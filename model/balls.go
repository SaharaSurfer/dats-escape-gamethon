package model

import "github.com/saharasurfer/dats-escape-gamethon/game"

// Round 18510-1e793d, turns 148–149 and 241–242.
const ballSpeed = 6

// BallTrack keeps the observation separate from its current estimated position.
type BallTrack struct {
	LastSeen game.DtoVisibleTrap
	SeenTurn int
	Current  game.DtoVisibleTrap
}

func (w *World) advance(ball game.DtoVisibleTrap) game.DtoVisibleTrap {
	path := w.ballMotion(ball)
	if n := len(path); n > 1 {
		end := path[n-1]
		ball.Position = end[:]
		ball.Facing = heading(path[n-2], end)
	}
	return ball
}

func (w *World) projectBalls(elapsed int) []BallTrack {
	out := make([]BallTrack, len(w.Balls))
	for i, t := range w.Balls {
		for range elapsed {
			t.Current = w.advance(t.Current)
		}
		out[i] = t
	}
	return out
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

// Balls have no wire ID. Match exact predictions first, then the closest
// reachable sighting on the same uninterrupted lane.
func (w *World) updateBalls(previousTurn int) {
	tracks := w.projectBalls(w.State.TurnNo - previousTurn)
	used := make([]bool, len(tracks))
	var observed []BallTrack
	for _, b := range w.State.Traps {
		if b.Type == "ball" && len(b.Position) == 2 && laneAxis(b.Facing) >= 0 {
			observed = append(observed, BallTrack{b, w.State.TurnNo, b})
		}
	}
	matched := make([]bool, len(observed))
	for j, b := range observed {
		for i, t := range tracks {
			if !used[i] && t.Current.Facing == b.Current.Facing &&
				Cell(t.Current.Position) == Cell(b.Current.Position) {
				used[i], matched[j] = true, true
				break
			}
		}
	}
	for j, b := range observed {
		if matched[j] {
			continue
		}
		axis := laneAxis(b.Current.Facing)
		dest := Cell(b.Current.Position)
		best, distance := -1, 0
		for i, t := range tracks {
			start := Cell(t.LastSeen.Position)
			if used[i] || laneAxis(t.LastSeen.Facing) != axis ||
				start[1-axis] != dest[1-axis] {
				continue
			}
			lo, hi := min(start[axis], dest[axis]), max(start[axis], dest[axis])
			d := hi - lo
			if d > ballSpeed*(w.State.TurnNo-t.SeenTurn) ||
				(best >= 0 && d >= distance) {
				continue
			}
			blocked := false
			for p := lo + 1; p < hi; p++ {
				start[axis] = p
				if w.Terrain[start] == Wall {
					blocked = true
					break
				}
			}
			if !blocked {
				best, distance = i, d
			}
		}
		if best >= 0 {
			used[best] = true
		}
	}
	for i, t := range tracks {
		if !used[i] {
			observed = append(observed, t)
		}
	}
	w.Balls = observed
}

// BallDanger includes the next sweep. When an unseen ball could already have
// bounced beyond known floor, also protect the reachable part of its last lane.
func (w *World) BallDanger(t BallTrack) []Cell {
	if t.SeenTurn == w.State.TurnNo {
		return w.BallPath(t.Current)
	}
	start := Cell(t.LastSeen.Position)
	axis := laneAxis(t.LastSeen.Facing)
	reach := ballSpeed * (w.State.TurnNo - t.SeenTurn + 1)
	lo, hi := start[axis], start[axis]
	uncertain := false
	for _, sign := range []int{-1, 1} {
		cell := start
		for range reach {
			cell[axis] += sign
			terrain := w.Terrain[cell]
			if terrain == Wall {
				break
			}
			uncertain = uncertain || terrain == Unknown
			lo, hi = min(lo, cell[axis]), max(hi, cell[axis])
		}
	}
	if !uncertain {
		return w.ballMotion(t.Current)
	}
	path := make([]Cell, 0, hi-lo+1)
	for x := lo; x <= hi; x++ {
		cell := start
		cell[axis] = x
		path = append(path, cell)
	}
	return path
}
