package main

import (
	"fmt"

	"ra/maze"
)

// wall degree of a pillar = closed passages among its 4 incident ones.
// A spanning tree's walls form a forest tied to the boundary: no pillar has
// wall degree 0 (that would be a 4-cycle of rooms around it).
func pillarObserved(path string) [5]float64 {
	var h [5]float64
	for _, m := range maze.Maps(maze.Load(path)) {
		K := func(x, y int) uint8 { return m.At(x, y) }
		n := m.Size/2 + 1
		for py := 1; py < n; py += 2 {
			for px := 1; px < n; px += 2 {
				x, y := maze.BlockCentre(px, py)
				if !m.Interior(int(x), int(y)) {
					continue
				}
				c, ok := 0, true
				for _, q := range [4][2]int{{px - 1, py}, {px + 1, py}, {px, py - 1}, {px, py + 1}} {
					s := maze.PassageState(K, q[0], q[1])
					if s == 0 {
						ok = false
						break
					}
					if s == 2 {
						c++
					}
				}
				if ok {
					h[c]++
				}
			}
		}
	}
	return h
}

func pillarSynth(g *grid) [5]float64 {
	var h [5]float64
	N := g.N
	for y := 2; y < N-3; y++ {
		for x := 2; x < N-3; x++ {
			// pillar between rooms (x,y),(x+1,y),(x,y+1),(x+1,y+1)
			c := 0
			for _, o := range []bool{g.open(x, y, 0), g.open(x, y+1, 0), g.open(x, y, 2), g.open(x+1, y, 2)} {
				if !o {
					c++
				}
			}
			h[c]++
		}
	}
	return h
}

func printP(name string, h [5]float64) {
	t := h[0] + h[1] + h[2] + h[3] + h[4]
	fmt.Printf("| %s | %.0f | %.3f | %.3f | %.3f | %.3f | %.3f |\n", name, t, h[0]/t, h[1]/t, h[2]/t, h[3]/t, h[4]/t)
}
