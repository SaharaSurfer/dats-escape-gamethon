// near (Q2): hatch rate on first entries by distance from the nearest known
// trap.
//
// Denominator: first entries of eligible cells (mid / inner ring / inner) by
// our mice. Numerator: a hatch fired under the mouse on that cell that turn
// (teleport throws are counted in a separate column).
//
// Variant A ("known before"): only traps that had fired under us on an
// earlier decision turn (ball lanes: first sighted on an earlier turn).
// Variant B ("whole round"): every trap known by the end of the round, except
// the entered cell itself.
//
// go run ./cmd/near <cache.gob>
package main

import (
	"fmt"
	"os"

	"ra/td"
)

type Cell = td.Cell

const maxD = 12

type cnt struct{ n, h, t int }
type table [maxD + 2]cnt // index maxD+1 = none within maxD

func (tb *table) add(d int, e td.Entry) {
	if d > maxD {
		d = maxD + 1
	}
	tb[d].n++
	if e.Hatch {
		tb[d].h++
	}
	if e.TP {
		tb[d].t++
	}
}

func main() {
	rs := td.Load(os.Args[1])
	srcs := []string{"hatch", "teleport", "lane", "any trap"}
	type key struct {
		src, metric string
		variant     byte
	}
	tabs := map[key]*table{}
	get := func(k key) *table {
		if tabs[k] == nil {
			tabs[k] = &table{}
		}
		return tabs[k]
	}
	var base cnt
	for _, r := range rs {
		var laneCells []td.Known
		for _, l := range r.Lanes {
			for _, c := range l.Cells() {
				laneCells = append(laneCells, td.Known{Cell: c, Turn: l.First})
			}
		}
		sets := map[string][]td.Known{"hatch": r.Hatches, "teleport": r.TPs, "lane": laneCells}
		for _, e := range r.Entries {
			if !r.Eligible(e.Cell) {
				continue
			}
			base.n++
			if e.Hatch {
				base.h++
			}
			if e.TP {
				base.t++
			}
			for _, m := range td.Metrics {
				if m.Name != "cheb" && m.Name != "manh" && m.Name != "eucl" {
					continue
				}
				for _, v := range []byte{'A', 'B'} {
					anyD := 1 << 30
					for _, s := range srcs[:3] {
						best := 1 << 30
						for _, k := range sets[s] {
							if k.Cell == e.Cell && s != "lane" {
								continue
							}
							if v == 'A' && k.Turn >= e.Turn {
								continue
							}
							if d := m.F(e.Cell, k.Cell); d < best {
								best = d
							}
						}
						if best < anyD {
							anyD = best
						}
						get(key{s, m.Name, v}).add(best, e)
					}
					get(key{"any trap", m.Name, v}).add(anyD, e)
				}
			}
		}
	}
	fmt.Printf("base: %d first entries of eligible cells, %d hatches (%.2f%%), %d teleport throws (%.2f%%)\n\n",
		base.n, base.h, td.Pct(base.h, base.n), base.t, td.Pct(base.t, base.n))
	for _, v := range []byte{'A', 'B'} {
		for _, s := range srcs {
			for _, m := range []string{"cheb", "manh", "eucl"} {
				tb := tabs[key{s, m, v}]
				name := "known before the entry"
				if v == 'B' {
					name = "known at any time in the round"
				}
				fmt.Printf("## variant %c: distance (%s) to nearest %s %s\n", v, m, s, name)
				fmt.Println("d\tfirst_entries\thatches\trate%\tlower95%\tupper95%\tteleports\ttp_rate%")
				for d := 0; d <= maxD+1; d++ {
					c := tb[d]
					if c.n == 0 {
						continue
					}
					lab := fmt.Sprint(d)
					if d == maxD+1 {
						lab = fmt.Sprintf(">%d/none", maxD)
					}
					fmt.Printf("%s\t%d\t%d\t%.2f\t%.2f\t%.2f\t%d\t%.2f\n", lab, c.n, c.h, td.Pct(c.h, c.n),
						100*td.Lower95(c.h, c.n), 100*td.Upper95(c.h, c.n), c.t, td.Pct(c.t, c.n))
				}
				fmt.Println()
			}
		}
	}
}
