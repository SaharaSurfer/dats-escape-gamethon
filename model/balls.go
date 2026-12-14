package model

import (
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// Round 18510-1e793d, turns 148–149 and 241–242.
const ballSpeed = 6

// BallTrack keeps the observation separate from its current estimated position.
type BallTrack struct {
	LastSeen game.DtoVisibleTrap
	SeenTurn int
	Current  game.DtoVisibleTrap
	cycle    cycleEvidence
	lane     *ballLane
	disputed bool // latest unambiguous sighting disagreed with the prediction
}

func (w *World) advance(ball game.DtoVisibleTrap,
	lane *ballLane) game.DtoVisibleTrap {
	path := w.ballMotion(ball, lane)
	if n := len(path); n > 1 {
		end := path[n-1]
		ball.Position = end[:]
		ball.Facing = heading(path[n-2], end)
	}
	return ball
}

// A newly revealed wall may have changed a previous speculative bounce.
// Re-anchor at the sighting before advancing against the updated map.
func (w *World) projectBalls(from, to int,
	previous map[Cell]Terrain) []BallTrack {
	out := make([]BallTrack, len(w.Balls))
	for i, t := range w.Balls {
		start := from
		if previous != nil && w.changedLane(t, previous, to) {
			start, t.Current = t.SeenTurn, t.LastSeen
		}
		for range to - start {
			t.Current = w.advance(t.Current, t.lane)
		}
		out[i] = t
	}
	return out
}

func (w *World) changedLane(t BallTrack,
	previous map[Cell]Terrain, to int) bool {
	axis := laneAxis(t.LastSeen.Facing)
	origin := Cell(t.LastSeen.Position)
	reach := ballSpeed * (to - t.SeenTurn)
	for _, p := range w.State.Walls {
		c := Cell(p)
		if c[1-axis] == origin[1-axis] && c[axis] >= origin[axis]-reach &&
			c[axis] <= origin[axis]+reach && previous[c] != Wall {
			return true
		}
	}
	return false
}

func laneAxis(facing string) int {
	switch facing {
	case "right", "left":
		return 0
	case "up", "down":
		return 1
	}
	return -1
}

// A matched ball traversed the interval between its sightings. Endpoints
// are the last passable cells, not walls in the world's observed terrain.
type ballLane struct {
	lo, hi             int
	closedLo, closedHi bool
}

func (w *World) ballTerrain(c Cell, axis int) Terrain {
	size := w.State.Size
	if len(size) == 2 && size[axis] > 0 &&
		(c[axis] < 0 || c[axis] >= size[axis]) {
		return Wall
	}
	return w.Terrain[c]
}

func (l *ballLane) terrain(w *World, c Cell, axis int) Terrain {
	actual := w.ballTerrain(c, axis)
	if l == nil || actual == Wall {
		return actual
	}
	v := c[axis]
	switch {
	case l.closedLo && v == l.lo-1, l.closedHi && v == l.hi+1:
		// OQ5: a ball can turn before the next visible floor cell.
		return Wall
	case v >= l.lo && v <= l.hi:
		return Floor
	default:
		return actual
	}
}

func forward(facing string) int {
	if facing == "left" || facing == "up" {
		return -1
	}
	return 1
}

func (w *World) sightLane(b game.DtoVisibleTrap) ballLane {
	c := Cell(b.Position)
	axis := laneAxis(b.Facing)
	v := c[axis]
	// After motion the facing is the last step, even on a reflection.
	if w.State.TurnNo > 0 {
		c[axis] -= forward(b.Facing)
	}
	l := ballLane{lo: v, hi: v}
	if w.ballTerrain(c, axis) != Wall {
		l = ballLane{lo: min(c[axis], v), hi: max(c[axis], v)}
	}
	return w.fullLength(l, Cell(b.Position), axis)
}

// ShortestLane is the fewest cells a ball's lane has: 8 of the lanes with
// both ends seen in every recorded round, against 6 cells a ball rolls
// in a turn.
const ShortestLane = 8

// fullLength widens l, a lane through c, over the cells it must hold to be
// ShortestLane long: a seen wall fewer cells than that past one end puts
// the rest past the other, unseen or not. In round 18692-8213d7 a ball was
// seen once on [559,426], rolling down to the wall on [559,429], with
// [559,424] unseen: its sweep stayed all it could reach, [559,419..428],
// and a mouse stood beside it from turn 420 to the round's end.
func (w *World) fullLength(l ballLane, c Cell, axis int) ballLane {
	lo, hi := l.lo, l.hi
	for _, sign := range []int{1, -1} {
		end := hi
		if sign < 0 {
			end = lo
		}
		free := 0
		for ; free < ShortestLane; free++ {
			c[axis] = end + sign*(free+1)
			if w.ballTerrain(c, axis) == Wall {
				break
			}
		}
		if free == ShortestLane {
			continue
		}
		if far := end + sign*(free+1-ShortestLane); sign > 0 {
			l.lo = min(l.lo, far)
		} else {
			l.hi = max(l.hi, far)
		}
	}
	return l
}

// Learn a turnaround only if one reflection explains the observations and
// even the shortest three-reflection trip in this corridor is too long.
func (w *World) learnLane(old BallTrack, now game.DtoVisibleTrap) *ballLane {
	l := w.sightLane(now)
	prior := old.lane
	if prior == nil {
		return &l
	}
	axis := laneAxis(now.Facing)
	c := Cell(now.Position)
	if prior.closedLo && l.lo < prior.lo || prior.closedHi && l.hi > prior.hi {
		return &l
	}
	for v := prior.lo; v <= prior.hi; v++ {
		c[axis] = v
		if w.Terrain[c] == Wall {
			return &l
		}
	}
	l.lo, l.hi = min(prior.lo, l.lo), max(prior.hi, l.hi)
	l.closedLo, l.closedHi = prior.closedLo, prior.closedHi
	if old.LastSeen.Facing == now.Facing {
		return &l
	}
	sign := forward(old.LastSeen.Facing)
	a, b := sign*old.LastSeen.Position[axis], sign*now.Position[axis]
	far := max(sign*l.lo, sign*l.hi)
	steps := ballSpeed * (w.State.TurnNo - old.SeenTurn)
	twiceEnd := a + b + steps
	minThree := (far - a) + (far - b) + 2*(l.hi-l.lo)
	if twiceEnd%2 != 0 || steps >= minThree {
		return &l
	}
	end := twiceEnd / 2
	if end < far || end <= b {
		return &l
	}
	// Only the ball's own travel establishes the lane. A visible wall
	// can stop it earlier, but walkable floor can extend past the end.
	for v := far + 1; v <= end; v++ {
		c[axis] = sign * v
		if l.terrain(w, c, axis) == Wall {
			return &l
		}
	}
	if sign < 0 {
		l.lo, l.closedLo = -end, true
	} else {
		l.hi, l.closedHi = end, true
	}
	return &l
}

func (w *World) sameLane(t BallTrack, b game.DtoVisibleTrap) bool {
	axis := laneAxis(b.Facing)
	start, dest := Cell(t.LastSeen.Position), Cell(b.Position)
	if laneAxis(t.LastSeen.Facing) != axis || start[1-axis] != dest[1-axis] {
		return false
	}
	lo, hi := min(start[axis], dest[axis]), max(start[axis], dest[axis])
	if hi-lo > ballSpeed*(w.State.TurnNo-t.SeenTurn) {
		return false
	}
	for v := lo + 1; v < hi; v++ {
		start[axis] = v
		if w.Terrain[start] == Wall {
			return false
		}
	}
	return true
}

// Prefer exact predictions, then nearest compatible sightings. Balls
// have no wire IDs; only an unambiguous match can supply lane evidence.
func (w *World) updateBalls(previous *World) {
	tracks := w.projectBalls(previous.State.TurnNo, w.State.TurnNo,
		previous.Terrain)
	var observed []BallTrack
	var candidates [][]int
	uses := make([]int, len(tracks))
	for _, b := range w.State.Traps {
		if b.Type != "ball" || len(b.Position) != 2 || laneAxis(b.Facing) < 0 {
			continue
		}
		lane := w.sightLane(b)
		observed = append(observed, BallTrack{LastSeen: b, Current: b,
			SeenTurn: w.State.TurnNo, lane: &lane})
		var possible []int
		for i, t := range tracks {
			if w.sameLane(t, b) {
				possible = append(possible, i)
				uses[i]++
			}
		}
		candidates = append(candidates, possible)
	}
	var newWalls []Cell
	for _, point := range w.State.Walls {
		c := Cell(point)
		if previous.Terrain[c] != Wall {
			newWalls = append(newWalls, c)
		}
	}
	used := make([]bool, len(tracks))
	matched := make([]bool, len(observed))
	for _, exact := range []bool{true, false} {
		for j, b := range observed {
			if matched[j] {
				continue
			}
			axis := laneAxis(b.Current.Facing)
			best, distance := -1, 0
			for _, i := range candidates[j] {
				t := tracks[i]
				if used[i] || exact && (t.Current.Facing != b.Current.Facing ||
					Cell(t.Current.Position) != Cell(b.Current.Position)) {
					continue
				}
				d := t.LastSeen.Position[axis] - b.Current.Position[axis]
				if d < 0 {
					d = -d
				}
				if best < 0 || d < distance {
					best, distance = i, d
				}
			}
			if best < 0 {
				continue
			}
			used[best], matched[j] = true, true
			if len(candidates[j]) == 1 && uses[best] == 1 {
				observed[j].lane = w.learnLane(tracks[best], b.Current)
				observed[j].disputed = !exact
				w.matchCycles(&observed[j], tracks[best], newWalls)
			}
		}
	}
	var visible map[Cell]bool
	for i, t := range tracks {
		if used[i] {
			continue
		}
		if len(t.cycle.options) > 0 {
			if visible == nil {
				visible = make(map[Cell]bool, len(w.State.Cells))
				for _, p := range w.State.Cells {
					visible[Cell(p)] = true
				}
			}
			e := t.cycle
			e.options = w.filterCycles(t, nil, visible, newWalls)
			if len(e.options) == 0 {
				e = cycleEvidence{}
				l := w.sightLane(t.LastSeen)
				t.lane, t.disputed = &l, true
			}
			t.setCycle(e)
			if len(e.options) == 1 {
				s := sighting(t.LastSeen, t.SeenTurn)
				pos, sign := e.options[0].at(s, w.State.TurnNo)
				axis := laneAxis(t.LastSeen.Facing)
				p := Cell(t.LastSeen.Position)
				p[axis] = pos
				prev := p
				prev[axis] -= sign
				t.Current.Position, t.Current.Facing = p[:], heading(prev, p)
			}
		}
		observed = append(observed, t)
	}
	w.Balls = observed
}

// laneReach bounds travel in one direction by the first wall, and records
// the clear distance before a possible unseen wall.
func (w *World) laneReach(t BallTrack, axis, sign, reach int) (
	total, clear int) {
	c := Cell(t.LastSeen.Position)
	for total < reach {
		c[axis] += sign
		terrain := t.lane.terrain(w, c, axis)
		if t.disputed {
			// Until a subsequent sighting agrees, also allow the ball to
			// pass an inferred end or to turn outside its observed span.
			terrain = w.ballTerrain(c, axis)
			if terrain != Wall {
				terrain = Unknown
				if c[axis] >= t.lane.lo && c[axis] <= t.lane.hi {
					terrain = Floor
				}
			}
		}
		if terrain == Wall {
			break
		}
		if terrain == Floor && clear == total {
			clear++
		}
		total++
	}
	return total, clear
}

// BallDanger includes the next sweep. From the last facing, getting
// behind the sighting first costs an out-and-back over known clear floor.
func (w *World) BallDanger(t BallTrack) []Cell {
	age := w.State.TurnNo - t.SeenTurn
	if age == 0 && !t.Current.Active {
		return nil
	}
	if len(t.cycle.options) > 1 {
		return t.cycleDanger(w.State.TurnNo)
	}
	axis := laneAxis(t.LastSeen.Facing)
	sign := forward(t.LastSeen.Facing)
	reach := ballSpeed * (age + 1)
	ahead, clear := w.laneReach(t, axis, sign, reach)
	backLimit := max(0, reach-2*clear)
	back, backClear := w.laneReach(t, axis, -sign, backLimit)
	if clear == ahead && backClear == back {
		return w.ballMotion(t.Current, t.lane)
	}
	lo := max(-back, min(ballSpeed*age, 2*clear-reach))
	c := Cell(t.LastSeen.Position)
	start := c[axis]
	path := make([]Cell, 0, ahead-lo+1)
	for v := lo; v <= ahead; v++ {
		c[axis] = start + sign*v
		path = append(path, c)
	}
	return path
}

// ballSwept reports whether a ball may have swept p on the turn from prev
// to w: a ball now in view within one sweep of p along p's line, or p in
// the danger of a ball prev tracked. The state names no ball behind a
// fatal trap stop: the team logs on our recordings name 216 of those
// stops ball crushes and 370 hatch deaths (docs/RULES.md).
func (w *World) ballSwept(prev *World, p []int) bool {
	if len(p) != 2 {
		return false
	}
	c := Cell(p)
	for _, b := range w.State.Traps {
		axis := laneAxis(b.Facing)
		if b.Type == "ball" && len(b.Position) == 2 && axis >= 0 &&
			b.Position[1-axis] == c[1-axis] &&
			abs(b.Position[axis]-c[axis]) <= ballSpeed {
			return true
		}
	}
	if prev.State.RoundId != w.State.RoundId {
		return false
	}
	for _, t := range prev.Balls {
		if slices.Contains(prev.BallDanger(t), c) {
			return true
		}
	}
	return false
}
