// gen: generator hypothesis. (1) Observed room-graph stats on interior rooms
// with all 4 passages decidable (and on rooms a mouse stood in). (2) The same
// stats on synthetic mazes: Wilson UST, Kruskal, Prim, DFS backtracker, each
// braided by opening a fraction q of the non-tree walls, and independent
// passages (percolation). go run ./cmd/gen ../recordings-analysis/out/maze.gob
package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"

	"ra/maze"
)

type stats struct {
	deg      [5]float64
	n        float64
	straight float64 // deg-2 rooms that go straight
	open     float64 // passages open / passages
	np       float64
	// dead-end corridor length: from a deg-1 room, rooms until a deg>=3 room
	dlen []int
}

func (s *stats) add(o [4]bool) { // E W S N
	d := 0
	for _, b := range o {
		if b {
			d++
		}
	}
	s.deg[d]++
	s.n++
	if d == 2 && ((o[0] && o[1]) || (o[2] && o[3])) {
		s.straight++
	}
}

func (s *stats) print(name string) {
	mean := 0.0
	for d := range s.deg {
		mean += float64(d) * s.deg[d]
	}
	fmt.Printf("| %s | %.0f | %.3f | %.3f | %.3f | %.3f | %.3f | %.2f | %.3f |", name, s.n, s.deg[0]/s.n, s.deg[1]/s.n, s.deg[2]/s.n, s.deg[3]/s.n, s.deg[4]/s.n, mean/s.n, s.straight/math.Max(1, s.deg[2]))
	if s.np > 0 {
		fmt.Printf(" %.3f |", s.open/s.np)
	} else {
		fmt.Printf(" – |")
	}
	if len(s.dlen) > 0 {
		t := 0
		for _, l := range s.dlen {
			t += l
		}
		fmt.Printf(" %.2f |", float64(t)/float64(len(s.dlen)))
	} else {
		fmt.Printf(" – |")
	}
	fmt.Println()
}

func observed(path string) {
	all := maze.Load(path)
	maps := maze.Maps(all)
	var a, b stats
	stood := map[string]map[[2]int]bool{}
	for _, r := range all {
		k := maze.GroupKey(r.ID)
		if stood[k] == nil {
			stood[k] = map[[2]int]bool{}
		}
		for _, p := range r.MiceAt {
			stood[k][[2]int{(p[0] + 1) / 2, (p[1] + 1) / 2}] = true
		}
	}
	for _, m := range maps {
		K := func(x, y int) uint8 { return m.At(x, y) }
		n := m.Size/2 + 1
		st := stood[maze.GroupKey(m.ID[:12])]
		for ry := 0; ry < n; ry += 2 {
			for rx := 0; rx < n; rx += 2 {
				x, y := maze.BlockCentre(rx, ry)
				if !m.Interior(int(x), int(y)) || m.At(2*rx, 2*ry) != maze.Floor {
					continue
				}
				ps := maze.RoomPassages(rx, ry) // W? order: (rx-1),(rx+1),(ry-1),(ry+1)
				var o [4]bool
				ok := true
				for i, q := range ps {
					s := maze.PassageState(K, q[0], q[1])
					if s == 0 {
						ok = false
						break
					}
					o[i] = s == 1
				}
				if !ok {
					continue
				}
				a.add(o)
				if st[[2]int{rx, ry}] {
					b.add(o)
				}
			}
		}
	}
	fmt.Println("| source | rooms | deg0 | deg1 | deg2 | deg3 | deg4 | mean deg | straight given deg2 | open passages | dead-end corridor length |")
	fmt.Println("|---|---|---|---|---|---|---|---|---|---|---|")
	a.print("observed: interior rooms, 4 passages known")
	b.print("observed: rooms a mouse stood in")
}

// synthetic room grid N x N; edges h[y][x] joins (x,y)-(x+1,y), v joins (x,y)-(x,y+1)
type grid struct {
	N    int
	h, v []bool
}

func (g *grid) open(x, y, d int) bool {
	switch d {
	case 0:
		return x+1 < g.N && g.h[y*g.N+x]
	case 1:
		return x > 0 && g.h[y*g.N+x-1]
	case 2:
		return y+1 < g.N && g.v[y*g.N+x]
	}
	return y > 0 && g.v[(y-1)*g.N+x]
}

func (g *grid) set(a, b int) {
	ax, ay, bx, by := a%g.N, a/g.N, b%g.N, b/g.N
	if ay == by {
		g.h[ay*g.N+min(ax, bx)] = true
	} else {
		g.v[min(ay, by)*g.N+ax] = true
	}
}

func (g *grid) nb(c int) []int {
	x, y := c%g.N, c/g.N
	var r []int
	if x+1 < g.N {
		r = append(r, c+1)
	}
	if x > 0 {
		r = append(r, c-1)
	}
	if y+1 < g.N {
		r = append(r, c+g.N)
	}
	if y > 0 {
		r = append(r, c-g.N)
	}
	return r
}

func newGrid(N int) *grid { return &grid{N: N, h: make([]bool, N*N), v: make([]bool, N*N)} }

func wilson(N int, rng *rand.Rand) *grid {
	g := newGrid(N)
	in := make([]bool, N*N)
	next := make([]int, N*N)
	in[rng.Intn(N*N)] = true
	for s := 0; s < N*N; s++ {
		if in[s] {
			continue
		}
		u := s
		for !in[u] {
			nb := g.nb(u)
			next[u] = nb[rng.Intn(len(nb))]
			u = next[u]
		}
		u = s
		for !in[u] {
			in[u] = true
			g.set(u, next[u])
			u = next[u]
		}
	}
	return g
}

