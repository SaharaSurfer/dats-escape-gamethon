package planner

import (
	"math"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// mark is the set of reasons a cell costs more than a plain step.
type mark uint8

const (
	markTrail    mark = 1 << iota // in g.trail
	markUnlikely                  // in g.shut, or an unseen pillar cell
	markLined                     // in g.lined
	markPinched                   // in g.pinched
	markFoe                       // in g.foes
	markNoRest                    // in g.noRest
	markWalked                    // in g.walked
)

// price is the price of standing on a cell with marks m.
func price(m mark, untested int) int32 {
	p := int32(1)
	if m&markTrail != 0 {
		p += retread
	}
	if m&markUnlikely != 0 {
		p += unlikely
	}
	if m&markLined != 0 {
		p += doubtful
	}
	if m&markPinched != 0 {
		p += never
	}
	if m&markFoe != 0 {
		p += wary
	}
	if m&markNoRest != 0 {
		// D28: of two ways as short, the one off a ball's lane. In round
		// 18549-111de0, turns 551-618, the leader's way from [83,603] ran
		// down the lane on x 84 beside the free x 83, and every turn was
		// cut at this sweep or the next.
		p++
	}
	if untested != 0 && m&markWalked == 0 {
		p += int32(untested)
	}
	return p
}

// marks are the marks of c in g, read from its board inside the map.
// Walked counts only where untested does.
func (g grid) marks(c cell) mark {
	var m mark
	if i := g.board.at(c); i >= 0 {
		m = g.board.marks[i]
	} else {
		m = g.staticMarks(c)
	}
	if g.trail[c] {
		m |= markTrail
	}
	if g.noRest[c] {
		m |= markNoRest
	}
	if g.untested != 0 && g.walked[c] {
		m |= markWalked
	}
	return m
}

// staticMarks are the marks of c that a board holds.
func (g grid) staticMarks(c cell) mark {
	var m mark
	if g.shut[c] || g.terrain[c] == model.Unknown && g.pillars.wall(c) {
		m |= markUnlikely
	}
	if g.lined[c] {
		m |= markLined
	}
	if g.pinched[c] {
		m |= markPinched
	}
	if g.foes[c] {
		m |= markFoe
	}
	return m
}

// cost is the price of standing on c on the way to a goal.
func (g grid) cost(c cell) int { return int(price(g.marks(c), g.untested)) }

// board is the turn's terrain and the marks that stay put through the
// turn, as dense arrays over the square [0, 2R] that holds the map around
// its centre (R, R). The grids of a turn copied from one share its
// terrain, shut, lined, pinched, pillars and foes, so one board serves
// them all: a grid with other sets of those needs a board of its own.
type board struct {
	size    int
	terrain []model.Terrain
	marks   []mark // markUnlikely, markLined, markPinched and markFoe
}

// at is the index of c on b, -1 off it or without a board.
func (b *board) at(c cell) int {
	if b == nil {
		return -1
	}
	return index(b.size, c)
}

func newBoard(g grid) *board {
	n := 2*exit[0] + 1
	b := &board{size: n, terrain: make([]model.Terrain, n*n),
		marks: make([]mark, n*n)}
	for c, t := range g.terrain {
		if i := b.at(c); i >= 0 {
			b.terrain[i] = t
		}
	}
	stamp(b, b.marks, g.shut, markUnlikely)
	stamp(b, b.marks, g.lined, markLined)
	stamp(b, b.marks, g.pinched, markPinched)
	stamp(b, b.marks, g.foes, markFoe)
	for tile, solid := range g.pillars.solid {
		if !solid {
			continue
		}
		for y := tile[1] * pillarTile; y < (tile[1]+1)*pillarTile; y++ {
			for x := tile[0] * pillarTile; x < (tile[0]+1)*pillarTile; x++ {
				c := cell{x, y}
				if i := b.at(c); i >= 0 && b.terrain[i] == model.Unknown &&
					g.pillars.wall(c) {
					b.marks[i] |= markUnlikely
				}
			}
		}
	}
	return b
}

// stamp adds k to the marks of each cell of set on b.
func stamp(b *board, marks []mark, set map[cell]bool, k mark) {
	for c, in := range set {
		if i := b.at(c); i >= 0 && in {
			marks[i] |= k
		}
	}
}

// field is the price of the way to one goal from each cell of the board,
// taking unseen cells as open.
type field struct {
	size int
	dist []int32 // -1 where the goal is out of reach
}

func (f field) at(c cell) int { return index(f.size, c) }

// index is the index of c in a square of side n stored row by row, -1
// off it.
func index(n int, c cell) int {
	if c[0] < 0 || c[1] < 0 || c[0] >= n || c[1] >= n {
		return -1
	}
	return c[1]*n + c[0]
}

// built keeps the last fields searched with the prices they were searched
// over: a field whose goal and prices have not changed since, as while
// the squad stands and sees nothing new, is not searched again.
var built []builtField

type builtField struct {
	goal         cell
	reach        int
	prices, dist []int32
}

const keptFields = 4

// newField prices the way to every cell within reach of goal, searching
// out from that zone over the board, with a bucket queue: every price is
// a small whole number.
func newField(g grid, goal cell, reach int) field {
	b := g.board
	if b == nil {
		b = newBoard(g)
	}
	n := b.size
	marks := slices.Clone(b.marks)
	stamp(b, marks, g.trail, markTrail)
	stamp(b, marks, g.noRest, markNoRest)
	stamp(b, marks, g.walked, markWalked)
	prices := make([]int32, n*n) // 0 where a cell is blocked
	top := int32(1)
	for y := range n {
		for x := range n {
			i := y*n + x
			if b.terrain[i] == model.Wall {
				continue
			}
			m := marks[i]
			if (roomLine(x) || roomLine(y)) && m&^markFoe == 0 {
				// The price table this replaced gave a cell on a room line
				// in no other set the plain price, foe or not.
				m = 0
			}
			prices[i] = price(m, g.untested)
			top = max(top, prices[i])
		}
	}
	for c := range g.hazard {
		if i := b.at(c); i >= 0 {
			prices[i] = 0
		}
	}
	for _, f := range built {
		if f.goal == goal && f.reach == reach && slices.Equal(f.prices, prices) {
			return field{size: n, dist: f.dist}
		}
	}
	f := field{size: n, dist: make([]int32, n*n)}
	for i := range f.dist {
		f.dist[i] = -1
	}
	// Dial's bucket queue: a step costs at most top, so the cells queued
	// at any time lie within top of each other, and a ring of more than top
	// buckets holds them; a power of two indexes it by a mask.
	wrap := int32(1)
	for wrap <= top {
		wrap *= 2
	}
	buckets := make([][]int32, wrap)
	queued := 0
	for dy := -reach; dy <= reach; dy++ {
		for dx := -reach; dx <= reach; dx++ {
			if i := f.at(cell{goal[0] + dx, goal[1] + dy}); i >= 0 && prices[i] > 0 {
				f.dist[i] = 0
				buckets[0] = append(buckets[0], int32(i))
				queued++
			}
		}
	}
	for d := int32(0); queued > 0; d++ {
		k := d & (wrap - 1)
		for _, i := range buckets[k] {
			queued--
			if f.dist[i] != d {
				continue // reached more cheaply since
			}
			x, y := int(i)%n, int(i)/n
			relax := func(j int32) {
				if p := prices[j]; p > 0 && (f.dist[j] < 0 || f.dist[j] > d+p) {
					f.dist[j] = d + p
					q := (d + p) & (wrap - 1)
					buckets[q] = append(buckets[q], j)
					queued++
				}
			}
			if x+1 < n {
				relax(i + 1)
			}
			if x > 0 {
				relax(i - 1)
			}
			if y+1 < n {
				relax(i + int32(n))
			}
			if y > 0 {
				relax(i - int32(n))
			}
		}
		buckets[k] = buckets[k][:0]
	}
	built = append(built, builtField{goal, reach, prices, f.dist})
	if len(built) > keptFields {
		built = built[1:]
	}
	return f
}

// descend is the path downhill from `from` toward the goal, up to steps
// long, or nil when the goal is out of reach. Of equally short steps it
// takes seen floor: an unseen side cell is often a wall, and a mouse
// stopped by it stops the mice behind it too. It never steps on a hazard
// of g, even one the field ignores.
func (f field) descend(g grid, from cell, steps int) []cell {
	i := f.at(from)
	if i < 0 {
		return nil
	}
	d := f.dist[i]
	if d < 0 {
		d = math.MaxInt32 // on a hazard: any reachable neighbour is downhill
	}
	var path []cell
	for c := from; len(path) < steps && d > 0; {
		next, nd := c, d
		for _, n := range neighbours(c) {
			j := f.at(n)
			if j < 0 || f.dist[j] < 0 || f.dist[j] >= d || g.hazard[n] {
				continue // D14: a sweep the field ignores still bans the step
			}
			if f.dist[j] < nd || next != c && f.dist[j] == nd &&
				g.terrain[n] == model.Floor && g.terrain[next] != model.Floor {
				next, nd = n, f.dist[j]
			}
		}
		if next == c {
			break
		}
		path = append(path, next)
		c, d = next, nd
	}
	return path
}
