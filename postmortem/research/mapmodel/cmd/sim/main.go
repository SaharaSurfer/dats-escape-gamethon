// sim: online replanning on synthetic mazes from the fitted generator
// (Kruskal spanning tree + braid q, rendered on the 4-cell lattice, pillar
// cells floor w.p. 0.34 when both adjacent passages are open). One mouse,
// 5 steps a turn, 180° raycast vision (radius 20), replans every turn with
// each cost model; counts turns to cross 160 cells of mid band.
// The probability model is trained on all real recordings.
// go run ./cmd/sim ../recordings-analysis/out/maze.gob
package main

import (
	"container/heap"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"sync"
	"time"

	"mm/mm"
	"ra/maze"
)

const (
	S                  = 823
	X0, X1, Y0, Y1     = 620, 780, 330, 490
	nr                 = 40 // rooms per side
)

type item struct {
	i int
	d float64
}
type pq []item

func (p pq) Len() int           { return len(p) }
func (p pq) Less(a, b int) bool { return p[a].d < p[b].d }
func (p pq) Swap(a, b int)      { p[a], p[b] = p[b], p[a] }
func (p *pq) Push(x any)        { *p = append(*p, x.(item)) }
func (p *pq) Pop() any          { o := *p; x := o[len(o)-1]; *p = o[:len(o)-1]; return x }

func inBox(x, y int) bool { return x >= X0-2 && x <= X1+2 && y >= Y0-2 && y <= Y1+2 }

func dijkstra(cost func(int) float64, src int, goal func(int) bool) []int {
	dist := map[int]float64{src: 0}
	prev := map[int]int{}
	h := &pq{{src, 0}}
	for h.Len() > 0 {
		it := heap.Pop(h).(item)
		if it.d > dist[it.i] {
			continue
		}
		if goal(it.i) {
			var p []int
			for c := it.i; c != src; c = prev[c] {
				p = append(p, c)
			}
			for a, b := 0, len(p)-1; a < b; a, b = a+1, b-1 {
				p[a], p[b] = p[b], p[a]
			}
			return p
		}
		x, y := it.i%S, it.i/S
		for _, d := range mm.D4 {
			nx, ny := x+d[0], y+d[1]
			if !inBox(nx, ny) {
				continue
			}
			j := ny*S + nx
			c := cost(j)
			if math.IsInf(c, 1) {
				continue
			}
			nd := it.d + c
			if od, ok := dist[j]; !ok || nd < od {
				dist[j] = nd
				prev[j] = it.i
				heap.Push(h, item{j, nd})
			}
		}
	}
	return nil
}

// synth renders a maze into a full 823 label array (walls outside the box).
func synth(rng *rand.Rand, q float64) []uint8 {
	lab := make([]uint8, S*S)
	for i := range lab {
		lab[i] = mm.W
	}
	// rooms at blocks (2*(bi)+B0, ...) inside box; block b covers cells 2b-1, 2b
	B0x, B0y := (X0+1)/2, (Y0+1)/2
	if B0x%2 == 1 {
		B0x++
	}
	if B0y%2 == 1 {
		B0y++
	}
	room := func(i, j int) (int, int) { return B0x + 2*i, B0y + 2*j }
	fill := func(bx, by int) {
		for y := 2*by - 1; y <= 2*by; y++ {
			for x := 2*bx - 1; x <= 2*bx; x++ {
				lab[y*S+x] = mm.F
			}
		}
	}
	// Kruskal
	p := make([]int, nr*nr)
	for i := range p {
		p[i] = i
	}
	find := func(a int) int {
		for p[a] != a {
			p[a] = p[p[a]]
			a = p[a]
		}
		return a
	}
	var es [][2]int
	for c := 0; c < nr*nr; c++ {
		if c%nr+1 < nr {
			es = append(es, [2]int{c, c + 1})
		}
		if c/nr+1 < nr {
			es = append(es, [2]int{c, c + nr})
		}
	}
	rng.Shuffle(len(es), func(i, j int) { es[i], es[j] = es[j], es[i] })
	for _, e := range es {
		a, b := find(e[0]), find(e[1])
		if a != b || rng.Float64() < q {
			p[a] = b
			ax, ay := room(e[0]%nr, e[0]/nr)
			bx, by := room(e[1]%nr, e[1]/nr)
			fill((ax+bx)/2, (ay+by)/2)
		}
	}
	for j := 0; j < nr; j++ {
		for i := 0; i < nr; i++ {
			fill(room(i, j))
		}
	}
	// pillar cells
	for y := Y0; y <= Y1; y++ {
		for x := X0; x <= X1; x++ {
			if maze.Class(x, y) != 'P' {
				continue
			}
			hx := -1
			if x%4 == 2 {
				hx = 1
			}
			vy := -1
			if y%4 == 2 {
				vy = 1
			}
			if lab[y*S+x+hx] == mm.F && lab[(y+vy)*S+x] == mm.F && rng.Float64() < 0.34 {
				lab[y*S+x] = mm.F
			}
		}
	}
	return lab
}

