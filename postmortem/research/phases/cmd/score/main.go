// score: reconstruct each round's score from the team log (kills, evacuations,
// trip penalties), attributed to trips (squads). Verifies the formula
// ceil(S*0.005*L) and whether evacuated mice earn +1.
//
// go run ./cmd/score <recordings dir> > score.tsv
package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"time"

	"ra/rec"
)

type trip struct {
	idx            int
	appear, end    int
	start          time.Time
	members        map[string]bool
	kills, evac    int
	coins, pen, L  int
	deathsHit      int
	deathsOther    int
	recalled       int
	scoreAtStart   int
	scoreAtEnd     int
	ended          bool
}

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	fmt.Println("round\ttrip\tappear\tend\tn\tkills\tevacMice\tcoins\tdeathsHit\tdeathsOther\trecalled\tpenaltyL\tpenalty\tnet\tscoreBefore\tscoreAfter\tformulaOK")
	var all []string
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		// squads from frames
		bySquad := map[string]*trip{}
		var trips []*trip
		for _, fr := range r.Frames {
			var fresh []string
			for _, m := range fr.State.Mice {
				if bySquad[m.ID] == nil {
					fresh = append(fresh, m.ID)
				}
			}
			if len(fresh) > 0 {
				t := &trip{idx: len(trips) + 1, appear: fr.TurnNo, start: fr.Received, members: map[string]bool{}}
				for _, id := range fresh {
					t.members[id] = true
					bySquad[id] = t
				}
				trips = append(trips, t)
			}
			for _, m := range fr.State.Mice {
				bySquad[m.ID].end = fr.TurnNo
			}
		}
		// turn for a log time
		turnOf := func(tm time.Time) int {
			i := sort.Search(len(r.Frames), func(i int) bool { return r.Frames[i].Received.After(tm) })
			if i >= len(r.Frames) {
				return -1
			}
			return r.Frames[i].TurnNo - 1
		}
		cur := func(tm time.Time) *trip {
			var c *trip
			for _, t := range trips {
				if !t.start.After(tm.Add(2 * time.Second)) {
					c = t
				}
			}
			return c
		}
		S := 0
		bad := 0
		for _, l := range r.Logs {
			id := l.MouseID()
			t := bySquad[id]
			if t == nil {
				t = cur(l.Time)
			}
			if t == nil {
				continue
			}
			switch {
			case l.Has("killed enemy"):
				S++
				t.kills++
			case l.Has("evacuated from centre"):
				c := l.Ints()[0]
				S += 15 * c
				t.evac++
				t.coins += c
			case l.Has("was killed by a hit"):
				t.deathsHit++
			case l.Has("died at") && !l.Has("dropped"):
			case l.Has("fell into a hatch") && l.Has("died"), l.Has("crushed by a rolling ball"), l.Has("died from overstaying"):
				t.deathsOther++
			case l.Has("trip lost"):
				ints := l.Ints()
				L, p := ints[0], -ints[1]
				if p < 0 {
					p = -p
				}
				want := int(math.Ceil(float64(S) * 0.005 * float64(L)))
				if want != p {
					bad++
					fmt.Fprintf(os.Stderr, "%s penalty mismatch S=%d L=%d logged=%d want=%d\n", r.ID, S, L, p, want)
				}
				S -= p
				t.pen += p
				t.L = L
			case strings.HasPrefix(l.Message, "recalled "):
				t.recalled += l.Ints()[0]
			}
			if l.Has("(total ") {
				ints := l.Ints()
				tot := ints[len(ints)-1]
				if tot != S {
					fmt.Fprintf(os.Stderr, "%s total mismatch at %s: log %d mine %d (turn %d)\n", r.ID, l.Time.Format("15:04:05"), tot, S, turnOf(l.Time))
					S = tot
				}
			}
		}
		// recompute running score per trip in trip order
		run := 0
		for _, t := range trips {
			t.scoreAtStart = run
			run += t.kills + 15*t.coins - t.pen
			t.scoreAtEnd = run
			fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%v\n", r.ID, t.idx, t.appear, t.end, len(t.members), t.kills, t.evac, t.coins, t.deathsHit, t.deathsOther, t.recalled, t.L, t.pen, t.kills+15*t.coins-t.pen, t.scoreAtStart, t.scoreAtEnd, bad == 0)
		}
		all = append(all, fmt.Sprintf("%s\tfinal=%d\ttrips=%d\tpenaltyMismatches=%d", r.ID, S, len(trips), bad))
	}
	fmt.Println()
	for _, s := range all {
		fmt.Println("#", s)
	}
}
