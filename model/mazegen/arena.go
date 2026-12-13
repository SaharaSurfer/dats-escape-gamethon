package main

import (
	"cmp"
	"image"
	"math"
	"math/rand"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

type cell = model.Cell
type ball struct{ pos, dir cell }
type arena struct {
	maze
	sites  map[cell]string
	balls  []ball
	food   map[cell]string
	nHatch int
	// wantBalls is the number of balls placement aimed for.
	wantBalls int
}

var axes = [...]cell{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
var faces = [...]string{"right", "left", "down", "up"}

func add(p, d cell) cell { return cell{p[0] + d[0], p[1] + d[1]} }

func (m maze) tile(p cell) uint8 { return m.ColorIndexAt(p[0], p[1]) }

// Multi-source walking distance from the edges of all spawn rooms.
func (m maze) spawnProtection() map[cell]bool {
	seen := map[cell]bool{}
	var layer []cell
	for i, v := range m.Pix {
		if v == spawn {
			p := cell{i % m.Stride, i / m.Stride}
			seen[p] = true
			layer = append(layer, p)
		}
	}
	for range 19 {
		var next []cell
		for _, p := range layer {
			for _, d := range axes {
				q := add(p, d)
				if !seen[q] && m.tile(q) != wall {
					seen[q] = true
					next = append(next, q)
				}
			}
		}
		layer = next
	}
	return seen
}

// Zones by distance from the centre, as the research draws them
// (research/recordings-analysis/REPORT.md:12): within 3 of the exit, inside
// the inner ring, the inner ring ±3, the middle, the outer ring ±3 and the
// spawn band beyond it (zoneOuter covers both).
const (
	zoneExit = iota
	zoneInner
	zoneInnerRing
	zoneMiddle
	zoneOuter
	zones
)

var zoneNames = [zones]string{"exit", "inner", "inner ring", "middle", "outer"}

func (m maze) zone(p cell) int {
	outer, inner := rings(m.Stride)
	c := m.Stride / 2
	r := math.Hypot(float64(p[0]-c), float64(p[1]-c))
	switch {
	case r <= 3:
		return zoneExit
	case r >= float64(outer)-3:
		return zoneOuter
	case math.Abs(r-inner) <= 3:
		return zoneInnerRing
	case r > inner:
		return zoneMiddle
	}
	return zoneInner
}

// Cheese and coins per 1,000 floor cells by zone as the server places them:
// undepleted rates in the outer ring and the middle (first 30 turns), and
// the rates seen all round elsewhere, where loot is not depleted
// (research/recordings-analysis/REPORT.md:127–128,134). The exit zone has
// no measurement and takes the inner rate.
var lootDensity = [zones][2]float64{
	zoneExit: {9.34, 4.94}, zoneInner: {9.34, 4.94},
	zoneInnerRing: {6.52, 2.88}, zoneMiddle: {7.2, 4.9}, zoneOuter: {6.15, 3.74},
}

// Lane lengths L = hi−lo of the 603 lanes with both ends seen, with how many
// had each (research/recordings-analysis/out/balls/tracks/lanes.tsv, column
// len): 7 to 72, median 13 (research/recordings-analysis/q5-balls.md:54).
var laneLengths = [...][2]int{
	{7, 12}, {8, 14}, {9, 189}, {10, 31}, {11, 13}, {12, 3}, {13, 104},
	{14, 36}, {15, 3}, {16, 4}, {17, 78}, {18, 18}, {19, 4}, {20, 1},
	{21, 32}, {22, 4}, {23, 2}, {25, 19}, {26, 4}, {27, 3}, {29, 9},
	{30, 1}, {33, 8}, {34, 3}, {37, 3}, {38, 1}, {40, 1}, {72, 3},
}

// Traps keep a trap-free 5×5 square (Chebyshev 2) around every hatch,
// teleport and ball lane (research/trap-spacing/REPORT.md:5,27,60–64), and
// two lanes were never closer than 5 (REPORT.md:63).
const trapGap, laneGap = 2, 4

// segment is a straight run of floor between two walls, a ball's lane.
type segment struct {
	start, axis cell
	length      int // L = hi − lo
}

func (s segment) cells() []cell {
	c := make([]cell, s.length+1)
	for k := range c {
		c[k] = cell{s.start[0] + k*s.axis[0], s.start[1] + k*s.axis[1]}
	}
	return c
}

// segments lists the wall-bounded runs along rows and columns whose every
// cell is ok, by length L.
func (m maze) segments(ok []bool) map[int][]segment {
	runs := map[int][]segment{}
	w := m.Stride
	for _, axis := range [...]cell{{1, 0}, {0, 1}} {
		for line := 0; line < w; line++ {
			at := func(k int) cell {
				if axis[0] == 1 {
					return cell{k, line}
				}
				return cell{line, k}
			}
			for k := 0; k < w; {
				if m.tile(at(k)) == wall {
					k++
					continue
				}
				start, valid := k, true
				for ; k < w && m.tile(at(k)) != wall; k++ {
					p := at(k)
					valid = valid && ok[p[1]*w+p[0]]
				}
				if valid && k-1 > start {
					s := segment{at(start), axis, k - 1 - start}
					runs[s.length] = append(runs[s.length], s)
				}
			}
		}
	}
	return runs
}

// mark sets every cell within Chebyshev r of p.
func (m maze) mark(grid []bool, p cell, r int) {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			x, y := p[0]+dx, p[1]+dy
			if x >= 0 && y >= 0 && x < m.Stride && y < m.Stride {
				grid[y*m.Stride+x] = true
			}
		}
	}
}

