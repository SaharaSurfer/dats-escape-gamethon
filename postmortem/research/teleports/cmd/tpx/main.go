// tpx: dump every teleport throw with context (throws.tsv on stdout) and every
// mouse-turn spent standing on a teleport entrance (stand.tsv to file arg 2).
package main

import (
	"fmt"
	"math"
	"os"
	"sort"

	"ra/an"
	"ra/rec"
)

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

func dirOf(a, b rec.Cell) string {
	switch {
	case b[0] > a[0]:
		return "right"
	case b[0] < a[0]:
		return "left"
	case b[1] > a[1]:
		return "down"
	case b[1] < a[1]:
		return "up"
	}
	return "none"
}

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	stand, _ := os.Create(os.Args[2])
	defer stand.Close()
	fmt.Println("round\tsize\tturn\tmouse\tex\tey\tlx\tly\tdx\tdy\tcheb\teucl\trE\trL\tgain\tmoveRes\tstartedOn\tstepIdx\tpathLen\tfacing\tentryDir\tnthUse\tsinceLast\tlandSeenBefore\tlandIsTP\tlandHatch\tlandBall\thpBefore\thpAfter\tsameTurnSameTP\tlandKnownFloorAtT\tfloorInDiskKnown\tlandTPdist")
	fmt.Fprintln(stand, "round\tturn\tmouse\tcell\tthrown\tsinceLastFire\tturnsOnCell\tcmdPathLen\tcellUses")
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		ix := an.NewIndex(r)
		tps := ix.Teleports()
		// all entrances known over the round, with throw turns
		fires := map[rec.Cell][]int{}
		for _, t := range tps {
			fires[t.Entrance] = append(fires[t.Entrance], t.Turn)
		}
		for c := range fires {
			sort.Ints(fires[c])
		}
		perTurnTP := map[string]int{}
		for _, t := range tps {
			perTurnTP[fmt.Sprintf("%d|%v", t.Turn, t.Entrance)]++
		}
		uses := map[rec.Cell]int{}
		lastFire := map[rec.Cell]int{}
		for _, t := range tps {
			fr := ix.ByTurn[t.Turn]
			nx := ix.ByTurn[t.Turn+1]
			moveRes, startedOn, stepIdx, pathLen := "none", 0, -1, -1
			facing, entryDir := "", ""
			hpB, hpA := -1, -1
			var from rec.Cell
			if fr != nil {
				for _, m := range fr.State.Mice {
					if m.ID == t.MouseID {
						from = m.Position
						facing = m.Facing
						hpB = m.HP
						if m.Position == t.Entrance {
							startedOn = 1
						}
					}
				}
				for _, c := range fr.Command.Mice {
					if c.ID == t.MouseID {
						pathLen = len(c.Path)
						prev := from
						for i, p := range c.Path {
							if p == t.Entrance {
								stepIdx = i
								entryDir = dirOf(prev, p)
								break
							}
							prev = p
						}
					}
				}
			}
			if nx != nil {
				for _, m := range nx.State.Moves {
					if m.MouseID == t.MouseID {
						moveRes = m.Reason
						if moveRes == "" {
							moveRes = "ok"
						}
					}
				}
				for _, m := range nx.State.Mice {
					if m.ID == t.MouseID {
						hpA = m.HP
					}
				}
			}
			landHatch, landBall := 0, 0
			if nx != nil {
				for _, l := range nx.Logs {
					if l.MouseID() == t.MouseID && (l.Has("hatch")) {
						landHatch = 1
					}
					if l.MouseID() == t.MouseID && l.Has("rolling ball") {
						landBall = 1
					}
				}
			}
			s, ok := ix.Terrain[t.Landing]
			seenBefore := 0
			if ok && s.Turn <= t.Turn {
				seenBefore = 1
			}
			landIsTP := 0
			landTPdist := 99
			for c, fs := range fires {
				if fs[0] <= t.Turn {
					d := cheb(c, t.Landing)
					if d < landTPdist {
						landTPdist = d
					}
					if c == t.Landing {
						landIsTP = 1
					}
				}
			}
			// known floor in disk at T
			kf := 0
			for x := t.Entrance[0] - 10; x <= t.Entrance[0]+10; x++ {
				for y := t.Entrance[1] - 10; y <= t.Entrance[1]+10; y++ {
					dx, dy := x-t.Entrance[0], y-t.Entrance[1]
					if dx*dx+dy*dy > 100 || (dx == 0 && dy == 0) {
						continue
					}
					if s, ok := ix.Terrain[rec.Cell{x, y}]; ok && s.Floor && s.Turn <= t.Turn {
						kf++
					}
				}
			}
			since := -1
			if lf, ok := lastFire[t.Entrance]; ok {
				since = t.Turn - lf
			}
			uses[t.Entrance]++
			dx, dy := t.Landing[0]-t.Entrance[0], t.Landing[1]-t.Entrance[1]
			eu := math.Sqrt(float64(dx*dx + dy*dy))
			rE, rL := r.Dist(t.Entrance), r.Dist(t.Landing)
			fmt.Printf("%s\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%.2f\t%.1f\t%.1f\t%.2f\t%s\t%d\t%d\t%d\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n",
				r.ID, r.Size, t.Turn, t.MouseID[:8], t.Entrance[0], t.Entrance[1], t.Landing[0], t.Landing[1], dx, dy, cheb(t.Entrance, t.Landing), eu, rE, rL, rE-rL,
				moveRes, startedOn, stepIdx, pathLen, facing, entryDir, uses[t.Entrance], since, seenBefore, landIsTP, landHatch, landBall, hpB, hpA,
				perTurnTP[fmt.Sprintf("%d|%v", t.Turn, t.Entrance)], btoi(ok && s.Floor && s.Turn <= t.Turn), kf, landTPdist)
			lastFire[t.Entrance] = t.Turn
		}
		// standing: mouse-turns at frame T on an entrance that is known (fired at or before T)
		thrown := map[string]bool{}
		for _, t := range tps {
			thrown[fmt.Sprintf("%d|%s|%v", t.Turn, t.MouseID[:8], t.Entrance)] = true
		}
		onSince := map[string]int{}
		onCell := map[string]rec.Cell{}
		for _, fr := range r.Frames {
			cmds := map[string]int{}
			for _, c := range fr.Command.Mice {
				cmds[c.ID] = len(c.Path)
			}
			for _, m := range fr.State.Mice {
				fs, ok := fires[m.Position]
				if !ok {
					delete(onCell, m.ID)
					continue
				}
				key := m.ID
				if c, ok := onCell[key]; !ok || c != m.Position {
					onCell[key] = m.Position
					onSince[key] = fr.TurnNo
				}
				// last fire strictly before T
				lf := -1
				n := 0
				for _, f := range fs {
					if f < fr.TurnNo {
						lf = f
						n++
					}
				}
				since := -1
				if lf >= 0 {
					since = fr.TurnNo - lf
				}
				cp, ok := cmds[m.ID]
				if !ok {
					cp = -1
				}
				fmt.Fprintf(stand, "%s\t%d\t%s\t%d,%d\t%d\t%d\t%d\t%d\t%d\n", r.ID, fr.TurnNo, m.ID[:8], m.Position[0], m.Position[1],
					btoi(thrown[fmt.Sprintf("%d|%s|%v", fr.TurnNo, m.ID[:8], m.Position)]), since, fr.TurnNo-onSince[key], cp, n)
			}
		}
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
