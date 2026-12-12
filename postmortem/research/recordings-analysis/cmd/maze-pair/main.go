// maze-pair: list overlapping passage cells (as in maze-reuse "informative")
// of two rounds, with labels; disagreements marked '!'.
// go run ./cmd/maze-pair out/maze.gob <roundA-prefix> <roundB-prefix>
package main

import (
	"fmt"
	"os"
	"strings"

	"ra/maze"
)

func main() {
	rs := maze.Load(os.Args[1])
	var A, B *maze.Round
	for _, r := range rs {
		if strings.HasPrefix(r.ID, os.Args[2]) {
			A = r
		}
		if strings.HasPrefix(r.ID, os.Args[3]) {
			B = r
		}
	}
	for i, la := range A.Lab {
		lb := B.Lab[i]
		if la == 0 || lb == 0 {
			continue
		}
		x, y := i%A.Size, i/A.Size
		d := A.Dist(x, y)
		if maze.Class(x, y) != 'G' || d >= A.Outer()-7 || (d >= A.Inner()-7 && d <= A.Inner()+7) {
			continue
		}
		m := " "
		if la != lb {
			m = "!"
		}
		fmt.Printf("%s [%d,%d] d=%.0f ang=%.1f A=%d(t%d) B=%d(t%d)\n", m, x, y, d, A.Angle(x, y), la, A.Turn[i], lb, B.Turn[i])
	}
}
