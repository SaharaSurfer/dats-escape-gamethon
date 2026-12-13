package main

import (
	"cmp"
	"image"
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

func (m maze) longLane(p, d cell) bool {
	n := 1
	for _, sign := range []int{-1, 1} {
		delta := cell{sign * d[0], sign * d[1]}
		for q := add(p, delta); n < 9 && m.tile(q) != wall; q = add(q, delta) {
			n++
		}
	}
	return n >= 9
}

func populate(m maze, seed int64, traps bool) *arena {
	a := &arena{maze: m, sites: map[cell]string{}, food: map[cell]string{}}
	rng := rand.New(rand.NewSource(seed + 1))
	// Keep pickups identical across the paired hazard/no-hazard runs.
	items := rand.New(rand.NewSource(seed + 2))
	safe := m.spawnProtection()
	var eligible []cell
	for i, v := range m.Pix {
		if v != floor && v != ringFloor {
			continue
		}
		p := cell{i % m.Stride, i / m.Stride}
		switch r := items.Float64(); {
		case r < 0.0056:
			a.food[p] = "cheese"
		case r < 0.00788:
			a.food[p] = "coin"
		case r < 0.01058:
			// First-sight bag density and picked equipment mix in 18523–27.
			n := (r - 0.00788) / 0.0027 * 44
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
		if !traps || safe[p] {
			continue
		}
		eligible = append(eligible, p)
	}
	rng.Shuffle(len(eligible), func(i, j int) {
		eligible[i], eligible[j] = eligible[j], eligible[i]
	})
	target := func(per10000 int) int {
		return (len(eligible)*per10000 + 5000) / 10000
	}
	hatches, stationary := target(121), target(121)+target(55)
	blocked := make([]bool, len(m.Pix))
	c := m.Stride / 2
	outerBand := 0.9 * float64(c-18)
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
			kind = "hatch"
			a.nHatch++
		}
		a.sites[p] = kind
		// Closest observed pair of stationary traps was three cells apart.
		for dx := -2; dx <= 2; dx++ {
			limit := 2 - abs(dx)
			for dy := -limit; dy <= limit; dy++ {
				blocked[(p[1]+dy)*m.Stride+p[0]+dx] = true
			}
		}
	}
	// Reshuffle so balls do not preferentially start near stationary traps.
	rng.Shuffle(len(eligible), func(i, j int) {
		eligible[i], eligible[j] = eligible[j], eligible[i]
	})
	for _, p := range eligible {
		if len(a.balls) == target(34) {
			break
		}
		if _, ok := a.sites[p]; ok {
			continue
		}
		d := axes[rng.Intn(4)]
		if m.longLane(p, d) {
			a.balls = append(a.balls, ball{p, d})
		}
	}
	return a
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
