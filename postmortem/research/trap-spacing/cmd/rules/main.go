// rules (Q5): evidence and coverage for planner rules that mark cells safe
// from hatches, using only knowledge available at the time of each entry
// (hatches / teleports that fired under us on an earlier turn, ball lanes
// first sighted on an earlier turn, loot last seen on the cell).
//
// go run ./cmd/rules <cache.gob>
package main

import (
	"fmt"
	"os"
	"sort"

	"ra/an"
	"ra/td"
)

type Cell = td.Cell

type cnt struct{ n, h, t int }

func (c *cnt) add(e td.Entry) {
	c.n++
	if e.Hatch {
		c.h++
	}
	if e.TP {
		c.t++
	}
}

func main() {
	rs := td.Load(os.Args[1])
	names := []string{
		"S1 within Chebyshev 2 of a known hatch or teleport",
		"S2a on/within 2 of a known lane, both ends observed",
		"S2b on/within 2 of a known lane, one end observed",
		"S2c on/within 2 of a known lane, no end observed",
		"S2 on/within 2 of a known lane, at least one end observed",
		"S3 coin or cheese last seen on the cell",
		"SAFE = S1 or S2 or S3",
		"SAFE+ = SAFE or S2c",
		"D3 at Chebyshev exactly 3 from a known trap (hatch/teleport/lane), not SAFE+",
		"rest (not SAFE+, not D3)",
	}
	tot := make([]cnt, len(names))
	var all cnt
	var perRound [][]float64 // share of entries SAFE, SAFE+
	fmt.Println("## per round: eligible first entries, share SAFE / SAFE+, seen floor cells (eligible) marked safe by S1/S2 at the end of the round")
	fmt.Println("round\tentries\tsafe%\tsafe+%\tfloor_seen\tfloor_S1\tfloor_S2")
	for _, r := range rs {
		type lk struct {
			c     Cell
			first int
			ends  int
		}
		var lanes []lk
		for _, l := range r.Lanes {
			for _, c := range l.Cells() {
				lanes = append(lanes, lk{c, l.First, l.Ends})
			}
		}
		var rc [2]int
		rn := 0
		for _, e := range r.Entries {
			if !r.Eligible(e.Cell) {
				continue
			}
			rn++
			all.add(e)
			s1 := false
			for _, ks := range [][]td.Known{r.Hatches, r.TPs} {
				for _, k := range ks {
					if k.Turn < e.Turn && k.Cell != e.Cell && td.Cheb(k.Cell, e.Cell) <= 2 {
						s1 = true
					}
				}
			}
			var s2 [3]bool // by ends 2,1,0
			minLane := 99
			for _, l := range lanes {
				if l.first >= e.Turn {
					continue
				}
				d := td.Cheb(l.c, e.Cell)
				if d < minLane {
					minLane = d
				}
				if d <= 2 {
					s2[2-l.ends] = true
				}
			}
			minTrap := minLane
			for _, ks := range [][]td.Known{r.Hatches, r.TPs} {
				for _, k := range ks {
					if k.Turn < e.Turn && k.Cell != e.Cell {
						if d := td.Cheb(k.Cell, e.Cell); d < minTrap {
							minTrap = d
						}
					}
				}
			}
			s2any := s2[0] || s2[1]
			s3 := e.Loot == uint8(an.Coin) || e.Loot == uint8(an.Cheese)
			safe := s1 || s2any || s3
			safePlus := safe || s2[2]
			flags := []bool{s1, s2[0], s2[1], s2[2], s2any, s3, safe, safePlus, !safePlus && minTrap == 3, !safePlus && minTrap != 3}
			for i, f := range flags {
				if f {
					tot[i].add(e)
				}
			}
			if safe {
				rc[0]++
			}
			if safePlus {
				rc[1]++
			}
		}
		// end-of-round floor coverage
		fs, f1, f2 := 0, 0, 0
		near := func(c Cell, cs []Cell) bool {
			for _, k := range cs {
				if td.Cheb(c, k) <= 2 {
					return true
				}
			}
			return false
		}
		var trapCells, laneCells []Cell
		isTrap := map[Cell]bool{}
		for _, k := range append(append([]td.Known{}, r.Hatches...), r.TPs...) {
			trapCells = append(trapCells, k.Cell)
			isTrap[k.Cell] = true
		}
		for _, l := range lanes {
			if l.ends >= 1 {
				laneCells = append(laneCells, l.c)
			}
		}
		// candidate cells: around traps and lanes only
		cand := map[Cell]bool{}
		for _, c := range append(append([]Cell{}, trapCells...), laneCells...) {
			for dx := -2; dx <= 2; dx++ {
				for dy := -2; dy <= 2; dy++ {
					cand[Cell{c[0] + dx, c[1] + dy}] = true
				}
			}
		}
		for i, l := range r.Terrain {
			c := Cell{i % r.Size, i / r.Size}
			if l == td.Floor && r.Eligible(c) {
				fs++
			}
		}
		for c := range cand {
			if r.At(c) != td.Floor || !r.Eligible(c) || isTrap[c] {
				continue
			}
			if near(c, trapCells) {
				f1++
			}
			if near(c, laneCells) {
				f2++
			}
		}
		fmt.Printf("%s\t%d\t%.1f\t%.1f\t%d\t%d\t%d\n", r.ID, rn, td.Pct(rc[0], rn), td.Pct(rc[1], rn), fs, f1, f2)
		perRound = append(perRound, []float64{td.Pct(rc[0], rn), td.Pct(rc[1], rn)})
	}
	fmt.Println()
	med := func(i int) float64 {
		var v []float64
		for _, p := range perRound {
			v = append(v, p[i])
		}
		sort.Float64s(v)
		return v[len(v)/2]
	}
	fmt.Printf("median per round: SAFE %.1f%% of first entries, SAFE+ %.1f%%\n\n", med(0), med(1))
	fmt.Printf("## rules over all %d eligible first entries (%d hatches, %.2f%%)\n", all.n, all.h, td.Pct(all.h, all.n))
	fmt.Println("rule\tfirst_entries\tshare%\thatches\trate%\tlower95%\tupper95%\tteleports\ttp_rate%\ttp_upper95%")
	for i, n := range names {
		c := tot[i]
		fmt.Printf("%s\t%d\t%.1f\t%d\t%.3f\t%.3f\t%.3f\t%d\t%.3f\t%.3f\n", n, c.n, td.Pct(c.n, all.n), c.h, td.Pct(c.h, c.n),
			100*td.Lower95(c.h, c.n), 100*td.Upper95(c.h, c.n), c.t, td.Pct(c.t, c.n), 100*td.Upper95(c.t, c.n))
	}
}
