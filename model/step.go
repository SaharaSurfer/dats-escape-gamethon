package model

import (
	"math/rand/v2"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

func heading(a, b Cell) string {
	switch (Cell{b[0] - a[0], b[1] - a[1]}) {
	case Cell{1, 0}:
		return "right"
	case Cell{-1, 0}:
		return "left"
	// OQ3: smaller Y means up; confirm with a recorded vertical move.
	case Cell{0, -1}:
		return "up"
	case Cell{0, 1}:
		return "down"
	}
	return ""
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
// are tentatively passable. Other actors and hidden events are not simulated.
func Step(w *World, moves game.Moves, _ *rand.Rand) *World {
	next := *w
	next.State.TurnNo++
	next.State.Moves = nil
	next.State.TrapEvents = nil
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
