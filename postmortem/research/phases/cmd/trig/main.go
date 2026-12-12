// trig: per squad (trip) time series of observable signals at fixed squad
// ages and absolute turns, plus outcome (evacuated mice). Used to find
// switch triggers.
//
// go run ./cmd/trig <recordings dir> > trig.tsv
package main

import (
	"fmt"
	"os"
	"strings"

	"ph/seg"
	"ra/rec"
)

type sq struct {
	round     string
	idx       int
	appear    int
	n         int
	members   map[string]bool
	evac      int
	evacTurns []int
	best      float64 // deepest radius reached so far
	snap      map[int]string
	lastTurn  int
	enemySeen int
	hitsTaken int
}

var checkpoints = []int{100, 150, 200, 250, 300, 350, 400, 450, 500, 600}

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	fmt.Println("round\ttrip\tappear\tn\tevac\tevacTurns\tlastTurn\t" + func() string {
		var h []string
		for _, c := range checkpoints {
			h = append(h, fmt.Sprintf("T%d(best/alive/hp/cheese/gear/enemyFrames)", c))
		}
		return strings.Join(h, "\t")
	}())
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		trips := seg.Trips(r)
		var list []*sq
		last := 0
		for i, fr := range r.Frames {
			for _, l := range fr.Logs {
				if l.Has("evacuated from centre") && last > 0 {
					list[last-1].evac++
					list[last-1].evacTurns = append(list[last-1].evacTurns, fr.TurnNo-1)
				}
			}
			t := trips[i]
			if t == 0 {
				continue
			}
			for len(list) < t {
				list = append(list, &sq{round: r.ID, idx: len(list) + 1, appear: fr.TurnNo, n: len(fr.State.Mice), best: 1e9, snap: map[int]string{}})
			}
			last = t
			s := list[t-1]
			ms := fr.State.Mice
			{
				s.lastTurn = fr.TurnNo
				if len(fr.State.Enemy) > 0 {
					s.enemySeen++
				}
				var hp, ch, gear float64
				for _, m := range ms {
					if d := r.Dist(m.Position); d < s.best {
						s.best = d
					}
					hp += float64(m.HP)
					ch += float64(m.Pocket.Cheese)
					gear += float64(m.Equipment.Armor + m.Equipment.Belt + m.Equipment.Boots + m.Equipment.Cap)
				}
				k := len(ms)
				for _, c := range checkpoints {
					if (os.Getenv("AGE") == "" && fr.TurnNo <= c) || (os.Getenv("AGE") != "" && fr.TurnNo-s.appear <= c) {
						s.snap[c] = fmt.Sprintf("%.0f/%d/%.0f/%.1f/%.1f/%d", s.best, k, hp/float64(k), ch/float64(k), gear/float64(k), s.enemySeen)
					}
				}
			}
		}
		for _, s := range list {
			var cols []string
			for _, c := range checkpoints {
				v, ok := s.snap[c]
				limit := c - 5
				if os.Getenv("AGE") != "" {
					limit = s.appear + c - 5
				}
				if !ok || s.lastTurn < limit {
					if c < s.appear {
						v = "-"
					} else {
						v = "gone"
					}
				}
				cols = append(cols, v)
			}
			et := fmt.Sprint(s.evacTurns)
			fmt.Printf("%s\t%d\t%d\t%d\t%d\t%s\t%d\t%s\n", s.round, s.idx, s.appear, s.n, s.evac, et, s.lastTurn, strings.Join(cols, "\t"))
		}
	}
}
