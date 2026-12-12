// evalm: held-out score of the recommended online model (mm.Model: 5x5
// pattern with backoff, template folded into ring-band keys, leaf rule), 8
// folds by map, on cells unknown at T (step 20) and seen later.
// go run ./cmd/evalm ../recordings-analysis/out/maze.gob
package main

import (
	"fmt"
	"math"
	"os"
	"sync"

	"mm/mm"
	"ra/maze"
)

func main() {
	all := maze.Load(os.Args[1])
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
					if k != fo {
						mu[k].Lock()
						models[k].Train(s, own, tm, 16)
						mu[k].Unlock()
					}
				}
			}
		}(r)
	}
	wg.Wait()
	for _, m := range models {
		m.Finish()
	}
	type sc struct{ n, ok, ll, br float64 }
	res := map[string]*sc{}
	var rmu sync.Mutex
	for _, r := range all {
		wg.Add(1)
		go func(r *maze.Round) {
			defer wg.Done()
			sem <- true
			defer func() { <-sem }()
			own := byKey[maze.GroupKey(r.ID)]
			m := models[foldOf[maze.GroupKey(r.ID)]]
			loc := map[string]*sc{}
			addk := func(k string, p float64, y bool) {
				if loc[k] == nil {
					loc[k] = &sc{}
				}
				s := loc[k]
				yy := 0.0
				if y {
					yy = 1
				}
				s.n++
				if (p >= 0.5) == y {
					s.ok++
				}
				s.ll += maze.LogLoss(p, yy)
				s.br += (p - yy) * (p - yy)
			}
			for T := 20; T < r.MaxTurn; T += 20 {
				s := mm.NewSnap(r, T)
				for i, l := range r.Lab {
					if l == 0 || int(r.Turn[i]) <= T || !s.Near(i) {
						continue
					}
					x, y := i%r.Size, i/r.Size
					for _, leaf := range []bool{false, true} {
						p := m.P(s, x, y, tm.Vote(own, i))
						if leaf && s.LeafOpen(x, y) {
							p = 0.99
						}
						p = mm.Clamp(p)
						tag := "model"
						if leaf {
							tag = "model+leaf"
						}
						d := r.Dist(x, y)
						addk(tag+" near", p, l == mm.F)
						if s.Frontier(i) {
							addk(tag+" frontier", p, l == mm.F)
							if d >= 12 && d < r.Outer()-9 && math.Abs(d-r.Inner()) > 10 {
								addk(tag+" int-frontier", p, l == mm.F)
							}
							if math.Abs(d-r.Inner()) <= 8 || math.Abs(d-r.Outer()) <= 6 {
								addk(tag+" ring-frontier", p, l == mm.F)
							}
							if T == 100 || T == 300 {
								addk(fmt.Sprintf("%s frontier T=%d", tag, T), p, l == mm.F)
							}
						}
					}
				}
			}
			rmu.Lock()
			for k, v := range loc {
				if res[k] == nil {
					res[k] = &sc{}
				}
				res[k].n += v.n
				res[k].ok += v.ok
				res[k].ll += v.ll
				res[k].br += v.br
			}
			rmu.Unlock()
		}(r)
	}
	wg.Wait()
	fmt.Println("| model / subset | n | acc | logloss | brier |\n|---|---|---|---|---|")
	for _, t := range []string{"model", "model+leaf"} {
		for _, sub := range []string{"near", "frontier", "frontier T=100", "frontier T=300", "int-frontier", "ring-frontier"} {
			s := res[t+" "+sub]
			fmt.Printf("| %s %s | %.0f | %.3f | %.3f | %.3f |\n", t, sub, s.n, s.ok/s.n, s.ll/s.n, s.br/s.n)
		}
	}
}
