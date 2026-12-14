// eval: held-out (8 folds by map) prediction of cells unknown at turn T and
// seen later. Models: const, lattice, D18 binary, D18 calibrated, pattern
// 3x3, pattern 5x5 (hierarchical backoff), stacked (+template, +conn).
// go run ./cmd/eval ../recordings-analysis/out/maze.gob
package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"sync"

	"mm/mm"
	"ra/maze"
)

type row struct {
	lat, k3, k5 uint64
	y           bool
	fold        int8
	T           int16
	cls         byte
	front, intr bool
	ring        bool  // within 8 of inner ring or 6 of outer ring line
	d18         uint8 // bit0 shut, bit1 pill, bit2 pinch, bit3 lined
	tmpl        int8  // -1 none, 0 W, 1 F, 2 mixed
	conn, leaf  int8
	fb          int16
	why         uint8
}

type cnt struct{ f, n float64 }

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
	const S = 823
	fl := make([]uint16, S*S)
	wl := make([]uint16, S*S)
	for _, m := range maps {
		if m.Size != S {
			continue
		}
		for i, l := range m.Lab {
			if l == maze.Floor {
				fl[i]++
			} else if l == maze.Wall {
				wl[i]++
			}
		}
	}
	var rows []row
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan bool, 12)
	for _, r := range all {
		wg.Add(1)
		go func(r *maze.Round) {
			defer wg.Done()
			sem <- true
			defer func() { <-sem }()
			key := maze.GroupKey(r.ID)
			own := byKey[key]
			var loc []row
			for T := 20; T < r.MaxTurn; T += 20 {
				s := mm.NewSnap(r, T)
				for i, l := range r.Lab {
					if l == 0 || int(r.Turn[i]) <= T || !s.Near(i) {
						continue
					}
					x, y := i%r.Size, i/r.Size
					d := r.Dist(x, y)
					rw := row{lat: mm.LatKey(r, x, y), k3: s.PatKey(x, y, 1), k5: s.PatKey(x, y, 2),
						y: l == maze.Floor, fold: int8(foldOf[key]), T: int16(T), cls: maze.Class(x, y),
						front: s.Frontier(i), fb: int16(mm.FineBand(r, x, y)),
						intr: d >= 12 && d < r.Outer()-9 && math.Abs(d-r.Inner()) > 10,
						ring: math.Abs(d-r.Inner()) <= 8 || (d-r.Outer() >= -6 && d-r.Outer() <= 6)}
					if s.Shut[i] {
						rw.d18 |= 1
					}
					if s.Pill[i] {
						rw.d18 |= 2
					}
					if s.Pinch[i] {
						rw.d18 |= 4
					}
					if s.Lined[i] {
						rw.d18 |= 8
					}
					rw.tmpl = -1
					if r.Size == S {
						f, w := int(fl[i]), int(wl[i])
						if ol := own.Lab[i]; ol == maze.Floor {
							f--
						} else if ol == maze.Wall {
							w--
						}
						switch {
						case f+w == 0:
						case f == 0:
							rw.tmpl = 0
						case w == 0:
							rw.tmpl = 1
						default:
							rw.tmpl = 2
						}
					}
					rw.why = s.Why[i]
					c, lf := s.Conn(x, y)
					rw.conn, rw.leaf = int8(c), int8(lf)
					loc = append(loc, rw)
				}
			}
			mu.Lock()
			rows = append(rows, loc...)
			mu.Unlock()
		}(r)
	}
	wg.Wait()
	fmt.Fprintf(os.Stderr, "rows %d\n", len(rows))

	// per-fold count tables
	type tab map[uint64]*[8]cnt
	mk := func(get func(*row) uint64) tab {
		t := tab{}
		for i := range rows {
			k := get(&rows[i])
			if t[k] == nil {
				t[k] = &[8]cnt{}
			}
			c := &t[k][rows[i].fold]
			c.n++
			if rows[i].y {
				c.f++
			}
		}
		return t
	}
	lookup := func(t tab, k uint64, fold int8) cnt {
		var c cnt
		if a := t[k]; a != nil {
			for f := range a {
				if int8(f) != fold {
					c.f += a[f].f
					c.n += a[f].n
				}
			}
		}
		return c
	}
	tLat := mk(func(r *row) uint64 { return r.lat })
	tK3 := mk(func(r *row) uint64 { return r.k3 })
	tK5 := mk(func(r *row) uint64 { return r.k5 })
	tD18 := mk(func(r *row) uint64 { return uint64(r.d18)<<8 | uint64(r.cls) })
	tAll := mk(func(r *row) uint64 { return 0 })
	n := len(rows)
	P := map[string][]float64{}
	for _, m := range []string{"const", "lattice", "d18bin", "d18cal", "pat3", "pat5"} {
		P[m] = make([]float64, n)
	}
	sm := func(c cnt, prior, a float64) float64 { return (c.f + a*prior) / (c.n + a) }
	for i := range rows {
		r := &rows[i]
		c0 := lookup(tAll, 0, r.fold)
		p0 := c0.f / c0.n
		P["const"][i] = p0
		pl := sm(lookup(tLat, r.lat, r.fold), p0, 2)
		P["lattice"][i] = pl
		if r.d18&3 != 0 {
			P["d18bin"][i] = 0.05
		} else {
			P["d18bin"][i] = 0.95
		}
		P["d18cal"][i] = sm(lookup(tD18, uint64(r.d18)<<8|uint64(r.cls), r.fold), p0, 2)
		p3 := sm(lookup(tK3, r.k3, r.fold), pl, 4)
		P["pat3"][i] = p3
		P["pat5"][i] = sm(lookup(tK5, r.k5, r.fold), p3, 4)
	}
	// stacked logistic: pat5 logit bins + d18 flags + template + conn
	stack := func(name string, feats func(i int) []string) {
		d := maze.Dict{}
		ss := make([]maze.Sample, n)
		for i := range rows {
			var f []int32
			for _, s := range feats(i) {
				f = append(f, d.ID(s))
			}
			y := 0.0
			if rows[i].y {
				y = 1
			}
			ss[i] = maze.Sample{F: f, Y: y, G: int(rows[i].fold)}
		}
		P[name] = make([]float64, n)
		var wg sync.WaitGroup
		for fold := 0; fold < 8; fold++ {
			wg.Add(1)
			go func(fold int) {
				defer wg.Done()
				w := maze.Fit(ss, len(d), func(s *maze.Sample) bool { return s.G != fold }, 300, 1e-6)
				for i := range ss {
					if ss[i].G == fold {
						P[name][i] = maze.Predict(w, ss[i].F)
					}
				}
			}(fold)
		}
		wg.Wait()
	}
	bin := func(p float64) string {
		p = math.Min(math.Max(p, 1e-3), 1-1e-3)
		z := math.Log(p / (1 - p))
		return fmt.Sprintf("pb%d", int(math.Round(z*3)))
	}
	base := func(i int) []string {
		r := &rows[i]
		return []string{"bias", bin(P["pat5"][i]), fmt.Sprintf("d18=%d/%c", r.d18, r.cls)}
	}
	stack("pat5+d18", base)
	tm := func(i int) []string {
		r := &rows[i]
		return append(base(i), fmt.Sprintf("tm=%d/%d", r.tmpl, r.fb))
	}
	stack("+tmpl", tm)
	stack("+conn", func(i int) []string {
		r := &rows[i]
		return append(tm(i), fmt.Sprintf("conn=%d/%d/%s", r.conn, r.leaf, bin(P["pat5"][i])), fmt.Sprintf("cl=%d/%d", r.conn, r.leaf))
	})
	models := []string{"const", "lattice", "d18bin", "d18cal", "pat3", "pat5", "pat5+d18", "+tmpl", "+conn"}
	subsets := []struct {
		name string
		f    func(r *row) bool
	}{
		{"near(all T)", func(r *row) bool { return true }},
		{"frontier(all T)", func(r *row) bool { return r.front }},
		{"frontier T=100", func(r *row) bool { return r.front && r.T == 100 }},
		{"frontier T=300", func(r *row) bool { return r.front && r.T == 300 }},
		{"int-frontier(all T)", func(r *row) bool { return r.front && r.intr }},
		{"int-frontier T=100", func(r *row) bool { return r.front && r.intr && r.T == 100 }},
		{"int-frontier T=300", func(r *row) bool { return r.front && r.intr && r.T == 300 }},
		{"int-frontier G", func(r *row) bool { return r.front && r.intr && r.cls == 'G' }},
		{"int-frontier G conn=2(loop)", func(r *row) bool { return r.front && r.intr && r.conn == 2 }},
		{"int-frontier G conn=3(joins)", func(r *row) bool { return r.front && r.intr && r.conn == 3 }},
		{"int-frontier G leaf=3", func(r *row) bool { return r.front && r.intr && r.leaf == 3 }},
		{"ring-frontier", func(r *row) bool { return r.front && r.ring }},
		{"d18 says wall (front)", func(r *row) bool { return r.front && r.d18&3 != 0 }},
		{"lined only (front)", func(r *row) bool { return r.front && r.d18 == 8 }},
	}
	for _, sb := range subsets {
		var idx []int
		fl := 0
		for i := range rows {
			if sb.f(&rows[i]) {
				idx = append(idx, i)
				if rows[i].y {
					fl++
				}
			}
		}
		fmt.Printf("\n### %s  n=%d floor=%.3f\n| model | acc | logloss | brier |\n|---|---|---|---|\n", sb.name, len(idx), float64(fl)/float64(len(idx)))
		for _, m := range models {
			ok, ll, br := 0, 0.0, 0.0
			for _, i := range idx {
				p := P[m][i]
				y := 0.0
				if rows[i].y {
					y = 1
				}
				if (p >= 0.5) == rows[i].y {
					ok++
				}
				ll += maze.LogLoss(p, y)
				br += (p - y) * (p - y)
			}
			k := float64(len(idx))
			fmt.Printf("| %s | %.3f | %.3f | %.3f |\n", m, float64(ok)/k, ll/k, br/k)
		}
	}
	// calibration on int-frontier
	for _, m := range []string{"d18cal", "pat5", "+conn"} {
		fmt.Printf("\n### calibration %s (frontier, all T)\n| p bin | n | mean p | observed floor |\n|---|---|---|---|\n", m)
		var b [10]struct{ n, p, y float64 }
		for i := range rows {
			if !rows[i].front {
				continue
			}
			p := P[m][i]
			k := int(p * 10)
			if k > 9 {
				k = 9
			}
			b[k].n++
			b[k].p += p
			if rows[i].y {
				b[k].y++
			}
		}
		for k := range b {
			if b[k].n > 0 {
				fmt.Printf("| %.1f-%.1f | %.0f | %.3f | %.3f |\n", float64(k)/10, float64(k+1)/10, b[k].n, b[k].p/b[k].n, b[k].y/b[k].n)
			}
		}
	}
	extra(rows)
	// connectivity rule tallies (frontier G, interior), raw
	type tl struct{ n, f int }
	tt := map[string]*tl{}
	for i := range rows {
		r := &rows[i]
		if !r.front || !r.intr || r.cls != 'G' {
			continue
		}
		k := fmt.Sprintf("conn=%d leaf=%d", r.conn, r.leaf)
		if tt[k] == nil {
			tt[k] = &tl{}
		}
		tt[k].n++
		if r.y {
			tt[k].f++
		}
	}
	var ks []string
	for k := range tt {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	fmt.Printf("\n### raw floor rate of interior frontier passage cells by conn/leaf\n")
	for _, k := range ks {
		fmt.Printf("%s n=%d floor=%.3f\n", k, tt[k].n, float64(tt[k].f)/float64(tt[k].n))
	}
}

