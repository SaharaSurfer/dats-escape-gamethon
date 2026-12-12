// maze-pillars: what decides whether a pillar cell or a passage cell is floor?
// go run ./cmd/maze-pillars out/maze.gob
//
// Interior 823 maps (merged groups), cells with maze.Interior-like radius
// (12 <= d < outer-9, |d-inner| > 10). For each pillar cell: its two
// orthogonal neighbours that lie in passage blocks (one horizontal, one
// vertical). Tabulate the cell's label against the neighbours' labels.
// For each passage cell: its two neighbours across the passage's width
// direction... we tabulate against the 2 room-side neighbours and the 2
// pillar-side neighbours.
package main

import (
	"fmt"
	"os"

	"ra/maze"
)

func lab(l uint8) string {
	switch l {
	case maze.Floor:
		return "F"
	case maze.Wall:
		return "W"
	}
	return "?"
}

func main() {
	rs := maze.Maps(maze.Load(os.Args[1]))
	pil := map[string][2]int{}
	pas := map[string][2]int{}
	pat := map[string]int{}
	for _, r := range rs {
		if r.Size != 823 {
			continue
		}
		in := func(x, y int) bool {
			d := r.Dist(x, y)
			return d >= 12 && d < r.Outer()-9 && (d < r.Inner()-10 || d > r.Inner()+10)
		}
		for i, l := range r.Lab {
			if l == 0 {
				continue
			}
			x, y := i%r.Size, i/r.Size
			if !in(x, y) {
				continue
			}
			cl := maze.Class(x, y)
			if cl == 'P' {
				// neighbour in horizontal direction outside this pillar block
				dx := -1
				if x%4 == 2 {
					dx = 1
				}
				dy := -1
				if y%4 == 2 {
					dy = 1
				}
				h := r.At(x+dx, y) // passage cell (horizontal neighbour)
				v := r.At(x, y+dy)
				if h == 0 || v == 0 {
					continue
				}
				k := lab(h) + lab(v)
				c := pil[k]
				if l == maze.Floor {
					c[0]++
				}
				c[1]++
				pil[k] = c
			}
			if cl == 'G' {
				// passage cell: the axis along which it connects rooms
				// if x%4 in {1,2} the passage joins rooms left/right; its
				// side neighbours are y+-1: one is the other passage cell
				// (same block), the other a pillar cell.
				var side uint8
				var along uint8 // neighbour along joining axis inside room or same block
				if x%4 == 1 || x%4 == 2 {
					dy := -1
					if y%4 == 0 {
						dy = 1
					}
					side = r.At(x, y-dy) // outside block: pillar cell side
					_ = side
					// other cell of the passage block in same row
					ox := x + 1
					if x%4 == 2 {
						ox = x - 1
					}
					along = r.At(ox, y)
				} else {
					ox := x
					oy := y + 1
					if y%4 == 2 {
						oy = y - 1
					}
					along = r.At(ox, oy)
				}
				if along == 0 {
					continue
				}
				k := "partner=" + lab(along)
				c := pas[k]
				if l == maze.Floor {
					c[0]++
				}
				c[1]++
				pas[k] = c
			}
		}
		// full pillar block patterns
		b := r.Blocks()
		for by := 1; by < b.N; by += 2 {
			for bx := 1; bx < b.N; bx += 2 {
				k := by*b.N + bx
				if b.Obs[k] != 4 {
					continue
				}
				x0, y0 := 2*bx-1, 2*by-1
				if !in(x0, y0) {
					continue
				}
				s := lab(r.At(x0, y0)) + lab(r.At(x0+1, y0)) + "/" + lab(r.At(x0, y0+1)) + lab(r.At(x0+1, y0+1))
				pat[s]++
			}
		}
	}
	fmt.Println("## pillar cell floor rate by its horizontal-passage neighbour (h) and vertical-passage neighbour (v)")
	fmt.Println("h v\tfloor\tn\trate")
	for _, k := range []string{"FF", "FW", "WF", "WW"} {
		c := pil[k]
		fmt.Printf("%s\t%d\t%d\t%.3f\n", k, c[0], c[1], float64(c[0])/float64(c[1]))
	}
	fmt.Println("\n## passage cell floor rate by the label of its partner cell along the joining axis (same block)")
	for k, c := range pas {
		fmt.Printf("%s\t%d\t%d\t%.3f\n", k, c[0], c[1], float64(c[0])/float64(c[1]))
	}
	fmt.Println("\n## fully observed interior pillar blocks: 2x2 pattern (top row / bottom row)")
	for k, n := range pat {
		fmt.Printf("%s\t%d\n", k, n)
	}
}
