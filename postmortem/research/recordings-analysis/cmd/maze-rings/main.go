// maze-rings: openings through the four ring walls, per round.
// go run ./cmd/maze-rings out/maze.gob
//
// Wall line radii (floor(d)) on 823 maps, measured by maze-lattice at
// 1-cell bins: 195 (floor fraction 0.20) and 202 (0.20) around the inner
// ring corridor (196-200); 390 (0.17) and 396 (0.24) around the outer ring
// corridor (391-395). 911 maps: same offsets from Inner()/Outer().
//
// An opening = 4-connected component of observed floor in the 4-cell band
// from the wall line away from the corridor, that touches a floor cell on
// the corridor side and reaches the band's far edge. The corridor itself is
// excluded so it cannot merge openings. Coverage = 1-degree sectors with at
// least one observed cell on the wall line (visibility-biased: squads look
// at the walls where they cross them).
package main

import (
	"fmt"
	"math"
	"os"
	"sort"

	"ra/maze"
)

type wall struct {
	name string
	line func(*maze.Round) int
	s    int // +1: corridor at larger d; -1: at smaller d
}

func main() {
	rs := maze.Load(os.Args[1])
	walls := []wall{
		{"inner-in", func(r *maze.Round) int { return int(r.Inner()) - 3 }, +1},  // 195
		{"inner-out", func(r *maze.Round) int { return int(r.Inner()) + 4 }, -1}, // 202
		{"outer-in", func(r *maze.Round) int { return int(r.Outer()) - 3 }, +1},  // 390
		{"outer-out", func(r *maze.Round) int { return int(r.Outer()) + 3 }, -1}, // 396
	}
	fmt.Println("round\twall\tline\tcoveredDeg\topenings\tangles")
	tot := map[string][2]float64{}
	allAngles := map[string][]float64{}
	for _, r := range rs {
		for _, w := range walls {
			L := w.line(r)
			far := L - 3*w.s
			lo, hi := L, far
			if lo > hi {
				lo, hi = hi, lo
			}
			fd := func(x, y int) int { return int(r.Dist(x, y)) }
			inA := func(x, y int) bool { d := fd(x, y); return d >= lo && d <= hi }
			comp := map[int]bool{}
			var openings []float64
			cov := map[int]bool{}
			for i, l := range r.Lab {
				if l == 0 {
					continue
				}
				x, y := i%r.Size, i/r.Size
				if fd(x, y) == L {
					cov[int(r.Angle(x, y))] = true
				}
				if l != maze.Floor || !inA(x, y) || comp[i] {
					continue
				}
				stack := []int{i}
				comp[i] = true
				touchCorr, touchFar := false, false
				var sx, sy float64
				n := 0
				for len(stack) > 0 {
					j := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					jx, jy := j%r.Size, j/r.Size
					dj := fd(jx, jy)
					if dj == far {
						touchFar = true
					}
					if dj == L {
						sx += float64(jx)
						sy += float64(jy)
						n++
					}
					for _, dd := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
						nx, ny := jx+dd[0], jy+dd[1]
						if !r.In(nx, ny) || r.At(nx, ny) != maze.Floor {
							continue
						}
						if (fd(nx, ny)-L)*w.s > 0 {
							touchCorr = true
							continue
						}
						if !inA(nx, ny) {
							continue
						}
						k := r.Idx(nx, ny)
						if !comp[k] {
							comp[k] = true
							stack = append(stack, k)
						}
					}
				}
				if touchCorr && touchFar && n > 0 {
					openings = append(openings, r.Angle(int(sx/float64(n)), int(sy/float64(n))))
				}
			}
			sort.Float64s(openings)
			t := tot[w.name]
			t[0] += float64(len(cov))
			t[1] += float64(len(openings))
			tot[w.name] = t
			allAngles[w.name] = append(allAngles[w.name], openings...)
			fmt.Printf("%s\t%s\t%d\t%d\t%d\t", r.ID, w.name, L, len(cov), len(openings))
			for _, a := range openings {
				fmt.Printf("%.1f ", a)
			}
			fmt.Println()
		}
	}
	fmt.Println("\n# totals: wall, covered degree-sectors summed over rounds, openings, openings per 360 covered degrees")
	for _, w := range walls {
		t := tot[w.name]
		fmt.Printf("%s\t%.0f\t%.0f\t%.2f per 360deg\n", w.name, t[0], t[1], t[1]/t[0]*360)
	}
	fmt.Println("\n# angle phase tests (Rayleigh R of k*angle); ~1/sqrt(n) = no k-fold regularity, 1 = all at same phase")
	for _, w := range walls {
		as := allAngles[w.name]
		fmt.Printf("%s n=%d (1/sqrt(n)=%.2f)", w.name, len(as), 1/math.Sqrt(float64(len(as))))
		for _, k := range []float64{4, 6, 8, 10, 12, 16, 24, 36} {
			var c, s float64
			for _, a := range as {
				c += math.Cos(a * k * math.Pi / 180)
				s += math.Sin(a * k * math.Pi / 180)
			}
			fmt.Printf("  k%.0f:%.2f", k, math.Hypot(c, s)/float64(len(as)))
		}
		fmt.Println()
	}
}
