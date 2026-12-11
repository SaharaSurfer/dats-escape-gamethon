package model

import "github.com/saharasurfer/dats-escape-gamethon/game"

// Round 18510-1e793d, turns 148–149 and 241–242.
const ballSpeed = 6

// BallTrack keeps the observation separate from its current estimated position.
type BallTrack struct {
	LastSeen game.DtoVisibleTrap
	SeenTurn int
	Current  game.DtoVisibleTrap
	lane     *ballLane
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
	if l := t.lane; l != nil {
		c := origin
		for _, v := range []int{l.lo - 1, l.hi + 1} {
			c[axis] = v
			if ((v < l.lo && l.closedLo) || (v > l.hi && l.closedHi)) &&
				w.Terrain[c] == Floor && previous[c] != Floor {
				return true
			}
		}
	}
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
	if actual := w.ballTerrain(c, axis); actual != Unknown || l == nil {
		return actual
	}
	v := c[axis]
	switch {
	case v >= l.lo && v <= l.hi:
		return Floor
	case l.closedLo && v == l.lo-1, l.closedHi && v == l.hi+1:
		return Wall
	default:
		return Unknown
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
	if w.ballTerrain(c, axis) == Wall {
		return ballLane{lo: v, hi: v}
	}
	return ballLane{lo: min(c[axis], v), hi: max(c[axis], v)}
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
	// Confirmed floor can rule out short lanes with multiple reflections.
	for c[axis] = l.lo - 1; w.Terrain[c] == Floor; c[axis]-- {
		l.lo = c[axis]
		l.closedLo = false
	}
	for c[axis] = l.hi + 1; w.Terrain[c] == Floor; c[axis]++ {
		l.hi = c[axis]
		l.closedHi = false
	}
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
	// End + 1 in the incoming direction must be a possible wall; the
	// swept cells themselves cannot cross an observed or inferred wall.
	for v := far + 1; v <= end; v++ {
		c[axis] = sign * v
		if l.terrain(w, c, axis) == Wall {
			return &l
		}
	}
	c[axis] = sign * (end + 1)
	if w.Terrain[c] == Floor {
		return &l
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
			}
		}
	}
	for i, t := range tracks {
		if !used[i] {
			observed = append(observed, t)
		}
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
	if age == 0 {
		if !t.Current.Active {
			return nil
		}
		return w.ballMotion(t.Current, t.lane)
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