// see reveals cells in the forward half-plane within radius 20 with a clear line.
func see(lab, K []uint8, x, y int, f [2]int, rev *[]int) {
	const R = 20
	for dy := -R; dy <= R; dy++ {
		for dx := -R; dx <= R; dx++ {
			if dx*f[0]+dy*f[1] < 0 || dx*dx+dy*dy > R*R {
				continue
			}
			tx, ty := x+dx, y+dy
			if tx < 0 || ty < 0 || tx >= S || ty >= S {
				continue
			}
			// walk the line, blocked by walls before the target
			n := max(abs(dx), abs(dy))
			ok := true
			for k := 1; k < n; k++ {
				cx := x + int(math.Round(float64(dx*k)/float64(n)))
				cy := y + int(math.Round(float64(dy*k)/float64(n)))
				if lab[cy*S+cx] == mm.W {
					ok = false
					break
				}
			}
			if ok {
				i := ty*S + tx
				if K[i] == mm.U {
					K[i] = lab[i]
					*rev = append(*rev, i)
				}
			}
		}
	}
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func main() {
	all := maze.Load(os.Args[1])
	maps := maze.Maps(all)
	byKey := map[string]*maze.Round{}
	for _, m := range maps {
		byKey[maze.GroupKey(m.ID[:12])] = m
	}
	model := mm.NewModel()
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan bool, 12)
	for _, r := range all {
		wg.Add(1)
		go func(r *maze.Round) {
			defer wg.Done()
			sem <- true
			defer func() { <-sem }()
			own := byKey[maze.GroupKey(r.ID)]
			for T := 20; T < r.MaxTurn; T += 20 {
				s := mm.NewSnap(r, T)
				mu.Lock()
				model.Train(s, own, nil, 16)
				mu.Unlock()
			}
		}(r)
	}
	wg.Wait()
	model.Finish()
	fake := &maze.Round{Size: S}
	names := []string{"optimistic", "d18 (planner costs)", "prob -4ln p", "prob -8ln p", "oracle (full map)"}
	type out struct {
		turns, bumps int
		upd          []time.Duration
	}
	for _, q := range []float64{0.1, 0.2, 0.3} {
		res := make([][]out, len(names))
		var rmu sync.Mutex
		for seed := 0; seed < 100; seed++ {
			lab := synth(rand.New(rand.NewSource(int64(seed))), q)
			// start: rightmost room centre row; goal: x <= X0+4 floor
			sy := (Y0+Y1)/2/4*4 + 3
			sx := X1 / 4 * 4
			for lab[sy*S+sx] != mm.F {
				sx--
			}
			for mi := range names {
				wg.Add(1)
				go func(mi int) {
					defer wg.Done()
					sem <- true
					defer func() { <-sem }()
					K := make([]uint8, S*S)
					P := make([]float64, S*S)
					for i := range P {
						P[i] = -1
					}
					x, y, f := sx, sy, [2]int{-1, 0}
					var rev []int
					see(lab, K, x, y, f, &rev)
					var o out
					goal := func(i int) bool { return i%S <= X0+4 && K[i] != mm.W }
					for t := 0; t < 400; t++ {
						if x <= X0+4 {
							break
						}
						o.turns++
						t0 := time.Now()
						s := mm.FromLab(fake, K)
						if mi >= 2 { // incremental p: cells within 2 of revealed
							for _, i := range rev {
								rx, ry := i%S, i/S
								for dy := -2; dy <= 2; dy++ {
									for dx := -2; dx <= 2; dx++ {
										P[(ry+dy)*S+rx+dx] = -1
									}
								}
							}
						}
						rev = rev[:0]
						o.upd = append(o.upd, time.Since(t0))
						cost := func(i int) float64 {
							if mi == 4 {
								if lab[i] == mm.W {
									return math.Inf(1)
								}
								return 1
							}
							switch K[i] {
							case mm.W:
								return math.Inf(1)
							case mm.F:
								return 1
							}
							switch mi {
							case 0:
								return 1
							case 1:
								c := 1.0
								if s.Shut[i] || s.Pill[i] {
									c += 40
								}
								if s.Pinch[i] {
									c += 1000
								}
								if s.Lined[i] {
									c += 5
								}
								return c
							}
							if P[i] < 0 {
								p := model.P(s, i%S, i/S, 0)
								if s.LeafOpen(i%S, i/S) {
									p = 0.99
								}
								P[i] = mm.Clamp(p)
							}
							if mi == 2 {
								return 1 - 4*math.Log(P[i])
							}
							return 1 - 8*math.Log(P[i])
						}
						path := dijkstra(cost, y*S+x, goal)
						if path == nil {
							o.turns = 999
							break
						}
						for k := 0; k < 5 && k < len(path); k++ {
							j := path[k]
							nx, ny := j%S, j/S
							nf := [2]int{nx - x, ny - y}
							if lab[j] == mm.W {
								if K[j] == mm.U {
									K[j] = mm.W
									rev = append(rev, j)
								}
								o.bumps++
								break
							}
							x, y, f = nx, ny, nf
						}
						see(lab, K, x, y, f, &rev)
					}
					rmu.Lock()
					res[mi] = append(res[mi], o)
					rmu.Unlock()
				}(mi)
			}
		}
		wg.Wait()
		fmt.Printf("\n### synthetic Kruskal + braid q=%.1f, 100 mazes, 40x40 rooms (160 cells to cross)\n| cost model | mean turns | median turns | mean wall bumps |\n|---|---|---|---|\n", q)
		for mi, nm := range names {
			var ts []int
			b := 0
			for _, o := range res[mi] {
				ts = append(ts, o.turns)
				b += o.bumps
			}
			sort.Ints(ts)
			tot := 0
			for _, t := range ts {
				tot += t
			}
			fmt.Printf("| %s | %.1f | %d | %.1f |\n", nm, float64(tot)/float64(len(ts)), ts[len(ts)/2], float64(b)/float64(len(ts)))
		}
	}
}

func init() {
	if len(os.Args) > 2 && os.Args[2] == "raster" {
		lab := synth(rand.New(rand.NewSource(3)), 0.2)
		for y := Y0; y < Y0+30; y++ {
			for x := X0; x < X0+70; x++ {
				fmt.Print(map[uint8]string{mm.F: ".", mm.W: "#"}[lab[y*S+x]])
			}
			fmt.Println()
		}
		os.Exit(0)
	}
}
