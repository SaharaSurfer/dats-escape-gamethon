// maze-template: the part of the 823 map that is identical across maps.
// go run ./cmd/maze-template out/maze.gob
//
// Builds, per cell, the floor/wall votes over the 55 distinct 823 maps
// (reused-map groups merged). A cell is "template" when >=2 maps observed it
// and all agree. Reports per 1-cell distance ring: cells seen by >=2 maps,
// unanimous fraction. Then lists openings (floor runs) in the inner ring's
// outer wall (d in [200.5,202)) and the outer ring's outer wall (d in
// [395.5,397.5)) as angular intervals, with how many maps confirm them.
package main

import (
	"fmt"
	"math"
	"os"
	"sort"

	"ra/maze"
)

func main() {
	all := maze.Maps(maze.Load(os.Args[1]))
	var rs []*maze.Round
	for _, r := range all {
		if r.Size == 823 {
			rs = append(rs, r)
		}
	}
	S := 823
	fl := make([]uint8, S*S)
	wl := make([]uint8, S*S)
	for _, r := range rs {
		for i, l := range r.Lab {
			if l == maze.Floor {
				fl[i]++
			} else if l == maze.Wall {
				wl[i]++
			}
		}
	}
	R0 := rs[0]
	type acc struct{ n, unan int }
	byd := map[int]*acc{}
	for i := range fl {
		if int(fl[i])+int(wl[i]) < 2 {
			continue
		}
		x, y := i%S, i/S
		d := int(R0.Dist(x, y))
		if byd[d] == nil {
			byd[d] = &acc{}
		}
		byd[d].n++
		if fl[i] == 0 || wl[i] == 0 {
			byd[d].unan++
		}
	}
	fmt.Println("## cells seen by >=2 maps, unanimous fraction, by distance (1-cell)")
	for d := 0; d <= 410; d++ {
		a := byd[d]
		if a == nil {
			continue
		}
		if d < 15 || (d >= 185 && d <= 215) || d >= 380 {
			fmt.Printf("%d\t%d\t%.3f\n", d, a.n, float64(a.unan)/float64(a.n))
		}
	}
	openings := func(name string, lo, hi float64) {
		// per 0.25 degree bins: floor votes, wall votes
		const nb = 1440
		f := make([]int, nb)
		w := make([]int, nb)
		mc := make([]int, nb) // max maps observing a cell in bin
		for i := range fl {
			x, y := i%S, i/S
			d := R0.Dist(x, y)
			if d < lo || d >= hi {
				continue
			}
			b := int(R0.Angle(x, y)*4) % nb
			// a bin is open if some cell in it is floor in the majority
			if fl[i] > wl[i] {
				f[b]++
			} else if wl[i] > fl[i] {
				w[b]++
			}
			if int(fl[i]+wl[i]) > mc[b] {
				mc[b] = int(fl[i] + wl[i])
			}
		}
		// runs of bins with f>0
		fmt.Printf("\n## %s: openings (runs of 0.25deg bins with a majority-floor cell at d in [%.1f,%.1f))\n", name, lo, hi)
		cov := 0
		for b := 0; b < nb; b++ {
			if f[b]+w[b] > 0 {
				cov++
			}
		}
		fmt.Printf("covered bins: %d of %d (%.0f%%)\n", cov, nb, 100*float64(cov)/nb)
		var runs [][2]int
		for b := 0; b < nb; b++ {
			if f[b] > 0 && f[(b+nb-1)%nb] == 0 {
				e := b
				for f[(e+1)%nb] > 0 && (e+1)%nb != b {
					e++
				}
				runs = append(runs, [2]int{b, e})
			}
		}
		var cs []float64
		for _, r := range runs {
			c := (float64(r[0]) + float64(r[1])) / 8
			cs = append(cs, math.Mod(c+0.125, 360))
			maxm := 0
			for b := r[0]; b <= r[1]; b++ {
				if mc[b%nb] > maxm {
					maxm = mc[b%nb]
				}
			}
			fmt.Printf("  %.2f-%.2f deg (centre %.2f, width %.2f deg, max maps seeing a cell: %d)\n", float64(r[0])/4, float64(r[1]+1)/4, c, float64(r[1]-r[0]+1)/4, maxm)
		}
		sort.Float64s(cs)
		fmt.Printf("  %d openings; gaps between consecutive centres:", len(cs))
		for i := 1; i < len(cs); i++ {
			fmt.Printf(" %.1f", cs[i]-cs[i-1])
		}
		fmt.Println()
	}
	if len(os.Args) > 2 {
		// raster window of the template: '.' unanimous floor, '#' unanimous wall,
		// 'x' disputed, '?' seen by <2 maps... (1 map: lower-case f/w)
		var x0, y0, x1, y1 int
		fmt.Sscan(os.Args[2], &x0)
		fmt.Sscan(os.Args[3], &y0)
		fmt.Sscan(os.Args[4], &x1)
		fmt.Sscan(os.Args[5], &y1)
		for y := y0; y <= y1; y++ {
			fmt.Printf("%4d ", y)
			for x := x0; x <= x1; x++ {
				i := y*S + x
				ch := "?"
				switch {
				case fl[i] > 0 && wl[i] > 0:
					ch = "x"
				case fl[i] >= 2:
					ch = "."
				case wl[i] >= 2:
					ch = "#"
				case fl[i] == 1:
					ch = ","
				case wl[i] == 1:
					ch = "+"
				}
				fmt.Print(ch)
			}
			fmt.Println()
		}
		return
	}
	openings("inner ring, outer wall", 200.5, 202)
	openings("inner ring, inner wall", 194.5, 196)
	openings("outer ring, inner wall", 389.5, 391)
	openings("outer ring, outer wall", 395.5, 397.5)
}
