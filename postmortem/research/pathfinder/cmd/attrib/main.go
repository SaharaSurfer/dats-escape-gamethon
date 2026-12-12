// attrib: per mouse-turn accounting of what our mice did with each turn,
// from recorded commands, planner debug notes and next-frame move results.
package main

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"pf/rec"
)

var noteRe = regexp.MustCompile(`^([0-9a-f-]{36}): (\S+)`)

type key struct{ cat string }

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	tot := map[string]int{}
	lost := map[string]int{} // lost steps by reason
	perRound := map[string]map[string]int{}
	mouseTurns := 0
	var stalls []string
	for _, r := range rec.Sorted(rounds) {
		pr := map[string]int{}
		perRound[r.ID] = pr
		byTurn := map[int]*rec.Frame{}
		for _, f := range r.Frames {
			byTurn[f.TurnNo] = f
		}
		for _, f := range r.Frames {
			next := byTurn[f.TurnNo+1]
			if next == nil {
				continue
			}
			notes := map[string]string{}
			for _, l := range strings.Split(f.Note, "\n") {
				if m := noteRe.FindStringSubmatch(l); m != nil {
					g := m[2]
					if strings.Contains(l, "after a jam") {
						g = "hold-jam"
					}
					if strings.Contains(l, "waiting on it") {
						g = "teleport-wait"
					}
					notes[m[1]] = g
				}
			}
			cmds := map[string]rec.CmdMouse{}
			for _, c := range f.Command.Mice {
				cmds[c.ID] = c
			}
			res := map[string]rec.MoveResult{}
			for _, m := range next.State.Moves {
				res[m.MouseID] = m
			}
			for _, mo := range f.State.Mice {
				if mo.HP <= 0 {
					continue
				}
				mouseTurns++
				pr["mt"]++
				c, has := cmds[mo.ID]
				n := notes[mo.ID]
				var cat string
				switch {
				case f.Note == "" && len(f.Command.Mice) == 0:
					cat = "nocmd-frame"
				case !has:
					cat = "idle:" + n
				case c.Heal > 0:
					cat = "heal"
				case c.Target != "":
					cat = "dash"
				case len(c.Path) > 0:
					rs, ok := res[mo.ID]
					if !ok {
						cat = "move:noresult"
						break
					}
					l := len(c.Path) - rs.Steps
					if l > 0 {
						lost[rs.Reason] += l
						pr["lost:"+rs.Reason] += l
					}
					if rs.Steps == 0 {
						cat = "move0:" + rs.Reason
					} else if l > 0 {
						cat = "movecut:" + rs.Reason
					} else {
						cat = "move-ok"
					}
					// short commands: how many steps of speed unused
					sp := mo.Speed
					if sp == 0 {
						sp = 8
					}
					if len(c.Path) < sp {
						pr["shortsteps"] += sp - len(c.Path)
						tot["shortsteps:"+n] += sp - len(c.Path)
					}
				default:
					cat = "other"
				}
				tot[cat]++
				pr[cat]++
			}
		}
		_ = stalls
	}
	fmt.Println("mouse-turns", mouseTurns)
	type kv struct {
		k string
		v int
	}
	var list []kv
	for k, v := range tot {
		list = append(list, kv{k, v})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].v > list[j].v })
	for _, e := range list {
		fmt.Printf("%-28s %7d %5.1f%%\n", e.k, e.v, 100*float64(e.v)/float64(mouseTurns))
	}
	fmt.Println("lost steps by reason:")
	for k, v := range lost {
		fmt.Printf("  %-12s %7d\n", k, v)
	}
	w, _ := os.Create("attrib-rounds.tsv")
	defer w.Close()
	cols := []string{"mt", "move-ok", "idle:wait", "idle:blocked", "idle:hold-jam", "idle:teleport-wait", "move0:collision", "move0:wall", "lost:wall", "lost:collision", "shortsteps"}
	fmt.Fprintln(w, "round\t"+strings.Join(cols, "\t"))
	var ids []string
	for id := range perRound {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		fmt.Fprint(w, id)
		for _, c := range cols {
			fmt.Fprintf(w, "\t%d", perRound[id][c])
		}
		fmt.Fprintln(w)
	}
}
