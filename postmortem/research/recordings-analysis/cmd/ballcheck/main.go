// ballcheck: independent check of the hit rule. Uses only balls visible in
// frame N-1 that went straight (seen at p+6f in frame N): sweep = p..p+6f.
// For each of our mice starting on that sweep: did it move off without
// entering a swept cell, and was it hit (log in frame N)?
package main

import (
	"fmt"
	"os"

	"ra/an"
	"ra/rec"
)

func dir(f string) rec.Cell {
	switch f {
	case "up":
		return rec.Cell{0, -1}
	case "down":
		return rec.Cell{0, 1}
	case "left":
		return rec.Cell{-1, 0}
	}
	return rec.Cell{1, 0}
}

func main() {
	rounds, _ := rec.LoadAll(os.Args[1], nil)
	offSafe, offHit, stayHit, staySafe, enterHit, enterSafe := 0, 0, 0, 0, 0, 0
	examples := 0
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		ix := an.NewIndex(r)
		for _, fr := range r.Frames {
			prev := ix.ByTurn[fr.TurnNo-1]
			if prev == nil {
				continue
			}
			hit := map[string]bool{}
			for _, l := range fr.Logs {
				if l.Has("rolling ball") {
					hit[l.MouseID()] = true
				}
			}
			nextBall := map[rec.Cell]bool{}
			for _, b := range fr.State.Traps {
				nextBall[b.Position] = true
			}
			for _, b := range prev.State.Traps {
				d := dir(b.Facing)
				end := rec.Cell{b.Position[0] + 6*d[0], b.Position[1] + 6*d[1]}
				if !nextBall[end] {
					continue // not a confirmed straight roll
				}
				sweep := map[rec.Cell]bool{}
				for k := 0; k <= 6; k++ {
					sweep[rec.Cell{b.Position[0] + k*d[0], b.Position[1] + k*d[1]}] = true
				}
				res := map[string]rec.MoveResult{}
				for _, m := range fr.State.Moves {
					res[m.MouseID] = m
				}
				cmd := map[string][]rec.Cell{}
				for _, c := range prev.Command.Mice {
					cmd[c.ID] = c.Path
				}
				for _, m := range prev.State.Mice {
					rs, ok := res[m.ID]
					if !ok || rs.Reason == "teleport" {
						continue
					}
					n := rs.Steps
					if n > len(cmd[m.ID]) {
						n = len(cmd[m.ID])
					}
					entered := cmd[m.ID][:n]
					enteredSwept := false
					for _, c := range entered {
						if sweep[c] {
							enteredSwept = true
						}
					}
					startOn := sweep[m.Position]
					switch {
					case startOn && n > 0 && !enteredSwept:
						if hit[m.ID] {
							offHit++
						} else {
							offSafe++
							if examples < 3 {
								examples++
								fmt.Printf("example step-off-safe: %s frame %d mouse %s start %v ball %v facing %s -> %v entered %v hp %d->%d\n", r.ID, fr.TurnNo, m.ID[:8], m.Position, b.Position, b.Facing, end, entered, m.HP, hpOf(fr, m.ID))
							}
						}
					case startOn && n == 0:
						if hit[m.ID] {
							stayHit++
						} else {
							staySafe++
						}
					case !startOn && enteredSwept:
						if hit[m.ID] {
							enterHit++
						} else {
							enterSafe++
						}
					}
				}
			}
		}
	}
	fmt.Printf("start on sweep, stepped off entering no swept cell: hit=%d safe=%d\n", offHit, offSafe)
	fmt.Printf("start on sweep, did not move: hit=%d safe=%d\n", stayHit, staySafe)
	fmt.Printf("start off sweep, entered a swept cell: hit=%d safe=%d\n", enterHit, enterSafe)
}

func hpOf(fr *rec.Frame, id string) int {
	for _, m := range fr.State.Mice {
		if m.ID == id {
			return m.HP
		}
	}
	return -1
}