func kruskal(N int, rng *rand.Rand) *grid {
	g := newGrid(N)
	p := make([]int, N*N)
	for i := range p {
		p[i] = i
	}
	var find func(int) int
	find = func(a int) int {
		for p[a] != a {
			p[a] = p[p[a]]
			a = p[a]
		}
		return a
	}
	var es [][2]int
	for c := 0; c < N*N; c++ {
		if c%N+1 < N {
			es = append(es, [2]int{c, c + 1})
		}
		if c/N+1 < N {
			es = append(es, [2]int{c, c + N})
		}
	}
	rng.Shuffle(len(es), func(i, j int) { es[i], es[j] = es[j], es[i] })
	for _, e := range es {
		a, b := find(e[0]), find(e[1])
		if a != b {
			p[a] = b
			g.set(e[0], e[1])
		}
	}
	return g
}

func prim(N int, rng *rand.Rand) *grid {
	g := newGrid(N)
	in := make([]bool, N*N)
	var front [][2]int
	add := func(c int) {
		in[c] = true
		for _, n := range g.nb(c) {
			if !in[n] {
				front = append(front, [2]int{c, n})
			}
		}
	}
	add(rng.Intn(N * N))
	for len(front) > 0 {
		i := rng.Intn(len(front))
		e := front[i]
		front[i] = front[len(front)-1]
		front = front[:len(front)-1]
		if in[e[1]] {
			continue
		}
		g.set(e[0], e[1])
		add(e[1])
	}
	return g
}

func dfs(N int, rng *rand.Rand) *grid {
	g := newGrid(N)
	in := make([]bool, N*N)
	st := []int{rng.Intn(N * N)}
	in[st[0]] = true
	for len(st) > 0 {
		c := st[len(st)-1]
		var cand []int
		for _, n := range g.nb(c) {
			if !in[n] {
				cand = append(cand, n)
			}
		}
		if len(cand) == 0 {
			st = st[:len(st)-1]
			continue
		}
		n := cand[rng.Intn(len(cand))]
		g.set(c, n)
		in[n] = true
		st = append(st, n)
	}
	return g
}

func braid(g *grid, q float64, rng *rand.Rand) {
	for i := range g.h {
		if !g.h[i] && rng.Float64() < q {
			g.h[i] = true
		}
		if !g.v[i] && rng.Float64() < q {
			g.v[i] = true
		}
	}
}

func perc(N int, p float64, rng *rand.Rand) *grid {
	g := newGrid(N)
	for i := range g.h {
		g.h[i] = rng.Float64() < p
		g.v[i] = rng.Float64() < p
	}
	return g
}

func measure(g *grid) stats {
	var s stats
	N := g.N
	deg := func(x, y int) int {
		d := 0
		for k := 0; k < 4; k++ {
			if g.open(x, y, k) {
				d++
			}
		}
		return d
	}
	for y := 2; y < N-2; y++ {
		for x := 2; x < N-2; x++ {
			s.add([4]bool{g.open(x, y, 0), g.open(x, y, 1), g.open(x, y, 2), g.open(x, y, 3)})
			for k := 0; k < 4; k += 2 {
				s.np++
				if g.open(x, y, k) {
					s.open++
				}
			}
			if deg(x, y) == 1 { // walk the dead-end corridor
				px, py, cx, cy, l := -1, -1, x, y, 0
				for l < 200 {
					moved := false
					for k := 0; k < 4; k++ {
						if !g.open(cx, cy, k) {
							continue
						}
						nx, ny := cx+[]int{1, -1, 0, 0}[k], cy+[]int{0, 0, 1, -1}[k]
						if nx == px && ny == py {
							continue
						}
						px, py, cx, cy = cx, cy, nx, ny
						moved = true
						break
					}
					l++
					if !moved || deg(cx, cy) != 2 {
						break
					}
				}
				s.dlen = append(s.dlen, l)
			}
		}
	}
	return s
}

func main() {
	observed(os.Args[1])
	defer printP("observed: interior pillars, 4 passages known", pillarObserved(os.Args[1]))
	defer fmt.Println("\n| pillar wall-degree | pillars | 0 | 1 | 2 | 3 | 4 |\n|---|---|---|---|---|---|---|")
	rng := rand.New(rand.NewSource(1))
	N := 160
	var pl []func()
	defer func() {
		for _, f := range pl {
			f()
		}
	}()
	gens := []struct {
		n string
		f func(int, *rand.Rand) *grid
	}{{"UST (Wilson)", wilson}, {"Kruskal", kruskal}, {"Prim", prim}, {"DFS backtracker", dfs}}
	for _, gn := range gens {
		for _, q := range []float64{0, 0.1, 0.2, 0.3} {
			g := gn.f(N, rng)
			braid(g, q, rng)
			s := measure(g)
			s.print(fmt.Sprintf("%s + braid q=%.1f", gn.n, q))
			pl = append(pl, func() { printP(fmt.Sprintf("%s + braid q=%.1f", gn.n, q), pillarSynth(g)) })
		}
	}
	for _, p := range []float64{0.54, 0.6} {
		g := perc(N, p, rng)
		s := measure(g)
		pl = append(pl, func() { printP(fmt.Sprintf("independent p=%.2f", p), pillarSynth(g)) })
		s.print(fmt.Sprintf("independent passages p=%.2f", p))
	}
}
