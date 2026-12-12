// bench: per-turn incremental update cost of the probability layer, replayed
// turn by turn over real rounds (single thread). Also the size of a
// per-turn stream of changed probabilities.
// go run ./cmd/bench ../recordings-analysis/out/maze.gob
package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"time"

	"mm/mm"
	"ra/maze"
)

func main() {
	all := maze.Load(os.Args[1])
	maps := maze.Maps(all)
	byKey := map[string]*maze.Round{}
	for _, m := range maps {
		byKey[maze.GroupKey(m.ID[:12])] = m
	}
	tm := mm.NewTmpl(maps, 823)
	model := mm.NewModel()
	for _, r := range all[:20] {
		own := byKey[maze.GroupKey(r.ID)]
		for T := 40; T < r.MaxTurn; T += 40 {
			model.Train(mm.NewSnap(r, T), own, tm, 16)
		}
	}
	model.Finish()
	var upd, init []time.Duration
	var delta, touched, changed, sent []int
	for _, r := range all[40:] {
		own := byKey[maze.GroupKey(r.ID)]
		S := r.Size
		// per-turn reveal lists
		byTurn := map[int][]int{}
		for i, l := range r.Lab {
			if l != 0 {
				byTurn[int(r.Turn[i])] = append(byTurn[int(r.Turn[i])], i)
			}
		}
		K := make([]uint8, S*S)
		s := &mm.Snap{R: r, S: S, K: K}
		P := make([]float32, S*S)
		q := make([]uint8, S*S) // quantised p (0..15) last sent
		t0 := time.Now()
		for i := range K {
			x, y := i%S, i/S
			P[i] = float32(model.P(s, x, y, tm.Vote(own, i)))
		}
		init = append(init, time.Since(t0))
		mark := make([]int32, S*S)
		for T := 1; T <= r.MaxTurn; T++ {
			rev := byTurn[T]
			if len(rev) == 0 {
				continue
			}
			t1 := time.Now()
			for _, i := range rev {
				K[i] = r.Lab[i]
			}
			n, ch := 0, 0
			for _, i := range rev {
				x, y := i%S, i/S
				for dy := -2; dy <= 2; dy++ {
					for dx := -2; dx <= 2; dx++ {
						j := (y+dy)*S + x + dx
						if j < 0 || j >= S*S || mark[j] == int32(T) || K[j] != mm.U {
							continue
						}
						mark[j] = int32(T)
						n++
						p := float32(model.P(s, x+dx, y+dy, tm.Vote(own, j)))
						if math.Abs(float64(p-P[j])) > 1e-6 {
							ch++
						}
						P[j] = p
					}
				}
			}
			upd = append(upd, time.Since(t1))
			// stream: cells whose 16-level quantised p changed, plus revealed
			st := 0
			for _, i := range rev {
				x, y := i%S, i/S
				for dy := -2; dy <= 2; dy++ {
					for dx := -2; dx <= 2; dx++ {
						j := (y+dy)*S + x + dx
						if j < 0 || j >= S*S || K[j] != mm.U {
							continue
						}
						nq := uint8(math.Round(float64(P[j]) * 15))
						if nq != q[j] {
							q[j] = nq
							st++
						}
					}
				}
			}
			delta = append(delta, len(rev))
			touched = append(touched, n)
			changed = append(changed, ch)
			sent = append(sent, st)
		}
	}
	pct := func(name string, v []int) {
		sort.Ints(v)
		fmt.Printf("%s: median %d p95 %d max %d\n", name, v[len(v)/2], v[len(v)*95/100], v[len(v)-1])
	}
	sort.Slice(upd, func(a, b int) bool { return upd[a] < upd[b] })
	sort.Slice(init, func(a, b int) bool { return init[a] < init[b] })
	fmt.Printf("turns %d\nincremental update: median %v p95 %v p99 %v max %v\nfull-map init (once per round): median %v\n", len(upd), upd[len(upd)/2], upd[len(upd)*95/100], upd[len(upd)*99/100], upd[len(upd)-1], init[len(init)/2])
	pct("cells revealed per turn", delta)
	pct("unknown cells re-scored per turn", touched)
	pct("cells whose p changed", changed)
	pct("cells whose 16-level p changed (stream delta)", sent)
}
