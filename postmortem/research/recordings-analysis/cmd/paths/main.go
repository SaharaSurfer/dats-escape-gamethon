// paths: did we observe walkable (teleport-free) paths from the outer ring /
// spawn band to the inner ring and the exit?
//
// Two kinds of evidence per round:
//  (1) Terrain: BFS over the union of floor cells the squad ever saw, from
//      the outer ring corridor, to the inner ring corridor and to the exit.
//      Shortest observed path lengths and the number of distinct gates
//      (angle clusters) where observed floor crosses the wall just inside
//      the outer ring and just inside the inner ring.
//  (2) Mice: for each mouse life, did it reach the inner ring / exit, and had
//      it been teleported before that?
//
// go run ./cmd/paths <recordings dir>
package main

import (
	"fmt"
	"math"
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
	fmt.Println("## Per round: observed-floor connectivity from the outer ring corridor (BFS over seen floor, 4-neighbour)")
	fmt.Println("round\tsize\tfloorSeen\toringSeen\tiringSeen\tinnerSeen\texitSeen\toring->iring\tlen\toring->exit\tlen\tspawn->exit\tlen\tgatesOuter\tgatesInner\tgatesInnerConnected\tmiceReachIringOnFoot\tmiceReachIringAfterTP\tfirstFootTurn\tmiceReachExitOnFoot\tmiceReachExitAfterTP\tevacuations\tevacOnFoot")
	totals := map[string]int{}
	var footTurns []int
	var pathLens []int
	for _, r := range rec.Sorted(rounds) {
		ix := an.NewIndex(r)
		floor := map[rec.Cell]bool{}
		for c, s := range ix.Terrain {
			if s.Floor {
				floor[c] = true
			}
		}
		in, out := r.InnerRadius(), r.OuterRadius()
		var oring, iring, inner, exit, spawn []rec.Cell
		for c := range floor {
			d := r.Dist(c)
			switch {
			case d <= 3:
				exit = append(exit, c)
			case math.Abs(d-in) <= 3:
				iring = append(iring, c)
			case math.Abs(d-out) <= 3:
				oring = append(oring, c)
			case d > out+3:
				spawn = append(spawn, c)
			case d < in-3:
				inner = append(inner, c)
			}
		}
		distO := bfs(floor, oring)
		distS := bfs(floor, spawn)
		minTo := func(dist map[rec.Cell]int, targets []rec.Cell) int {
			best := -1
			for _, c := range targets {
				if d, ok := dist[c]; ok && (best < 0 || d < best) {
					best = d
				}
			}
			return best
		}
		oi := minTo(distO, iring)
		oe := minTo(distO, exit)
		se := minTo(distS, exit)
		distI := bfs(floor, iring)
		ie := minTo(distI, exit)
		if ie >= 0 {
			totals["iring->exit"]++
		}
		if len(exit) > 0 {
			totals["roundsExitSeen"]++
		}
		// entries into the inner ring from outside: floor just outside the
		// ring's outer wall (d in [R+3, R+5)) adjacent to ring floor
		entries := 0
		{
			cx, cy := float64(r.Centre()[0]), float64(r.Centre()[1])
			var angles []float64
			for c := range floor {
				d := r.Dist(c)
				if d < in+3 || d >= in+5 {
					continue
				}
				ok := false
				for _, n := range an.Neighbours(c) {
					if floor[n] && r.Dist(n) < in+3 {
						ok = true
					}
				}
				if ok {
					angles = append(angles, math.Atan2(float64(c[1])-cy, float64(c[0])-cx)*180/math.Pi)
				}
			}
			sort.Float64s(angles)
			last := -1e9
			for _, a := range angles {
				if a-last > 2.5 {
					entries++
				}
				last = a
			}
		}
		totals["entriesIntoIring"] += entries
		fmt.Fprintf(os.Stderr, "%s iring->exit=%v len=%d entriesIntoIringFromMid=%d\n", r.ID, ie >= 0, ie, entries)
		if oi >= 0 {
			pathLens = append(pathLens, oi)
		}
		// gates: floor cells just inside a ring's inner wall (d in [R-4.5,R-3)) adjacent to floor with d >= R-3
		gates := func(R float64, dist map[rec.Cell]int, needConn bool) int {
			var angles []float64
			cx, cy := float64(r.Centre()[0]), float64(r.Centre()[1])
			for c := range floor {
				d := r.Dist(c)
				if d < R-5 || d >= R-3 {
					continue
				}
				if needConn {
					if _, ok := dist[c]; !ok {
						continue
					}
				}
				ok := false
				for _, n := range an.Neighbours(c) {
					if floor[n] && r.Dist(n) >= R-3 {
						ok = true
					}
				}
				if ok {
					angles = append(angles, math.Atan2(float64(c[1])-cy, float64(c[0])-cx)*180/math.Pi)
				}
			}
			sort.Float64s(angles)
			n := 0
			last := -1e9
			for _, a := range angles {
				if a-last > 2.5 {
					n++
				}
				last = a
			}
			return n
		}
		gO := gates(out, nil, false)
		gI := gates(in, nil, false)
		gIc := gates(in, distO, true)

		// mouse lives
		type life struct {
			tp              bool
			reachedIring    bool
			iringTurn       int
			iringTP         bool
			reachedExit     bool
			exitTP          bool
			firstTurn       int
			evac            bool
			evacTP          bool
			lastTP          int
			lastTPDist      float64
			minDist         float64
			evacTurn        int
		}
		lives := map[string]*life{}
		tpByTurn := map[int]map[string]bool{}
		for _, t := range ix.Teleports() {
			if tpByTurn[t.Turn] == nil {
				tpByTurn[t.Turn] = map[string]bool{}
			}
			tpByTurn[t.Turn][t.MouseID] = true
		}
		for _, fr := range r.Frames {
			for _, m := range fr.State.Moves {
				if m.Reason == "teleport" {
					if tpByTurn[fr.TurnNo-1] == nil {
						tpByTurn[fr.TurnNo-1] = map[string]bool{}
					}
					tpByTurn[fr.TurnNo-1][m.MouseID] = true
				}
			}
		}
		for _, fr := range r.Frames {
			for _, l := range fr.Logs {
				if l.Has("evacuated from centre") {
					lf := lives[l.MouseID()]
					if lf != nil {
						lf.evac = true
						lf.evacTP = lf.tp
						lf.evacTurn = fr.TurnNo - 1
						fmt.Fprintf(os.Stderr, "EVAC: %s mouse %s appeared %d evacuated turn %d; last teleport turn %d landed at radius %.0f; reached inner ring (r<=%.0f) turn %d\n", r.ID, l.MouseID()[:8], lf.firstTurn, lf.evacTurn, lf.lastTP, lf.lastTPDist, in+3, lf.firstTurn+lf.iringTurn)
					}
				}
			}
			for _, m := range fr.State.Mice {
				lf := lives[m.ID]
				if lf == nil {
					lf = &life{firstTurn: fr.TurnNo}
					lives[m.ID] = lf
				}
				if tpByTurn[fr.TurnNo-1][m.ID] {
					lf.tp = true
					lf.lastTP = fr.TurnNo - 1
					lf.lastTPDist = r.Dist(m.Position)
				}
				if d := r.Dist(m.Position); d < lf.minDist || lf.minDist == 0 {
					lf.minDist = d
				}
				d := r.Dist(m.Position)
				if !lf.reachedIring && d <= in+3 {
					lf.reachedIring = true
					lf.iringTurn = fr.TurnNo - lf.firstTurn
					lf.iringTP = lf.tp
				}
				if !lf.reachedExit && d <= 3 {
					lf.reachedExit = true
					lf.exitTP = lf.tp
				}
			}
		}
		foot, tp, efoot, etp, ev, evfoot := 0, 0, 0, 0, 0, 0
		firstFoot := -1
		for id, lf := range lives {
			if lf.reachedIring {
				if lf.iringTP {
					tp++
				} else {
					foot++
					fmt.Fprintf(os.Stderr, "ON FOOT: %s mouse %s appeared turn %d reached inner ring after %d turns\n", r.ID, id, lf.firstTurn, lf.iringTurn)
					footTurns = append(footTurns, lf.iringTurn)
					if firstFoot < 0 || lf.iringTurn < firstFoot {
						firstFoot = lf.iringTurn
					}
				}
			}
			if lf.reachedExit {
				if lf.exitTP {
					etp++
				} else {
					efoot++
				}
			}
			if lf.evac {
				ev++
				if !lf.evacTP {
					evfoot++
				}
			}
		}
		totals["rounds"]++
		if oi >= 0 {
			totals["oring->iring"]++
		}
		if oe >= 0 {
			totals["oring->exit"]++
		}
		if foot > 0 {
			totals["roundsFootIring"]++
		}
		if efoot > 0 {
			totals["roundsFootExit"]++
		}
		totals["gatesInner"] += gI
		totals["gatesInnerConnected"] += gIc
		totals["gatesOuter"] += gO
		totals["miceFoot"] += foot
		totals["miceTP"] += tp
		totals["evac"] += ev
		totals["evacFoot"] += evfoot
		fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\t%v\t%d\t%v\t%d\t%v\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n",
			r.ID, r.Size, len(floor), len(oring), len(iring), len(inner), len(exit), oi >= 0, oi, oe >= 0, oe, se >= 0, se, gO, gI, gIc, foot, tp, firstFoot, efoot, etp, ev, evfoot)
	}
	fmt.Println()
	fmt.Println("## Totals")
	ks := make([]string, 0, len(totals))
	for k := range totals {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Printf("%s\t%d\n", k, totals[k])
	}
	sort.Ints(footTurns)
	if len(footTurns) > 0 {
		fmt.Printf("mice reaching inner ring on foot: n=%d, turns since appearance min=%d median=%d max=%d\n", len(footTurns), footTurns[0], footTurns[len(footTurns)/2], footTurns[len(footTurns)-1])
	}
	sort.Ints(pathLens)
	if len(pathLens) > 0 {
		fmt.Printf("observed shortest floor path outer ring -> inner ring: n=%d min=%d median=%d max=%d (radial gap is ~194 cells on 823 maps)\n", len(pathLens), pathLens[0], pathLens[len(pathLens)/2], pathLens[len(pathLens)-1])
	}
}

func bfs(floor map[rec.Cell]bool, src []rec.Cell) map[rec.Cell]int {
	dist := map[rec.Cell]int{}
	q := make([]rec.Cell, 0, len(src))
	for _, c := range src {
		dist[c] = 0
		q = append(q, c)
	}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, n := range an.Neighbours(c) {
			if floor[n] {
				if _, ok := dist[n]; !ok {
					dist[n] = dist[c] + 1
					q = append(q, n)
				}
			}
		}
	}
	return dist
}
