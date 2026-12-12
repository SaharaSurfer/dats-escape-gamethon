// wallcut classifies every move the server cut at a wall: what the bot
// knew about the cut cell when it planned, its lattice class, and the role
// of the mouse (from the planner's debug note).
package main

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/saharasurfer/dats-escape-gamethon/model"
	"pf/planner"
	"pf/rec"
)

var noteRe = regexp.MustCompile(`^([0-9a-f-]{36}): (\S+)`)

func roomLine(v int) bool { return v%4 == 0 || v%4 == 3 }

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	var mu sync.Mutex
	cnt := map[string]int{}
	lost := map[string]int{}
	var wg sync.WaitGroup
	sem := make(chan bool, 16)
	for _, r := range rec.Sorted(rounds) {
		wg.Add(1)
		go func(r *rec.Round) {
			sem <- true
			defer func() { <-sem; wg.Done() }()
			terrain := map[model.Cell]model.Terrain{}
			by := map[int]*rec.Frame{}
			for _, f := range r.Frames {
				by[f.TurnNo] = f
			}
			local := map[string]int{}
			llost := map[string]int{}
			for _, f := range r.Frames {
				for _, c := range f.State.Cells {
					terrain[model.Cell(c)] = model.Floor
				}
				for _, c := range f.State.Walls {
					terrain[model.Cell(c)] = model.Wall
				}
				nx := by[f.TurnNo+1]
				if nx == nil {
					continue
				}
				roles := map[string]string{}
				for _, l := range strings.Split(f.Note, "\n") {
					if m := noteRe.FindStringSubmatch(l); m != nil {
						roles[m[1]] = m[2]
					}
				}
				res := map[string]rec.MoveResult{}
				for _, m := range nx.State.Moves {
					res[m.MouseID] = m
				}
				var shut map[model.Cell]bool
				for _, cm := range f.Command.Mice {
					rs, ok := res[cm.ID]
					if !ok || rs.Reason != "wall" || rs.Steps >= len(cm.Path) {
						continue
					}
					cut := model.Cell(cm.Path[rs.Steps])
					role := roles[cm.ID]
					switch role {
					case "follow":
						role = "member-follow"
					case "exit", "waypoint", "look", "frontier":
						role = "leader-" + role
					case "":
						role = "no-note"
					default:
						role = "goal-" + role
					}
					var known string
					switch terrain[cut] {
					case model.Wall:
						known = "KNOWN-WALL"
					case model.Floor:
						known = "known-floor?!"
					default:
						if shut == nil {
							shut = planner.Shut(terrain)
						}
						xr, yr := roomLine(cut[0]), roomLine(cut[1])
						cls := "passage"
						if xr && yr {
							cls = "room"
						} else if !xr && !yr {
							cls = "pillar"
						}
						known = "unknown-" + cls
						if shut[cut] {
							known += "-shut"
						}
					}
					// position of the cut along the path: first step?
					k := known + " | " + role
					local[k]++
					llost[k] += len(cm.Path) - rs.Steps
					local["ALL"]++
					llost["ALL"] += len(cm.Path) - rs.Steps
				}
			}
			mu.Lock()
			for k, v := range local {
				cnt[k] += v
				lost[k] += llost[k]
			}
			mu.Unlock()
		}(r)
	}
	wg.Wait()
	var ks []string
	for k := range cnt {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool { return lost[ks[i]] > lost[ks[j]] })
	for _, k := range ks {
		fmt.Printf("%-48s moves %6d lost steps %6d\n", k, cnt[k], lost[k])
	}
}
