// maze-lattice-rounds: per round, lattice-class floor rates in the maze
// interior (12 <= d < outer-9, |d-inner| > 10) and in the rim (d >= outer+4).
// go run ./cmd/maze-lattice-rounds out/maze.gob
package main

import (
	"fmt"
	"math"
	"os"

	"ra/maze"
)

func main() {
	rs := maze.Load(os.Args[1])
	fmt.Println("round\tR n\tR wall\tP n\tP floor\tG n\tG floor\trim n\trim floor\tmaxd")
	for _, r := range rs {
		var n, f [3]int
		rn, rf := 0, 0
		maxd := 0.0
		for i, l := range r.Lab {
			if l == 0 {
				continue
			}
			x, y := i%r.Size, i/r.Size
			d := r.Dist(x, y)
			if d > maxd {
				maxd = d
			}
			if d >= r.Outer()+4 {
				rn++
				if l == maze.Floor {
					rf++
				}
				continue
			}
			if d < 12 || d >= r.Outer()-9 || math.Abs(d-r.Inner()) <= 10 {
				continue
			}
			k := map[byte]int{'R': 0, 'P': 1, 'G': 2}[maze.Class(x, y)]
			n[k]++
			if l == maze.Floor {
				f[k]++
			}
		}
		fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%.0f\n", r.ID, n[0], n[0]-f[0], n[1], f[1], n[2], f[2], rn, rf, maxd)
	}
}
