// tpwalk: for every executed walk that entered a teleport entrance cell
// (entrances = cells that threw one of our mice in the round), was the mouse
// thrown there, by time since that entrance last fired (our throws only).
package main

import (
	"fmt"
	"os"
	"sort"

	"ra/an"
	"ra/rec"
)

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	type k struct {
		since string
		res   string
	}
	tab := map[k]int{}
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		ix := an.NewIndex(r)
		tps := ix.Teleports()
		fires := map[rec.Cell][]int{}
		thrownAt := map[string]rec.Cell{}
		for _, t := range tps {
			fires[t.Entrance] = append(fires[t.Entrance], t.Turn)
			thrownAt[fmt.Sprintf("%d|%s", t.Turn, t.MouseID)] = t.Entrance
		}
		for c := range fires {
			sort.Ints(fires[c])
		}
		for _, tr := range ix.Traversals() {
			// cells entered: need full path to know cells passed; use command path
			fr := ix.ByTurn[tr.Turn]
			var path []rec.Cell
			for _, c := range fr.Command.Mice {
				if c.ID == tr.MouseID {
					path = c.Path
				}
			}
			if tr.Result == nil {
				continue
			}
			n := tr.Result.Steps
			if n > len(path) {
				n = len(path)
			}
			for i := 0; i < n; i++ {
				c := path[i]
				fs, ok := fires[c]
				if !ok {
					continue
				}
				lf := -1
				for _, f := range fs {
					if f < tr.Turn || (f == tr.Turn && !(thrownAt[fmt.Sprintf("%d|%s", tr.Turn, tr.MouseID)] == c)) {
						lf = f
					}
				}
				s := "never"
				if lf >= 0 {
					d := tr.Turn - lf
					switch {
					case d < 5 && d >= 0:
						s = fmt.Sprintf("%d", d)
					default:
						s = ">=5"
					}
				}
				e, thrown := thrownAt[fmt.Sprintf("%d|%s", tr.Turn, tr.MouseID)]
				res := "passed"
				if thrown && e == c {
					res = "thrown"
				} else if i == n-1 {
					res = "stoppedOn:" + tr.Reason
				}
				if s == ">=5" && res != "thrown" && os.Getenv("V") != "" {
					fmt.Println("EX", r.ID, tr.Turn, tr.MouseID[:8], c, res, i, n, len(path))
				}
				tab[k{s, res}]++
				if res == "thrown" {
					break
				}
			}
		}
	}
	keys := make([]k, 0)
	for x := range tab {
		keys = append(keys, x)
	}
	sort.Slice(keys, func(i, j int) bool { return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j]) })
	for _, x := range keys {
		fmt.Println(x.since, x.res, tab[x])
	}
}
