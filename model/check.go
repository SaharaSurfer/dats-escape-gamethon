package model

import (
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// Check compares consecutive observations. A survivor's path is deterministic
// even when enemy commands are unknown; an unexpected death need not be.
func Check(w *World, moves game.Moves, next game.State) []contracts.Mismatch {
	if next.Turn != w.State.Turn+1 {
		return nil
	}
	var misses []contracts.Mismatch
	for _, old := range w.State.Snakes {
		if !hasHead(old) {
			continue
		}
		want := advance(old, moves, w.Food)
		for _, got := range next.Snakes {
			if got.Id != old.Id || !hasHead(got) ||
				got.DeathCount != old.DeathCount {
				continue
			}
			if !slices.Equal(want.Geometry[0], got.Geometry[0]) {
				misses = append(misses, contracts.Mismatch{
					Rule: "movement", SnakeID: old.Id,
				})
			} else if !slices.EqualFunc(want.Geometry, got.Geometry,
				slices.Equal[[]int]) {
				misses = append(misses, contracts.Mismatch{
					Rule: "body", SnakeID: old.Id,
				})
			}
		}
	}
	return misses
}
