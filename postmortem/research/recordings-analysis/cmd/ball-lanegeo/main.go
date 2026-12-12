// ball-lanegeo: geometry of lanes whose both ends were observed (from
// out/tracks/lanes.tsv): side openings inside the lane and beyond each end,
// and per-round lane counts / zones / orientation for all lanes.
// usage: ball-lanegeo <recordings dir> <out/tracks/lanes.tsv>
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

func atoi(s string) int { v, _ := strconv.Atoi(s); return v }

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	idx := map[string]*bl.Index{}
	f, _ := os.Open(os.Args[2])
	sc := bufio.NewScanner(f)
	sc.Scan()
	interiorJ, interiorN := 0, 0
	interiorUnseenSide := 0
	beyond := map[string]int{}
	perRound := map[string]map[string]int{}
	zoneAll := map[string]int{}
	axisAll := map[int]int{}
	sightsHist := map[string]int{}
	lenByZone := map[string][]int{}
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		r := rounds[p[0]]
		ix := idx[p[0]]
		if ix == nil {
			ix = bl.NewIndex(r)
			idx[p[0]] = ix
		}
		axis, fixed := atoi(p[1]), atoi(p[2])
		lo, hi := atoi(p[8]), atoi(p[9])
		ns := atoi(p[13])
		if perRound[p[0]] == nil {
			perRound[p[0]] = map[string]int{}
		}
		zone := p[12]
		// zone of first sighting for lanes without both ends: recompute
		perRound[p[0]]["lanes"]++
		zoneAll[zone]++
		axisAll[axis]++
		switch {
		case ns == 1:
			sightsHist["1"]++
		case ns < 5:
			sightsHist["2-4"]++
		case ns < 20:
			sightsHist["5-19"]++
		default:
			sightsHist["20+"]++
		}
		if lo < 0 || hi < 0 {
			continue
		}
		lenByZone[zone] = append(lenByZone[zone], hi-lo)
		mk := func(v int) Cell {
			c := Cell{}
			c[axis] = v
			c[1-axis] = fixed
			return c
		}
		open := func(c Cell) bool {
			if ix.Walls[c] {
				return false
			}
			_, ok := ix.CellFirst[c]
			return ok
		}
		known := func(c Cell) bool {
			if ix.Walls[c] {
				return true
			}
			_, ok := ix.CellFirst[c]
			return ok
		}
		for v := lo; v <= hi; v++ {
			c := mk(v)
			sides := 0
			unk := false
			for _, d := range []int{-1, 1} {
				q := c
				q[1-axis] += d
				if open(q) {
					sides++
				}
				if !known(q) {
					unk = true
				}
			}
			if v > lo && v < hi {
				interiorN++
				if sides > 0 {
					interiorJ++
				}
				if unk {
					interiorUnseenSide++
				}
			}
		}
		for _, e := range []struct{ end, s int }{{lo, -1}, {hi, 1}} {
			b := mk(e.end + e.s)
			cls := "unseen"
			if !ix.In(b) {
				cls = "offmap"
			} else if ix.Walls[b] {
				cls = "wall"
			} else if open(b) {
				sides := 0
				for _, d := range []int{-1, 1} {
					q := b
					q[1-axis] += d
					if open(q) {
						sides++
					}
				}
				cls = fmt.Sprintf("floor, %d side openings", sides)
			}
			beyond[cls]++
		}
	}
	fmt.Printf("lanes (wall segments with >=1 sighting): %d; by axis (0=row,1=col): %v\n", sum(perRound), axisAll)
	fmt.Printf("lanes by zone (lane midpoint if both ends known, else first sighting): %v\n", zoneAll)
	fmt.Printf("lanes by number of sightings: %v\n", sightsHist)
	fmt.Printf("interior cells of fully known lanes: %d, with a seen open side cell: %d, with an unknown side cell: %d\n", interiorN, interiorJ, interiorUnseenSide)
	fmt.Println("cell beyond each end of fully known lanes:")
	var ks []string
	for k := range beyond {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Printf("  %-30s %d\n", k, beyond[k])
	}
	for z, ls := range lenByZone {
		sort.Ints(ls)
		fmt.Printf("lane length (hi-lo) zone %s: n=%d median %d min %d max %d\n", z, len(ls), ls[len(ls)/2], ls[0], ls[len(ls)-1])
	}
	var rs []string
	for r := range perRound {
		rs = append(rs, r)
	}
	sort.Strings(rs)
	fmt.Print("lanes per round:")
	for _, r := range rs {
		fmt.Printf(" %s:%d", r[:5], perRound[r]["lanes"])
	}
	fmt.Println()
}

func sum(m map[string]map[string]int) int {
	n := 0
	for _, v := range m {
		n += v["lanes"]
	}
	return n
}
