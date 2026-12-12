// maze-roomwalls: list interior room cells that are walls (lattice exceptions).
// go run ./cmd/maze-roomwalls out/maze.gob <round-prefix>
package main

import (
	"fmt"
	"math"
	"os"
	"strings"

	"ra/maze"
)

func main() {
	for _, r := range maze.Load(os.Args[1]) {
		if !strings.HasPrefix(r.ID, os.Args[2]) {
			continue
		}
		for i, l := range r.Lab {
			x, y := i%r.Size, i/r.Size
			d := r.Dist(x, y)
			if l != maze.Wall || maze.Class(x, y) != 'R' || d < 12 || d >= r.Outer()-9 || math.Abs(d-r.Inner()) <= 10 {
				continue
			}
			fmt.Printf("[%d,%d] d=%.1f ang=%.1f t%d\n", x, y, d, r.Angle(x, y), r.Turn[i])
		}
	}
}