func init() { extra = d18Report }

var extra func(rows []row)

func d18Report(rows []row) {
	type tl struct{ n, f int }
	names := []string{"across-wall", "one-wide step", "between two walls", "behind wall", "pillar tile", "lined only"}
	var t [6]tl
	walls, caught := 0, 0
	iw, ic := 0, 0
	for i := range rows {
		r := &rows[i]
		if !r.front {
			continue
		}
		if !r.y {
			walls++
			if r.d18&3 != 0 {
				caught++
			}
			if r.intr {
				iw++
				if r.d18&3 != 0 {
					ic++
				}
			}
		}
		for b := 0; b < 4; b++ {
			if r.why&(1<<b) != 0 && r.why == 1<<b {
				t[b].n++
				if r.y {
					t[b].f++
				}
			}
		}
		if r.d18&2 != 0 && r.why == 0 {
			t[4].n++
			if r.y {
				t[4].f++
			}
		}
		if r.d18 == 8 {
			t[5].n++
			if r.y {
				t[5].f++
			}
		}
	}
	fmt.Printf("\n### D18 rules alone on frontier cells (all T): n, share that was floor (false wall)\n")
	for b, nm := range names {
		fmt.Printf("%s: n=%d floor=%.3f\n", nm, t[b].n, float64(t[b].f)/float64(max(1, t[b].n)))
	}
	fmt.Printf("D18 recall: frontier walls flagged %d/%d=%.3f; interior %d/%d=%.3f\n", caught, walls, float64(caught)/float64(walls), ic, iw, float64(ic)/float64(iw))
}
