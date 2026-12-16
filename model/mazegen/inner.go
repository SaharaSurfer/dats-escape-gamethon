package main

import (
	"image"
	"math"
	"math/rand"
)

// The maze inside ring 2 as the server's maps have it, measured on map A
// (100 rounds on one map) and on the fresh maps since round 18782
// (/tmp/amc-spine, mapA.grid and cache/): from each open mouth of the
// exit's frame one sealed spine winds out to the ring's corridor; all other
// floor inside is pockets, each a braided spanning tree joined to the
// corridor alone, by one opening or two, and a few sealed islands. Lengths
// and counts are those of an 823 map, scaled by the interior's radius.

// breach is a passage to cut from a room straight out to ring 2.
type breach struct {
	room int
	d    image.Point
}

// Room labels besides 0, the maze between the rings, and the pockets and
// islands from 1: rooms of no Kruskal passage (the wall inside ring 2, the
// exit, the spines) and rooms still to settle.
const (
	sealed = -1
	unset  = -2
)

// fitted builds the fitted maze: between the rings a Kruskal spanning tree
// of rooms as before, inside ring 2 the spines of the open arms (arm, as
// armDraws drew it), pockets and islands.
func (m maze) fitted(rooms []image.Point, ids map[image.Point]int,
	edges []gate, arm [4]int, rng *rand.Rand) {
	c := m.Stride / 2
	_, ring := rings(m.Stride)
	edge := ring - 2     // 196.5: the corridor's inner edge
	limit := ring - 3.5  // 195: the inside's floor stays within
	scale := limit / 195 // lengths and counts measured on an 823 map
	centre := func(j int) (float64, float64) {
		return float64(rooms[j].X-c) - 0.5, float64(rooms[j].Y-c) - 0.5
	}
	radius := func(j int) float64 { return math.Hypot(centre(j)) }
	label := make([]int, len(rooms))
	inside := make([]bool, len(rooms))
	spine := make([]bool, len(rooms)) // past the arms
	for j, p := range rooms {
		x, y := centre(j)
		switch {
		case math.Hypot(math.Abs(x)+0.5, math.Abs(y)+0.5) < limit:
			label[j], inside[j] = unset, true
		case math.Hypot(x, y) < ring:
			label[j] = sealed
			m.square(p, -1, 0, wall)
		}
	}
	next := func(j int, d image.Point) int {
		if j < 0 {
			return -1
		}
		if n, ok := ids[rooms[j].Add(d.Mul(4))]; ok {
			return n
		}
		return -1
	}
	var passages []gate
	var holes []breach
	far := -1 // the spine with a far-off opening, in 1 map of 10
	if rng.Float64() < 0.1 {
		far = rng.Intn(4)
	}
	hub := ids[image.Pt(c+1, c+1)]
	if arm != [4]int{} {
		label[hub] = sealed
	}
	for i, d := range mouths {
		if arm[i] == 0 {
			continue
		}
		e := image.Pt(abs(d.Y), abs(d.X))
		along := func(j int) float64 {
			x, y := centre(j)
			return x*float64(d.X) + y*float64(d.Y)
		}
		lat := func(j int) float64 {
			x, y := centre(j)
			return x*float64(e.X) + y*float64(e.Y)
		}
		// free rooms of this spine's wedge, so spines never meet.
		free := func(j int, taken map[int]bool) bool {
			return j >= 0 && label[j] == unset && !taken[j] &&
				math.Abs(lat(j)) < along(j)-2
		}
		// The arm's rooms, as arms stamps it, up to its closed passage.
		line := []int{hub}
		s := d.X + d.Y
		for k := frameRing; k < armEnd(c, s, arm[i]); k++ {
			v, p := c+k*s, image.Pt(c+1, c+1)
			if v%4 == 1 || v%4 == 2 {
				continue
			}
			if v%4 == 3 {
				v++
			}
			if d.X != 0 {
				p.X = v
			} else {
				p.Y = v
			}
			if j := ids[p]; j != line[len(line)-1] {
				line = append(line, j)
				label[j] = sealed
			}
		}
		// The main line follows a lateral wave, never backs out by more
		// than one room and is 270–330 cells long (275–330 measured).
		start := line[len(line)-1]
		var path []int
		for try := 0; inside[start]; try++ {
			amp := scale * (8 + 14*rng.Float64())
			wave := scale * (80 + 50*rng.Float64())
			phase := 2 * math.Pi * rng.Float64()
			tilt := 0.06 * (2*rng.Float64() - 1)
			if i == far {
				tilt = math.Copysign(0.25+0.35*rng.Float64(), tilt)
			}
			off := scale * 10 * (2*rng.Float64() - 1)
			path = path[:0]
			taken := map[int]bool{}
			at, top := start, radius(start)
			for {
				ahead := next(at, d)
				if ahead < 0 || !inside[ahead] {
					break
				}
				x := along(at) + 4
				want := off + tilt*x + amp*math.Sin(2*math.Pi*x/wave+phase) -
					lat(at)
				side := e
				if want < 0 {
					side = e.Mul(-1)
				}
				var sides []image.Point
				switch {
				case len(path) == 0: // the arm's passage ahead is closed
					sides = []image.Point{side, side.Mul(-1)}
				case math.Abs(want) > 2 && rng.Float64() < 0.8:
					sides = []image.Point{side}
				case rng.Float64() < 0.15:
					sides = []image.Point{e.Mul(1 - 2*rng.Intn(2))}
				}
				for _, v := range sides {
					if j := next(at, v); free(j, taken) && radius(j) > top-3.5 {
						ahead = j
						break
					}
				}
				taken[ahead] = true
				path = append(path, ahead)
				at, top = ahead, max(top, radius(ahead))
			}
			cells := along(start) + 4*float64(len(path))
			if math.Abs(cells-300*scale) <= 30*scale || try == 30 {
				break
			}
		}
		for _, j := range path {
			label[j], spine[j] = sealed, true
		}
		line = append(line, path...)
		for k := 1; k < len(line); k++ {
			passages = append(passages, gate{line[k-1], line[k]})
		}
		holes = append(holes, breach{line[len(line)-1], d})
		if len(path) < 2 {
			continue
		}
		// Side stubs of 1–3 rooms and 2×2 bays, about 5 and 4 a spine,
		// bring a spine to ~100 rooms with ~15% junctions.
		grow := func(j int, v image.Point) int {
			n := next(j, v)
			if !free(n, nil) {
				return -1
			}
			label[n], spine[n] = sealed, true
			passages = append(passages, gate{j, n})
			return n
		}
		stubs, bays := len(path)/12, len(path)/15
		for try := 0; stubs > 0 && try < 50; try++ {
			k := grow(path[rng.Intn(len(path)-1)], mouths[rng.Intn(4)])
			if k < 0 {
				continue
			}
			stubs--
			for n := rng.Intn(3); n > 0; n-- {
				if l := grow(k, mouths[rng.Intn(4)]); l >= 0 {
					k = l
				}
			}
		}
		for try := 0; bays > 0 && try < 50; try++ {
			j := path[rng.Intn(len(path)-1)]
			v := mouths[rng.Intn(4)]
			g := image.Pt(v.Y, v.X).Mul(1 - 2*rng.Intn(2))
			b1 := next(j, v)
			b2, b4 := next(b1, v), next(b1, g)
			b3 := next(b2, g)
			if !free(b1, nil) || !free(b2, nil) || !free(b3, nil) ||
				!free(b4, nil) {
				continue
			}
			bay := []int{j, b1, b2, b3, b4, b1}
			for k := 1; k < len(bay); k++ {
				label[bay[k]], spine[bay[k]] = sealed, true
				passages = append(passages, gate{bay[k-1], bay[k]})
			}
			bays--
		}
	}
	// Pockets grow from ~55 rooms on the ring at uneven rates, so they reach
	// from the ring towards the centre, 40 to 2,800 floor cells each; ~6
	// islands grow from inside to at most 100 rooms.
	type region struct {
		frontier         []int
		weight           float64
		home, size, most int
	}
	var regions []*region
	settle := func(j, id int) {
		label[j] = id
		r := regions[id-1]
		r.size++
		for _, v := range mouths {
			if n := next(j, v); n >= 0 && label[n] == unset {
				r.frontier = append(r.frontier, n)
			}
		}
	}
	found := func(j, most int) {
		regions = append(regions,
			&region{weight: math.Exp(0.25 * rng.NormFloat64()), home: j,
				most: most})
		settle(j, len(regions))
	}
	var shore []breach // rooms an opening can join to the corridor
	for j := range rooms {
		for _, v := range mouths {
			x, y := centre(j)
			out := (x*float64(v.X) + y*float64(v.Y)) / radius(j)
			if n := next(j, v); label[j] == unset && out >= 0.7 &&
				(n < 0 || !inside[n]) {
				shore = append(shore, breach{j, v})
			}
		}
	}
	rng.Shuffle(len(shore), func(i, j int) {
		shore[i], shore[j] = shore[j], shore[i]
	})
	var seeds []image.Point
	for _, b := range shore {
		p := rooms[b.room]
		near := label[b.room] != unset
		for _, q := range seeds {
			near = near || abs(p.X-q.X)+abs(p.Y-q.Y) < 14
		}
		if !near && len(seeds) < int(math.Round(55*scale)) {
			seeds = append(seeds, p)
			found(b.room, len(rooms))
		}
	}
	pockets := len(regions)
	for range 1000 {
		if len(regions) == pockets+int(math.Round(6*scale*scale)) {
			break
		}
		j := rng.Intn(len(rooms))
		if r := radius(j) / limit; label[j] == unset && r > 0.3 && r < 0.75 {
			found(j, 5+rng.Intn(96))
		}
	}
	for {
		total := 0.0
		for _, r := range regions {
			if len(r.frontier) > 0 && r.size < r.most {
				total += r.weight
			}
		}
		if total == 0 {
			break
		}
		pick, id := rng.Float64()*total, 0
		for k, r := range regions {
			if len(r.frontier) > 0 && r.size < r.most {
				pick -= r.weight
				if id = k + 1; pick < 0 {
					break
				}
			}
		}
		r := regions[id-1]
		n := rng.Intn(len(r.frontier))
		j := r.frontier[n]
		r.frontier[n] = r.frontier[len(r.frontier)-1]
		r.frontier = r.frontier[:len(r.frontier)-1]
		if label[j] == unset {
			settle(j, id)
		}
	}
	// Rooms no region reached, shut in by a spine, are islands too.
	for j := range rooms {
		if label[j] != unset {
			continue
		}
		found(j, len(rooms))
		r := regions[len(regions)-1]
		for len(r.frontier) > 0 {
			n := r.frontier[len(r.frontier)-1]
			r.frontier = r.frontier[:len(r.frontier)-1]
			if label[n] == unset {
				settle(n, len(regions))
			}
		}
	}
	// A region of one room would have no passage: it joins a pocket beside
	// it, or else a spine as a stub.
	for _, r := range regions {
		for _, v := range mouths {
			n := next(r.home, v)
			if r.size != 1 || n < 0 {
				continue
			}
			if label[n] > 0 && regions[label[n]-1].size > 1 {
				label[r.home], r.size = label[n], 0
			} else if spine[n] {
				label[r.home], r.size = sealed, 0
				passages = append(passages, gate{n, r.home})
			}
		}
	}
	for _, g := range passages {
		if p, q := rooms[g.a], rooms[g.b]; p.X+p.Y < q.X+q.Y {
			m.carve(p, q, 1, 2)
		} else {
			m.carve(q, p, 1, 2)
		}
	}
	m.kruskal(rooms, edges, label, rng)
	for _, h := range holes {
		m.breach(rooms[h.room], h.d, edge)
	}
	// Each pocket opens onto the corridor once, a third of them twice a
	// few rooms apart: ~75 openings a map, 2 cells wide.
	for id := 1; id <= pockets; id++ {
		want := 1 + rng.Intn(3)/2
		var made []image.Point
		for _, b := range shore {
			p := rooms[b.room]
			if len(made) == want || label[b.room] != id {
				continue
			}
			if len(made) == 1 {
				if d := abs(p.X-made[0].X) + abs(p.Y-made[0].Y); d < 8 || d > 20 {
					continue
				}
			}
			if m.breach(p, b.d, edge) {
				made = append(made, p)
			}
		}
	}
	// The corridor's inner edge, 196.5 to 197, is floor.
	for y := c - int(ring); y <= c+int(ring); y++ {
		for x := c - int(ring); x <= c+int(ring); x++ {
			r := math.Hypot(float64(x-c), float64(y-c))
			if r >= edge && r < ring-1.5 {
				m.SetColorIndex(x, y, ringFloor)
			}
		}
	}
}

