// segcheck: compare frame-based trip segmentation with the log's respawn count.
package main

import (
	"fmt"
	"os"

	"ph/seg"
	"ra/rec"
)

func main() {
	rounds, _ := rec.LoadAll(os.Args[1], nil)
	tot, resp := 0, 0
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		t := seg.Trips(r)
		max := 0
		for _, v := range t {
			if v > max {
				max = v
			}
		}
		n := 0
		for _, l := range r.Logs {
			if l.Has("respawned") && l.Has("respawn room") {
				n++
			}
		}
		tot += max
		resp += n + 1
		fmt.Println(r.ID, max, n+1)
	}
	fmt.Println("total", tot, resp)
}
