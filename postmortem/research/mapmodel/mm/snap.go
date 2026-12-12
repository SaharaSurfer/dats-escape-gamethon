// Package mm: snapshot of what the squad knew at turn T, D18 port, features.
package mm

import (
	"math"

	"ra/maze"
)

const (
	U = maze.Unseen
	F = maze.Floor
	W = maze.Wall
)

// Snap is knowledge at turn T for one round.
type Snap struct {
	R    *maze.Round
	T    int
	S    int
	K    []uint8 // label known at T
	Comp []int32 // floor component id (known floor, 4-conn), -1 otherwise
	// D18 sets (planner port), indexed by cell
	Shut, Pinch, Pill, Lined []bool
	// Why: bit0 across-wall, bit1 one-wide step, bit2 between two walls, bit3 behind wall
	Why []uint8
	Known                    []int // indices of known cells
}

func (s *Snap) At(x, y int) uint8 {
	if x < 0 || y < 0 || x >= s.S || y >= s.S {
		return U
	}
	return s.K[y*s.S+x]
}

func NewSnap(r *maze.Round, T int) *Snap {
	s := &Snap{R: r, T: T, S: r.Size, K: make([]uint8, len(r.Lab))}
	for i, l := range r.Lab {
		if l != 0 && int(r.Turn[i]) <= T {
			s.K[i] = l
			s.Known = append(s.Known, i)
		}
	}
	s.d18()
	s.comps()
	return s
}

// FromLab builds a snapshot from an arbitrary knowledge array (for online use).
func FromLab(r *maze.Round, K []uint8) *Snap {
	s := &Snap{R: r, S: r.Size, K: K}
	for i, l := range K {
		if l != 0 {
			s.Known = append(s.Known, i)
		}
	}
	s.d18()
	s.comps()
	return s
}

func (s *Snap) comps() {
	n := len(s.K)
	s.Comp = make([]int32, n)
	for i := range s.Comp {
		s.Comp[i] = -1
	}
	var id int32
	stack := []int{}
	for _, i := range s.Known {
		if s.K[i] != F || s.Comp[i] >= 0 {
			continue
		}
		s.Comp[i] = id
		stack = append(stack[:0], i)
		for len(stack) > 0 {
			c := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			x, y := c%s.S, c/s.S
			for _, d := range D4 {
				nx, ny := x+d[0], y+d[1]
				if s.At(nx, ny) == F {
					j := ny*s.S + nx
					if s.Comp[j] < 0 {
						s.Comp[j] = id
						stack = append(stack, j)
					}
				}
			}
		}
		id++
	}
}

var D4 = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

func roomLine(v int) bool { return v%4 == 0 || v%4 == 3 }

func across(x, y int) (int, int, bool) {
	mate := func(v int) int {
		if v%4 == 3 {
			return v + 1
		}
		return v - 1
	}
	xr, yr := roomLine(x), roomLine(y)
	switch {
	case xr && !yr:
		return mate(x), y, true
	case yr && !xr:
		return x, mate(y), true
	}
	return x, y, false
}

func behind(x, y int) (int, int, bool) {
	mate := func(v int) int {
		if v%4 == 1 {
			return v + 1
		}
		return v - 1
	}
	xr, yr := roomLine(x), roomLine(y)
	switch {
	case xr && !yr:
		return x, mate(y), true
	case yr && !xr:
		return mate(x), y, true
	}
	return x, y, false
}

