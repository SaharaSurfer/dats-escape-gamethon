// ball-exposure: on lanes whose both ends were seen reflecting (exact
// oracle), (1) does every intersection of a mouse's executed path with the
// ball's sweep produce a ball-hit log line, and does every hit come from an
// intersection; (2) how often do our mice cross / enter such lanes;
// (3) is the ball listed when one of our mice stands on its lane, by facing.
// usage: ball-exposure <recordings dir>
package main

import (
	"fmt"
	"os"
	"sort"

	"ra/bl"
	"ra/rec"
)

type Cell = rec.Cell

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	m := map[string]int{}
	vis := map[string][2]int{}
	var ex []string
	riskSum, riskMax, riskMin := 0.0, 0.0, 0.0
	riskN := 0
	periods := map[int]int{}
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		ix := bl.NewIndex(r)
		var lanes []*bl.Lane
		los, his := map[*bl.Lane]int{}, map[*bl.Lane]int{}
		for _, l := range ix.Lanes() {
			if lo, hi, ok := l.Oracle(); ok && l.Observed() == 2 {
				br, per := blindRisk(lo, hi)
				riskSum += br
				riskN++
				periods[per]++
				if br > riskMax {
					riskMax = br
				}
				if riskMin == 0 || br < riskMin {
					riskMin = br
				}
				lanes = append(lanes, l)
				los[l], his[l] = lo, hi
			}
		}
		crossed := map[*bl.Lane]bool{}
		for _, fr := range r.Frames {
			n := fr.TurnNo
			prev := ix.ByTurn[n-1]
			if prev == nil {
				continue
			}
			hitLog := map[string]bool{}
			tele := map[string]Cell{}
			for _, l := range fr.Logs {
				if l.Has("rolling ball") {
					hitLog[l.MouseID()] = true
				}
				if l.Has("teleported") {
					if cs := l.Cells(); len(cs) == 2 {
						tele[l.MouseID()] = cs[1]
					}
				}
			}
			alive := map[string]bool{}
			for _, mm := range fr.State.Mice {
				alive[mm.ID] = true
			}
			// sweeps
			type sw struct {
				l  *bl.Lane
				in map[int]bool
			}
			var sws []sw
			for _, l := range lanes {
				p, g := bl.PosAt(l.Sights[0], los[l], his[l], n-1)
				in := map[int]bool{}
				for _, v := range bl.Sweep(p, g, los[l], his[l]) {
					in[v] = true
				}
				sws = append(sws, sw{l, in})
			}
			for _, mm := range prev.State.Mice {
				exec := []Cell{mm.Position}
				var path []Cell
				for _, c := range prev.Command.Mice {
					if c.ID == mm.ID {
						path = c.Path
					}
				}
				steps := 0
				for _, mv := range fr.State.Moves {
					if mv.MouseID == mm.ID {
						steps = mv.Steps
					}
				}
				for i := 0; i < steps && i < len(path); i++ {
					exec = append(exec, path[i])
				}
				if c, ok := tele[mm.ID]; ok {
					exec = append(exec, c)
				}
				inter := false
				var hitLane *bl.Lane
				for _, s := range sws {
					a := s.l.Line.Axis
					onBefore := false
					for i, c := range exec {
						on := s.l.Contains(c) && c[a] >= los[s.l] && c[a] <= his[s.l]
						if on && s.in[c[a]] {
							inter = true
							hitLog := s.l
							hitLane = hitLog
						}
						if on && i > 0 && !onBefore {
							m["lane entries (step from off-lane onto lane cell)"]++
							seen := false
							for _, q := range ix.SightsTurn[n-1] {
								if s.l.Contains(q.Pos) {
									seen = true
								}
							}
							hitHere := false
							for _, e := range exec[1:] {
								if s.l.Contains(e) && s.in[e[a]] {
									hitHere = true
								}
							}
							ever := false
							for _, q := range s.l.Sights {
								if q.Turn <= n-1 {
									ever = true
								}
							}
							st := "ball never seen on lane before"
							if seen {
								st = "ball listed at N-1"
							} else if ever {
								st = "ball seen earlier, not at N-1"
							}
							m[fmt.Sprintf("entry; %s; hit=%v", st, hitHere)]++
							if !crossed[s.l] {
								crossed[s.l] = true
								m["first entry of the squad into a lane"]++
							}
						}
						onBefore = on
					}
				}
				h := hitLog[mm.ID]
				imm := mm.ImmunityTurns > 0
				switch {
				case inter && h:
					m["intersection & hit log"]++
				case inter && !h:
					if imm {
						m["intersection, no hit log, mouse immune"]++
					} else {
						m["intersection, NO hit log"]++
						if len(ex) < 12 {
							ex = append(ex, fmt.Sprintf("%s N=%d mouse %s exec %v lane %v [%d,%d] alive=%v", r.ID, n, mm.ID[:8], exec, hitLane.Line, los[hitLane], his[hitLane], alive[mm.ID]))
						}
					}
				case !inter && h:
					m["hit log, no intersection with an exact lane (other ball)"]++
				}
			}
			// vision: own mice standing on an exact lane (or adjacent parallel row) at frame n
			for _, mm := range fr.State.Mice {
				for _, l := range lanes {
					a := l.Line.Axis
					c := mm.Position
					if c[a] < los[l] || c[a] > his[l] {
						continue
					}
					off := c[1-a] - l.Line.Fixed
					if off < -1 || off > 1 {
						continue
					}
					where := "on lane"
					if off != 0 {
						where = "adjacent parallel row"
						// require the cell between to be open: it's the lane itself, fine
					}
					p, _ := bl.PosAt(l.Sights[0], los[l], his[l], n)
					rel := "perpendicular"
					if bl.Axis(mm.Facing) == a {
						if (p-c[a])*bl.Sign(mm.Facing) > 0 {
							rel = "facing toward ball"
						} else if p == c[a] {
							rel = "same coord"
						} else {
							rel = "facing away"
						}
					}
					listed := false
					for _, s := range ix.SightsTurn[n] {
						if l.Contains(s.Pos) {
							listed = true
						}
					}
					k := where + ", " + rel
					v := vis[k]
					v[0]++
					if listed {
						v[1]++
					}
					vis[k] = v
				}
			}
		}
	}
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Printf("  %-60s %d\n", k, m[k])
	}
	for _, e := range ex {
		fmt.Println("   ", e)
	}
	fmt.Printf("exact lanes %d: probability an interior lane cell is in the 7-cell sweep on a random turn: mean %.2f, min %.2f, max %.2f\nperiod (turns) histogram: %v\n", riskN, riskSum/float64(riskN), riskMin, riskMax, periods)
	fmt.Println("ball listed when an own mouse is on / beside its exact lane (mouse-frames, listed):")
	ks = ks[:0]
	for k := range vis {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Printf("  %-50s %6d %6d (%.0f%%)\n", k, vis[k][0], vis[k][1], 100*float64(vis[k][1])/float64(vis[k][0]))
	}
}

func init() {
	blindRisk = func(lo, hi int) (float64, int) {
		L := hi - lo
		per := 2 * L / gcd(2*L, bl.Speed)
		tot, cnt := 0.0, 0
		for v := lo + 1; v < hi; v++ {
			k := 0
			for ph := 0; ph < per; ph++ {
				p, g := bl.PosAt(bl.Sight{Turn: 0, Pos: [2]int{lo, 0}, Sign: 1, Axis: 0}, lo, hi, ph)
				for _, w := range bl.Sweep(p, g, lo, hi) {
					if w == v {
						k++
						break
					}
				}
			}
			tot += float64(k) / float64(per)
			cnt++
		}
		return tot / float64(cnt), per
	}
}

var blindRisk func(lo, hi int) (float64, int)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
