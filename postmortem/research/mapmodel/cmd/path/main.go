// path: at turn T, plan the leader's shortest way to the inner ring (or the
// exit once inside) under each cost model, and score the path against what
// the round revealed later. Models held out by map (8 folds).
// go run ./cmd/path ../recordings-analysis/out/maze.gob out/pos.gob
package main

import (
	"container/heap"
	"encoding/gob"
	"fmt"
	"math"
	"os"
	"sort"
	"sync"
	"time"

	"mm/mm"
	"ra/maze"
)

type TP struct {
	Turn int
	Mice [][2]int
}

type item struct {
	i int
	d float64
}
type pq []item

func (p pq) Len() int            { return len(p) }
func (p pq) Less(a, b int) bool  { return p[a].d < p[b].d }
func (p pq) Swap(a, b int)       { p[a], p[b] = p[b], p[a] }
func (p *pq) Push(x any)         { *p = append(*p, x.(item)) }
func (p *pq) Pop() any           { o := *p; x := o[len(o)-1]; *p = o[:len(o)-1]; return x }

// dijkstra over cost (inf = blocked) from src to first goal cell; returns path.
func dijkstra(S int, cost []float64, src int, goal func(int) bool) []int {
	dist := make([]float64, S*S)
	prev := make([]int32, S*S)
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	dist[src] = 0
	h := &pq{{src, 0}}
	for h.Len() > 0 {
		it := heap.Pop(h).(item)
		if it.d > dist[it.i] {
			continue
		}
		if goal(it.i) {
			var p []int
			for c := it.i; c != src; c = int(prev[c]) {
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
			if nx < 0 || ny < 0 || nx >= S || ny >= S {
				continue
			}
			j := ny*S + nx
			c := cost[j]
			if math.IsInf(c, 1) {
				continue
			}
			if nd := it.d + c; nd < dist[j] {
				dist[j] = nd
				prev[j] = int32(it.i)
				heap.Push(h, item{j, nd})
			}
		}
	}
	return nil
}

type res struct {
	unk, wall, floor, never, firstWall, plen int
	agree, agreeN                            float64
	valid                                    bool
}

func main() {
	all := maze.Load(os.Args[1])
	var pos map[string][]TP
	f, _ := os.Open(os.Args[2])
	gob.NewDecoder(f).Decode(&pos)
	maps := maze.Maps(all)
	foldOf := map[string]int{}
	byKey := map[string]*maze.Round{}
	for i, m := range maps {
		k := maze.GroupKey(m.ID[:12])
		foldOf[k] = i % 8
		byKey[k] = m
	}
	tm := mm.NewTmpl(maps, 823)
	var models [8]*mm.Model
	for i := range models {
		models[i] = mm.NewModel()
	}
	var mu [8]sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan bool, 12)
	for _, r := range all {
		wg.Add(1)
		go func(r *maze.Round) {
			defer wg.Done()
			sem <- true
			defer func() { <-sem }()
			own := byKey[maze.GroupKey(r.ID)]
			fo := foldOf[maze.GroupKey(r.ID)]
			for T := 20; T < r.MaxTurn; T += 20 {
				s := mm.NewSnap(r, T)
				for k := range models {
					if k == fo {
						continue
					}
					mu[k].Lock()
					models[k].Train(s, own, tm, 16)
					mu[k].Unlock()
				}
			}
		}(r)
	}
	wg.Wait()
	for _, m := range models {
		m.Finish()
	}
	fmt.Fprintln(os.Stderr, "trained", len(models[0].K5))
	names := []string{"optimistic", "d18 (planner costs)", "prob -4ln p", "prob -8ln p", "prob binary p<0.3"}
	agg := make([][]res, len(names))
	var amu sync.Mutex
	var tP, tD []time.Duration
	for _, r := range all {
		wg.Add(1)
		go func(r *maze.Round) {
			defer wg.Done()
			sem <- true
			defer func() { <-sem }()
			own := byKey[maze.GroupKey(r.ID)]
			model := models[foldOf[maze.GroupKey(r.ID)]]
			S := r.Size
			c := r.C()
			for _, T := range []int{100, 200, 300, 400, 500} {
				var lead [2]int
				found := false
				bd := math.Inf(1)
				for _, tp := range pos[r.ID] {
					if tp.Turn < T || tp.Turn > T+5 {
						continue
					}
					for _, p := range tp.Mice {
						if d := r.Dist(p[0], p[1]); d < bd {
							bd, lead, found = d, p, true
						}
					}
					break
				}
				if !found {
					continue
				}
				s := mm.NewSnap(r, T)
				src := lead[1]*S + lead[0]
				in := r.Inner()
				var goal func(int) bool
				if bd > in+3 {
					goal = func(i int) bool { return math.Abs(r.Dist(i%S, i/S)-in) <= 1.5 }
				} else {
					goal = func(i int) bool { return math.Hypot(float64(i%S)-c, float64(i/S)-c) <= 2 }
				}
				t0 := time.Now()
				P := make([]float64, S*S)
				for i, k := range s.K {
					if k != mm.U {
						continue
					}
					x, y := i%S, i/S
					if r.Dist(x, y) > c+1 {
						P[i] = 0
						continue
					}
					p := model.P(s, x, y, tm.Vote(own, i))
					if s.LeafOpen(x, y) {
						p = 0.99
					}
					P[i] = mm.Clamp(p)
				}
				dP := time.Since(t0)
				// real path over final known floor
				fc := make([]float64, S*S)
				for i, l := range r.Lab {
					if l == maze.Floor {
						fc[i] = 1
					} else {
						fc[i] = math.Inf(1)
					}
				}
				real := dijkstra(S, fc, src, goal)
				near := map[int]bool{}
				for _, i := range real {
					x, y := i%S, i/S
					for dy := -1; dy <= 1; dy++ {
						for dx := -1; dx <= 1; dx++ {
							near[(y+dy)*S+x+dx] = true
						}
					}
				}
				for mi := range names {
					cost := make([]float64, S*S)
					for i, k := range s.K {
						switch {
						case k == mm.W:
							cost[i] = math.Inf(1)
						case k == mm.F:
							cost[i] = 1
						default:
							x, y := i%S, i/S
							if r.Dist(x, y) > c+1 {
								cost[i] = math.Inf(1)
								continue
							}
							switch mi {
							case 0:
								cost[i] = 1
							case 1:
								cost[i] = 1
								if s.Shut[i] || s.Pill[i] {
									cost[i] += 40
								}
								if s.Pinch[i] {
									cost[i] += 1000
								}
								if s.Lined[i] {
									cost[i] += 5
								}
							case 2:
								cost[i] = 1 - 4*math.Log(P[i])
							case 3:
								cost[i] = 1 - 8*math.Log(P[i])
							case 4:
								cost[i] = 1
								if P[i] < 0.3 {
									cost[i] += 40
								}
							}
						}
					}
					t1 := time.Now()
					path := dijkstra(S, cost, src, goal)
					dd := time.Since(t1)
					var rs res
					rs.plen = len(path)
					rs.firstWall = -1
					for k, i := range path {
						if s.K[i] != mm.U {
							continue
						}
						rs.unk++
						switch r.Lab[i] {
						case maze.Wall:
							rs.wall++
							if rs.firstWall < 0 {
								rs.firstWall = k
							}
						case maze.Floor:
							rs.floor++
						default:
							rs.never++
						}
					}
					rs.valid = rs.wall == 0
					if real != nil {
						n := min(40, len(path))
						for _, i := range path[:n] {
							if near[i] {
								rs.agree++
							}
						}
						rs.agreeN = float64(n)
					}
					amu.Lock()
					agg[mi] = append(agg[mi], rs)
					if mi == 2 {
						tP = append(tP, dP)
						tD = append(tD, dd)
					}
					amu.Unlock()
				}
			}
		}(r)
	}
	wg.Wait()
	fmt.Printf("| cost model | cases | mean path len | unknown cells on path | of those seen later: wall share | paths with no later-seen wall | steps to first later-seen wall (median, cases with one) | first-40 agreement with real known-floor path (cases) |\n|---|---|---|---|---|---|---|---|\n")
	for mi, nm := range names {
		var n, pl, unk, w, fl, valid float64
		var fw []int
		var ag, agN, agCases float64
		for _, rs := range agg[mi] {
			n++
			pl += float64(rs.plen)
			unk += float64(rs.unk)
			w += float64(rs.wall)
			fl += float64(rs.floor)
			if rs.valid {
				valid++
			}
			if rs.firstWall >= 0 {
				fw = append(fw, rs.firstWall)
			}
			if rs.agreeN > 0 {
				ag += rs.agree
				agN += rs.agreeN
				agCases++
			}
		}
		sort.Ints(fw)
		med := -1
		if len(fw) > 0 {
			med = fw[len(fw)/2]
		}
		fmt.Printf("| %s | %.0f | %.0f | %.0f | %.3f | %.3f | %d (%d) | %.3f (%.0f) |\n", nm, n, pl/n, unk/n, w/(w+fl), valid/n, med, len(fw), ag/agN, agCases)
	}
	sort.Slice(tP, func(a, b int) bool { return tP[a] < tP[b] })
	sort.Slice(tD, func(a, b int) bool { return tD[a] < tD[b] })
	fmt.Printf("\ntiming (single goroutine of 12 busy): full-map p recompute median %v p95 %v; dijkstra median %v p95 %v\n", tP[len(tP)/2], tP[len(tP)*95/100], tD[len(tD)/2], tD[len(tD)*95/100])
}