func populate(m maze, seed int64, traps bool) *arena {
	a := &arena{maze: m, sites: map[cell]string{}, food: map[cell]string{}}
	rng := rand.New(rand.NewSource(seed + 1))
	// Keep pickups identical across the paired hazard/no-hazard runs.
	items := rand.New(rand.NewSource(seed + 2))
	safe := m.spawnProtection()
	ok := make([]bool, len(m.Pix))
	var eligible []cell
	for i, v := range m.Pix {
		if v != floor && v != ringFloor {
			continue
		}
		p := cell{i % m.Stride, i / m.Stride}
		zone := m.zone(p)
		cheese := lootDensity[zone][0] / 1000
		coin := cheese + lootDensity[zone][1]/1000
		switch r := items.Float64(); {
		case r < cheese:
			a.food[p] = "cheese"
		case r < coin:
			a.food[p] = "coin"
		case r < coin+0.0027:
			// First-sight bag density and picked equipment mix in 18523–27.
			n := (r - coin) / 0.0027 * 44
			switch {
			case n < 8:
				a.food[p] = "belt"
			case n < 17:
				a.food[p] = "armor"
			case n < 27:
				a.food[p] = "boots"
			default:
				a.food[p] = "cap"
			}
		}
		// No hatch, teleport or lane was seen in the outer ring, the spawn
		// band or the exit zone (research/recordings-analysis/REPORT.md:65,174).
		if !traps || safe[p] || zone == zoneExit || zone == zoneOuter {
			continue
		}
		ok[i] = true
		eligible = append(eligible, p)
	}
	target := func(per10000 int) int {
		return (len(eligible)*per10000 + 5000) / 10000
	}
	blocked := make([]bool, len(m.Pix))
	a.wantBalls = target(34)
	a.placeBalls(m.segments(ok), blocked, rng)
	rng.Shuffle(len(eligible), func(i, j int) {
		eligible[i], eligible[j] = eligible[j], eligible[i]
	})
	hatches, stationary := target(121), target(121)+target(55)
	c := m.Stride / 2
	outer, _ := rings(m.Stride)
	outerBand := 0.9 * float64(outer)
	for _, p := range eligible {
		if len(a.sites) == stationary {
			break
		}
		if blocked[p[1]*m.Stride+p[0]] {
			continue
		}
		kind := "teleport"
		if a.nHatch < hatches {
			dx, dy := p[0]-c, p[1]-c
			if float64(dx*dx+dy*dy) >= outerBand*outerBand && rng.Intn(2) == 0 {
				continue
			}
			// No hatch under a coin or cheese (postmortem/README.md:99).
			if f := a.food[p]; f == "coin" || f == "cheese" {
				continue
			}
			kind = "hatch"
			a.nHatch++
		}
		a.sites[p] = kind
		m.mark(blocked, p, trapGap)
	}
	return a
}

