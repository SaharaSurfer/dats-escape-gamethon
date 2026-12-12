// tpchain: (1) nearest OTHER known entrance to each landing; (2) chains:
// a mouse thrown again from a different entrance within W turns; (3) return
// to the same entrance: turns until the same mouse is thrown from it again,
// and known-floor BFS distance landing->entrance (terrain seen by T+3).
package main

import (
	"fmt"
	"os"
	"sort"

	"ra/an"
	"ra/rec"
)

func cheb(a, b rec.Cell) int {
	dx, dy := a[0]-b[0], a[1]-b[1]
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if dx > dy {
		return dx
	}
	return dy
}

func bfs(ix *an.Index, from, to rec.Cell, by, limit int) int {
	if from == to {
		return 0
	}
	dist := map[rec.Cell]int{from: 0}
	q := []rec.Cell{from}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		if dist[c] >= limit {
			continue
		}
		for _, n := range an.Neighbours(c) {
			if _, ok := dist[n]; ok {
				continue
			}
			s, ok := ix.Terrain[n]
			if !ok || !s.Floor || s.Turn > by {
				continue
			}
			dist[n] = dist[c] + 1
			if n == to {
				return dist[n]
			}
			q = append(q, n)
		}
	}
	return -1
}

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	near := map[string]int{}
	nearEver := map[string]int{}
	ret := map[string]int{}
	bfsH := map[string]int{}
	var chains []string
	chainN, throwsN := 0, 0
	var retGaps []int
	type ch struct {
		s    string
		gain float64
		n    int
	}
	var all []ch
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		ix := an.NewIndex(r)
		tps := ix.Teleports()
		first := map[rec.Cell]int{}
		for _, t := range tps {
			if _, ok := first[t.Entrance]; !ok {
				first[t.Entrance] = t.Turn
			}
		}
		bucket := func(d int) string {
			switch {
			case d <= 2:
				return "a<=2"
			case d <= 5:
				return "b3-5"
			case d <= 10:
				return "c6-10"
			case d <= 20:
				return "d11-20"
			}
			return "e>20"
		}
		byMouse := map[string][]an.TeleportEvent{}
		for _, t := range tps {
			throwsN++
			best, bestEver := 999, 999
			for c, f := range first {
				if c == t.Entrance {
					continue
				}
				d := cheb(c, t.Landing)
				if f <= t.Turn && d < best {
					best = d
				}
				if d < bestEver {
					bestEver = d
				}
			}
			near[bucket(best)]++
			nearEver[bucket(bestEver)]++
			byMouse[t.MouseID] = append(byMouse[t.MouseID], t)
			b := bfs(ix, t.Landing, t.Entrance, t.Turn+3, 60)
			fmt.Fprintf(os.Stderr, "%s\t%d\t%s\t%d\n", r.ID, t.Turn, t.MouseID[:8], b)
			switch {
			case b < 0:
				bfsH["e none<=60"]++
			case b <= 10:
				bfsH["a<=10"]++
			case b <= 20:
				bfsH["b11-20"]++
			case b <= 40:
				bfsH["c21-40"]++
			default:
				bfsH["d41-60"]++
			}
		}
		for id, ts := range byMouse {
			for i := 0; i+1 < len(ts); i++ {
				gap := ts[i+1].Turn - ts[i].Turn
				if ts[i+1].Entrance == ts[i].Entrance {
					retGaps = append(retGaps, gap)
					ret["same"]++
				} else {
					ret["other"]++
				}
			}
			// chains of distinct entrances, each next throw within 15 turns
			i := 0
			for i < len(ts) {
				j := i
				for j+1 < len(ts) && ts[j+1].Turn-ts[j].Turn <= 15 && ts[j+1].Entrance != ts[j].Entrance && cheb(ts[j+1].Entrance, ts[j].Landing) <= 15 {
					j++
				}
				if j > i {
					chainN++
					g := r.Dist(ts[i].Entrance) - r.Dist(ts[j].Landing)
					s := fmt.Sprintf("%s %s t%d-%d hops=%d r %.0f->%.0f :", r.ID, id[:8], ts[i].Turn, ts[j].Turn, j-i+1, r.Dist(ts[i].Entrance), r.Dist(ts[j].Landing))
					for k := i; k <= j; k++ {
						s += fmt.Sprintf(" %v>%v@%d", ts[k].Entrance, ts[k].Landing, ts[k].Turn)
					}
					all = append(all, ch{s, g, j - i + 1})
				}
				i = j + 1
			}
		}
	}
	fmt.Println("throws", throwsN)
	fmt.Println("nearest other entrance to landing (known at T):", near)
	fmt.Println("nearest other entrance to landing (known any time in round):", nearEver)
	fmt.Println("BFS landing->entrance over floor seen by T+3:", bfsH)
	fmt.Println("next throw of same mouse from same / other entrance:", ret)
	sort.Ints(retGaps)
	if len(retGaps) > 0 {
		h := map[string]int{}
		for _, g := range retGaps {
			switch {
			case g <= 5:
				h["a5"]++
			case g <= 10:
				h["b6-10"]++
			case g <= 20:
				h["c11-20"]++
			case g <= 50:
				h["d21-50"]++
			default:
				h["e>50"]++
			}
		}
		fmt.Printf("re-throw gap same entrance: n=%d p25=%d median=%d p75=%d hist=%v\n", len(retGaps), retGaps[len(retGaps)/4], retGaps[len(retGaps)/2], retGaps[3*len(retGaps)/4], h)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].gain > all[j].gain })
	fmt.Println("chains (distinct entrances, <=15 turns apart):", chainN)
	gs := []float64{}
	for _, c := range all {
		gs = append(gs, c.gain)
	}
	s := 0.0
	for _, g := range gs {
		s += g
	}
	if len(gs) > 0 {
		fmt.Printf("chain net gain mean %.1f\n", s/float64(len(gs)))
	}
	for i, c := range all {
		if i < 12 {
			fmt.Printf("%.1f %s\n", c.gain, c.s)
		}
	}
	_ = chains
}
