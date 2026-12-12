// tpcomp: for entrances with >=5 of our throws, split landings into local
// components of whole-round seen floor (4-neighbour BFS inside entrance +-25):
// share of landings in the entrance's own component (no crossing) and, for
// landings outside it, the chance a later throw lands in the same component
// as a given crossing landing (what a mate following through gets).
package main

import (
	"fmt"
	"os"
	"sort"

	"ra/an"
	"ra/rec"
)

func main() {
	rounds, _ := rec.LoadAll(os.Args[1], nil)
	totalL, own, unk := 0, 0, 0
	var qs []float64
	var rows []string
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		ix := an.NewIndex(r)
		byE := map[rec.Cell][]rec.Cell{}
		for _, t := range ix.Teleports() {
			byE[t.Entrance] = append(byE[t.Entrance], t.Landing)
		}
		for e, ls := range byE {
			if len(ls) < 5 {
				continue
			}
			comp := map[rec.Cell]int{}
			id := 0
			label := func(s rec.Cell) int {
				if c, ok := comp[s]; ok {
					return c
				}
				if t, ok := ix.Terrain[s]; !ok || !t.Floor {
					return -1
				}
				id++
				comp[s] = id
				q := []rec.Cell{s}
				for len(q) > 0 {
					c := q[0]
					q = q[1:]
					for _, n := range an.Neighbours(c) {
						if n[0] < e[0]-25 || n[0] > e[0]+25 || n[1] < e[1]-25 || n[1] > e[1]+25 {
							continue
						}
						if _, ok := comp[n]; ok {
							continue
						}
						if t, ok := ix.Terrain[n]; ok && t.Floor {
							comp[n] = id
							q = append(q, n)
						}
					}
				}
				return id
			}
			ec := label(e)
			cnt := map[int]int{}
			for _, l := range ls {
				c := label(l)
				totalL++
				if c == ec {
					own++
				}
				cnt[c]++
			}
			// q for crossing landings: share of all landings in that landing's component
			for _, l := range ls {
				c := label(l)
				if c == ec || c < 0 {
					continue
				}
				qs = append(qs, float64(cnt[c]-1)/float64(len(ls)-1))
			}
			rows = append(rows, fmt.Sprintf("%s %v r=%.0f throws=%d ownComp=%d comps=%v", r.ID, e, r.Dist(e), len(ls), cnt[ec], cnt))
		}
	}
	_ = unk
	sort.Float64s(qs)
	s := 0.0
	for _, q := range qs {
		s += q
	}
	fmt.Printf("landings from entrances with >=5 throws: %d; in entrance's own local component: %d (%.0f%%)\n", totalL, own, 100*float64(own)/float64(totalL))
	fmt.Printf("crossing landings: %d; chance another throw from the same entrance lands in the same component: mean %.2f median %.2f p25 %.2f p75 %.2f\n", len(qs), s/float64(len(qs)), qs[len(qs)/2], qs[len(qs)/4], qs[3*len(qs)/4])
	for _, x := range rows {
		fmt.Println(x)
	}
}