// d18 ports shut, pinched, pillars and lined from bot/planner/planner.go.
func (s *Snap) d18() {
	n := len(s.K)
	s.Shut = make([]bool, n)
	s.Pinch = make([]bool, n)
	s.Pill = make([]bool, n)
	s.Lined = make([]bool, n)
	s.Why = make([]uint8, n)
	S := s.S
	wall := func(x, y int) bool { return s.At(x, y) == W }
	unk := func(x, y int) bool {
		return x >= 0 && y >= 0 && x < S && y < S && s.K[y*S+x] == U
	}
	var squeezed []int
	var acr []int
	walls, open := 0, 0
	c0 := (S - 1) / 2
	rP := float64(c0 - 26)
	for _, i := range s.Known {
		x, y := i%S, i/S
		t := s.K[i]
		if t == F {
			for _, d := range D4 {
				ux, uy := x+d[0], y+d[1]
				sx, sy := d[1], d[0]
				if unk(ux, uy) && (wall(ux+sx, uy+sy) || wall(x+sx, y+sy)) &&
					(wall(ux-sx, uy-sy) || wall(x-sx, y-sy)) {
					squeezed = append(squeezed, uy*S+ux)
					s.Why[uy*S+ux] |= 2
				}
			}
			continue
		}
		for _, d := range [2][2]int{{1, 0}, {0, 1}} {
			mx, my := x+d[0], y+d[1]
			if unk(mx, my) && wall(x+2*d[0], y+2*d[1]) {
				squeezed = append(squeezed, my*S+mx)
				s.Why[my*S+mx] |= 4
				if math.Hypot(float64(mx-c0), float64(my-c0)) < rP {
					s.Pinch[my*S+mx] = true
				}
			}
		}
		if bx, by, ok := behind(x, y); ok && unk(bx, by) {
			squeezed = append(squeezed, by*S+bx)
			s.Why[by*S+bx] |= 8
		}
		if mx, my, ok := across(x, y); ok {
			switch s.At(mx, my) {
			case U:
				if mx >= 0 && my >= 0 && mx < S && my < S {
					acr = append(acr, my*S+mx)
				}
			case W:
				walls++
			default:
				open++
			}
		}
	}
	if open*7 <= walls {
		for _, i := range acr {
			s.Shut[i] = true
			s.Why[i] |= 1
		}
	}
	for _, i := range squeezed {
		s.Shut[i] = true
	}
	// pillars
	type tk [2]int
	pw, po := map[tk]int{}, map[tk]int{}
	holes := map[tk]bool{}
	for _, i := range s.Known {
		x, y := i%S, i/S
		if roomLine(x) || roomLine(y) {
			continue
		}
		if s.K[i] == W {
			pw[tk{x / 32, y / 32}]++
		} else {
			po[tk{x / 32, y / 32}]++
			holes[tk{x / 4, y / 4}] = true
		}
	}
	for i := range s.K {
		if s.K[i] != U {
			continue
		}
		x, y := i%S, i/S
		if roomLine(x) || roomLine(y) {
			continue
		}
		t := tk{x / 32, y / 32}
		n := pw[t]
		if n >= 8 && po[t]*3 <= n && !holes[tk{x / 4, y / 4}] {
			s.Pill[i] = true
		}
	}
	// lined
	for _, i := range s.Known {
		if s.K[i] != W {
			continue
		}
		x, y := i%S, i/S
		for _, sd := range D4 {
			if s.At(x+sd[0], y+sd[1]) != F {
				continue
			}
			for _, al := range [2][2]int{{sd[1], sd[0]}, {-sd[1], -sd[0]}} {
				for k := 1; k <= 12; k++ {
					cx, cy := x+al[0]*k, y+al[1]*k
					if !unk(cx, cy) || s.At(cx+sd[0], cy+sd[1]) != F {
						break
					}
					s.Lined[cy*S+cx] = true
				}
			}
		}
	}
}

// D18Wall: the planner's "almost surely wall" (+40 or +1000).
func (s *Snap) D18Wall(i int) bool { return s.Shut[i] || s.Pill[i] }

// Frontier: unknown and 4-adjacent to known floor.
func (s *Snap) Frontier(i int) bool {
	x, y := i%s.S, i/s.S
	for _, d := range D4 {
		if s.At(x+d[0], y+d[1]) == F {
			return true
		}
	}
	return false
}

// Near: unknown, a known cell within Chebyshev 2.
func (s *Snap) Near(i int) bool {
	x, y := i%s.S, i/s.S
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			if s.At(x+dx, y+dy) != U {
				return true
			}
		}
	}
	return false
}
