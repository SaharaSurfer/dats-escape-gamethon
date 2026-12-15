package model

import (
	"fmt"
	"maps"
)

// Walked records observations only. Predicted steps never establish safe floor.
func (w *World) observeWalked(terrainPrivate bool) error {
	floor := func(cell Cell) {
		if w.Terrain[cell] == Unknown {
			if !terrainPrivate {
				w.Terrain = maps.Clone(w.Terrain)
				terrainPrivate = true
			}
			w.Terrain[cell] = Floor
		}
	}
	// A teleport stands on floor, seen or not: in round 18653 the entrance
	// [408,383] threw our mice yet was never seen (ticket 28). Its trap
	// keeps it off Walked.
	for c, t := range w.Traps {
		if t.Type == "teleport" {
			floor(c)
		}
	}
	private := false
	mark := func(p []int) {
		cell := Cell(p)
		floor(cell)
		if w.Walked[cell] {
			return
		}
		if !private {
			if w.Walked == nil {
				w.Walked = make(map[Cell]bool)
			} else {
				w.Walked = maps.Clone(w.Walked)
			}
			private = true
		}
		w.Walked[cell] = true
	}
	for _, m := range w.State.Mice {
		mark(m.Position) // validated by Update
	}
	for _, e := range w.State.Enemy { // validated by observeTraps
		mark(e.Position)
		path := e.Walked
		if _, thrown := thrownFrom(e); thrown {
			path = path[:len(path)-1] // the teleport
		}
		for _, p := range path {
			mark(p)
		}
	}
	cmd := w.command
	if cmd.RoundId != w.State.RoundId || cmd.TurnNo+1 != w.State.TurnNo {
		return nil
	}
	for _, r := range w.State.Moves {
		if (r.Action != "move" && r.Action != "dash") || r.Steps <= 0 {
			continue
		}
		for _, m := range cmd.Mice {
			if m.Id != r.MouseId || r.Steps > len(m.Path) ||
				(r.Action == "dash" && r.Steps == len(m.Path)) {
				continue
			}
			last := r.Steps
			if r.Reason != "teleport" && (len(r.Position) != 2 ||
				len(m.Path[last-1]) != 2 || Cell(m.Path[last-1]) != Cell(r.Position)) {
				continue
			}
			if r.Reason == "trap" || r.Reason == "teleport" {
				last--
			}
			for _, p := range m.Path[:last] {
				if len(p) != 2 {
					return fmt.Errorf("walked path must have two coordinates")
				}
				mark(p)
			}
		}
	}
	return nil
}
