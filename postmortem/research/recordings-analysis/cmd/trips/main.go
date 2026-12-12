// trips: one row per squad (mice appearing together), with what it achieved
// and what it met. Used to compare evacuating squads with the rest.
//
// go run ./cmd/trips <recordings dir>
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"ra/an"
	"ra/rec"
)

type squad struct {
	round, rev, preset string
	appear, end        int
	n                  int
	members            map[string]bool
	evac, coinsDeliv   int
	dHatch, dBall      int
	dHit, dStay        int
	recalled           int
	hatchHits          int
	ballHits           int
	enemyHits          int
	teleports          int
	tpBeforeIring      int
	firstIring         int
	iringN             int
	iringHP            float64
	iringCheese        float64
	iringGear          float64
	iringCoins         float64
	minR               float64
	minRTurn           int
	enemyFramesBefore  int
	enemyFramesAfter   int
	framesTotal        int
	cheeseEaten        int
	r100, r200, r300   float64
	r450, r600         float64
	deathTurns         []int
}

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	var squads []*squad
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		ix := an.NewIndex(r)
		in := r.InnerRadius()
		bySquad := map[string]*squad{}
		var list []*squad
		presets := map[*squad]map[string]int{}
		for _, fr := range r.Frames {
			var fresh []string
			for _, m := range fr.State.Mice {
				if bySquad[m.ID] == nil {
					fresh = append(fresh, m.ID)
				}
			}
			if len(fresh) > 0 {
				s := &squad{round: r.ID, rev: r.Revision, appear: fr.TurnNo, members: map[string]bool{}, minR: 1e9, firstIring: -1}
				for _, id := range fresh {
					s.members[id] = true
					bySquad[id] = s
				}
				s.n = len(fresh)
				list = append(list, s)
				presets[s] = map[string]int{}
			}
			present := map[*squad][]rec.Mouse{}
			for _, m := range fr.State.Mice {
				s := bySquad[m.ID]
				present[s] = append(present[s], m)
			}
			for s, ms := range present {
				s.end = fr.TurnNo
				s.framesTotal++
				presets[s][fr.Preset]++
				near := false
				for _, m := range ms {
					d := r.Dist(m.Position)
					if d < s.minR {
						s.minR, s.minRTurn = d, fr.TurnNo
					}
					for _, e := range fr.State.Enemy {
						if cheb(e.Position, m.Position) <= 25 {
							near = true
						}
					}
				}
				if s.firstIring < 0 {
					for _, m := range ms {
						if r.Dist(m.Position) <= in+3 {
							s.firstIring = fr.TurnNo
							s.iringN = len(ms)
							for _, mm := range ms {
								s.iringHP += float64(mm.HP)
								s.iringCheese += float64(mm.Pocket.Cheese)
								s.iringCoins += float64(mm.Pocket.Coins)
								s.iringGear += float64(mm.Equipment.Boots + mm.Equipment.Belt + mm.Equipment.Armor + mm.Equipment.Cap)
							}
							s.iringHP /= float64(len(ms))
							s.iringCheese /= float64(len(ms))
							s.iringCoins /= float64(len(ms))
							s.iringGear /= float64(len(ms))
							break
						}
					}
				}
				if near {
					if s.firstIring < 0 {
						s.enemyFramesBefore++
					} else {
						s.enemyFramesAfter++
					}
				}
				t := fr.TurnNo - s.appear
				minNow := 1e9
				for _, m := range ms {
					if d := r.Dist(m.Position); d < minNow {
						minNow = d
					}
				}
				switch t {
				case 100:
					s.r100 = minNow
				case 200:
					s.r200 = minNow
				case 300:
					s.r300 = minNow
				case 450:
					s.r450 = minNow
				case 600:
					s.r600 = minNow
				}
			}
			for _, l := range fr.Logs {
				s := bySquad[l.MouseID()]
				if s == nil {
					continue
				}
				switch {
				case l.Has("evacuated from centre"):
					s.evac++
					s.coinsDeliv += l.Ints()[0]
				case l.Has("fell into a hatch") && l.Has("and died"):
					s.dHatch++
					s.hatchHits++
					s.deathTurns = append(s.deathTurns, fr.TurnNo-1)
				case l.Has("fell into a hatch"), l.Has("absorbing hatch trap"):
					s.hatchHits++
				case l.Has("crushed by a rolling ball"):
					s.dBall++
					s.ballHits++
					s.deathTurns = append(s.deathTurns, fr.TurnNo-1)
				case l.Has("hit by rolling ball"), l.Has("absorbing rolling ball"):
					s.ballHits++
				case l.Has("was killed by a hit"):
					s.dHit++
					s.deathTurns = append(s.deathTurns, fr.TurnNo-1)
				case l.Has("was hit in the"):
					s.enemyHits++
				case l.Has("died from overstaying"):
					s.dStay++
					s.deathTurns = append(s.deathTurns, fr.TurnNo-1)
				case l.Has("teleported"):
					s.teleports++
					if s.firstIring < 0 {
						s.tpBeforeIring++
					}
				case l.Has("ate "):
					s.cheeseEaten += l.Ints()[0]
				}
			}
			for _, res := range fr.State.Moves {
				if res.Reason == "recalled" {
					if s := bySquad[res.MouseID]; s != nil {
						s.recalled++
					}
				}
			}
		}
		_ = ix
		for _, s := range list {
			best, bn := "", 0
			for p, n := range presets[s] {
				if n > bn {
					best, bn = p, n
				}
			}
			s.preset = best
			squads = append(squads, s)
		}
	}
	fmt.Println("round\trev\tpreset\tappear\tend\tn\tevac\tcoinsDeliv\tdHatch\tdBall\tdHit\tdStay\trecalled\thatchHits\tballHits\tenemyHits\tteleports\ttpBeforeIring\tfirstIring\tiringN\tiringHP\tiringCheese\tiringGear\tiringCoins\tminR\tminRTurn\tr100\tr200\tr300\tr450\tr600\tenemyFramesBefore\tenemyFramesAfter\tframes\tcheeseEaten\tdeathTurns")
	for _, s := range squads {
		dt := make([]string, 0, len(s.deathTurns))
		for _, t := range s.deathTurns {
			dt = append(dt, fmt.Sprint(t))
		}
		fmt.Printf("%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%.0f\t%.1f\t%.1f\t%.1f\t%.0f\t%d\t%.0f\t%.0f\t%.0f\t%.0f\t%.0f\t%d\t%d\t%d\t%d\t%s\n",
			s.round, s.rev[:6], s.preset, s.appear, s.end, s.n, s.evac, s.coinsDeliv, s.dHatch, s.dBall, s.dHit, s.dStay, s.recalled, s.hatchHits, s.ballHits, s.enemyHits, s.teleports, s.tpBeforeIring, s.firstIring, s.iringN, s.iringHP, s.iringCheese, s.iringGear, s.iringCoins, s.minR, s.minRTurn, s.r100, s.r200, s.r300, s.r450, s.r600, s.enemyFramesBefore, s.enemyFramesAfter, s.framesTotal, s.cheeseEaten, strings.Join(dt, ","))
	}
	// summary: evacuating squads vs first squads that did not evacuate vs later squads
	type grp struct {
		name string
		s    []*squad
	}
	groups := []grp{{"evacuating squads", nil}, {"first squads, no evacuation", nil}, {"later squads (respawns)", nil}}
	for _, s := range squads {
		switch {
		case s.evac > 0:
			groups[0].s = append(groups[0].s, s)
		case s.appear <= 1:
			groups[1].s = append(groups[1].s, s)
		default:
			groups[2].s = append(groups[2].s, s)
		}
	}
	fmt.Println()
	fmt.Println("## Group medians (n = squads). reachedIring = share of squads with a member at radius <= inner+3. minR = deepest radius reached by any member.")
	fmt.Println("group\tn\treachedIring%\tmedFirstIring\tmedMinR\tmedTeleports\tmedTpBeforeIring\tmedHatchHits\tmedBallHits\tmedEnemyHits\tmedDeaths\tmedLifeTurns\tmedIringHP\tmedIringGear\tmedIringCheese\tmedIringN\tmedEnemyFramesBefore\tmedR100\tmedR200\tmedR300")
	for _, g := range groups {
		if len(g.s) == 0 {
			continue
		}
		reached := 0
		var fi, mr, tp, tpb, hh, bh, eh, dd, life, hp, gear, ch, nI, ef, r100, r200, r300 []float64
		for _, s := range g.s {
			if s.firstIring >= 0 {
				reached++
				fi = append(fi, float64(s.firstIring-s.appear))
				hp = append(hp, s.iringHP)
				gear = append(gear, s.iringGear)
				ch = append(ch, s.iringCheese)
				nI = append(nI, float64(s.iringN))
			}
			mr = append(mr, s.minR)
			tp = append(tp, float64(s.teleports))
			tpb = append(tpb, float64(s.tpBeforeIring))
			hh = append(hh, float64(s.hatchHits))
			bh = append(bh, float64(s.ballHits))
			eh = append(eh, float64(s.enemyHits))
			dd = append(dd, float64(s.dHatch+s.dBall+s.dHit+s.dStay))
			life = append(life, float64(s.end-s.appear))
			ef = append(ef, float64(s.enemyFramesBefore))
			if s.r100 > 0 {
				r100 = append(r100, s.r100)
			}
			if s.r200 > 0 {
				r200 = append(r200, s.r200)
			}
			if s.r300 > 0 {
				r300 = append(r300, s.r300)
			}
		}
		fmt.Printf("%s\t%d\t%.0f\t%.0f\t%.0f\t%.0f\t%.0f\t%.0f\t%.0f\t%.0f\t%.0f\t%.0f\t%.0f\t%.1f\t%.1f\t%.0f\t%.0f\t%.0f\t%.0f\t%.0f\n", g.name, len(g.s), 100*float64(reached)/float64(len(g.s)), med(fi), med(mr), med(tp), med(tpb), med(hh), med(bh), med(eh), med(dd), med(life), med(hp), med(gear), med(ch), med(nI), med(ef), med(r100), med(r200), med(r300))
	}
}

func med(v []float64) float64 {
	if len(v) == 0 {
		return -1
	}
	sort.Float64s(v)
	return v[len(v)/2]
}

func cheb(a, b rec.Cell) int {
	dx, dy := a[0]-b[0], a[1]-b[1]
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if dx > dy {
		return dx
	}
	return dy
}
