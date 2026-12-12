package planner

import (
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// frontierLocal is how far, in steps over seen floor, a frontier cell is
// still local: one the mouse is working on rather than one it left behind.
const frontierLocal = 12

// frontierSearchNodes bounds the search over seen floor for frontiers.
const frontierSearchNodes = 40000

// frontierPath is the leader's way to the exit by frontiers, after FPAS
// (Choi et al., arXiv 2606.22838). A frontier is seen floor beside an
// unseen cell that may be open. The mouse walks, over seen floor, to the
// local frontier whose unseen side the field f puts nearest the exit, and
// on into the unseen from there. It turns back for a frontier it left
// behind only when none is local, or when that one makes the whole way to
// the exit shorter by more than margin: the plain descent of f turns back
// as soon as another way looks one step shorter.
//
// D26: with keeping set, the mouse keeps walking to keep, the unseen cell
// it chose before, while it is still unseen and still may be open, unless
// another frontier makes the whole way shorter by more than margin. The
// unseen cell the path heads for comes back with it.
func frontierPath(
	g grid,
	f field,
	from cell,
	steps, margin int,
	keep cell,
	keeping bool,
) ([]cell, cell) {
	dist := map[cell]int{from: 0}
	prev := map[cell]cell{from: from}
	buckets := [][]cell{{from}}
	var local, global cell
	localH, globalCost := -1, -1
	for d := 0; d < len(buckets) && len(prev) < frontierSearchNodes; d++ {
		for _, c := range buckets[d] {
			if dist[c] != d {
				continue // reached more cheaply since
			}
			if _, h := beyond(g, f, c); h >= 0 {
				if d <= frontierLocal && (localH < 0 || h < localH) {
					local, localH = c, h
				}
				if globalCost < 0 || d+h < globalCost {
					global, globalCost = c, d+h
				}
			}
			for _, n := range neighbours(c) {
				nd := d + g.cost(n)
				if old, seen := dist[n]; seen && old <= nd ||
					g.terrain[n] != model.Floor || g.hazard[n] {
					continue
				}
				dist[n], prev[n] = nd, c
				for len(buckets) <= nd {
					buckets = append(buckets, nil)
				}
				buckets[nd] = append(buckets[nd], n)
			}
		}
	}
	if _, ok := kept(g, f, keep, dist); keeping && !ok && mayOpen(g, f, keep) {
		if path := waylaid(g, from, keep); path != nil {
			return path, keep
		}
	}
	if globalCost < 0 {
		return f.descend(g, from, steps), cell{-1, -1}
	}
	goal := global
	if localH >= 0 && globalCost+margin >= dist[local]+localH {
		goal = local
	}
	next, _ := beyond(g, f, goal)
	if k, ok := kept(g, f, keep, dist); keeping && ok &&
		globalCost+margin >= dist[k]+f.distance(keep) {
		goal, next = k, keep
	}
	path := unwind(prev, from, goal)
	if next != goal {
		path = append(path, next)
		goal = next
	}
	// The field may lead back the way the mouse came: it stops at the
	// unseen cell instead, facing it, and sees what lies beyond.
	for _, c := range f.descend(g, goal, max(0, steps-len(path))) {
		if c == from || slices.Contains(path, c) {
			break
		}
		path = append(path, c)
	}
	return path, next
}

// mayOpen reports that the unseen cell keep still may be open.
func mayOpen(g grid, f field, keep cell) bool {
	return g.terrain[keep] == model.Unknown && f.distance(keep) >= 0 &&
		!g.shut[keep] && !g.pillars.wall(keep)
}

// kept is the frontier cell nearest from, by dist, beside the unseen cell
// keep, if keep still may be open.
func kept(g grid, f field, keep cell, dist map[cell]int) (cell, bool) {
	if !mayOpen(g, f, keep) || g.hazard[keep] {
		return keep, false
	}
	best, found := keep, false
	for _, n := range neighbours(keep) {
		if d, ok := dist[n]; ok && (!found || d < dist[best]) {
			best, found = n, true
		}
	}
	return best, found
}

// beyond is where the way goes on from the frontier cell c: its unseen
// neighbour that may be open and lies nearest the exit, and the price of
// the way from there. An exit cell is its own way on, at price 0. The
// price is -1 where c is no frontier.
func beyond(g grid, f field, c cell) (cell, int) {
	if f.distance(c) == 0 {
		return c, 0
	}
	next, best := c, -1
	for _, n := range neighbours(c) {
		h := f.distance(n)
		if h < 0 || g.hazard[n] || g.terrain[n] != model.Unknown ||
			g.shut[n] || g.pillars.wall(n) {
			continue
		}
		if best < 0 || h < best {
			next, best = n, h
		}
	}
	return next, best
}

// waylaid is the way over seen floor to beside keep when only a sweep or
// a standing enemy cuts it this turn, cut short of the first such cell;
// nil when no way leads there even so. D26: a ball's lane between two
// frontiers cut the way to each in turn, and the leader turned from one
// to the other as the ball rolled: in round 18536-35ca1a, turns 411-418,
// between [587,234] and [580,242].
func waylaid(g grid, from, keep cell) []cell {
	beside := map[cell]bool{}
	for _, n := range neighbours(keep) {
		if g.terrain[n] == model.Floor {
			beside[n] = true
		}
	}
	clear := g
	clear.hazard, clear.seenOnly = nil, true
	path := nearest(clear, from, beside, frontierSearchNodes)
	if path == nil {
		return nil
	}
	cut := func(c cell) bool { return g.hazard[c] }
	if i := slices.IndexFunc(path, cut); i >= 0 {
		path = path[:i]
	}
	return path
}
