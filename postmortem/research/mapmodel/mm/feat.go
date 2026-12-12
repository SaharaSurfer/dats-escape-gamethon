package mm

import (
	"math"

	"ra/maze"
)

// Band codes: 0 exit, 1 inner, 2 iring, 3 mid, 4 oring, 5 rim.
func BandCode(r *maze.Round, x, y int) int {
	d := r.Dist(x, y)
	in, out := r.Inner(), r.Outer()
	switch {
	case d < 12:
		return 0
	case d < in-8:
		return 1
	case d <= in+8:
		return 2
	case d < out-6:
		return 3
	case d <= out+6:
		return 4
	}
	return 5
}

// FineBand: 1-cell rings near ring/exit, else band code (+1000).
func FineBand(r *maze.Round, x, y int) int {
	d := r.Dist(x, y)
	in, out := r.Inner(), r.Outer()
	if math.Abs(d-in) <= 8 {
		return 100 + int(math.Floor(d-in)) + 10
	}
	if d-out >= -6 && d-out <= 14 {
		return 200 + int(math.Floor(d-out)) + 10
	}
	if d < 12 {
		return 300 + int(d)
	}
	return 1000 + BandCode(r, x, y)
}

func phase(x, y int) uint64 { return uint64((x%4)*4 + y%4) }

// LatKey: phase x fine band.
func LatKey(r *maze.Round, x, y int) uint64 {
	return phase(x, y)<<20 | uint64(FineBand(r, x, y))
}

// PatKey: phase, band, and (2k+1)^2-1 neighbour states base 3.
func (s *Snap) PatKey(x, y, k int) uint64 {
	v := uint64(0)
	for dy := -k; dy <= k; dy++ {
		for dx := -k; dx <= k; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			v = v*3 + uint64(s.At(x+dx, y+dy))
		}
	}
	b := uint64(FineBand(s.R, x, y))
	return v<<16 | phase(x, y)<<11 | b
}

// Conn describes a passage target: 0 not a passage cell; 1 other line of
// the passage already open; 2 rooms already joined over known floor (a loop
// would close); 3 rooms seen, not joined; 4 a room unseen.
// leaf: max over the two rooms of closed other passages (0..3) when the room
// has a seen floor cell and none of its other passages is open: 3 = this is
// its last way out.
func (s *Snap) Conn(x, y int) (conn, leaf int) {
	if maze.Class(x, y) != 'G' {
		return 0, 0
	}
	bx, by := (x+1)/2, (y+1)/2
	if maze.PassageState(s.At, bx, by) == 1 {
		return 1, 0
	}
	var comp [2]int32
	for k, rm := range maze.PassageRooms(bx, by) {
		comp[k] = -1
		for yy := 2*rm[1] - 1; yy <= 2*rm[1]; yy++ {
			for xx := 2*rm[0] - 1; xx <= 2*rm[0]; xx++ {
				if s.At(xx, yy) == F {
					comp[k] = s.Comp[yy*s.S+xx]
				}
			}
		}
		if comp[k] < 0 {
			continue
		}
		o, c := 0, 0
		for _, q := range maze.RoomPassages(rm[0], rm[1]) {
			if q == [2]int{bx, by} {
				continue
			}
			switch maze.PassageState(s.At, q[0], q[1]) {
			case 1:
				o++
			case 2:
				c++
			}
		}
		if o == 0 && c > leaf {
			leaf = c
		}
	}
	switch {
	case comp[0] < 0 || comp[1] < 0:
		return 4, leaf
	case comp[0] == comp[1]:
		return 2, leaf
	}
	return 3, leaf
}
