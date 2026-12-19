package planner

import (
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// frontierLocal is how far, in steps over seen floor, a frontier cell is
// still local: one the mouse is working on rather than one it left behind.
const frontierLocal = 12

// keptNear is how far, in steps over seen floor, a kept frontier may lie
// and still hold against a local one within margin of the best. With no
// such limit the offline mazes took 65 turns at the mean, not 63.
const keptNear = 30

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
// another frontier makes the whole way shorter by more than margin, or it
// lies over keptNear steps off and a local one is within margin of the
// best. The unseen cell the path heads for comes back with it. In round
// 18549-111de0, turn
// 440, the leader at [475,46] kept [413,16], 91 steps off, over the
// frontier [478,52], 9 steps off and within 8 of it by price, and walked
// back to the spawn band; of 83 such turns away in the recordings the
// mouse came back 30 times, 11.5 turns later at the median
// (model/analysis/frontier-trips-18549.md).
//
// D30: a step of the way on through the unseen counts as ahead steps over
// seen floor, since a squad finding its way makes that much less ground a
// turn than one walking floor it knows. So a squad back at the spawn walks
// the known way to the deepest frontier it left rather than start anew.
//
// D26: still holds the hazards that stay put, and only those close a way:
// a ball's sweep has moved on before the mouse is there. The path stops
// short of a sweep it would cross this turn. In round 18543-02caaf, turns
// 677-696, the ball on row 727 made the way to [556,741] 100 steps longer
// on the turns it crossed it, and the leader turned between that cell and
// [567,730] nine times.
//
// D28: a cell of g.noRest, where no turn can end while a ball rolls, is no
// frontier: the mouse would never get to stand there and look.
//
// D31: the floor a teleport has thrown a mouse of ours onto is part of the
// way: g.jumps holds each entrance's landings at their expected price
// (priced; D27 says which entrances), and the search steps onto such an
// entrance though it is armed. A path that takes a throw ends on its
// entrance, which comes back as via,
// {-1, -1} when the way takes none. In round 18547-8cac0d the first squad
// crossed the inner ring by the teleport on [421,186], turns 322-332; the
// second walked the known floor to [415,142] in 60 turns, then past that
// teleport on turns 840 and 875-882, and ended the round outside the ring.
//
// D49: with g.forage set the mouse fills its pockets rather than finds the
// exit: no exit cell is a target or a step of the way, every way on costs
// nothing, so the nearest frontier wins, no throw, fence or spine price
// counts, and with no frontier the path is nil, not the field's
// descent.
func frontierPath(
	g grid,
	f field,
	from cell,
	steps, margin int,
	keep cell,
	keeping bool,
	ahead int,
	still map[cell]bool,
) (path []cell, unseen, via cell) {
	via = cell{-1, -1}
	if g.forage {
		g.jumps, g.exitFence, g.spine = nil, 0, nil
	}
	sweep := g.hazard
	g.hazard = still
	dist := map[cell]int{from: 0}
	prev := map[cell]cell{from: from}
	buckets := [][]cell{{from}}
	for d := 0; d < len(buckets) && len(prev) < frontierSearchNodes; d++ {
		for _, c := range buckets[d] {
			if dist[c] != d {
				continue // reached more cheaply since
			}
			reach := func(n cell, nd int) {
				if old, seen := dist[n]; seen && old <= nd ||
					g.terrain[n] != model.Floor || g.fenced(n) {
					return
				}
				dist[n], prev[n] = nd, c
				for len(buckets) <= nd {
					buckets = append(buckets, nil)
				}
				buckets[nd] = append(buckets[nd], n)
			}
			for _, l := range g.jumps[c] {
				reach(l.to, d+l.cost)
			}
			if g.hazard[c] && c != from {
				continue // an armed entrance: the mouse walks no further
			}
			for _, n := range neighbours(c) {
				if !g.hazard[n] || len(g.jumps[n]) > 0 {
					reach(n, d+g.cost(n, 0))
				}
			}
		}
	}
	// The frontiers are judged once the search is done: whether an unseen
	// hole is closed depends on all the floor the mouse can reach.
	closed := holes(g, f, dist)
	cost := f.distance
	reached := func(c cell) bool {
		_, ok := dist[c]
		return ok
	}
	// D46: to a mouse inside ring 2 an unseen cell costs as much more as
	// it is unlikely to lie on a spine. Outside, the ring's own corridor
	// would cost more than the floor just beyond it, and the squad would
	// work round the ring before stepping on.
	spine := g.spine
	if !g.fence {
		spine = nil
	}
	if g.forage {
		cost = func(cell) int { return 0 }
	} else if g.room > 0 || spine != nil {
		cache := map[cell]int{}
		cost = func(c cell) int {
			if v, ok := cache[c]; ok {
				return v
			}
			h := f.distance(c)
			if h > 0 && g.room > 0 {
				h += roomPenalty(g, f, c, g.room) * unit
			}
			if h > 0 && spine != nil {
				h = spine.wayOn(h, c, reached)
			}
			cache[c] = h
			return h
		}
	}
	type candidate struct {
		c, next cell
		d, h    int
	}
	var found []candidate
	for d, bucket := range buckets {
		for _, c := range bucket {
			if dist[c] != d {
				continue
			}
			if g.apart != nil && manhattan(c, *g.apart) <= splitApart {
				continue // D33: the other team's
			}
			if next, h := beyond(g, f, c, closed, cost); h >= 0 && !g.noRest[c] {
				found = append(found, candidate{c, next, d, h})
			}
		}
	}
	var local, global cell
	localH, globalCost := -1, -1
	// D42: near the exit only the frontiers whose unseen side lies within
	// the fence count, and it widens by its slack while none does.
	limit := g.exitFence
	for {
		for _, k := range found {
			if !inside(k.next, limit) {
				continue
			}
			if k.d <= frontierLocal*unit && (localH < 0 || k.h < localH) {
				local, localH = k.c, k.h
			}
			if globalCost < 0 || k.d+ahead*k.h < globalCost {
				global, globalCost = k.c, k.d+ahead*k.h
			}
		}
		if globalCost >= 0 || limit <= 0 {
			break
		}
		limit = fenceOut(limit, g.exitSlack)
	}
	if keeping && (closed(keep) || !inside(keep, limit)) {
		keeping = false // nothing beyond it to find, or past the fence
	}
	if globalCost < 0 && g.apart != nil {
		// D33: no other frontier, so the teams share this way.
		g.hazard, g.apart = sweep, nil
		return frontierPath(g, f, from, steps, margin, keep, keeping, ahead,
			still)
	}
	if globalCost < 0 && g.forage {
		return nil, via, via // D49: nothing left to forage
	}
	if globalCost < 0 {
		g.hazard = sweep
		return f.descend(g, from, steps), via, via
	}
	goal := global
	near := localH >= 0 &&
		globalCost+margin*unit >= dist[local]+ahead*localH
	if near {
		goal = local
	}
	next, _ := beyond(g, f, goal, closed, cost)
	if k, ok := kept(g, f, keep, dist); keeping && ok && !g.noRest[k] &&
		(!near || dist[k] <= keptNear*unit) &&
		globalCost+margin*unit >= dist[k]+ahead*cost(keep) {
		goal, next = k, keep
	}
	path = unwind(prev, from, goal)
	for i, c := range path {
		at := from
		if i > 0 {
			at = path[i-1]
		}
		if manhattan(at, c) > 1 {
			// Armed, the entrance is a hazard, yet no sweep.
			short := clearOf(path[:max(0, i-1)], sweep, steps)
			if len(short) == i-1 && (!sweep[at] || still[at]) {
				short = path[:i]
			}
			return short, next, at
		}
	}
	// D29: the look at a probable wall is taken from the floor beside it,
	// which shows it the next turn, and the move ends there. In round
	// 18543-02caaf, turn 385, the leader was ordered from [471,640] into
	// the predicted wall [470,640] and four cells on behind it; of 32
	// such orders in the recordings to that round all 32 met a wall
	// (model/analysis/narrow-gaps-18543.md). A mouse already beside the
	// cell that still does not see it tries the step.
	if next != goal && len(path) > 0 && g.likelyWall(next) {
		return clearOf(path, sweep, steps), next, via
	}
	if next != goal {
		path = append(path, next)
		goal = next
	}
	if short := clearOf(path, sweep, steps); len(short) < len(path) {
		return short, next, via
	}
	g.hazard = sweep
	// The field may lead back the way the mouse came: it stops at the
	// unseen cell instead, facing it, and sees what lies beyond.
	for _, c := range f.descend(g, goal, max(0, steps-len(path))) {
		if c == from || slices.Contains(path, c) || g.fenced(c) {
			break
		}
		path = append(path, c)
	}
	return path, next, via
}

// holeCells bounds the unseen patch holes looks round.
const holeCells = 400

// D29: holes reports which unseen cells lie in a closed hole: a patch of
// unseen cells inside the map, of at most holeCells, that seen walls and
// floor in reach enclose. reach holds the floor the mouse reaches.
// Whatever such a hole holds, every way through it leads to floor the
// mouse already reaches, so it is no frontier. In round 18540-3271a9,
// turns 293-337, the leader walked back into the sealed pocket by the
// inner ring for holes of 1 to 15 unseen cells, [237,539], [237,532] and
// [242,548].
func holes(g grid, f field, reach map[cell]int) func(cell) bool {
	known := map[cell]bool{}
	return func(u cell) bool {
		if g.terrain[u] != model.Unknown || f.at(u) < 0 {
			return false
		}
		if closed, ok := known[u]; ok {
			return closed
		}
		patch := []cell{u}
		in := map[cell]bool{u: true}
		closed := true
		for i := 0; i < len(patch) && closed; i++ {
			// The exit is worth a look, but not to a mouse that forages
			// (D49), to which the exit's floor counts as reached.
			closed = g.forage || f.distance(patch[i]) != 0
			for _, n := range neighbours(patch[i]) {
				switch {
				case in[n] || f.at(n) < 0 || g.terrain[n] == model.Wall:
				case g.terrain[n] == model.Floor:
					_, ok := reach[n]
					closed = closed && (ok || g.forage && inExit(n))
				case len(patch) == holeCells:
					closed = false
				default:
					in[n] = true
					patch = append(patch, n)
				}
			}
		}
		for _, c := range patch {
			known[c] = closed
		}
		return closed
	}
}

// mayOpen reports that the unseen cell keep still may be open.
func mayOpen(g grid, f field, keep cell) bool {
	return g.terrain[keep] == model.Unknown && f.distance(keep) >= 0 &&
		!g.likelyWall(keep)
}

// kept is the frontier cell nearest from, by dist, beside the unseen cell
// keep, if keep still may be open.
func kept(g grid, f field, keep cell, dist map[cell]int) (cell, bool) {
	if !mayOpen(g, f, keep) || g.hazard[keep] || g.fenced(keep) {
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
// the way from there. An exit cell is its own way on, at price 0, but to
// a mouse that forages (D49). The price is -1 where c is no frontier. An
// unseen cell closed reports, when closed is not nil, leads nowhere new.
func beyond(g grid, f field, c cell, closed func(cell) bool,
	cost func(cell) int) (cell, int) {
	if f.distance(c) == 0 && !g.forage {
		return c, 0
	}
	next, best := c, -1
	for _, n := range neighbours(c) {
		h := f.distance(n)
		if h < 0 || g.hazard[n] || g.terrain[n] != model.Unknown ||
			closed != nil && closed(n) || g.fenced(n) {
			continue
		}
		// D29: a cell that is probably a wall is worth a look only where the
		// way on from c leads through it, whatever it costs: the field
		// takes it as open, so until a mouse sees it, every frontier
		// beside the way to c looks that much nearer the exit. In round
		// 18540-3271a9, turns 200-360, the way from the whole pocket by
		// the inner ring led through [251,535], behind a seen wall that
		// no mouse ever faced, and the leader came back three times to
		// work the pocket's frontiers.
		// D49: to a mouse that forages, never: the way on is no matter.
		if g.likelyWall(n) && (g.forage || h >= f.distance(c)) {
			continue
		}
		h = cost(n)
		if best < 0 || h < best {
			next, best = n, h
		}
	}
	return next, best
}

// clearOf is path cut short of the first cell of sweep among the steps
// the mouse takes this turn.
func clearOf(path []cell, sweep map[cell]bool, steps int) []cell {
	for i, c := range path[:min(steps, len(path))] {
		if sweep[c] {
			return path[:i]
		}
	}
	return path
}

// roomPenalty measures unknown space reachable behind this opening within
// four cardinal steps. Known floor or walls must not connect unrelated pockets.
func roomPenalty(g grid, f field, start cell, weight int) int {
	const radius, enough = 4, 20
	var ring [2*radius + 1][2*radius + 1]bool
	ring[radius][radius] = true
	queue := [enough]cell{start}
	count, end := 1, 1
	for begin, depth := 0, 0; depth < radius && begin < end; depth++ {
		for _, at := range queue[begin:end] {
			for _, n := range neighbours(at) {
				x, y := radius+n[0]-start[0], radius+n[1]-start[1]
				if ring[x][y] {
					continue
				}
				ring[x][y] = true
				if !mayOpen(g, f, n) || g.pinched[n] {
					continue
				}
				queue[count] = n
				count++
				if count == enough {
					return 0
				}
			}
		}
		begin, end = end, count
	}
	return (enough - count) * weight / (enough - 1)
}
