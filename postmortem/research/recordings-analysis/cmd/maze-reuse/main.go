// maze-reuse: cross-round terrain agreement, identity transform.
// go run ./cmd/maze-reuse out/maze.gob
// For each pair of rounds of equal size: overlap / agree on (a) all cells,
// (b) "informative" cells = passage(G) cells with d < outer-7, |d-inner| > 7.
// kappa = (agree-baseline)/(1-baseline), baseline from both rounds' marginals.
package main

import (
	"fmt"
	"os"

	"ra/maze"
)

func informative(r *maze.Round, x, y int) bool {
	// passage cells away from the ring corridors and their walls
	d := r.Dist(x, y)
	return maze.Class(x, y) == 'G' && d < r.Outer()-7 && (d < r.Inner()-7 || d > r.Inner()+7)
}

func main() {
	rs := maze.Load(os.Args[1])
	type cell struct{ i int }
	fmt.Println("A\tB\tallOv\tallAgree\tinfOv\tinfAgree\tinfBaseline\tkappa")
	for a := 0; a < len(rs); a++ {
		for b := a + 1; b < len(rs); b++ {
			A, B := rs[a], rs[b]
			if A.Size != B.Size {
				continue
			}
			ov, ag, iov, iag := 0, 0, 0, 0
			// marginal wall rates on informative overlap for baseline
			wa, wb := 0, 0
			for i, la := range A.Lab {
				if la == 0 || B.Lab[i] == 0 {
					continue
				}
				ov++
				if la == B.Lab[i] {
					ag++
				}
				x, y := i%A.Size, i/A.Size
				if informative(A, x, y) {
					iov++
					if la == B.Lab[i] {
						iag++
					}
					if la == maze.Wall {
						wa++
					}
					if B.Lab[i] == maze.Wall {
						wb++
					}
				}
			}
			base := 0.0
			if iov > 0 {
				pa, pb := float64(wa)/float64(iov), float64(wb)/float64(iov)
				base = pa*pb + (1-pa)*(1-pb)
			}
			kappa := 0.0
			if base < 1 {
				kappa = (frac(iag, iov) - base) / (1 - base)
			}
			fmt.Printf("%s\t%s\t%d\t%.3f\t%d\t%.3f\t%.3f\t%.2f\n", A.ID, B.ID, ov, frac(ag, ov), iov, frac(iag, iov), base, kappa)
		}
	}
}

func frac(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}
