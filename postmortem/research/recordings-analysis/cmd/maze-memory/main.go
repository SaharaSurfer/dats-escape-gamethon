// maze-memory: for rounds that replay an earlier map (maze.Groups), how much
// of what the round saw (all of it, and what it first saw after turn 100)
// was already in the union of EARLIER rounds of the same map, and did it agree?
// go run ./cmd/maze-memory out/maze.gob
package main

import (
	"fmt"
	"os"

	"ra/maze"
)

func main() {
	rs := maze.Load(os.Args[1])
	atlas := map[string][]uint8{}
	fmt.Println("round\tobserved\tinAtlas\tagree\tafterT100\tafterT100InAtlas\tagree")
	for _, r := range rs { // sorted by ID = chronological
		k := maze.GroupKey(r.ID)
		if k == r.ID {
			continue
		}
		a := atlas[k]
		if a == nil {
			a = make([]uint8, len(r.Lab))
			atlas[k] = a
		}
		n, in, ag, n1, in1, ag1 := 0, 0, 0, 0, 0, 0
		for i, l := range r.Lab {
			if l == 0 {
				continue
			}
			n++
			late := r.Turn[i] > 100
			if late {
				n1++
			}
			if a[i] != 0 {
				in++
				if late {
					in1++
				}
				if a[i] == l {
					ag++
					if late {
						ag1++
					}
				}
			}
		}
		fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\n", r.ID, n, in, ag, n1, in1, ag1)
		for i, l := range r.Lab {
			if l != 0 && a[i] == 0 {
				a[i] = l
			}
		}
	}
}
