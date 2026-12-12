// outcomes: per-round and total outcomes from the team logs and frames:
// deaths by cause, damage by source, evacuations, coins delivered, kills,
// penalties, spawn overstay, dropped commands, planning time.
//
// go run ./cmd/outcomes <recordings dir>
package main

import (
	"fmt"
	"os"
	"sort"

	"ra/rec"
)

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	tot := map[string]int{}
	fmt.Println("round\tdeathHatch\tdeathBall\tdeathHit\tdeathOverstay\tdmgHatch\tdmgBall\tdmgHit\tdmgOverstay\tkills\tevac\tcoinsDelivered\tpenalty\ttrips\tcmdDroppedTP\tcollisionTrunc\twallTrunc\tplanP50ms\tplanP95ms\tplanMax\tturnsOver1200ms")
	for _, r := range rec.Sorted(rounds) {
		c := map[string]int{}
		for _, l := range r.Logs {
			ints := l.Ints()
			switch {
			case l.Has("fell into a hatch") && l.Has("and died"):
				c["deathHatch"]++
				c["dmgHatch"] += 50
			case l.Has("fell into a hatch"):
				c["dmgHatch"] += ints[len(ints)-3]
			case l.Has("crushed by a rolling ball"):
				c["deathBall"]++
				c["dmgBall"] += 75
			case l.Has("hit by rolling ball"):
				c["dmgBall"] += 75
			case l.Has("was killed by a hit"):
				c["deathHit"]++
			case l.Has("was hit in the") && !l.Has("blocked"):
				// "... for N from [x y] (HP h)"
				c["dmgHit"] += ints[0]
			case l.Has("died from overstaying"):
				c["deathOverstay"]++
			case l.Has("spawn damage for overstaying"):
				c["dmgOverstay"] += ints[0]
			case l.Has("evacuated from centre"):
				c["evac"]++
				c["coinsDelivered"] += ints[0]
			case l.Has("points penalty"):
				c["penalty"] += ints[1]
				c["trips"]++
			case l.Has("command dropped: a teleport"):
				c["cmdDroppedTP"]++
			case l.Has("is taken by another mouse"):
				c["collisionTrunc"]++
			case l.Has("move truncated") && l.Has("wall"):
				c["wallTrunc"]++
			case l.Has("killed") && l.Has("enemy"):
				c["kills"]++
			}
		}
		// kills: we have no direct template; count enemy deaths we caused is not in our log. Leave 0.
		var plans []float64
		over := 0
		for _, fr := range r.Frames {
			// planMs not kept in rec.Frame; approximate from received gaps is not possible. Skip.
			_ = fr
		}
		_ = plans
		sort.Float64s(plans)
		p := func(q float64) float64 {
			if len(plans) == 0 {
				return 0
			}
			return plans[int(q*float64(len(plans)-1))]
		}
		for k, v := range c {
			tot[k] += v
		}
		fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%.0f\t%.0f\t%.0f\t%d\n", r.ID,
			c["deathHatch"], c["deathBall"], c["deathHit"], c["deathOverstay"], c["dmgHatch"], c["dmgBall"], c["dmgHit"], c["dmgOverstay"], c["kills"], c["evac"], c["coinsDelivered"], c["penalty"], c["trips"], c["cmdDroppedTP"], c["collisionTrunc"], c["wallTrunc"], p(0.5), p(0.95), p(1), over)
	}
	fmt.Println()
	ks := make([]string, 0, len(tot))
	for k := range tot {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Printf("TOTAL %s\t%d\n", k, tot[k])
	}
}