// placeBalls puts up to wantBalls balls on lanes whose lengths follow the
// measured ones, each lane at least laneGap+1 from another, and marks the
// cells within trapGap of every lane as blocked.
func (a *arena) placeBalls(runs map[int][]segment, blocked []bool,
	rng *rand.Rand) {
	for _, l := range laneLengths {
		r := runs[l[0]]
		rng.Shuffle(len(r), func(i, j int) { r[i], r[j] = r[j], r[i] })
	}
	near := make([]bool, len(a.Pix))
	for len(a.balls) < a.wantBalls {
		total := 0
		for _, l := range laneLengths {
			if len(runs[l[0]]) > 0 {
				total += l[1]
			}
		}
		if total == 0 {
			return
		}
		draw := rng.Intn(total)
		length := 0
		for _, l := range laneLengths {
			if len(runs[l[0]]) == 0 {
				continue
			}
			if draw < l[1] {
				length = l[0]
				break
			}
			draw -= l[1]
		}
		// Try runs of the drawn length until one fits, so that crowding does
		// not favour short lanes. A length with no run left drops out.
		var s segment
		var lane []cell
		for r := runs[length]; len(r) > 0 && lane == nil; r = runs[length] {
			s, runs[length] = r[len(r)-1], r[:len(r)-1]
			lane = s.cells()
			if slices.ContainsFunc(lane, func(p cell) bool {
				return near[p[1]*a.Stride+p[0]]
			}) {
				lane = nil
			}
		}
		if lane == nil {
			continue
		}
		for _, p := range lane {
			a.mark(near, p, laneGap)
			a.mark(blocked, p, trapGap)
		}
		d := s.axis
		if rng.Intn(2) == 0 {
			d = cell{-d[0], -d[1]}
		}
		a.balls = append(a.balls, ball{lane[rng.Intn(len(lane))], d})
	}
}

func (a *arena) picture() *image.Paletted {
	im := image.NewPaletted(a.Rect, palette)
	copy(im.Pix, a.Pix)
	for p, s := range a.sites {
		ink := uint8(hatchInk)
		if s == "teleport" {
			ink = teleportInk
		}
		im.SetColorIndex(p[0], p[1], ink)
	}
	for _, b := range a.balls {
		im.SetColorIndex(b.pos[0], b.pos[1], ballInk)
	}
	return im
}

func abs(n int) int { return max(n, -n) }

// lane is the end cells a ball rolls between, behind it first: it turns
// back at a wall.
func (m maze) lane(b ball) [2]cell {
	ends := [2]cell{b.pos, b.pos}
	back := cell{-b.dir[0], -b.dir[1]}
	for m.tile(add(ends[0], back)) != wall {
		ends[0] = add(ends[0], back)
	}
	for m.tile(add(ends[1], b.dir)) != wall {
		ends[1] = add(ends[1], b.dir)
	}
	return ends
}

// segment is a ball's lane from its lower end along the positive axis.
func (m maze) segment(b ball) segment {
	e := m.lane(b)
	lo := cell{min(e[0][0], e[1][0]), min(e[0][1], e[1][1])}
	return segment{lo, cell{abs(b.dir[0]), abs(b.dir[1])},
		abs(e[1][0]-e[0][0]) + abs(e[1][1]-e[0][1])}
}

// hidden is every trap of the arena, for a recording's hidden layer.
func (a *arena) hidden() *contracts.HiddenTraps {
	h := &contracts.HiddenTraps{
		Hatches: [][2]int{}, Teleports: [][2]int{}, Lanes: [][4]int{}}
	for p, kind := range a.sites {
		if kind == "hatch" {
			h.Hatches = append(h.Hatches, [2]int(p))
		} else {
			h.Teleports = append(h.Teleports, [2]int(p))
		}
	}
	for _, b := range a.balls {
		e := a.lane(b)
		h.Lanes = append(h.Lanes, [4]int{e[0][0], e[0][1], e[1][0], e[1][1]})
	}
	byCell := func(p, q [2]int) int {
		return cmp.Or(cmp.Compare(p[0], q[0]), cmp.Compare(p[1], q[1]))
	}
	slices.SortFunc(h.Hatches, byCell)
	slices.SortFunc(h.Teleports, byCell)
	return h
}

// A route outside every ball lane and every stationary trap is sufficient
// for a safe crossing. Failure to find one leaves timed crossings possible.
func (a *arena) safeDistance() int {
	m := a.maze
	masked := image.NewPaletted(m.Rect, palette)
	copy(masked.Pix, m.Pix)
	for p := range a.sites {
		masked.SetColorIndex(p[0], p[1], wall)
	}
	for _, b := range a.balls {
		ends := m.lane(b)
		for p := ends[0]; p != add(ends[1], b.dir); p = add(p, b.dir) {
			masked.SetColorIndex(p[0], p[1], wall)
		}
	}
	m.Paletted = masked
	p := m.starts[0]
	return m.distances()[p.Y*m.Stride+p.X]
}
