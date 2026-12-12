// Package proto is a prototype of the proposed pathfinder core:
// dense grids, a probabilistic static cost-to-go field, and a
// windowed space-time A* that treats predicted ball sweeps as exact
// time-dependent obstacles and mates' end cells as reservations.
package proto

import (
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

type Cell = model.Cell

// Grid is a dense copy of what the bot knows.
type Grid struct {
	N       int
	Terrain []model.Terrain
	Cost    []int32 // price of entering the cell in step units (>=1), 0 = impassable
}

func (g *Grid) Idx(c Cell) int {
	if c[0] < 0 || c[1] < 0 || c[0] >= g.N || c[1] >= g.N {
		return -1
	}
	return c[1]*g.N + c[0]
}

func roomLine(v int) bool { return v%4 == 0 || v%4 == 3 }

// PFloor is the lattice prior for an unseen cell (recordings-analysis §3):
// room cells ~0.999, passage cells 0.67, pillar cells 0.14; a cell the D18
// rules mark shut ~0.05.
func PFloor(c Cell, shut bool) float64 {
	xr, yr := roomLine(c[0]), roomLine(c[1])
	p := 0.67
	switch {
	case xr && yr:
		p = 0.99
	case !xr && !yr:
		p = 0.14
	}
	if shut {
		p = min(p, 0.05)
	}
	return p
}

// WallPenalty is what meeting a wall where we expected floor costs, in
// steps: the rest of the turn on average plus the detour.
const WallPenalty = 8

// NewGrid prices every cell. blocked cells (armed traps, spawn cells)
// are impassable.
func NewGrid(n int, terrain map[Cell]model.Terrain, shut, blocked map[Cell]bool) *Grid {
	g := &Grid{N: n, Terrain: make([]model.Terrain, n*n), Cost: make([]int32, n*n)}
	for c, t := range terrain {
		if i := g.Idx(c); i >= 0 {
			g.Terrain[i] = t
		}
	}
	for i := range g.Cost {
		c := Cell{i % n, i / n}
		switch g.Terrain[i] {
		case model.Wall:
			g.Cost[i] = 0
		case model.Floor:
			g.Cost[i] = 1
		default:
			p := PFloor(c, shut[c])
			g.Cost[i] = int32(1 + float64(WallPenalty)*(1-p)/p + 0.5)
		}
	}
	for c := range blocked {
		if i := g.Idx(c); i >= 0 {
			g.Cost[i] = 0
		}
	}
	return g
}

// Field is the static cost-to-go to a goal square (Dijkstra, bucket queue).
type Field []int32

func (g *Grid) Field(goal Cell, reach int) Field {
	f := make(Field, len(g.Cost))
	for i := range f {
		f[i] = -1
	}
	var buckets [][]int32
	push := func(i int32, d int32) {
		for int(d) >= len(buckets) {
			buckets = append(buckets, nil)
		}
		buckets[d] = append(buckets[d], i)
	}
	for dx := -reach; dx <= reach; dx++ {
		for dy := -reach; dy <= reach; dy++ {
			if i := g.Idx(Cell{goal[0] + dx, goal[1] + dy}); i >= 0 && g.Cost[i] > 0 {
				f[i] = 0
				push(int32(i), 0)
			}
		}
	}
	n := int32(g.N)
	for d := int32(0); int(d) < len(buckets); d++ {
		for _, i := range buckets[d] {
			if f[i] != d {
				continue
			}
			x, y := i%n, i/n
			for _, j := range [4]int32{i - 1, i + 1, i - n, i + n} {
				if (j == i-1 && x == 0) || (j == i+1 && x == n-1) || (j == i-n && y == 0) || (j == i+n && y == n-1) {
					continue
				}
				// cost of the step from j into i is the price of i; we
				// search backwards so use the price of i as entered from j.
				c := g.Cost[i]
				if i == j || g.Cost[j] == 0 {
					continue
				}
				if f[i] == 0 {
					c = 1
				}
				nd := d + c
				if f[j] >= 0 && f[j] <= nd {
					continue
				}
				f[j] = nd
				push(j, nd)
			}
		}
	}
	return f
}

// Plan is a windowed space-time A*: up to H turns of up to speed steps.
// sweep[k] are the cells balls occupy on turn k (a mouse that enters one,
// or stands on one without moving, is hit); reserved[k] are end cells
// other mice hold at the end of turn k. It returns one path per turn
// (first entry = this turn's command) and the cost.
type Result struct {
	Turns    [][]Cell
	Cost     int32
	Expanded int
}

type node struct {
	x, y, k, s int16
}

func (g *Grid) Plan(from Cell, f Field, speed, H int, sweep []map[Cell]bool,
	reserved []map[Cell]bool) Result {
	R := H * speed
	W := 2*R + 1
	ox, oy := from[0]-R, from[1]-R
	S := speed + 1
	K := H + 1
	size := W * W * K * S
	gval := make([]int32, size)
	prev := make([]int32, size)
	for i := range gval {
		gval[i] = -1
	}
	id := func(x, y, k, s int) int { return ((k*S+s)*W+(y-oy))*W + (x - ox) }
	inWin := func(x, y int) bool { return x-ox >= 0 && x-ox < W && y-oy >= 0 && y-oy < W }
	fat := func(x, y int) int32 {
		i := g.Idx(Cell{x, y})
		if i < 0 {
			return -1
		}
		return f[i]
	}
	// bucket queue on f = g + h
	type item struct{ id int32 }
	var buckets [][]int32
	push := func(i int, pr int32) {
		for int(pr) >= len(buckets) {
			buckets = append(buckets, nil)
		}
		buckets[pr] = append(buckets[pr], int32(i))
	}
	start := id(from[0], from[1], 0, 0)
	h0 := fat(from[0], from[1])
	if h0 < 0 {
		return Result{}
	}
	gval[start] = 0
	prev[start] = -1
	push(start, h0)
	best, bestID := int32(-1), -1
	expanded := 0
	sw := func(k int, x, y int) bool {
		if k >= len(sweep) {
			return false
		}
		return sweep[k][Cell{x, y}]
	}
	rs := func(k int, x, y int) bool {
		if k >= len(reserved) || reserved[k] == nil {
			return false
		}
		return reserved[k][Cell{x, y}]
	}
	decode := func(i int) (x, y, k, s int) {
		x = i%W + ox
		i /= W
		y = i%W + oy
		i /= W
		s = i % S
		k = i / S
		return
	}
	for pr := 0; pr < len(buckets); pr++ {
		if best >= 0 && int32(pr) >= best {
			break
		}
		for bi := 0; bi < len(buckets[pr]); bi++ {
			i := int(buckets[pr][bi])
			x, y, k, s := decode(i)
			gv := gval[i]
			h := fat(x, y)
			if gv+h != int32(pr) {
				continue
			}
			expanded++
			// terminal: goal reached at a turn end, or horizon
			if s == 0 && (h == 0 || k == H) {
				tot := gv + h
				if best < 0 || tot < best {
					best, bestID = tot, i
				}
				continue
			}
			if k == H {
				continue
			}
			// step
			if s < speed {
				for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nx, ny := x+d[0], y+d[1]
					if !inWin(nx, ny) {
						continue
					}
					gi := g.Idx(Cell{nx, ny})
					if gi < 0 || g.Cost[gi] == 0 || sw(k, nx, ny) || f[gi] < 0 {
						continue
					}
					j := id(nx, ny, k, s+1)
					ng := gv + g.Cost[gi]
					if gval[j] >= 0 && gval[j] <= ng {
						continue
					}
					gval[j], prev[j] = ng, int32(i)
					push(j, ng+f[gi])
				}
			}
			// end the turn here
			if (s > 0 || !sw(k, x, y)) && !rs(k, x, y) {
				j := id(x, y, k+1, 0)
				ng := gv + int32(speed-s)
				if s == 0 {
					ng = gv + int32(speed)
				}
				if gval[j] < 0 || gval[j] > ng {
					gval[j], prev[j] = ng, int32(i)
					push(j, ng+h)
				}
			}
		}
	}
	if bestID < 0 {
		return Result{Expanded: expanded}
	}
	// unwind
	var seq []int
	for i := bestID; i >= 0; i = int(prev[i]) {
		seq = append(seq, i)
	}
	turns := [][]Cell{}
	cur := []Cell{}
	for j := len(seq) - 1; j >= 0; j-- {
		x, y, _, s := decode(seq[j])
		if j == len(seq)-1 {
			continue
		}
		if s == 0 {
			turns = append(turns, cur)
			cur = []Cell{}
			continue
		}
		cur = append(cur, Cell{x, y})
	}
	return Result{Turns: turns, Cost: best, Expanded: expanded}
}
