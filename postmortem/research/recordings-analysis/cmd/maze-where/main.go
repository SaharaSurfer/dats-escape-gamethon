// maze-where: per round, the 40x40 windows (step 20) with most observed cells
// whose centre-distance is in [dmin,dmax).
// go run ./cmd/maze-where out/maze.gob dmin dmax [top]
package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"

	"ra/maze"
)

func main() {
	rs := maze.Load(os.Args[1])
	dmin, _ := strconv.ParseFloat(os.Args[2], 64)
	dmax, _ := strconv.ParseFloat(os.Args[3], 64)
	top := 10
	if len(os.Args) > 4 {
		top, _ = strconv.Atoi(os.Args[4])
	}
	type w struct {
		id      string
		x, y, n int
	}
	var ws []w
	for _, r := range rs {
		cnt := map[[2]int]int{}
		for i, l := range r.Lab {
			if l == 0 {
				continue
			}
			x, y := i%r.Size, i/r.Size
			d := r.Dist(x, y)
			if d < dmin || d >= dmax {
				continue
			}
			cnt[[2]int{x / 20, y / 20}]++
		}
		for k := range cnt {
			n := cnt[k] + cnt[[2]int{k[0] + 1, k[1]}] + cnt[[2]int{k[0], k[1] + 1}] + cnt[[2]int{k[0] + 1, k[1] + 1}]
			ws = append(ws, w{r.ID, k[0] * 20, k[1] * 20, n})
		}
	}
	sort.Slice(ws, func(i, j int) bool { return ws[i].n > ws[j].n })
	for i := 0; i < top && i < len(ws); i++ {
		fmt.Printf("%s x=%d..%d y=%d..%d n=%d\n", ws[i].id, ws[i].x, ws[i].x+39, ws[i].y, ws[i].y+39, ws[i].n)
	}
}
