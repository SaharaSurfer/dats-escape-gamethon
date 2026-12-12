// maze-lattice: floor fraction per lattice class (R room, P pillar, G passage)
// by radial distance bin, pooled over rounds of the given size.
// go run ./cmd/maze-lattice out/maze.gob 823 [binWidth]
package main

import (
	"fmt"
	"os"
	"strconv"

	"ra/maze"
)

func main() {
	rs := maze.Load(os.Args[1])
	size, _ := strconv.Atoi(os.Args[2])
	bw := 20
	if len(os.Args) > 3 {
		bw, _ = strconv.Atoi(os.Args[3])
	}
	type k struct {
		bin int
		cl  byte
	}
	fl := map[k]int{}
	tot := map[k]int{}
	nr := 0
	for _, r := range rs {
		if r.Size != size {
			continue
		}
		nr++
		for i, l := range r.Lab {
			if l == 0 {
				continue
			}
			x, y := i%r.Size, i/r.Size
			kk := k{int(r.Dist(x, y)) / bw, maze.Class(x, y)}
			tot[kk]++
			if l == maze.Floor {
				fl[kk]++
			}
		}
	}
	fmt.Printf("size %d rounds %d; outer %.0f inner %.1f\n", size, nr, rs[len(rs)-1].Outer(), rs[len(rs)-1].Inner())
	fmt.Println("dist\tR n\tR floor\tP n\tP floor\tG n\tG floor\tall n\tall floor")
	for b := 0; b*bw < size; b++ {
		fmt.Printf("%d-%d", b*bw, b*bw+bw-1)
		an, af := 0, 0
		for _, c := range []byte{'R', 'P', 'G'} {
			n, f := tot[k{b, c}], fl[k{b, c}]
			an += n
			af += f
			fmt.Printf("\t%d\t%s", n, pct(f, n))
		}
		fmt.Printf("\t%d\t%s\n", an, pct(af, an))
	}
}

func pct(a, b int) string {
	if b == 0 {
		return "-"
	}
	return fmt.Sprintf("%.3f", float64(a)/float64(b))
}