// breach opens a passage two cells wide from the room anchored at p
// straight out along d, through the wall inside ring 2, to the cells at
// radius edge or more. It opens nothing and reports false where that
// passage would need more than 12 cells or run beside other floor.
func (m maze) breach(p, d image.Point, edge float64) bool {
	c := float64(m.Stride / 2)
	radius := func(q image.Point) float64 {
		return math.Hypot(float64(q.X)-c, float64(q.Y)-c)
	}
	e := image.Pt(abs(d.Y), abs(d.X))
	own := map[image.Point]bool{}
	for _, q := range []image.Point{{}, {1, 0}, {0, 1}, {1, 1}} {
		own[p.Sub(q)] = true
	}
	base := p
	if d.X+d.Y < 0 {
		base = p.Add(d)
	}
	var cut []image.Point
	for k := 1; ; k++ {
		v := base.Add(d.Mul(k))
		w := v.Sub(e)
		if radius(v) >= edge && radius(w) >= edge {
			break
		}
		if k > 12 {
			return false
		}
		cut = append(cut, v, w)
		own[v], own[w] = true, true
	}
	for _, q := range cut {
		for _, v := range mouths {
			if n := q.Add(v); !own[n] && radius(n) < edge &&
				m.ColorIndexAt(n.X, n.Y) != wall {
				return false
			}
		}
	}
	for _, q := range cut {
		m.SetColorIndex(q.X, q.Y, floor)
	}
	return true
}
