// ball-rule: which intersections of a mouse's executed path with an exact
// ball sweep produce a hit? Tabulates candidate rules against the team log.
// usage: ball-rule <recordings dir> [verbose]
package main

import (
	"fmt"
	"os"
	"sort"

	"ra/bl"
	"ra/rec"
)

type Cell = rec.Cell

type obs struct {
	round           string
	n               int
	mouse           string
	hit             bool
	endIn, startIn  bool
	meetSync        bool // same cell at same unit sub-step, or swap
	meetFrac        bool // continuous-time meeting with mouse speed len/turn
	active          int
	sinceHit        int // turns since this lane's ball last hit one of ours (-1 none)
	imm             bool
	exec            []Cell
	sweep           []Cell
}

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	verbose := len(os.Args) > 2
	var all []obs
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		ix := bl.NewIndex(r)
		var lanes []*bl.Lane
		los, his := map[*bl.Lane]int{}, map[*bl.Lane]int{}
		for _, l := range ix.Lanes() {
			if lo, hi, ok := l.Oracle(); ok && l.Observed() == 2 {
				lanes = append(lanes, l)
				los[l], his[l] = lo, hi
			}
		}
		lastHit := map[*bl.Lane]int{}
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
			var newHits []*bl.Lane
			for _, l := range lanes {
				a := l.Line.Axis
				p, g := bl.PosAt(l.Sights[0], los[l], his[l], n-1)
				swv := bl.Sweep(p, g, los[l], his[l])
				var sweep []Cell
				in := map[int]bool{}
				for _, v := range swv {
					c := l.Sights[0].Pos
					c[a] = v
					sweep = append(sweep, c)
					in[v] = true
				}
				act := -1
				for _, s := range l.Sights {
					if s.Turn <= n-1 {
						act = s.Active
					}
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
					onLane := func(c Cell) bool { return l.Contains(c) && in[c[a]] }
					inter := false
					for _, c := range exec {
						if onLane(c) {
							inter = true
						}
					}
					if !inter {
						continue
					}
					o := obs{round: r.ID, n: n, mouse: mm.ID[:8], hit: hitLog[mm.ID], active: act, imm: mm.ImmunityTurns > 0, exec: exec, sweep: sweep, sinceHit: -1}
					if t, ok := lastHit[l]; ok {
						o.sinceHit = n - t
					}
					o.endIn = onLane(exec[len(exec)-1])
					o.startIn = onLane(exec[0])
					mpos := func(k int) Cell {
						if k >= len(exec) {
							return exec[len(exec)-1]
						}
						return exec[k]
					}
					for k := 0; k <= 6; k++ {
						if mpos(k) == sweep[k] {
							o.meetSync = true
						}
						if k < 6 && mpos(k) == sweep[k+1] && mpos(k+1) == sweep[k] {
							o.meetSync = true
						}
					}
					// continuous: mouse moves len(exec)-1 steps over the turn
					ms := len(exec) - 1
					for i := 0; i <= 60; i++ {
						tt := float64(i) / 60
						bi := int(tt*6 + 1e-9)
						mi := 0
						if ms > 0 {
							mi = int(tt*float64(ms) + 1e-9)
						}
						if exec[mi] == sweep[bi] {
							o.meetFrac = true
						}
					}
					all = append(all, o)
					if o.hit {
						newHits = append(newHits, l)
					}
				}
			}
			for _, l := range newHits {
				lastHit[l] = n
			}
		}
	}
	tab := map[string][2]int{}
	add := func(k string, hit bool) {
		v := tab[k]
		v[0]++
		if hit {
			v[1]++
		}
		tab[k] = v
	}
	for _, o := range all {
		add("all intersections", o.hit)
		add(fmt.Sprintf("active=%d", o.active), o.hit)
		add(fmt.Sprintf("immune=%v", o.imm), o.hit)
		add(fmt.Sprintf("meetSync=%v", o.meetSync), o.hit)
		add(fmt.Sprintf("meetFrac=%v", o.meetFrac), o.hit)
		add(fmt.Sprintf("endIn=%v", o.endIn), o.hit)
		add(fmt.Sprintf("startIn=%v", o.startIn), o.hit)
		sh := "none"
		switch {
		case o.sinceHit < 0:
		case o.sinceHit <= 1:
			sh = "1"
		case o.sinceHit <= 5:
			sh = "2-5"
		case o.sinceHit <= 20:
			sh = "6-20"
		default:
			sh = ">20"
		}
		add("turns since this ball last hit ours: "+sh, o.hit)
		add(fmt.Sprintf("act=%d imm=%v endIn=%v meetSync=%v", o.active, o.imm, o.endIn, o.meetSync), o.hit)
		for _, mv := range []string{"mouse all cells", "mouse entered cells (start only if stationary)"} {
			for _, bv := range []string{"ball incl. start", "ball entered cells"} {
				ms := o.exec
				if mv != "mouse all cells" && len(ms) > 1 {
					ms = ms[1:]
				}
				bs := o.sweep
				if bv != "ball incl. start" {
					bs = bs[1:]
				}
				x := false
				for _, a := range ms {
					for _, b := range bs {
						if a == b {
							x = true
						}
					}
				}
				if mv != "mouse all cells" && bv == "ball incl. start" {
					era := "rounds to 18520-f50846 (active field reported)"
					if o.round >= "18520-fa89b5" {
						era = "rounds from 18520-fa89b5 (no active field)"
					}
					add(fmt.Sprintf("Y %s; entered-cells rule: %v", era, x), o.hit)
				}
				if o.active != 0 {
					add(fmt.Sprintf("V [active!=false] %s x %s: %v", mv, bv, x), o.hit)
				} else {
					add(fmt.Sprintf("W [active=false] %s x %s: %v", mv, bv, x), o.hit)
				}
				if mv != "mouse all cells" && bv == "ball incl. start" && o.active != 0 && o.startIn && len(o.exec) > 1 {
					add(fmt.Sprintf("X [active!=false] started on sweep, moved; entered cells swept: %v", x), o.hit)
				}
				if mv != "mouse all cells" && bv == "ball incl. start" && x && !o.hit {
					fmt.Printf("RULE-MISS %s N=%d %s exec %v sweep %v act=%d imm=%v\n", o.round, o.n, o.mouse, o.exec, o.sweep, o.active, o.imm)
				}
			}
		}
	}
	var ks []string
	for k := range tab {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	fmt.Println("rule feature                                   intersections  with hit log")
	for _, k := range ks {
		fmt.Printf("  %-55s %5d %5d\n", k, tab[k][0], tab[k][1])
	}
	if verbose {
		c := 0
		for _, o := range all {
			if o.hit && !o.endIn && c < 30 {
				c++
				fmt.Printf("HIT-NOT-END %s N=%d %s exec %v sweep %v endIn=%v sync=%v sinceHit=%d\n", o.round, o.n, o.mouse, o.exec, o.sweep, o.endIn, o.meetSync, o.sinceHit)
			}
		}
	}
}
