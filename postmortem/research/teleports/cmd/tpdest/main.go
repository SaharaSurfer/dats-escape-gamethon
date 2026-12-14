// tpdest: destination tests. For each throw, candidate set = cells within
// Euclidean 10 of the entrance (excluding it) that were ever seen as floor in
// the round. Reports PIT (rank) histograms of the landing among candidates for
// distance, radial gain, projection on facing and on entry direction; actual
// vs candidate-mean gain by ring; repeats per entrance; trap cells landed on.
package main

import (
	"fmt"
	"math"
	"os"
	"sort"

	"ra/an"
	"ra/rec"
)

var dirs = map[string][2]int{"up": {0, -1}, "down": {0, 1}, "left": {-1, 0}, "right": {1, 0}}

func pit(vals []float64, v float64) float64 {
	lo, eq := 0, 0
	for _, x := range vals {
		if x < v-1e-9 {
			lo++
		} else if math.Abs(x-v) < 1e-9 {
			eq++
		}
	}
	return (float64(lo) + float64(eq)/2) / float64(len(vals))
}

type hist [10]int

func (h *hist) add(p float64) {
	i := int(p * 10)
	if i > 9 {
		i = 9
	}
	h[i]++
}

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	var hDist, hGain, hFace, hEntry, hTang hist
	type agg struct {
		n          int
		act, exp   float64
		toward     int
		candToward float64
	}
	ring := map[string]*agg{}
	repeatsN, pairs, expRepeat := 0, 0, 0.0
	landHatch, landTP, landTPever := 0, 0, 0
	nUses := map[int]int{}
	var expH, expE float64
	fmt.Println("# per-entrance with >=4 uses: round entrance uses distinct candFloor landings")
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		ix := an.NewIndex(r)
		hatchCells := map[rec.Cell]bool{}
		for _, h := range ix.Hatches() {
			hatchCells[h.Cell] = true
		}
		tps := ix.Teleports()
		entr := map[rec.Cell]bool{}
		for _, t := range tps {
			entr[t.Entrance] = true
		}
		byE := map[rec.Cell][]rec.Cell{}
		cx, cy := float64(r.Centre()[0]), float64(r.Centre()[1])
		for _, t := range tps {
			byE[t.Entrance] = append(byE[t.Entrance], t.Landing)
			if hatchCells[t.Landing] {
				landHatch++
			}
			if entr[t.Landing] {
				landTPever++
			}
			fr := ix.ByTurn[t.Turn]
			facing, entry := "", ""
			if fr != nil {
				var from rec.Cell
				for _, m := range fr.State.Mice {
					if m.ID == t.MouseID {
						facing = m.Facing
						from = m.Position
					}
				}
				for _, c := range fr.Command.Mice {
					if c.ID == t.MouseID {
						prev := from
						for _, p := range c.Path {
							if p == t.Entrance {
								d := [2]int{p[0] - prev[0], p[1] - prev[1]}
								for k, v := range dirs {
									if v == d {
										entry = k
									}
								}
								break
							}
							prev = p
						}
					}
				}
			}
			var cd, cg, cf, ce, ct []float64
			e := t.Entrance
			rE := r.Dist(e)
			// unit radial (towards centre) and tangential
			ux, uy := (cx-float64(e[0]))/math.Max(rE, 1e-9), (cy-float64(e[1]))/math.Max(rE, 1e-9)
			found := false
			candH, candE := 0, 0
			for x := e[0] - 10; x <= e[0]+10; x++ {
				for y := e[1] - 10; y <= e[1]+10; y++ {
					dx, dy := x-e[0], y-e[1]
					if dx*dx+dy*dy > 100 || (dx == 0 && dy == 0) {
						continue
					}
					c := rec.Cell{x, y}
					s, ok := ix.Terrain[c]
					if !ok || !s.Floor {
						continue
					}
					if c == t.Landing {
						found = true
					}
					if hatchCells[c] {
						candH++
					}
					if entr[c] {
						candE++
					}
					cd = append(cd, math.Hypot(float64(dx), float64(dy)))
					cg = append(cg, rE-r.Dist(c))
					ct = append(ct, -float64(dx)*uy+float64(dy)*ux)
					if v, ok := dirs[facing]; ok {
						cf = append(cf, float64(dx*v[0]+dy*v[1]))
					}
					if v, ok := dirs[entry]; ok {
						ce = append(ce, float64(dx*v[0]+dy*v[1]))
					}
				}
			}
			if !found || len(cd) < 5 {
				continue
			}
			expH += float64(candH) / float64(len(cd))
			expE += float64(candE) / float64(len(cd))
			dx, dy := t.Landing[0]-e[0], t.Landing[1]-e[1]
			g := rE - r.Dist(t.Landing)
			hDist.add(pit(cd, math.Hypot(float64(dx), float64(dy))))
			hGain.add(pit(cg, g))
			hTang.add(pit(ct, -float64(dx)*uy+float64(dy)*ux))
			if v, ok := dirs[facing]; ok {
				hFace.add(pit(cf, float64(dx*v[0]+dy*v[1])))
			}
			if v, ok := dirs[entry]; ok {
				hEntry.add(pit(ce, float64(dx*v[0]+dy*v[1])))
			}
			z := r.Zone(e)
			if ring[z] == nil {
				ring[z] = &agg{}
			}
			a := ring[z]
			a.n++
			a.act += g
			m := 0.0
			tw := 0
			for _, x := range cg {
				m += x
				if x > 0 {
					tw++
				}
			}
			a.exp += m / float64(len(cg))
			a.candToward += float64(tw) / float64(len(cg))
			if g > 0 {
				a.toward++
			}
		}
		for e, ls := range byE {
			nUses[len(ls)]++
			// candidate floor count
			n := 0
			for x := e[0] - 10; x <= e[0]+10; x++ {
				for y := e[1] - 10; y <= e[1]+10; y++ {
					dx, dy := x-e[0], y-e[1]
					if dx*dx+dy*dy > 100 || (dx == 0 && dy == 0) {
						continue
					}
					if s, ok := ix.Terrain[rec.Cell{x, y}]; ok && s.Floor {
						n++
					}
				}
			}
			cnt := map[rec.Cell]int{}
			for _, l := range ls {
				cnt[l]++
			}
			k := len(ls)
			pairs += k * (k - 1) / 2
			for _, c := range cnt {
				repeatsN += c * (c - 1) / 2
			}
			if n > 0 {
				expRepeat += float64(k*(k-1)/2) / float64(n)
			}
			if k >= 4 {
				fmt.Printf("%s\t%v\t%d\t%d\t%d\tr=%.0f\n", r.ID, e, k, len(cnt), n, r.Dist(e))
			}
		}
	}
	fmt.Println("# PIT deciles (uniform over ever-seen floor in disk => flat)")
	fmt.Println("distance ", hDist)
	fmt.Println("radialGain", hGain)
	fmt.Println("tangential", hTang)
	fmt.Println("facing   ", hFace)
	fmt.Println("entryDir ", hEntry)
	fmt.Println("# by entrance zone: n, mean actual gain, mean expected gain (uniform over seen floor), %toward, expected %toward")
	zs := []string{}
	for z := range ring {
		zs = append(zs, z)
	}
	sort.Strings(zs)
	for _, z := range zs {
		a := ring[z]
		fmt.Printf("%s\t%d\t%.2f\t%.2f\t%.0f%%\t%.0f%%\n", z, a.n, a.act/float64(a.n), a.exp/float64(a.n), 100*float64(a.toward)/float64(a.n), 100*a.candToward/float64(a.n))
	}
	fmt.Printf("# repeats: same-landing pairs %d of %d pairs; expected under uniform over seen floor %.1f (upper bound)\n", repeatsN, pairs, expRepeat)
	fmt.Printf("# landings on cells where a hatch fired in the round: %d; on an entrance cell: %d\n", landHatch, landTPever)
	fmt.Println("# entrances by number of our throws:", nUses)
	fmt.Printf("# expected landings on hatch cells %.1f, on entrance cells %.1f if uniform over seen floor\n", expH, expE)
	_ = landTP
}
