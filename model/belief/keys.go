// Package belief is the predicted map: for each unseen cell, the
// probability that it is floor (postmortem/README.md, section 4, Predicted
// map). Count tables trained offline on the recordings score a cell from
// its lattice phase, its distance band, the 3×3 and 5×5 patterns of known
// cells round it, and, near the rings, what other maps had there.
package belief

import "math"

// Cell labels, as model.Terrain numbers them.
const (
	unknown uint8 = iota
	floor
	wall
)

// geom is the fixed layout of a map of one size: the centre, the inner
// ring and the outer ring (docs/RULES.md).
type geom struct {
	size            int
	c, inner, outer float64
}

func newGeom(size int) geom {
	c := float64((size - 1) / 2)
	outer := c - 18
	return geom{size: size, c: c, inner: (outer + 4) / 2, outer: outer}
}

func (g geom) dist(x, y int) float64 {
	return math.Hypot(float64(x)-g.c, float64(y)-g.c)
}

// interior tells whether (x,y) lies away from the exit, the rings and the
// rim: the part generated afresh per map.
func (g geom) interior(x, y int) bool {
	d := g.dist(x, y)
	return d >= 12 && d < g.outer-9 && abs(d-g.inner) > 10
}

// telling marks the interior cells that are not lattice rooms (both
// coordinates 0 or 3 modulo 4): the cells that tell one map from another,
// as every map shares the rest.
func (g geom) telling() []bool {
	room := func(v int) bool { return v%4 == 0 || v%4 == 3 }
	t := make([]bool, g.size*g.size)
	for i := range t {
		x, y := i%g.size, i/g.size
		t[i] = g.interior(x, y) && (!room(x) || !room(y))
	}
	return t
}

// band codes the radial band: 0 exit, 1 inner, 2 inner ring, 3 middle,
// 4 outer ring, 5 rim.
func (g geom) band(d float64) int {
	switch {
	case d < 12:
		return 0
	case d < g.inner-8:
		return 1
	case d <= g.inner+8:
		return 2
	case d < g.outer-6:
		return 3
	case d <= g.outer+6:
		return 4
	}
	return 5
}

// fineBand is a one-cell ring near the rings and the exit, the band
// (+1000) elsewhere. Below 1000 is the frame: the part every map shares.
func (g geom) fineBand(x, y int) int {
	d := g.dist(x, y)
	if math.Abs(d-g.inner) <= 8 {
		return 110 + int(math.Floor(d-g.inner))
	}
	if d-g.outer >= -6 && d-g.outer <= 14 {
		return 210 + int(math.Floor(d-g.outer))
	}
	if d < 12 {
		return 300 + int(d)
	}
	return 1000 + g.band(d)
}

// keys of the unknown cell (x,y) under knowledge k: the lattice key and
// the 3×3 and 5×5 pattern keys. vote is the other maps' vote on the cell
// (see votes), used only in the frame.
func keys(k []uint8, g geom, x, y int, vote uint8) [3]uint64 {
	fb := g.fineBand(x, y)
	tv := uint64(vote)
	if fb >= 1000 {
		tv = 0
	}
	ph := uint64((x%4)*4 + y%4)
	var v3, v5 uint64
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			l := unknown
			if nx, ny := x+dx, y+dy; nx >= 0 && ny >= 0 && nx < g.size && ny < g.size {
				l = k[ny*g.size+nx]
			}
			v5 = v5*3 + uint64(l)
			if dx >= -1 && dx <= 1 && dy >= -1 && dy <= 1 {
				v3 = v3*3 + uint64(l)
			}
		}
	}
	tail := ph<<11 | uint64(fb)
	return [3]uint64{
		ph<<20 | uint64(fb) | tv<<30,
		(v3<<16 | tail) ^ tv<<62,
		(v5<<16 | tail) ^ tv<<62,
	}
}
