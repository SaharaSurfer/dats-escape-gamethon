// Package bl holds ball helpers shared by the cmd/ball-* programs.
package bl

import (
	"ra/rec"
)

const Speed = 6

type Cell = rec.Cell

// Axis: 0 = ball moves along x (row lane, facing left/right), 1 = along y.
func Axis(f string) int {
	switch f {
	case "left", "right":
		return 0
	case "up", "down":
		return 1
	}
	return -1
}

func Sign(f string) int {
	if f == "left" || f == "up" {
		return -1
	}
	return 1
}

// Line identifies a row (axis 0, fixed y) or column (axis 1, fixed x).
type Line struct {
	Axis, Fixed int
}

func LineOf(c Cell, axis int) Line { return Line{axis, c[1-axis]} }

type Sight struct {
	Turn   int
	Pos    Cell
	Sign   int
	Axis   int
	Active int // -1 field absent, 0 false, 1 true
}

// Index precomputes per-round lookups.
type Index struct {
	R          *rec.Round
	ByTurn     map[int]*rec.Frame
	Walls      map[Cell]bool // union over the round
	WallFirst  map[Cell]int  // first turn a wall was seen
	CellFirst  map[Cell]int  // first turn a floor cell was seen
	Sights     map[Line][]Sight
	SightsTurn map[int][]Sight
}

func NewIndex(r *rec.Round) *Index {
	ix := &Index{R: r, ByTurn: map[int]*rec.Frame{}, Walls: map[Cell]bool{},
		WallFirst: map[Cell]int{}, CellFirst: map[Cell]int{},
		Sights: map[Line][]Sight{}, SightsTurn: map[int][]Sight{}}
	for _, fr := range r.Frames {
		t := fr.TurnNo
		ix.ByTurn[t] = fr
		for _, w := range fr.State.Walls {
			if !ix.Walls[w] {
				ix.Walls[w] = true
				ix.WallFirst[w] = t
			}
		}
		for _, c := range fr.State.Cells {
			if _, ok := ix.CellFirst[c]; !ok {
				ix.CellFirst[c] = t
			}
		}
		for _, tr := range fr.State.Traps {
			a := Axis(tr.Facing)
			if tr.Type != "ball" || a < 0 {
				continue
			}
			act := -1
			if tr.Active != nil {
				act = 0
				if *tr.Active {
					act = 1
				}
			}
			s := Sight{t, tr.Position, Sign(tr.Facing), a, act}
			ix.Sights[LineOf(tr.Position, a)] = append(ix.Sights[LineOf(tr.Position, a)], s)
			ix.SightsTurn[t] = append(ix.SightsTurn[t], s)
		}
	}
	return ix
}

func (ix *Index) In(c Cell) bool {
	return c[0] >= 0 && c[1] >= 0 && c[0] < ix.R.Size && c[1] < ix.R.Size
}

// Blocked reports whether c is a wall known by turn `by` (by<0: whole round)
// or off the map.
func (ix *Index) Blocked(c Cell, by int) bool {
	if !ix.In(c) {
		return true
	}
	t, ok := ix.WallFirst[c]
	return ok && (by < 0 || t <= by)
}

// Segment returns the open interval [lo,hi] along axis through c bounded by
// known walls (by turn `by`, whole round if by<0); the bool flags say whether
// each end is closed by a known wall (false = stopped at maxReach).
func (ix *Index) Segment(c Cell, axis, by, maxReach int) (lo, hi int, closedLo, closedHi bool) {
	lo, hi = c[axis], c[axis]
	p := c
	for i := 0; i < maxReach; i++ {
		p[axis] = lo - 1
		if ix.Blocked(p, by) {
			closedLo = true
			break
		}
		lo--
	}
	for i := 0; i < maxReach; i++ {
		p[axis] = hi + 1
		if ix.Blocked(p, by) {
			closedHi = true
			break
		}
		hi++
	}
	return
}

// Step advances a ball n cells in lane [lo,hi]; returns new pos, sign and
// the visited coordinates (excluding start).
func Step(pos, sign, lo, hi, n int) (int, int, []int) {
	var seen []int
	if lo == hi {
		return pos, sign, nil
	}
	for i := 0; i < n; i++ {
		if pos+sign < lo || pos+sign > hi {
			sign = -sign
		}
		pos += sign
		seen = append(seen, pos)
	}
	return pos, sign, seen
}

func Abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
