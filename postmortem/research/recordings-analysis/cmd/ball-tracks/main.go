// ball-tracks: ball kinematics, lane ends, determinism and lane geography.
// usage: ball-tracks <recordings dir> <out dir>
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ra/bl"
	"ra/rec"
)

type Cell = rec.Cell

func at(c Cell, axis, v int) Cell { c[axis] = v; return c }

type laneKey struct {
	Round string
	Line  bl.Line
	SegLo int
}

type lane struct {
	key          laneKey
	segLo, segHi int
	cLo, cHi     bool
	ends         map[int]map[int]int // sign -> end coord -> count
	sights       []bl.Sight
	maxSimul     int
}

func main() {
	dir, out := os.Args[1], os.Args[2]
	os.MkdirAll(out, 0o755)
	rounds, err := rec.LoadAll(dir, nil)
	if err != nil {
		panic(err)
	}
	trans, _ := os.Create(filepath.Join(out, "transitions.tsv"))
	fmt.Fprintln(trans, "round\tturn\taxis\tfixed\tfrom\tsign\tto\tsign2\tdelta\tkind\tcands")
	endsF, _ := os.Create(filepath.Join(out, "ends.tsv"))
	fmt.Fprintln(endsF, "round\tturn\taxis\tfixed\tend\tsign\tbeyond\tbeyondClass\tsegBound\tshort\toccupied")
	lanesF, _ := os.Create(filepath.Join(out, "lanes.tsv"))
	fmt.Fprintln(lanesF, "round\taxis\tfixed\tsegLo\tsegHi\tsegClosed\tloEnds\thiEnds\tlo\thi\tlen\tperiod\tzone\tsights\tfirst\tlast\tpredOK\tpredBad\tmaxSimul\tfixedMod4\tloMod4\thiMod4")

	kind := map[string]int{}
	deltaSame := map[string]map[int]int{"911": {}, "823": {}}
	parity := map[string]int{}
	endClass := map[string]int{}
	shortHist := map[int]int{}
	var shortExamples []string
	visIn, visOut := 0, 0
	totalSights := 0
	var allLanes []*lane
	predOK, predBad, predLanes := 0, 0, 0
	predWallOK, predWallBad := 0, 0
	var badExamples []string

	for _, r := range rec.Sorted(rounds) {
		ix := bl.NewIndex(r)
		sz := fmt.Sprint(r.Size)
		c := r.Centre()
		// visibility of sightings
		for _, fr := range r.Frames {
			vis := map[Cell]bool{}
			for _, cc := range fr.State.Cells {
				vis[cc] = true
			}
			for _, s := range ix.SightsTurn[fr.TurnNo] {
				totalSights++
				if vis[s.Pos] {
					visIn++
				} else {
					visOut++
				}
			}
		}
		lanes := map[laneKey]*lane{}
		getLane := func(p Cell, axis int) *lane {
			lo, hi, clo, chi := ix.Segment(p, axis, -1, 2000)
			k := laneKey{r.ID, bl.LineOf(p, axis), lo}
			l := lanes[k]
			if l == nil {
				l = &lane{key: k, segLo: lo, segHi: hi, cLo: clo, cHi: chi, ends: map[int]map[int]int{-1: {}, 1: {}}}
				lanes[k] = l
			}
			return l
		}
		for _, fr := range r.Frames {
			perLane := map[*lane]int{}
			for _, s := range ix.SightsTurn[fr.TurnNo] {
				l := getLane(s.Pos, s.Axis)
				l.sights = append(l.sights, s)
				perLane[l]++
			}
			for l, n := range perLane {
				if n > l.maxSimul {
					l.maxSimul = n
				}
			}
		}
		// transitions
		for _, fr := range r.Frames {
			t := fr.TurnNo
			if _, ok := ix.ByTurn[t+1]; !ok {
				continue
			}
			for _, s := range ix.SightsTurn[t] {
				var cands []bl.Sight
				for _, q := range ix.SightsTurn[t+1] {
					if q.Axis == s.Axis && q.Pos[1-s.Axis] == s.Pos[1-s.Axis] {
						// same wall segment
						l1 := getLane(s.Pos, s.Axis)
						l2 := getLane(q.Pos, q.Axis)
						if l1 == l2 {
							cands = append(cands, q)
						}
					}
				}
				if len(cands) == 0 {
					kind["unmatched (not visible next frame)"]++
					continue
				}
				best, bestKind, bestDelta := cands[0], "", 0
				rank := 99
				for _, q := range cands {
					d := s.Sign * (q.Pos[s.Axis] - s.Pos[s.Axis])
					k, rk := "", 0
					switch {
					case q.Sign == s.Sign && d == bl.Speed:
						k, rk = "straight6", 0
					case q.Sign != s.Sign && d >= -6 && d <= 4 && (d+6)%2 == 0:
						k, rk = "reflect1", 1
					case q.Sign == s.Sign:
						k, rk = fmt.Sprintf("same-sign d=%d", d), 2
					default:
						k, rk = fmt.Sprintf("opp-sign d=%d", d), 3
					}
					if rk < rank {
						rank, best, bestKind, bestDelta = rk, q, k, d
					}
				}
				amb := ""
				if len(cands) > 1 {
					amb = "multi"
				}
				kind[bestKind]++
				if best.Sign == s.Sign {
					deltaSame[sz][bestDelta]++
				} else {
					parity[fmt.Sprintf("opp-sign delta parity %s", map[bool]string{true: "even", false: "odd"}[bl.Abs(bestDelta)%2 == 0])]++
				}
				fmt.Fprintf(trans, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\t%d%s\n", r.ID, t, s.Axis, s.Pos[1-s.Axis], s.Pos[s.Axis], s.Sign, best.Pos[s.Axis], best.Sign, bestDelta, bestKind, len(cands), amb)
				if bestKind == "reflect1" {
					k := (bestDelta + 6) / 2
					e := s.Pos[s.Axis] + s.Sign*k
					l := getLane(s.Pos, s.Axis)
					l.ends[s.Sign][e]++
					beyond := at(s.Pos, s.Axis, e+s.Sign)
					cls := "unseen"
					switch {
					case !ix.In(beyond):
						cls = "offmap"
					case ix.Walls[beyond]:
						cls = "wall"
					default:
						if _, ok := ix.CellFirst[beyond]; ok {
							cls = "seen-floor"
						}
					}
					seg := l.segHi
					if s.Sign < 0 {
						seg = l.segLo
					}
					short := s.Sign * (seg - e)
					// occupancy of end or beyond cell in frames t, t+1
					occ := []string{}
					for _, tt := range []int{t, t + 1} {
						f := ix.ByTurn[tt]
						for _, m := range f.State.Mice {
							if m.Position == beyond || m.Position == at(s.Pos, s.Axis, e) {
								occ = append(occ, fmt.Sprintf("own@%d", tt))
							}
						}
						for _, m := range f.State.Enemy {
							if m.Position == beyond || m.Position == at(s.Pos, s.Axis, e) {
								occ = append(occ, fmt.Sprintf("enemy@%d", tt))
							}
						}
					}
					endClass[cls]++
					if cls != "wall" {
						shortHist[short]++
						if len(shortExamples) < 400 {
							shortExamples = append(shortExamples, fmt.Sprintf("%s t%d->%d %s end=%v beyond=%v(%s) seg=[%d,%d] short=%d occ=%v", r.ID, t, t+1, map[int]string{0: "row", 1: "col"}[s.Axis], at(s.Pos, s.Axis, e), beyond, cls, l.segLo, l.segHi, short, occ))
						}
					}
					fmt.Fprintf(endsF, "%s\t%d\t%d\t%d\t%d\t%d\t%v\t%s\t%d\t%d\t%s\n", r.ID, t, s.Axis, s.Pos[1-s.Axis], e, s.Sign, beyond, cls, seg, short, strings.Join(occ, ","))
				}
			}
		}
		// lanes: determine ends, simulate
		keys := make([]laneKey, 0, len(lanes))
		for k := range lanes {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			a, b := keys[i], keys[j]
			if a.Line != b.Line {
				if a.Line.Axis != b.Line.Axis {
					return a.Line.Axis < b.Line.Axis
				}
				return a.Line.Fixed < b.Line.Fixed
			}
			return a.SegLo < b.SegLo
		})
		for _, k := range keys {
			l := lanes[k]
			allLanes = append(allLanes, l)
			lo, hi := -1, -1
			if len(l.ends[-1]) == 1 {
				for e := range l.ends[-1] {
					lo = e
				}
			}
			if len(l.ends[1]) == 1 {
				for e := range l.ends[1] {
					hi = e
				}
			}
			ok, bad := 0, 0
			if lo >= 0 && hi >= 0 && l.maxSimul == 1 {
				predLanes++
				s0 := l.sights[0]
				for _, s := range l.sights[1:] {
					p, sg, _ := bl.Step(s0.Pos[s0.Axis], s0.Sign, lo, hi, bl.Speed*(s.Turn-s0.Turn))
					if p == s.Pos[s.Axis] && sg == s.Sign {
						ok++
					} else {
						bad++
						if len(badExamples) < 40 {
							badExamples = append(badExamples, fmt.Sprintf("%s lane %v [%d,%d] from t%d %v s%d -> t%d predicted %d s%d, saw %v s%d", r.ID, k.Line, lo, hi, s0.Turn, s0.Pos, s0.Sign, s.Turn, p, sg, s.Pos, s.Sign))
						}
					}
				}
				predOK += ok
				predBad += bad
			}
			// wall-only prediction (segment bounds), for lanes with both ends closed and single ball
			if l.cLo && l.cHi && l.maxSimul == 1 && len(l.sights) > 1 {
				s0 := l.sights[0]
				for _, s := range l.sights[1:] {
					p, sg, _ := bl.Step(s0.Pos[s0.Axis], s0.Sign, l.segLo, l.segHi, bl.Speed*(s.Turn-s0.Turn))
					if p == s.Pos[s.Axis] && sg == s.Sign {
						predWallOK++
					} else {
						predWallBad++
					}
				}
			}
			ln, period := -1, -1
			if lo >= 0 && hi >= 0 {
				ln = hi - lo
				if ln > 0 {
					period = 2 * ln / gcd(2*ln, bl.Speed)
				}
			}
			mid := l.sights[0].Pos
			if lo >= 0 && hi >= 0 {
				mid = at(mid, k.Line.Axis, (lo+hi)/2)
			}
			fc := c[1-k.Line.Axis]
			ac := c[k.Line.Axis]
			fmt.Fprintf(lanesF, "%s\t%d\t%d\t%d\t%d\t%v/%v\t%v\t%v\t%d\t%d\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n",
				r.ID, k.Line.Axis, k.Line.Fixed, l.segLo, l.segHi, l.cLo, l.cHi, fmtEnds(l.ends[-1]), fmtEnds(l.ends[1]), lo, hi, ln, period, r.Zone(mid), len(l.sights), l.sights[0].Turn, l.sights[len(l.sights)-1].Turn, ok, bad, l.maxSimul,
				mod4(k.Line.Fixed-fc), mod4(lo-ac), mod4(hi-ac))
		}
	}
	trans.Close()
	endsF.Close()
	lanesF.Close()

	fmt.Println("== sightings visible-cell check ==")
	fmt.Printf("sightings %d, on a cell listed in the same frame's cells: %d, not: %d\n", totalSights, visIn, visOut)
	fmt.Println("== transitions frame N -> N+1 (best candidate on same wall segment) ==")
	printMap(kind)
	for _, sz := range []string{"911", "823"} {
		fmt.Printf("same-facing displacement histogram (%s maps): %v\n", sz, deltaSame[sz])
	}
	printMap(parity)
	fmt.Println("== reflection ends: what lies one cell beyond the turnaround ==")
	printMap(endClass)
	fmt.Printf("non-wall turnarounds: cells short of the whole-round wall-bounded segment end: %v\n", shortHist)
	for i, e := range shortExamples {
		if i < 25 {
			fmt.Println("  ", e)
		}
	}
	fmt.Println("== determinism ==")
	fmt.Printf("lanes with a unique observed lo end and hi end and one ball: %d; later sightings predicted from first sighting: ok %d, bad %d\n", predLanes, predOK, predBad)
	for _, e := range badExamples {
		fmt.Println("  ", e)
	}
	fmt.Printf("wall-bounded prediction (segment between whole-round known walls, both closed): ok %d, bad %d\n", predWallOK, predWallBad)
	_ = allLanes
}

func mod4(v int) int { return ((v % 4) + 4) % 4 }

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func fmtEnds(m map[int]int) string {
	var ks []int
	for k := range m {
		ks = append(ks, k)
	}
	sort.Ints(ks)
	var p []string
	for _, k := range ks {
		p = append(p, fmt.Sprintf("%d:%d", k, m[k]))
	}
	return strings.Join(p, ",")
}

func printMap(m map[string]int) {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool { return m[ks[i]] > m[ks[j]] })
	for _, k := range ks {
		fmt.Printf("  %-40s %d\n", k, m[k])
	}
}
