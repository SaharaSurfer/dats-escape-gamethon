// summary: per-round inventory and a check that team-log lines land on the
// right frame (hatch log cell == move result position with reason "trap").
package main

import (
	"fmt"
	"os"

	"ra/rec"
)

func main() {
	dir := os.Args[1]
	rounds, err := rec.LoadAll(dir, nil)
	if err != nil {
		panic(err)
	}
	fmt.Println("round\tserver\tsize\tfiles\tframes\tfirst\tlast\tgaps\tlogs\torphans\thatchLogMatch\thatchLogMiss")
	totM, totX := 0, 0
	for _, r := range rec.Sorted(rounds) {
		gaps := 0
		for i := 1; i < len(r.Frames); i++ {
			if r.Frames[i].TurnNo != r.Frames[i-1].TurnNo+1 {
				gaps++
			}
		}
		match, miss := 0, 0
		for _, fr := range r.Frames {
			for _, l := range fr.Logs {
				if !(l.Has("fell into a hatch") || l.Has("absorbing hatch trap")) {
					continue
				}
				cs := l.Cells()
				if len(cs) == 0 {
					continue
				}
				ok := false
				for _, m := range fr.State.Moves {
					if m.MouseID == l.MouseID() && m.Position == cs[0] {
						ok = true
					}
				}
				if ok {
					match++
				} else {
					miss++
				}
			}
		}
		totM += match
		totX += miss
		first, last := 0, 0
		if len(r.Frames) > 0 {
			first, last = r.Frames[0].TurnNo, r.Frames[len(r.Frames)-1].TurnNo
		}
		fmt.Printf("%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", r.ID, r.Server, r.Size, len(r.Files), len(r.Frames), first, last, gaps, len(r.Logs), len(r.Orphans), match, miss)
	}
	fmt.Fprintf(os.Stderr, "rounds=%d hatch log/move match=%d miss=%d\n", len(rounds), totM, totX)
}
