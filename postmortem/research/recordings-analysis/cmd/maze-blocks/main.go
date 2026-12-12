// maze-blocks: lattice rule and passage statistics at the 2x2-block level.
// go run ./cmd/maze-blocks out/maze.gob [size]
//
// Bands by centre distance of the block centre (823 maps: exit <12,
// inner <190, iring 190-208, mid 208-384, oring 384-400, spawn >=400; 911
// maps shifted by +0/+44 for outer ring 437 and inner 220.5 scale).
// For each band and kind (R room, P pillar, G passage): blocks observed,
// fully observed (4 cells), floor / wall / mixed among fully observed.
// Passages are further split by orientation relative to the centre: a
// passage between two rooms side by side (horizontal neighbours) is
// "radial" when the line joining the rooms points within 30 deg of the
// centre direction, "tangential" when within 30 deg of perpendicular, else
// "oblique". Also H vs V (absolute orientation).
package main

import (
	"fmt"
	"math"
	"os"
	"strconv"

	"ra/maze"
)

func band(r *maze.Round, d float64) string {
	in, out := r.Inner(), r.Outer()
	switch {
	case d < 12:
		return "exit"
	case d < in-8:
		return "inner"
	case d < in+10:
		return "iring"
	case d < out-9:
		return "mid"
	case d < out+7:
		return "oring"
	}
	return "spawn"
}

var bands = []string{"exit", "inner", "iring", "mid", "oring", "spawn"}

type cnt struct{ obs, full, fl, wl, mx int }

func main() {
	rs := maze.Maps(maze.Load(os.Args[1]))
	size := 823
	if len(os.Args) > 2 {
		size, _ = strconv.Atoi(os.Args[2])
	}
	kinds := map[string]*cnt{}
	get := func(k string) *cnt {
		if kinds[k] == nil {
			kinds[k] = &cnt{}
		}
		return kinds[k]
	}
	nm := 0
	for _, r := range rs {
		if r.Size != size {
			continue
		}
		nm++
		b := r.Blocks()
		c := float64(r.C())
		for by := 0; by < b.N; by++ {
			for bx := 0; bx < b.N; bx++ {
				k := by*b.N + bx
				if b.Obs[k] == 0 {
					continue
				}
				x, y := maze.BlockCentre(bx, by)
				dx, dy := x-c, y-c
				d := math.Hypot(dx, dy)
				bd := band(r, d)
				kind := maze.BlockKind(bx, by)
				keys := []string{bd + "/" + string(kind)}
				if kind == 'G' {
					// rooms joined along x if bx odd (by even)
					horiz := bx%2 == 1
					var ang float64 // angle between joining direction and radial direction
					if d > 0 {
						jx, jy := 1.0, 0.0
						if !horiz {
							jx, jy = 0, 1
						}
						cosv := math.Abs(jx*dx+jy*dy) / d
						ang = math.Acos(math.Min(1, cosv)) * 180 / math.Pi
					}
					o := "oblique"
					if ang < 30 {
						o = "radial"
					} else if ang > 60 {
						o = "tangential"
					}
					hv := "V"
					if horiz {
						hv = "H"
					}
					keys = append(keys, bd+"/G-"+o, bd+"/G-"+hv)
				}
				for _, kk := range keys {
					s := get(kk)
					s.obs++
					if b.Obs[k] == 4 {
						s.full++
						switch b.Lab[k] {
						case maze.Floor:
							s.fl++
						case maze.Wall:
							s.wl++
						default:
							s.mx++
						}
					}
				}
			}
		}
	}
	fmt.Printf("size %d, %d maps (reused-map groups merged)\n", size, nm)
	fmt.Println("band/kind\tobserved\tfull\tfloor\twall\tmixed\tfloorFrac(full)\tmixedFrac")
	for _, bd := range bands {
		for _, kk := range []string{"R", "P", "G", "G-radial", "G-oblique", "G-tangential", "G-H", "G-V"} {
			s := kinds[bd+"/"+kk]
			if s == nil {
				continue
			}
			ff, mf := 0.0, 0.0
			if s.full > 0 {
				ff = float64(s.fl) / float64(s.full)
				mf = float64(s.mx) / float64(s.full)
			}
			fmt.Printf("%s/%s\t%d\t%d\t%d\t%d\t%d\t%.3f\t%.3f\n", bd, kk, s.obs, s.full, s.fl, s.wl, s.mx, ff, mf)
		}
	}
}
