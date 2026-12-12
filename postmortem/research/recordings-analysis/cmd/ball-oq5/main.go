// ball-oq5: what lies beyond turnarounds that are not at a known wall.
// usage: ball-oq5 <recordings dir> <out/tracks/ends.tsv>
package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"ra/bl"
	"ra/rec"
)

type Cell = rec.Cell

func parseCell(s string) Cell {
	s = strings.Trim(s, "[]")
	p := strings.Fields(s)
	x, _ := strconv.Atoi(p[0])
	y, _ := strconv.Atoi(p[1])
	return Cell{x, y}
}

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	f, _ := os.Open(os.Args[2])
	sc := bufio.NewScanner(f)
	sc.Scan()
	type key struct {
		round  string
		beyond Cell
		end    int
	}
	seen := map[key]bool{}
	class := map[string]int{}
	classAll := map[string]int{}
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if p[7] == "wall" {
			continue
		}
		r := rounds[p[0]]
		beyond := parseCell(p[6])
		turn, _ := strconv.Atoi(p[1])
		axis, _ := strconv.Atoi(p[2])
		sign, _ := strconv.Atoi(p[5])
		k := key{p[0], beyond, sign}
		dup := seen[k]
		seen[k] = true
		ix := bl.NewIndex(r) // fine: few cases
		hatch, tele, teleOut, stood := 0, 0, 0, 0
		for _, l := range r.Logs {
			cs := l.Cells()
			if len(cs) == 0 {
				continue
			}
			if (l.Has("fell into a hatch") || l.Has("absorbing hatch")) && cs[0] == beyond {
				hatch++
			}
			if l.Has("teleported") && cs[0] == beyond {
				tele++
			}
			if l.Has("teleported") && len(cs) > 1 && cs[1] == beyond {
				teleOut++
			}
		}
		for _, fr := range r.Frames {
			for _, m := range fr.State.Mice {
				if m.Position == beyond {
					stood++
				}
			}
		}
		// the next cell after beyond along the axis
		b2 := beyond
		b2[axis] += sign
		b2c := "unseen"
		if ix.Walls[b2] {
			b2c = "wall"
		} else if _, ok := ix.CellFirst[b2]; ok {
			b2c = "floor"
		}
		// is beyond a cell perpendicular-side open (junction)?
		side := 0
		for _, d := range []int{-1, 1} {
			q := beyond
			q[1-axis] += d
			if _, ok := ix.CellFirst[q]; ok && !ix.Walls[q] {
				side++
			}
		}
		vis := "beyond not visible at t/t+1"
		for _, tt := range []int{turn, turn + 1} {
			for _, c := range ix.ByTurn[tt].State.Cells {
				if c == beyond {
					vis = "beyond visible at t or t+1"
				}
			}
		}
		lbl := fmt.Sprintf("%s hatch=%v teleIn=%v", p[7], hatch > 0, tele > 0)
		classAll[lbl]++
		if !dup {
			class[lbl]++
			fmt.Printf("%s t%d axis%d end=%s beyond=%v(%s,%s) next=%v(%s) sideOpen=%d hatchLogs=%d teleIn=%d teleOut=%d ownStoodFrames=%d short=%s occ=%s\n",
				p[0], turn, axis, p[4], beyond, p[7], vis, b2, b2c, side, hatch, tele, teleOut, stood, p[9], p[10])
		}
	}
	fmt.Println("== distinct (round, beyond cell, side) ==")
	var ks []string
	for k := range class {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Printf("  %-45s distinct %d, events %d\n", k, class[k], classAll[k])
	}
}
