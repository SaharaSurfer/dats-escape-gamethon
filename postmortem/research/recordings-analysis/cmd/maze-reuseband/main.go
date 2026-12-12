// maze-reuseband: pooled cross-round agreement of passage (G) and pillar (P)
// cells by centre distance, over pairs of 823 rounds from DIFFERENT maps
// (excluding the 18516-18518 group, which shares one map).
// go run ./cmd/maze-reuseband out/maze.gob [binWidth]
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
	bw := 10
	if len(os.Args) > 2 {
		bw, _ = strconv.Atoi(os.Args[2])
	}
	same := func(a, b string) bool {
		g := func(s string) bool {
			return strings.HasPrefix(s, "18516") || strings.HasPrefix(s, "18517") || strings.HasPrefix(s, "18518")
		}
		return g(a) && g(b)
	}
	type acc struct{ n, ag, wa, wb int }
	bins := map[[2]int]*acc{}
	for a := 0; a < len(rs); a++ {
		for b := a + 1; b < len(rs); b++ {
			A, B := rs[a], rs[b]
			if A.Size != 823 || B.Size != 823 || same(A.ID, B.ID) {
				continue
			}
			for i, la := range A.Lab {
				lb := B.Lab[i]
				if la == 0 || lb == 0 {
					continue
				}
				x, y := i%A.Size, i/A.Size
				c := maze.Class(x, y)
				if c == 'R' {
					continue
				}
				k := [2]int{int(A.Dist(x, y)) / bw, int(c)}
				s := bins[k]
				if s == nil {
					s = &acc{}
					bins[k] = s
				}
				s.n++
				if la == lb {
					s.ag++
				}
				if la == maze.Wall {
					s.wa++
				}
				if lb == maze.Wall {
					s.wb++
				}
			}
		}
	}
	fmt.Println("dist\tclass\tpairCells\tagree\tbaseline\tkappa")
	for d := 0; d*bw < 420; d++ {
		for _, c := range []byte{'G', 'P'} {
			s := bins[[2]int{d, int(c)}]
			if s == nil || s.n == 0 {
				continue
			}
			pa, pb := float64(s.wa)/float64(s.n), float64(s.wb)/float64(s.n)
			base := pa*pb + (1-pa)*(1-pb)
			ag := float64(s.ag) / float64(s.n)
			k := 0.0
			if base < 1 {
				k = (ag - base) / (1 - base)
			}
			fmt.Printf("%d-%d\t%c\t%d\t%.3f\t%.3f\t%.2f\n", d*bw, d*bw+bw-1, c, s.n, ag, base, k)
		}
	}
}
