package mm

import (
	"math"

	"ra/maze"
)

type Cnt struct{ F, N float32 }

// Model: hierarchical count tables, key = lattice phase + fine band
// (+ frame template in ring bands), 3x3 and 5x5 neighbourhoods.
type Model struct {
	Lat, K3, K5 map[uint64]*Cnt
	P0          float64
}

func NewModel() *Model {
	return &Model{Lat: map[uint64]*Cnt{}, K3: map[uint64]*Cnt{}, K5: map[uint64]*Cnt{}}
}

// Tmpl votes of other maps for frame cells (823 maps only).
type Tmpl struct {
	S      int
	Fl, Wl []uint16
}

func NewTmpl(maps []*maze.Round, S int) *Tmpl {
	t := &Tmpl{S: S, Fl: make([]uint16, S*S), Wl: make([]uint16, S*S)}
	for _, m := range maps {
		if m.Size != S {
			continue
		}
		for i, l := range m.Lab {
			if l == maze.Floor {
				t.Fl[i]++
			} else if l == maze.Wall {
				t.Wl[i]++
			}
		}
	}
	return t
}

// Vote for cell i excluding the labels of map own: 0 none, 1 W, 2 F, 3 mixed.
func (t *Tmpl) Vote(own *maze.Round, i int) uint64 {
	if t == nil || own.Size != t.S {
		return 0
	}
	f, w := int(t.Fl[i]), int(t.Wl[i])
	if ol := own.Lab[i]; ol == maze.Floor {
		f--
	} else if ol == maze.Wall {
		w--
	}
	switch {
	case f+w == 0:
		return 0
	case f == 0:
		return 1
	case w == 0:
		return 2
	}
	return 3
}

func frame(fb int) bool { return fb < 1000 }

// Keys for cell (x,y) in snapshot s; tv = template vote.
func (s *Snap) Keys(x, y int, tv uint64) (lat, k3, k5 uint64) {
	fb := FineBand(s.R, x, y)
	if !frame(fb) {
		tv = 0
	}
	lat = LatKey(s.R, x, y) | tv<<30
	k3 = s.PatKey(x, y, 1) ^ tv<<62
	k5 = s.PatKey(x, y, 2) ^ tv<<62
	return
}

func add(m map[uint64]*Cnt, k uint64, y bool) {
	c := m[k]
	if c == nil {
		c = &Cnt{}
		m[k] = c
	}
	c.N++
	if y {
		c.F++
	}
}

// Train adds the snapshot targets: cells unknown at T and seen later; far
// cells (no known cell within 2) are sampled 1 in farEvery.
func (m *Model) Train(s *Snap, own *maze.Round, t *Tmpl, farEvery int) {
	r := s.R
	for i, l := range r.Lab {
		if l == 0 || int(r.Turn[i]) <= s.T {
			continue
		}
		if !s.Near(i) && i%farEvery != 0 {
			continue
		}
		x, y := i%r.Size, i/r.Size
		a, b, c := s.Keys(x, y, t.Vote(own, i))
		add(m.Lat, a, l == F)
		add(m.K3, b, l == F)
		add(m.K5, c, l == F)
	}
}

func (m *Model) Finish() {
	var f, n float64
	for _, c := range m.Lat {
		f += float64(c.F)
		n += float64(c.N)
	}
	m.P0 = f / n
}

func sm(c *Cnt, prior, a float64) float64 {
	if c == nil {
		return prior
	}
	return (float64(c.F) + a*prior) / (float64(c.N) + a)
}

// P of floor for unknown cell (x,y).
func (m *Model) P(s *Snap, x, y int, tv uint64) float64 {
	a, b, c := s.Keys(x, y, tv)
	pl := sm(m.Lat[a], m.P0, 2)
	p3 := sm(m.K3[b], pl, 4)
	return sm(m.K5[c], p3, 4)
}

// Leaf rule: a passage cell that is the last unknown way out of a seen room
// whose other three passages are known closed is floor.
func (s *Snap) LeafOpen(x, y int) bool {
	c, l := s.Conn(x, y)
	return c != 0 && l == 3
}

func Clamp(p float64) float64 { return math.Min(math.Max(p, 1e-3), 1-1e-3) }
