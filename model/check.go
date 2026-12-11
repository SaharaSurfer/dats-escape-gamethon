package model

import (
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// Check validates ordinary movement against the steps the server says occurred.
// This lets it check path geometry without guessing what blocked the next step.
func Check(w *World, moves game.Moves, next game.State) []contracts.Mismatch {
	if w.State.RoundId == "" || next.RoundId != w.State.RoundId ||
		next.TurnNo != w.State.TurnNo+1 || moves.RoundId != w.State.RoundId ||
		moves.TurnNo != w.State.TurnNo || moves.Recall {
		return nil
	}
	var misses []contracts.Mismatch
	for _, r := range next.Moves {
		if r.Action != "move" || !r.Alive {
			continue
		}
		switch r.Reason {
		case "", "wall", "spawn", "border", "collision":
		default:
			continue
		}
		for _, mouse := range w.State.Mice {
			if mouse.Id != r.MouseId {
				continue
			}
			for _, cmd := range moves.Mice {
				if cmd.Id != mouse.Id || cmd.Target != "" || cmd.Heal != 0 {
					continue
				}
				path := walk(w, mouse, cmd)
				var rule string
				switch {
				case r.Steps < 0 || r.Steps >= len(path):
					rule = "walkable-steps"
				case !slices.Equal(path[r.Steps][:], r.Position):
					rule = "walk-position"
				case r.Completed && r.Steps != len(cmd.Path):
					rule = "completed-path"
				}
				if rule != "" {
					misses = append(misses, contracts.Mismatch{
						Rule: rule, MouseID: mouse.Id,
					})
				}
			}
		}
	}
	return misses
}
