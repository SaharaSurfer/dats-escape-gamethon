// traffic: enemy density and our exposure by zone and turn bucket.
//
//  A. enemies visible per 1,000 visible floor cells (per frame, summed)
//  B. our mouse-turns per zone: share with an enemy within 11 (dash reach),
//     enemy hits / trap hits / ball hits per 100 mouse-turns, split moving vs
//     stationary (same cell as previous frame, no move).
//  C. stationary stretches: runs of >= 20 turns a mouse stayed on one cell,
//     with what hit it during the run.
//
// go run ./cmd/traffic <recordings dir>
package main

import (
	"fmt"
	"os"
	"sort"

	"ra/rec"
)

func zone(r *rec.Round, c rec.Cell) string {
	k := r.Dist(c) - r.OuterRadius()
	switch {
	case k > 3:
		return "a spawn"
	case k >= -3:
		return "b ring1"
	case k >= -10:
		return "c -4..-10"
	case k >= -20:
		return "d -11..-20"
	case k >= -33:
		return "e -21..-33"
	case k >= -60:
		return "f -34..-60"
	case k >= -100:
		return "g -61..-100"
	case r.Dist(c) >= r.InnerRadius()+3:
		return "h deepmid"
	default:
		return "i ring2+inner"
	}
}

func bucket(t int) string {
	switch {
	case t < 50:
		return "a<50"
	case t < 150:
		return "b50-149"
	case t < 300:
		return "c150-299"
	case t < 600:
		return "d300-599"
	default:
		return "e600+"
	}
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

type acc struct {
	cells, enemies          int
	mt, near, seen          int
	still, stillNear        int
	hitsMove, hitsStill     int
	hatchMove, hatchStill   int
	ballMove, ballStill     int
	deathsMove, deathsStill int
}

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	A := map[string]*acc{}
	get := func(k string) *acc {
		a := A[k]
		if a == nil {
			a = &acc{}
			A[k] = a
		}
		return a
	}
	type run struct {
		round      string
		id         string
		zone       string
		from, to   int
		hits, trap int
		ball       int
		nearTurns  int
		died       bool
		pos        rec.Cell
	}
	var runs []run
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		by := map[int]*rec.Frame{}
		for _, fr := range r.Frames {
			by[fr.TurnNo] = fr
		}
		open := map[string]*run{}
		for _, fr := range r.Frames {
			b := bucket(fr.TurnNo)
			for _, c := range fr.State.Cells {
				get(zone(r, c) + " " + b).cells++
			}
			for _, e := range fr.State.Enemy {
				get(zone(r, e.Position) + " " + b).enemies++
			}
			// per-mouse outcomes of the turn starting at this frame are in frame+1 logs
			next := by[fr.TurnNo+1]
			prev := by[fr.TurnNo-1]
			hits := map[string]string{}
			if next != nil {
				for _, l := range next.Logs {
					id := l.MouseID()
					switch {
					case l.Has("was hit in the") && !l.Has("blocked"):
						hits[id] += "h"
					case l.Has("was killed by a hit"):
						hits[id] += "H"
					case l.Has("fell into a hatch"), l.Has("absorbing hatch"):
						hits[id] += "t"
					case l.Has("hit by rolling ball"), l.Has("crushed by a rolling"), l.Has("absorbing rolling"):
						hits[id] += "b"
					}
				}
			}
			for _, m := range fr.State.Mice {
				z := zone(r, m.Position)
				a := get(z + " " + b)
				az := get(z + " all")
				still := false
				if prev != nil && next != nil {
					for _, pm := range prev.State.Mice {
						if pm.ID == m.ID && pm.Position == m.Position {
							still = true
						}
					}
					if still {
						// and did not move this turn either
						moved := true
						for _, nm := range next.State.Mice {
							if nm.ID == m.ID && nm.Position == m.Position {
								moved = false
							}
						}
						still = !moved
					}
				}
				near := false
				for _, e := range fr.State.Enemy {
					if cheb(e.Position, m.Position) <= 11 {
						near = true
					}
				}
				h := hits[m.ID]
				for _, x := range []*acc{a, az} {
					x.mt++
					if len(fr.State.Enemy) > 0 {
						x.seen++
					}
					if near {
						x.near++
					}
					if still {
						x.still++
						if near {
							x.stillNear++
						}
					}
					for _, c := range h {
						switch {
						case c == 'h' && still:
							x.hitsStill++
						case c == 'h':
							x.hitsMove++
						case c == 'H' && still:
							x.hitsStill++
							x.deathsStill++
						case c == 'H':
							x.hitsMove++
							x.deathsMove++
						case c == 't' && still:
							x.hatchStill++
						case c == 't':
							x.hatchMove++
						case c == 'b' && still:
							x.ballStill++
						case c == 'b':
							x.ballMove++
						}
					}
				}
				// stationary runs
				o := open[m.ID]
				if o != nil && o.pos != m.Position {
					if o.to-o.from >= 20 {
						runs = append(runs, *o)
					}
					delete(open, m.ID)
					o = nil
				}
				if o == nil {
					o = &run{round: r.ID, id: m.ID[:8], zone: z, from: fr.TurnNo, to: fr.TurnNo, pos: m.Position}
					open[m.ID] = o
				}
				o.to = fr.TurnNo
				if near {
					o.nearTurns++
				}
				for _, c := range h {
					switch c {
					case 'h':
						o.hits++
					case 'H':
						o.hits++
						o.died = true
					case 't':
						o.trap++
					case 'b':
						o.ball++
					}
				}
			}
			// close runs for mice gone
			present := map[string]bool{}
			for _, m := range fr.State.Mice {
				present[m.ID] = true
			}
			for id, o := range open {
				if !present[id] {
					if o.to-o.from >= 20 {
						runs = append(runs, *o)
					}
					delete(open, id)
				}
			}
		}
		for _, o := range open {
			if o.to-o.from >= 20 {
				runs = append(runs, *o)
			}
		}
	}
	var keys []string
	for k := range A {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println("## A/B. zone bucket | visFloorCells enemiesSeen enemies/1000cells | ourMouseTurns %enemySeen %enemyWithin11 | moving: enemyHits/100 hatch/100 ball/100 | stationary: turns %near enemyHits/100 hatch/100 ball/100 deaths")
	for _, k := range keys {
		a := A[k]
		mv := a.mt - a.still
		p := func(n, d int) float64 {
			if d == 0 {
				return 0
			}
			return 100 * float64(n) / float64(d)
		}
		dens := 0.0
		if a.cells > 0 {
			dens = 1000 * float64(a.enemies) / float64(a.cells)
		}
		fmt.Printf("%-22s cells=%8d en=%6d dens=%6.2f | mt=%6d seen=%5.1f%% near=%5.1f%% | mv hit=%5.2f hatch=%5.2f ball=%5.2f | still=%6d near=%5.1f%% hit=%5.2f hatch=%5.2f ball=%5.2f deaths=%d\n",
			k, a.cells, a.enemies, dens, a.mt, p(a.seen, a.mt), p(a.near, a.mt), p(a.hitsMove, mv), p(a.hatchMove, mv), p(a.ballMove, mv), a.still, p(a.stillNear, a.still), p(a.hitsStill, a.still), p(a.hatchStill, a.still), p(a.ballStill, a.still), a.deathsStill)
	}
	fmt.Println()
	fmt.Println("## C. stationary runs >= 20 turns: round mouse zone from to len nearTurns enemyHits trapHits ballHits died")
	agg := map[string][6]int{}
	for _, o := range runs {
		fmt.Printf("%s %s %s %d %d %d %d %d %d %d %v\n", o.round, o.id, o.zone, o.from, o.to, o.to-o.from, o.nearTurns, o.hits, o.trap, o.ball, o.died)
		x := agg[o.zone]
		x[0]++
		x[1] += o.to - o.from
		x[2] += o.hits
		x[3] += o.trap
		x[4] += o.ball
		if o.died {
			x[5]++
		}
		agg[o.zone] = x
	}
	fmt.Println("## C summary: zone runs turns enemyHits trapHits ballHits died")
	for z, x := range agg {
		fmt.Println(z, x)
	}
}
