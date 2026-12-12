// maze-raster: ASCII window of one round's observed terrain.
// go run ./cmd/maze-raster out/maze.gob <round-prefix> x0 y0 x1 y1
// '.' floor '#' wall '?' unseen. Column/row headers give x mod 10 / y.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"ra/maze"
)

func main() {
	rs := maze.Load(os.Args[1])
	a := func(i int) int { v, _ := strconv.Atoi(os.Args[i]); return v }
	x0, y0, x1, y1 := a(3), a(4), a(5), a(6)
	for _, r := range rs {
		if !strings.HasPrefix(r.ID, os.Args[2]) {
			continue
		}
		fmt.Printf("round %s x=%d..%d y=%d..%d (centre %.0f)\n", r.ID, x0, x1, y0, y1, r.C())
		fmt.Print("      ")
		for x := x0; x <= x1; x++ {
			fmt.Print(x % 10)
		}
		fmt.Println()
		lines := strings.Split(r.Raster(x0, y0, x1, y1), "\n")
		for i, l := range lines {
			if l == "" {
				continue
			}
			fmt.Printf("%5d %s\n", y0+i, l)
		}
	}
}
