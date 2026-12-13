// lanes (Q4): do hatches or teleports sit on or beside ball lanes?
//
// Lane cells = Lo..Hi of every tracked lane (reflection ends where observed,
// else the wall-bounded segment; bl.Lane.Oracle). For each Chebyshev distance
// d from the nearest lane cell (whole round): our first entries of eligible
// cells and the hatches / teleports that fired on them. Then every known trap
// within distance 2 of a lane, with the lane, for checking by hand.
//
// go run ./cmd/lanes <cache.gob>
package main

import (
	"fmt"
	"os"

	"ra/td"
)

type Cell = td.Cell

func main() {
	rs := td.Load(os.Args[1])
	type cnt struct{ n, h, t int }
	var all, both [8]cnt // d 0..6, 7 = >6
	type ex struct {
		round string
		kind  string
		cell  Cell
		turn  int
		d     int
		lane  td.Lane
	}
	var exs []ex
	for _, r := range rs {
		laneOf := map[Cell][]int{}
		for i, l := range r.Lanes {
			for _, c := range l.Cells() {
				laneOf[c] = append(laneOf[c], i)
			}
		}
		// nearest lane distance (<=6) and lane index, optionally only lanes with both ends observed
		near := func(c Cell, needBoth bool) (int, int) {
			for d := 0; d <= 6; d++ {
				for dx := -d; dx <= d; dx++ {
					for dy := -d; dy <= d; dy++ {
						if td.Abs(dx) != d && td.Abs(dy) != d {
							continue
						}
						for _, li := range laneOf[Cell{c[0] + dx, c[1] + dy}] {
							if !needBoth || r.Lanes[li].Ends == 2 {
								return d, li
							}
						}
					}
				}
			}
			return 7, -1
		}
		for _, e := range r.Entries {
			if !r.Eligible(e.Cell) {
				continue
			}
			for v, arr := range []*[8]cnt{&all, &both} {
				d, _ := near(e.Cell, v == 1)
				arr[d].n++
				if e.Hatch {
					arr[d].h++
				}
				if e.TP {
					arr[d].t++
				}
			}
		}
		for _, k := range r.Hatches {
			if d, li := near(k.Cell, false); d <= 2 {
				exs = append(exs, ex{r.ID, "hatch", k.Cell, k.Turn, d, r.Lanes[li]})
			}
		}
		for _, k := range r.TPs {
			if d, li := near(k.Cell, false); d <= 2 {
				exs = append(exs, ex{r.ID, "teleport", k.Cell, k.Turn, d, r.Lanes[li]})
			}
		}
	}
	for v, arr := range []*[8]cnt{&all, &both} {
		if v == 0 {
			fmt.Println("## first entries by Chebyshev distance to the nearest lane cell (all tracked lanes)")
		} else {
			fmt.Println("## same, lanes with both reflection ends observed only")
		}
		fmt.Println("d\tfirst_entries\thatches\trate%\tupper95%\tteleports\trate%")
		for d, c := range arr {
			lab := fmt.Sprint(d)
			if d == 7 {
				lab = ">6"
			}
			fmt.Printf("%s\t%d\t%d\t%.2f\t%.2f\t%d\t%.2f\n", lab, c.n, c.h, td.Pct(c.h, c.n), 100*td.Upper95(c.h, c.n), c.t, td.Pct(c.t, c.n))
		}
		fmt.Println()
	}
	laneLane(rs)
	fmt.Println("## known traps within Chebyshev 2 of a lane cell")
	fmt.Println("round\tkind\tcell\tturn\td\tlane(axis fixed lo..hi)\texact\tends_observed\tfirst_sighting")
	for _, e := range exs {
		fmt.Printf("%s\t%s\t[%d,%d]\t%d\t%d\t%d %d %d..%d\t%v\t%d\t%d\n", e.round, e.kind, e.cell[0], e.cell[1], e.turn, e.d,
			e.lane.Axis, e.lane.Fixed, e.lane.Lo, e.lane.Hi, e.lane.Exact, e.lane.Ends, e.lane.First)
	}
}

// laneLane prints the minimum Chebyshev distance between the cells of two
// different lanes of the same round (lanes with both ends observed, and all).
func laneLane(rs []*td.Round) {
	for _, both := range []bool{true, false} {
		var h [8]int
		var close []string
		for _, r := range rs {
			var ls []td.Lane
			for _, l := range r.Lanes {
				if !both || l.Ends == 2 {
					ls = append(ls, l)
				}
			}
			for i := range ls {
				ci := ls[i].Cells()
				for j := i + 1; j < len(ls); j++ {
					best := 99
					for _, a := range ci {
						for _, b := range ls[j].Cells() {
							if d := td.Cheb(a, b); d < best {
								best = d
							}
						}
					}
					if best > 7 {
						best = 7
					}
					h[best]++
					if best <= 2 && len(close) < 12 {
						close = append(close, fmt.Sprintf("%s %d %d %d..%d / %d %d %d..%d d=%d", r.ID,
							ls[i].Axis, ls[i].Fixed, ls[i].Lo, ls[i].Hi, ls[j].Axis, ls[j].Fixed, ls[j].Lo, ls[j].Hi, best))
					}
				}
			}
		}
		fmt.Printf("## lane-to-lane minimum Chebyshev distance (pairs of lanes in a round; both ends observed only: %v)\n", both)
		fmt.Println("d\tpairs")
		for d, n := range h {
			lab := fmt.Sprint(d)
			if d == 7 {
				lab = ">6"
			}
			fmt.Printf("%s\t%d\n", lab, n)
		}
		for _, s := range close {
			fmt.Println("  close:", s)
		}
		fmt.Println()
	}
}
