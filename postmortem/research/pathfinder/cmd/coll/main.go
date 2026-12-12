// coll: why were moves cut by "collision"? For each collided move, look at
// the cell where it stopped short (the next path cell) and what was there.
package main

import (
	"fmt"
	"os"

	"pf/rec"
)

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	c := map[string]int{}
	lostBy := map[string]int{}
	wallTurns, wallTurnsWithColl := 0, 0
	for _, r := range rec.Sorted(rounds) {
		by := map[int]*rec.Frame{}
		for _, f := range r.Frames {
			by[f.TurnNo] = f
		}
		for _, f := range r.Frames {
			nx := by[f.TurnNo+1]
			if nx == nil {
				continue
			}
			cmd := map[string]rec.CmdMouse{}
			for _, m := range f.Command.Mice {
				cmd[m.ID] = m
			}
			start := map[rec.Cell]string{}
			for _, m := range f.State.Mice {
				if m.HP > 0 {
					start[m.Position] = m.ID
				}
			}
			enemyAt := map[rec.Cell]bool{}
			for _, e := range f.State.Enemy {
				enemyAt[e.Position] = true
			}
			plannedEnd := map[rec.Cell][]string{}
			for id, m := range cmd {
				if len(m.Path) > 0 {
					plannedEnd[m.Path[len(m.Path)-1]] = append(plannedEnd[m.Path[len(m.Path)-1]], id)
				}
			}
			res := map[string]rec.MoveResult{}
			endAt := map[rec.Cell]string{}
			anyWall := false
			for _, m := range nx.State.Moves {
				res[m.MouseID] = m
				endAt[m.Position] = m.MouseID
				if m.Reason == "wall" && m.Steps < m.Requested {
					anyWall = true
				}
			}
			anyColl := false
			for id, m := range cmd {
				rs, ok := res[id]
				if !ok || rs.Reason != "collision" || len(m.Path) == 0 {
					continue
				}
				anyColl = true
				lost := len(m.Path) - rs.Steps
				// cut cell = path[steps] (first cell not reached)
				var cut rec.Cell
				if rs.Steps < len(m.Path) {
					cut = m.Path[rs.Steps]
				}
				var k string
				other, mateEnded := endAt[cut]
				switch {
				case enemyAt[cut]:
					k = "enemy standing on cut cell"
				case start[cut] != "" && cmd[start[cut]].Path == nil:
					k = "mate standing still (no command) on cut cell"
				case mateEnded && other != id:
					orr := res[other]
					om := cmd[other]
					if len(om.Path) > 0 && om.Path[len(om.Path)-1] == cut {
						k = "mate planned to end on same cell"
					} else if orr.Reason == "wall" {
						k = "mate cut short by WALL onto this cell"
					} else if orr.Reason == "collision" {
						k = "mate cut short by collision onto this cell"
					} else if orr.Steps == 0 {
						k = "mate stood (0 steps) on cell"
					} else {
						k = "mate ended there (other: " + orr.Reason + ")"
					}
				case len(plannedEnd[cut]) > 0 && rs.Steps < len(m.Path)-1:
					k = "intermediate cut, cascaded tie"
				default:
					k = "unexplained (mate moved off / cascade)"
				}
				c[k]++
				lostBy[k] += lost
			}
			if anyWall {
				wallTurns++
				if anyColl {
					wallTurnsWithColl++
				}
			}
		}
	}
	tot := 0
	for _, v := range c {
		tot += v
	}
	for k, v := range c {
		fmt.Printf("%-50s moves %6d (%4.1f%%)  lost steps %6d\n", k, v, 100*float64(v)/float64(tot), lostBy[k])
	}
	fmt.Println("frames with a wall cut:", wallTurns, "of which also a collision:", wallTurnsWithColl)
}
