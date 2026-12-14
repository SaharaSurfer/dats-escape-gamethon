// stalls finds episodes of >= 60 turns in which no live mouse got nearer
// the exit (radius) than the squad's best so far, and summarises what the
// mice were doing (recorded debug-note goals) during them.
package main

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strings"

	"pf/rec"
)

var noteRe = regexp.MustCompile(`^([0-9a-f-]{36}): (\S+)`)

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	minLen := 60
	totEp, totTurns, totMT := 0, 0, 0
	type ep struct {
		round              string
		from, to           int
		mt                 int
		best               float64
		goals              map[string]int
		steps, fresh, seen int
	}
	var eps []ep
	var gS, gF int
	for _, r := range rec.Sorted(rounds) {
		c := r.Centre()
		walked := map[rec.Cell]bool{}
		known := map[rec.Cell]bool{}
		by := map[int]*rec.Frame{}
		for _, f := range r.Frames {
			by[f.TurnNo] = f
		}
		allSteps, allFresh, allSeen := 0, 0, 0
		best := math.Inf(1)
		since := -1
		var cur *ep
		flush := func(end int) {
			if cur != nil && end-cur.from >= minLen {
				cur.to = end
				eps = append(eps, *cur)
			}
			cur = nil
		}
		prevAlive := 0
		for _, f := range r.Frames {
			st, fr, sn := 0, 0, 0
			for _, c := range f.State.Cells {
				if !known[c] {
					known[c] = true
					sn++
				}
			}
			if nx := by[f.TurnNo+1]; nx != nil {
				res := map[string]int{}
				for _, m := range nx.State.Moves {
					res[m.MouseID] = m.Steps
				}
				for _, cm := range f.Command.Mice {
					for i, c := range cm.Path {
						if i >= res[cm.ID] {
							break
						}
						st++
						if !walked[c] {
							walked[c] = true
							fr++
						}
					}
				}
			}
			allSteps += st
			allFresh += fr
			allSeen += sn
			if cur != nil {
				cur.steps += st
				cur.fresh += fr
				cur.seen += sn
			}
			alive := 0
			d := math.Inf(1)
			for _, m := range f.State.Mice {
				if m.HP > 0 {
					alive++
					dx, dy := float64(m.Position[0]-c[0]), float64(m.Position[1]-c[1])
					d = math.Min(d, math.Sqrt(dx*dx+dy*dy))
				}
			}
			if alive == 0 || prevAlive == 0 { // new squad: reset
				best, since = math.Inf(1), f.TurnNo
				flush(f.TurnNo)
			}
			prevAlive = alive
			if alive == 0 {
				continue
			}
			if d < best-0.5 {
				best, since = d, f.TurnNo
				flush(f.TurnNo)
				continue
			}
			if cur == nil {
				cur = &ep{round: r.ID, from: since, best: best, goals: map[string]int{}}
			}
			cur.mt += alive
			for _, l := range strings.Split(f.Note, "\n") {
				if m := noteRe.FindStringSubmatch(l); m != nil {
					g := m[2]
					if strings.Contains(l, "after a jam") {
						g = "hold-jam"
					}
					cur.goals[g]++
				}
			}
		}
		gS += allSteps
		gF += allFresh
		if len(r.Frames) > 0 {
			flush(r.Frames[len(r.Frames)-1].TurnNo)
		}
	}
	sort.Slice(eps, func(i, j int) bool { return eps[i].to-eps[i].from > eps[j].to-eps[j].from })
	agg := map[string]int{}
	var S, Fr, Sn int
	for _, e := range eps {
		totEp++
		totTurns += e.to - e.from
		totMT += e.mt
		S += e.steps
		Fr += e.fresh
		Sn += e.seen
		for k, v := range e.goals {
			agg[k] += v
		}
	}
	fmt.Printf("in episodes: steps walked %d, of them onto never-walked cells %d (%.0f%%), new floor cells seen %d (%.1f per squad-turn)\n", S, Fr, 100*float64(Fr)/float64(S), Sn, float64(Sn)/float64(totTurns))
	fmt.Printf("episodes >= %d turns with no new closest approach: %d, %d squad-turns, %d mouse-turns\n", minLen, totEp, totTurns, totMT)
	var ks []string
	for k := range agg {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool { return agg[ks[i]] > agg[ks[j]] })
	for _, k := range ks {
		fmt.Printf("  %-14s %6d\n", k, agg[k])
	}
	fmt.Printf("whole corpus: steps %d fresh %d (%.0f%%)\n", gS, gF, 100*float64(gF)/float64(gS))
	fz, fzT, fzMT := 0, 0, 0
	for _, e := range eps {
		if float64(e.steps) < 1.0*float64(e.mt) {
			fz++
			fzT += e.to - e.from
			fzMT += e.mt
			fmt.Printf("FROZEN %s %d-%d (%d turns) mouse-turns %d steps %d best r=%.0f goals %v\n", e.round, e.from, e.to, e.to-e.from, e.mt, e.steps, e.best, e.goals)
		}
	}
	fmt.Printf("frozen episodes (<1 step per mouse-turn): %d, %d squad-turns, %d mouse-turns\n", fz, fzT, fzMT)
	fmt.Println("longest 25:")
	for i, e := range eps {
		if i >= 25 {
			break
		}
		var top []string
		for k, v := range e.goals {
			top = append(top, fmt.Sprintf("%s=%d", k, v))
		}
		sort.Slice(top, func(a, b int) bool {
			var x, y int
			fmt.Sscanf(top[a][strings.Index(top[a], "=")+1:], "%d", &x)
			fmt.Sscanf(top[b][strings.Index(top[b], "=")+1:], "%d", &y)
			return x > y
		})
		if len(top) > 5 {
			top = top[:5]
		}
		fmt.Printf("    steps %d fresh %d (%.0f%%) seen %d\n", e.steps, e.fresh, 100*float64(e.fresh)/float64(max(1, e.steps)), e.seen)
		fmt.Printf("  %s turns %d-%d (%d) best r=%.0f mouse-turns %d: %s\n", e.round, e.from, e.to, e.to-e.from, e.best, e.mt, strings.Join(top, " "))
	}
}
