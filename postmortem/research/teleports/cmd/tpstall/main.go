// tpstall: per mouse, stretches of >=40 turns with no new record (min distance
// to centre). For each stretch that ended with a new record: length, band, and
// whether the mouse was thrown during the last 30 turns of the stretch (or on
// the breaking turn). Also stretches still open at death/round end.
package main

import (
	"fmt"
	"os"
	"sort"

	"ra/an"
	"ra/rec"
)

func band(r float64) string {
	switch {
	case r > 300:
		return "1 r>300"
	case r > 205:
		return "2 205-300"
	case r > 100:
		return "3 100-205"
	case r > 30:
		return "4 30-100"
	}
	return "5 <=30"
}

func main() {
	rounds, _ := rec.LoadAll(os.Args[1], nil)
	type st struct {
		n, thrown, open int
		lens            []int
		tl              []int
	}
	res := map[string]*st{}
	get := func(b string) *st {
		if res[b] == nil {
			res[b] = &st{}
		}
		return res[b]
	}
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 || r.Size != 823 {
			continue
		}
		ix := an.NewIndex(r)
		thr := map[string][]int{}
		for _, t := range ix.Teleports() {
			thr[t.MouseID] = append(thr[t.MouseID], t.Turn)
		}
		best := map[string]float64{}
		since := map[string]int{}
		last := map[string]int{}
		for _, fr := range r.Frames {
			for _, m := range fr.State.Mice {
				d := r.Dist(m.Position)
				last[m.ID] = fr.TurnNo
				b, ok := best[m.ID]
				if !ok {
					best[m.ID], since[m.ID] = d, fr.TurnNo
					continue
				}
				if d < b-0.5 {
					gap := fr.TurnNo - since[m.ID]
					if gap >= 40 {
						s := get(band(b))
						s.n++
						s.lens = append(s.lens, gap)
						for _, tt := range thr[m.ID] {
							if tt >= fr.TurnNo-31 && tt < fr.TurnNo {
								s.thrown++
								if os.Getenv("V") != "" {
									fmt.Println("BREAK", r.ID, m.ID[:8], "turn", fr.TurnNo, "gap", gap, "r", int(b), "->", int(d))
								}
								break
							}
						}
					}
					best[m.ID], since[m.ID] = d, fr.TurnNo
				}
			}
		}
		for id, s0 := range since {
			gap := last[id] - s0
			if gap >= 40 {
				s := get(band(best[id]))
				s.open++
				s.tl = append(s.tl, gap)
			}
		}
	}
	bs := []string{}
	for b := range res {
		bs = append(bs, b)
	}
	sort.Strings(bs)
	fmt.Println("band\tstallsBroken\tmedianLen\tbrokenWithThrowInLast30\tstallsNeverBroken(medianLen)")
	for _, b := range bs {
		s := res[b]
		sort.Ints(s.lens)
		sort.Ints(s.tl)
		ml, mt := 0, 0
		if len(s.lens) > 0 {
			ml = s.lens[len(s.lens)/2]
		}
		if len(s.tl) > 0 {
			mt = s.tl[len(s.tl)/2]
		}
		fmt.Printf("%s\t%d\t%d\t%d (%.0f%%)\t%d (%d)\n", b, s.n, ml, s.thrown, 100*float64(s.thrown)/float64(max(1, s.n)), s.open, mt)
	}
}
