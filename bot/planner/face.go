package planner

import (
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// faceNodes bounds the steps faceOn tries.
const faceNodes = 4096

// facing is the facing a step from a to the side-adjacent b leaves.
func facing(a, b cell) string {
	for name, dir := range dirs {
		if add(a, dir, 1) == b {
			return name
		}
	}
	return ""
}

// D39: faceOn is path, walked from `from`, reordered so that its last step
// leaves the mouse facing at, at worst side on (sight is the forward half,
// sides included): as many steps to the same end, every step before the
// end on seen floor g opens, at no greater price under g. Nil when path
// faces at already or no such walk is found.
func faceOn(g grid, from cell, path []cell, at cell) []cell {
	n := len(path)
	end := path[n-1]
	faces := func(before cell) bool {
		return (at[0]-end[0])*(end[0]-before[0])+
			(at[1]-end[1])*(end[1]-before[1]) >= 0
	}
	before := from
	if n > 1 {
		before = path[n-2]
	}
	if faces(before) {
		return nil
	}
	budget := 0
	for k, c := range path {
		budget += g.cost(c, k+1)
	}
	var best []cell
	bestCost := budget + 1
	way := make([]cell, 0, n)
	nodes := 0
	var walk func(c cell, spent int)
	walk = func(c cell, spent int) {
		k := len(way)
		if k == n-1 {
			if manhattan(c, end) == 1 && faces(c) {
				if total := spent + g.cost(end, n); total < bestCost {
					best, bestCost = append(slices.Clone(way), end), total
				}
			}
			return
		}
		for _, x := range neighbours(c) {
			if nodes++; nodes > faceNodes {
				return
			}
			if x == from || x == end || slices.Contains(way, x) ||
				manhattan(x, end) > n-k-1 ||
				g.terrain[x] != model.Floor || !open(g, x) {
				continue
			}
			price := spent + g.cost(x, k+1)
			if price >= bestCost {
				continue
			}
			way = append(way, x)
			walk(x, price)
			way = way[:k]
		}
	}
	walk(from, 0)
	return best
}
