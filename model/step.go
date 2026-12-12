package model

import (
	"math/rand/v2"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// OQ3: smaller Y means up pending a recorded vertical move.
var directions = [...]struct {
	name  string
	delta Cell
}{
	{"right", Cell{1, 0}}, {"left", Cell{-1, 0}},
	{"up", Cell{0, -1}}, {"down", Cell{0, 1}},
}

func heading(a, b Cell) string {
	delta := Cell{b[0] - a[0], b[1] - a[1]}
	for _, dir := range directions {
		if delta == dir.delta {
			return dir.name
		}
	}
	return ""
}

// BallPath includes the starting cell of an active visible ball.
func (w *World) BallPath(ball game.DtoVisibleTrap) []Cell {
	if ball.Type != "ball" || !ball.Active || len(ball.Position) != 2 {
		return nil
	}
	return w.ballMotion(ball, w.laneFor(ball))
}

func (w *World) laneFor(ball game.DtoVisibleTrap) *ballLane {
	if ball.Type != "ball" || len(ball.Position) != 2 {
		return nil
	}
	axis := laneAxis(ball.Facing)
	if axis < 0 {
		return nil
	}
	for _, t := range w.Balls {
		if t.Current.Facing == ball.Facing &&
			Cell(t.Current.Position) == Cell(ball.Position) {
			return t.lane
		}
	}
	var lane *ballLane
	for _, t := range w.Balls {
		if len(t.cycle.options) != 1 || laneAxis(t.LastSeen.Facing) != axis ||
			t.LastSeen.Position[1-axis] != ball.Position[1-axis] {
			continue
		}
		// The planner feeds each sweep's last step back to BallPath.
		// A hypothetical phase must belong to this exact track's cycle.
		c := t.cycle.options[0]
		p := ball.Position[axis]
		sign := forward(ball.Facing)
		if p < c.lo || p > c.hi || p == c.lo && sign > 0 ||
			p == c.hi && sign < 0 {
			continue
		}
		s := sighting(t.LastSeen, t.SeenTurn)
		delta := sign*(p-c.lo) - s.sign*(s.pos-c.lo)
		if delta%gcd(2*(c.hi-c.lo), ballSpeed) != 0 {
			continue
		}
		if lane != nil && (lane.lo != c.lo || lane.hi != c.hi) {
			return nil
		}
		lane = t.lane
	}
	return lane
}

func (w *World) ballMotion(ball game.DtoVisibleTrap, lane *ballLane) []Cell {
	if ball.Type != "ball" || len(ball.Position) != 2 {
		return nil
	}
	for _, dir := range directions {
		if dir.name != ball.Facing {
			continue
		}
		axis := laneAxis(dir.name)
		pos, delta := Cell(ball.Position), dir.delta
		path := []Cell{pos}
		for range ballSpeed {
			next := Cell{pos[0] + delta[0], pos[1] + delta[1]}
			if lane.terrain(w, next, axis) == Wall {
				// Confirmed at the wall on turns 177–178 of round 18510.
				delta = Cell{-delta[0], -delta[1]}
				next = Cell{pos[0] + delta[0], pos[1] + delta[1]}
				if lane.terrain(w, next, axis) == Wall {
					break
				}
			}
			path = append(path, next)
			pos = next
		}
		return path
	}
	return nil
}

// walk includes the start. Validate the entire route before clipping at walls.
func walk(w *World, mouse game.DtoMouse, cmd game.CommandMouse) []Cell {
	if len(mouse.Position) != 2 {
		return nil
	}
	start := Cell(mouse.Position)
	path := []Cell{start}
	if cmd.Target != "" || cmd.Heal != 0 || len(cmd.Path) > mouse.Speed {
		return path
	}
	blocked := false
	prev := start
	for _, pos := range cmd.Path {
		if len(pos) != 2 || heading(prev, Cell(pos)) == "" {
			return path[:1]
		}
		prev = Cell(pos)
		blocked = blocked || w.Terrain[prev] == Wall
		if !blocked {
			path = append(path, prev)
		}
	}
	return path
}

// Resolve destinations together. Only a unique shortest path keeps its end.
func resolve(paths [][]Cell) {
	for {
		groups := map[Cell][]int{}
		for i, path := range paths {
			if len(path) > 0 {
				end := path[len(path)-1]
				groups[end] = append(groups[end], i)
			}
		}
		changed := false
		for _, group := range groups {
			if len(group) < 2 {
				continue
			}
			best := len(paths[group[0]])
			for _, i := range group {
				best = min(best, len(paths[i]))
			}
			shortest := 0
			for _, i := range group {
				if len(paths[i]) == best {
					shortest++
				}
			}
			for _, i := range group {
				n := len(paths[i])
				if n > 1 && (n > best || shortest > 1) {
					paths[i] = paths[i][:n-1]
					changed = true
				}
			}
		}
		if !changed {
			return
		}
	}
}

// Step projects ordinary moves and turns on known terrain. Unknown cells
// are tentatively passable. Visible balls move before the next observation.
func Step(w *World, moves game.Moves, _ *rand.Rand) *World {
	next := *w
	next.State.TurnNo++
	next.State.Moves = nil
	next.State.TrapEvents = nil
	next.State.Traps = slices.Clone(w.State.Traps)
	for i, ball := range next.State.Traps {
		next.State.Traps[i] = w.advance(ball, w.laneFor(ball))
	}
	next.Balls = w.projectBalls(w.State.TurnNo, next.State.TurnNo, nil)
	next.State.Mice = slices.Clone(w.State.Mice)
	commands := map[string]game.CommandMouse{}
	if moves.RoundId == w.State.RoundId && moves.TurnNo == w.State.TurnNo &&
		!moves.Recall {
		for _, cmd := range moves.Mice {
			commands[cmd.Id] = cmd
		}
	}
	paths := make([][]Cell, len(next.State.Mice))
	for i, m := range next.State.Mice {
		paths[i] = walk(w, m, commands[m.Id])
	}
	resolve(paths)
	for i, path := range paths {
		m := &next.State.Mice[i]
		n := len(path)
		cmd := commands[m.Id]
		if n > 1 {
			end := path[n-1]
			m.Position = end[:]
			m.Facing = heading(path[n-2], end)
		} else if len(cmd.Path) == 0 && cmd.Target == "" && cmd.Heal == 0 {
			switch cmd.Facing {
			case "up", "down", "left", "right":
				m.Facing = cmd.Facing
			}
		}
	}
	return &next
}
