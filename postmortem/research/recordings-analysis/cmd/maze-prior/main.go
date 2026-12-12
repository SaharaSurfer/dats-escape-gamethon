// maze-prior: how many cells first seen after turn T would a prior have
// predicted from what the squad had seen by turn T?
// go run ./cmd/maze-prior out/maze.gob 100 300
//
// For each round (not merged) and T: knowledge K_T = cells first seen at
// turn <= T. Targets = cells first seen after T. Cell-level logistic
// regression, 8 folds by map (rounds of a reused map share a fold), models:
//   const      bias only (= predict the majority label, floor)
//   lattice    lattice class x radial band (1-cell bins near the rings)
//   lat+tmpl   + label of the cell in OTHER maps (majority vote of all other
//              distinct maps; fixed rim/ring template)
//   lat+cell   lattice + cell-neighbour rules from K_T (4-neighbours, block
//              mates, the passage cell in line, a pillar's two passage
//              neighbours): the information D18's rules use
//   lat+local  lattice + local features from K_T (block mates, neighbours,
//              passage context: rooms' other passages, straight-across)
//   full       lattice + template + local
// Reports accuracy, log-loss and correct counts on: all targets; interior
// (inner+mid bands); frontier (target 4-adjacent to a known floor cell at T).
package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"sync"

	"ra/maze"
)

type tgt struct {
	f        map[string][]string
	y        float64
	fold     int
	interior bool
	frontier bool
	cls      byte
}

func bandFine(r *maze.Round, x, y int) string {
	d := r.Dist(x, y)
	in, out := r.Inner(), r.Outer()
	if math.Abs(d-in) <= 12 || math.Abs(d-out) <= 14 || d < 12 {
		return "d=" + strconv.Itoa(int(d))
	}
	return r.Band(x, y)
}

func lab(l uint8) string { return [...]string{"?", "F", "W"}[l] }

