// maze-passage: how predictable is one passage from the rest of its map?
// go run ./cmd/maze-passage out/maze.gob
//
// Targets: every passage block in bands inner+mid (away from exit, rings,
// rim) whose state (open/closed, maze.PassageState) is known from the map's
// final observed terrain. Features come from the same terrain with the
// target's 4 cells masked (leave-one-out within the map). Model weights are
// fitted on other maps (8 folds by map, reused-map groups merged), so every
// number is held out twice: target unseen in its features, map unseen in
// training.
package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"sync"

	"ra/maze"
)

type tgt struct {
	m       int
	bx, by  int
	y       float64
	band    string
	feats   map[string][]string // model name -> feature names
	mapRate float64             // open rate of other passages of the map
}

func main() {
	rs := maze.Maps(maze.Load(os.Args[1]))
	var ts []tgt
	// room degree distribution (all 4 passages known), interior
	deg := map[int]int{}
	open, known := 0, 0
	for mi, r := range rs {
		b := r.Blocks()
		K := func(x, y int) uint8 { return r.At(x, y) }
		// map-level counts for LOO map rate
		mo, mk := 0, 0
		type pb struct {
			bx, by int
			st     uint8
		}
		var list []pb
		for by := 0; by < b.N; by++ {
			for bx := 0; bx < b.N; bx++ {
				if maze.BlockKind(bx, by) != 'G' {
					continue
				}
				bd := r.BandOfBlock(bx, by)
				if bd != "inner" && bd != "mid" {
					continue
				}
				st := maze.PassageState(K, bx, by)
				if st == 0 {
					continue
				}
				list = append(list, pb{bx, by, st})
				mk++
				if st == 1 {
					mo++
				}
			}
		}
		open += mo
		known += mk
		for by := 0; by < b.N; by += 2 {
			for bx := 0; bx < b.N; bx += 2 {
				bd := r.BandOfBlock(bx, by)
				if bd != "inner" && bd != "mid" {
					continue
				}
				o, k := 0, 0
				for _, p := range maze.RoomPassages(bx, by) {
					s := maze.PassageState(K, p[0], p[1])
					if s != 0 {
						k++
					}
					if s == 1 {
						o++
					}
				}
				if k == 4 {
					deg[o]++
				}
			}
		}
		for _, p := range list {
			x0, y0 := 2*p.bx-1, 2*p.by-1
			Km := func(x, y int) uint8 {
				if x >= x0 && x <= x0+1 && y >= y0 && y <= y0+1 {
					return 0
				}
				return r.At(x, y)
			}
			y := 0.0
			if p.st == 1 {
				y = 1
			}
			t := tgt{m: mi, bx: p.bx, by: p.by, y: y, band: r.BandOfBlock(p.bx, p.by), feats: map[string][]string{}}
			t.mapRate = (float64(mo) - y + 1) / float64(mk-1+2)
			band := "band=" + t.band
			ori := "ori=" + r.Orientation(p.bx, p.by)
			hv := "hv=V"
			if p.bx%2 == 1 {
				hv = "hv=H"
			}
			var roomF []string
			sumo, sumc := 0, 0
			for _, rm := range maze.PassageRooms(p.bx, p.by) {
				o, c := 0, 0
				for _, q := range maze.RoomPassages(rm[0], rm[1]) {
					if q == [2]int{p.bx, p.by} {
						continue
					}
					switch maze.PassageState(Km, q[0], q[1]) {
					case 1:
						o++
					case 2:
						c++
					}
				}
				sumo += o
				sumc += c
				roomF = append(roomF, fmt.Sprintf("room o=%d c=%d", o, c))
				// dead-end feature: room whose other 3 are all known closed
			}
			roomF = append(roomF, fmt.Sprintf("sumo=%d", sumo), fmt.Sprintf("sumc=%d", sumc))
			var str, par []string
			dx, dy := 2, 0
			if p.bx%2 == 0 {
				dx, dy = 0, 2
			}
			for _, sgn := range []int{-1, 1} {
				str = append(str, fmt.Sprintf("straight=%d", maze.PassageState(Km, p.bx+sgn*dx, p.by+sgn*dy)))
				par = append(par, fmt.Sprintf("par=%d", maze.PassageState(Km, p.bx+sgn*dy, p.by+sgn*dx)))
			}
			// pillar cells 4-adjacent to the block, known floor count
			pf := 0
			for yy := y0 - 1; yy <= y0+2; yy++ {
				for xx := x0 - 1; xx <= x0+2; xx++ {
					inB := xx >= x0 && xx <= x0+1 && yy >= y0 && yy <= y0+1
					if inB || maze.Class(xx, yy) != 'P' {
						continue
					}
					// 4-adjacent to block?
					if (xx >= x0 && xx <= x0+1) || (yy >= y0 && yy <= y0+1) {
						if r.At(xx, yy) == maze.Floor {
							pf++
						}
					}
				}
			}
			pil := fmt.Sprintf("pillarF=%d", pf)
			t.feats["global"] = []string{"bias"}
			t.feats["band"] = []string{"bias", band}
			t.feats["band+ori"] = []string{"bias", band, ori, hv}
			t.feats["rooms"] = append([]string{"bias", band}, roomF...)
			t.feats["straight"] = append([]string{"bias", band}, str...)
			t.feats["parallel"] = append([]string{"bias", band}, par...)
			t.feats["pillars"] = []string{"bias", band, pil}
			all := append([]string{"bias", band, ori, hv}, roomF...)
			all = append(all, str...)
			all = append(all, par...)
			t.feats["rooms+straight+parallel"] = all
			t.feats["all+pillars"] = append(append([]string{}, all...), pil)
			ts = append(ts, t)
		}
	}
	fmt.Printf("maps %d; target passages (inner+mid, state known) %d, open %d (%.3f)\n", len(rs), known, open, float64(open)/float64(known))

	// degree distribution vs independent binomial
	p := float64(open) / float64(known)
	nd := 0
	for _, v := range deg {
		nd += v
	}
	fmt.Printf("\n## rooms with all 4 passages known: %d; open-passage count distribution vs binomial(4,%.3f)\n", nd, p)
	for k := 0; k <= 4; k++ {
		bin := float64(nd) * float64(choose(4, k)) * math.Pow(p, float64(k)) * math.Pow(1-p, float64(4-k))
		fmt.Printf("degree %d: %d observed, %.0f expected\n", k, deg[k], bin)
	}

	models := []string{"global", "band", "band+ori", "rooms", "straight", "parallel", "pillars", "rooms+straight+parallel", "all+pillars"}
	fmt.Println("\n## held-out passage prediction (8 folds by map; target masked from its own features)")
	fmt.Println("model\tn\taccuracy\tlogloss(nats)\tbrier")
	// per-map LOO rate baseline
	{
		ll, acc, br := 0.0, 0, 0.0
		for _, t := range ts {
			ll += maze.LogLoss(t.mapRate, t.y)
			if (t.mapRate >= 0.5) == (t.y > 0.5) {
				acc++
			}
			br += (t.mapRate - t.y) * (t.mapRate - t.y)
		}
		n := float64(len(ts))
		fmt.Printf("map-rate(LOO)\t%d\t%.4f\t%.4f\t%.4f\n", len(ts), float64(acc)/n, ll/n, br/n)
	}
	var wg sync.WaitGroup
	out := make([]string, len(models))
	for mi, name := range models {
		wg.Add(1)
		go func(mi int, name string) {
			defer wg.Done()
			d := maze.Dict{}
			ss := make([]maze.Sample, len(ts))
			for i, t := range ts {
				var f []int32
				for _, s := range t.feats[name] {
					f = append(f, d.ID(s))
				}
				ss[i] = maze.Sample{F: f, Y: t.y, G: t.m % 8}
			}
			ll, acc, br := 0.0, 0, 0.0
			var lastW []float64
			for fold := 0; fold < 8; fold++ {
				w := maze.Fit(ss, len(d), func(s *maze.Sample) bool { return s.G != fold }, 300, 1e-4)
				lastW = w
				for i := range ss {
					if ss[i].G != fold {
						continue
					}
					pp := maze.Predict(w, ss[i].F)
					ll += maze.LogLoss(pp, ss[i].Y)
					if (pp >= 0.5) == (ss[i].Y > 0.5) {
						acc++
					}
					br += (pp - ss[i].Y) * (pp - ss[i].Y)
				}
			}
			n := float64(len(ss))
			s := fmt.Sprintf("%s\t%d\t%.4f\t%.4f\t%.4f", name, len(ss), float64(acc)/n, ll/n, br/n)
			if name == "rooms+straight+parallel" || name == "all+pillars" {
				// print weights of last fold
				var ks []string
				for k := range d {
					ks = append(ks, k)
				}
				sort.Strings(ks)
				var b strings.Builder
				for _, k := range ks {
					fmt.Fprintf(&b, "\n    %-14s %+.2f", k, lastW[d[k]])
				}
				s += "\n  weights (fold 7):" + b.String()
			}
			out[mi] = s
		}(mi, name)
	}
	wg.Wait()
	for _, s := range out {
		fmt.Println(s)
	}

	// conditional tables (pooled, descriptive)
	fmt.Println("\n## descriptive: open rate by room context (target masked), pooled")
	tab := map[string][2]int{}
	for _, t := range ts {
		for _, f := range t.feats["all+pillars"] {
			if strings.HasPrefix(f, "room") || strings.HasPrefix(f, "straight") || strings.HasPrefix(f, "par") || strings.HasPrefix(f, "sumo") || strings.HasPrefix(f, "pillarF") || strings.HasPrefix(f, "ori") || strings.HasPrefix(f, "band") || strings.HasPrefix(f, "hv") {
				c := tab[f]
				c[1]++
				if t.y > 0.5 {
					c[0]++
				}
				tab[f] = c
			}
		}
	}
	var ks []string
	for k := range tab {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		c := tab[k]
		fmt.Printf("%-16s open %6d / %6d = %.3f\n", k, c[0], c[1], float64(c[0])/float64(c[1]))
	}
}

func choose(n, k int) int {
	r := 1
	for i := 0; i < k; i++ {
		r = r * (n - i) / (i + 1)
	}
	return r
}
