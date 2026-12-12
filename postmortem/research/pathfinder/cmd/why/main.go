// why replays recordings through the instrumented planner copy and
// classifies every mouse-turn by why the mouse did not use its full speed.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime/pprof"
	"sort"
	"strings"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
	"pf/planner"
)

type dbg struct {
	Orders []struct {
		Position [2]int  `json:"position"`
		Mice     []string `json:"mice"`
	} `json:"orders"`
	Note string `json:"note"`
}

func main() {
	if p := os.Getenv("PROF"); p != "" {
		pf, _ := os.Create(p)
		pprof.StartCPUProfile(pf)
		defer pprof.StopCPUProfile()
	}
	presets, err := planner.LoadPresets("../../../bot/presets.json")
	if err != nil {
		panic(err)
	}
	cnt := map[string]int{}     // all mice: mouse-turns by class
	steps := map[string]int{}   // all mice: unused steps by class
	lcnt := map[string]int{}    // leaders
	lsteps := map[string]int{}
	same, turns := 0, 0
	var planMs []float64
	w := model.NewWorld()
	lastOrders := ""
	out, _ := os.Create(os.Getenv("OUT"))
	defer out.Close()
	for _, src := range os.Args[1:] {
		_, ts, err := contracts.ReadRecording(src)
		if err != nil {
			panic(err)
		}
		for _, t := range ts {
			if err := w.UpdateRecorded(t); err != nil {
				panic(err)
			}
			var d dbg
			_ = json.Unmarshal(t.Debug, &d)
			ob, _ := json.Marshal(d.Orders)
			if string(ob) != lastOrders {
				for _, o := range d.Orders {
					planner.SetWaypoint(w.State.RoundId, model.Cell(o.Position), o.Mice)
				}
				lastOrders = string(ob)
			}
			p := presets[t.Preset]
			if p == nil {
				p = presets["frontier"]
			}
			start := time.Now()
			moves, _ := planner.Plan(w, p, time.Second)
			planMs = append(planMs, float64(time.Since(start).Microseconds())/1000)
			var rec game.Moves
			_ = json.Unmarshal(t.Moves, &rec)
			recBy := map[string]string{}
			for _, m := range rec.Mice {
				b, _ := json.Marshal(m)
				recBy[m.Id] = string(b)
			}
			cmdBy := map[string]game.CommandMouse{}
			for _, m := range moves.Mice {
				cmdBy[m.Id] = m
				b, _ := json.Marshal(m)
				turns++
				if recBy[m.Id] == string(b) {
					same++
				}
			}
			for _, mo := range w.State.Mice {
				if mo.Hp <= 0 {
					continue
				}
				sp := mo.Speed
				if sp == 0 {
					sp = 8
				}
				tr := planner.Traces[mo.Id]
				c := cmdBy[mo.Id]
				var cls string
				lead := false
				used := len(c.Path)
				switch {
				case c.Heal > 0:
					cls, used = "heal", sp
				case c.Target != "":
					cls, used = "dash", sp
				case tr == nil:
					cls = "noTrace(teleport-wait/jam-hold)"
				default:
					lead = tr.Leader
					role := "member"
					if lead {
						role = "leader"
					}
					switch {
					case tr.Cover:
						cls = "cover(step off sweep/trap)"
					case tr.Planned == 0:
						cls = "noPath:" + tr.Goal
						if tr.Frontier != "" {
							cls += "/" + tr.Frontier
						}
					case tr.Regroup == "wait":
						cls = "regroupWait"
					case tr.AfterTaken < tr.AfterRegroup:
						var by []string
						for k := range tr.TakenBy {
							by = append(by, k)
						}
						sort.Strings(by)
						cls = "trimmed:" + strings.Join(by, "+")
						if tr.AfterTaken == 0 {
							cls = "trimmedToZero:" + strings.Join(by, "+")
						}
					case tr.Regroup == "slow":
						cls = "regroupSlow"
					case tr.Planned < sp:
						cls = "shortPath:" + tr.Goal
						if tr.Frontier != "" {
							cls += "/" + tr.Frontier
						}
					default:
						cls = "full"
					}
					_ = role
				}
				cnt[cls]++
				steps[cls] += sp - used
				if lead {
					lcnt[cls]++
					lsteps[cls] += sp - used
					fmt.Fprintf(out, "%s\t%d\t%s\t%s\t%d\n", w.State.RoundId, w.State.TurnNo, mo.Id[:8], cls, used)
				}
			}
		}
	}
	sort.Float64s(planMs)
	n := len(planMs)
	fmt.Printf("commands identical to recorded: %d/%d\n", same, turns)
	fmt.Printf("plan ms p50 %.0f p95 %.0f max %.0f; >1s %d\n", planMs[n/2], planMs[n*95/100], planMs[n-1], func() int {
		k := 0
		for _, v := range planMs {
			if v > 1000 {
				k++
			}
		}
		return k
	}())
	dump := func(title string, c, s map[string]int) {
		fmt.Println(title)
		var ks []string
		for k := range c {
			ks = append(ks, k)
		}
		sort.Slice(ks, func(i, j int) bool { return s[ks[i]] > s[ks[j]] })
		for _, k := range ks {
			fmt.Printf("  %-44s turns %6d  unused steps %7d\n", k, c[k], s[k])
		}
	}
	dump("ALL MICE", cnt, steps)
	dump("LEADERS", lcnt, lsteps)
}