func main() {
	all := maze.Load(os.Args[1])
	maps := maze.Maps(all)
	byKey := map[string]*maze.Round{}
	foldOf := map[string]int{}
	for i, m := range maps {
		k := maze.GroupKey(m.ID[:12])
		byKey[k] = m
		foldOf[k] = i % 8
	}
	// template votes over 823 maps
	S := 823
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
	var Ts []int
	for _, a := range os.Args[2:] {
		t, _ := strconv.Atoi(a)
		Ts = append(Ts, t)
	}
	for _, T := range Ts {
		var ts []tgt
		var mu sync.Mutex
		var wg sync.WaitGroup
		for _, r := range all {
			if r.MaxTurn <= T {
				continue
			}
			wg.Add(1)
			go func(r *maze.Round) {
				defer wg.Done()
				key := maze.GroupKey(r.ID)
				own := byKey[key]
				K := func(x, y int) uint8 {
					if !r.In(x, y) {
						return 0
					}
					i := r.Idx(x, y)
					if r.Lab[i] != 0 && int(r.Turn[i]) <= T {
						return r.Lab[i]
					}
					return 0
				}
				var local []tgt
				for i, l := range r.Lab {
					if l == 0 || int(r.Turn[i]) <= T {
						continue
					}
					x, y := i%r.Size, i/r.Size
					cls := maze.Class(x, y)
					base := string(cls) + "/" + bandFine(r, x, y)
					// template from other maps
					tm := "tmpl=none"
					if r.Size == S {
						f, w := int(fl[i]), int(wl[i])
						if ol := own.Lab[i]; ol == maze.Floor {
							f--
						} else if ol == maze.Wall {
							w--
						}
						switch {
						case f+w == 0:
							tm = "tmpl=none"
						case f == 0:
							tm = "tmpl=W"
						case w == 0:
							tm = "tmpl=F"
						default:
							tm = "tmpl=mixed"
						}
						tm = tm + "/" + base
					}
					// local
					n4f, n4w := 0, 0
					fr := false
					for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
						switch K(x+d[0], y+d[1]) {
						case maze.Floor:
							n4f++
							fr = true
						case maze.Wall:
							n4w++
						}
					}
					loc := []string{fmt.Sprintf("%c n4 f=%d w=%d", cls, n4f, n4w)}
					bx, by := (x+1)/2, (y+1)/2
					x0, y0 := 2*bx-1, 2*by-1
					bf, bw := 0, 0
					for yy := y0; yy <= y0+1; yy++ {
						for xx := x0; xx <= x0+1; xx++ {
							if xx == x && yy == y {
								continue
							}
							switch K(xx, yy) {
							case maze.Floor:
								bf++
							case maze.Wall:
								bw++
							}
						}
					}
					loc = append(loc, fmt.Sprintf("%c blk f=%d w=%d", cls, bf, bw))
					nCell := len(loc)
					switch cls {
					case 'G':
						horiz := bx%2 == 1
						px, py := x, y
						if horiz {
							px = x0 + (1 - (x - x0))
						} else {
							py = y0 + (1 - (y - y0))
						}
						loc = append(loc, "G line="+lab(K(px, py)))
						nCell = len(loc)
						for _, rm := range maze.PassageRooms(bx, by) {
							o, c := 0, 0
							for _, q := range maze.RoomPassages(rm[0], rm[1]) {
								if q == [2]int{bx, by} {
									continue
								}
								switch maze.PassageState(K, q[0], q[1]) {
								case 1:
									o++
								case 2:
									c++
								}
							}
							loc = append(loc, fmt.Sprintf("G room o=%d c=%d", o, c))
						}
						dx, dy := 2, 0
						if !horiz {
							dx, dy = 0, 2
						}
						for _, s := range []int{-1, 1} {
							loc = append(loc, fmt.Sprintf("G straight=%d", maze.PassageState(K, bx+s*dx, by+s*dy)))
						}
					case 'P':
						hx := -1
						if x%4 == 2 {
							hx = 1
						}
						vy := -1
						if y%4 == 2 {
							vy = 1
						}
						loc = append(loc, "P hv="+lab(K(x+hx, y))+lab(K(x, y+vy)))
						nCell = len(loc)
					}
					yv := 0.0
					if l == maze.Floor {
						yv = 1
					}
					d := r.Dist(x, y)
					t := tgt{y: yv, fold: foldOf[key], frontier: fr, cls: cls,
						interior: d >= 12 && d < r.Outer()-9 && math.Abs(d-r.Inner()) > 10}
					t.f = map[string][]string{
						"const":     {"bias"},
						"lattice":   {"bias", base},
						"lat+tmpl":  {"bias", base, tm},
						"lat+cell":  append([]string{"bias", base}, loc[:nCell]...),
						"lat+local": append([]string{"bias", base}, loc...),
						"full":      append([]string{"bias", base, tm}, loc...),
					}
					local = append(local, t)
				}
				mu.Lock()
				ts = append(ts, local...)
				mu.Unlock()
			}(r)
		}
		wg.Wait()
		models := []string{"const", "lattice", "lat+tmpl", "lat+cell", "lat+local", "full"}
		type sc struct{ n, ok int; ll float64 }
		res := make([]map[string]*sc, len(models))
		var wg2 sync.WaitGroup
		for mi, name := range models {
			wg2.Add(1)
			go func(mi int, name string) {
				defer wg2.Done()
				d := maze.Dict{}
				ss := make([]maze.Sample, len(ts))
				for i, t := range ts {
					var f []int32
					for _, s := range t.f[name] {
						f = append(f, d.ID(s))
					}
					ss[i] = maze.Sample{F: f, Y: t.y, G: t.fold}
				}
				m := map[string]*sc{}
				add := func(k string, p, y float64) {
					if m[k] == nil {
						m[k] = &sc{}
					}
					m[k].n++
					m[k].ll += maze.LogLoss(p, y)
					if (p >= 0.5) == (y > 0.5) {
						m[k].ok++
					}
				}
				for fold := 0; fold < 8; fold++ {
					w := maze.Fit(ss, len(d), func(s *maze.Sample) bool { return s.G != fold }, 200, 1e-5)
					for i := range ss {
						if ss[i].G != fold {
							continue
						}
						p := maze.Predict(w, ss[i].F)
						t := ts[i]
						add("all", p, t.y)
						if t.interior {
							add("interior", p, t.y)
							if t.frontier {
								add("interior-frontier", p, t.y)
								add("interior-frontier-"+string(t.cls), p, t.y)
							}
							add("interior-"+string(t.cls), p, t.y)
						}
						if t.frontier {
							add("frontier", p, t.y)
						}
					}
				}
				res[mi] = m
			}(mi, name)
		}
		wg2.Wait()
		fmt.Printf("\n## T=%d: %d target cells (first seen after T) in %d rounds\n", T, len(ts), func() int {
			n := 0
			for _, r := range all {
				if r.MaxTurn > T {
					n++
				}
			}
			return n
		}())
		for _, sub := range []string{"all", "frontier", "interior", "interior-frontier", "interior-frontier-G", "interior-frontier-P", "interior-R", "interior-P", "interior-G"} {
			fl := 0
			for _, t := range ts {
				_ = t
			}
			_ = fl
			fmt.Printf("subset %s (n=%d)\n  model\tcorrect\taccuracy\tlogloss\n", sub, res[0][sub].n)
			for mi, name := range models {
				s := res[mi][sub]
				fmt.Printf("  %s\t%d\t%.4f\t%.4f\n", name, s.ok, float64(s.ok)/float64(s.n), s.ll/float64(s.n))
			}
		}
	}
}
