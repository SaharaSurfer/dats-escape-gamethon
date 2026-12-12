// tpprog: per mouse, record-radius progress (new minimum distance to centre)
// attributed to walking or to a throw, by band of the record before the step;
// mouse-turns spent per band; mouse-turns spent on/adjacent to a known
// entrance; teleport entrances discovered per band. Also per-round count of
// known entrances by turn 100/250/500 and distance from squad to nearest known.
package main

import (
	"fmt"
	"math"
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
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	walk := map[string]float64{}
	thr := map[string]float64{}
	turns := map[string]int{}
	onTP := map[string]int{}
	nThrow := map[string]int{}
	newE := map[string]int{}
	fmt.Println("# per round: known entrances by turn 100/250/500/end; median Cheb distance from each live mouse to nearest known entrance at turns 100/250/500")
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 || r.Size != 823 {
			continue
		}
		ix := an.NewIndex(r)
		tps := ix.Teleports()
		thrownAt := map[string]bool{}
		first := map[rec.Cell]int{}
		for _, t := range tps {
			thrownAt[fmt.Sprintf("%d|%s", t.Turn, t.MouseID)] = true
			if _, ok := first[t.Entrance]; !ok {
				first[t.Entrance] = t.Turn
				newE[band(r.Dist(t.Entrance))]++
			}
		}
		best := map[string]float64{}
		for _, fr := range r.Frames {
			nx := ix.ByTurn[fr.TurnNo+1]
			if nx == nil {
				continue
			}
			pos := map[string]rec.Cell{}
			for _, m := range nx.State.Mice {
				pos[m.ID] = m.Position
			}
			for _, m := range fr.State.Mice {
				d := r.Dist(m.Position)
				b, ok := best[m.ID]
				if !ok {
					b = d
					best[m.ID] = d
				}
				bd := band(b)
				turns[bd]++
				if f, ok := first[m.Position]; ok && f <= fr.TurnNo {
					onTP[bd]++
				}
				if thrownAt[fmt.Sprintf("%d|%s", fr.TurnNo, m.ID)] {
					nThrow[bd]++
				}
				p, ok := pos[m.ID]
				if !ok {
					continue
				}
				nd := r.Dist(p)
				if nd < b {
					if thrownAt[fmt.Sprintf("%d|%s", fr.TurnNo, m.ID)] {
						thr[bd] += b - nd
					} else {
						walk[bd] += b - nd
					}
					best[m.ID] = nd
				}
			}
		}
		// knowledge
		cnt := func(T int) int {
			n := 0
			for _, f := range first {
				if f <= T {
					n++
				}
			}
			return n
		}
		md := func(T int) string {
			fr := ix.ByTurn[T]
			if fr == nil {
				return "-"
			}
			var ds []int
			for _, m := range fr.State.Mice {
				bd := 9999
				for c, f := range first {
					if f <= T {
						d := int(math.Max(math.Abs(float64(c[0]-m.Position[0])), math.Abs(float64(c[1]-m.Position[1]))))
						if d < bd {
							bd = d
						}
					}
				}
				ds = append(ds, bd)
			}
			if len(ds) == 0 {
				return "-"
			}
			sort.Ints(ds)
			return fmt.Sprint(ds[len(ds)/2])
		}
		fmt.Printf("K\t%s\t%d\t%d\t%d\t%d\t%s\t%s\t%s\n", r.ID, cnt(100), cnt(250), cnt(500), len(first), md(100), md(250), md(500))
	}
	fmt.Println("# band\tmouseTurns\twalkRecordGain\tthrowRecordGain\twalk/turn\tthrow/turn\tthrows\tturnsOnEntrance\tnewEntrances\tturnsPerNewEntrance")
	bs := []string{}
	for b := range turns {
		bs = append(bs, b)
	}
	sort.Strings(bs)
	for _, b := range bs {
		t := float64(turns[b])
		fmt.Printf("%s\t%d\t%.0f\t%.0f\t%.3f\t%.3f\t%d\t%d\t%d\t%.0f\n", b, turns[b], walk[b], thr[b], walk[b]/t, thr[b]/t, nThrow[b], onTP[b], newE[b], t/math.Max(1, float64(newE[b])))
	}
}
