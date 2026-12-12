// ball-active: distribution of traps[].active per round.
package main

import (
	"fmt"
	"os"

	"ra/bl"
	"ra/rec"
)

func main() {
	rounds, _ := rec.LoadAll(os.Args[1], nil)
	for _, r := range rec.Sorted(rounds) {
		ix := bl.NewIndex(r)
		c := map[int]int{}
		for _, ss := range ix.SightsTurn {
			for _, s := range ss {
				c[s.Active]++
			}
		}
		fmt.Printf("%s absent=%d false=%d true=%d\n", r.ID, c[-1], c[0], c[1])
	}
}
