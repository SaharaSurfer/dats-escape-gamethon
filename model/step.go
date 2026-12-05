package model

import (
	"math/rand/v2"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// Step predicts the world after one turn in which we send moves. It is pure
// (w is left untouched) and deterministic for a given rng.
//
// Step also predicts every other actor: NPCs by their rules, enemies by a
// policy fitted to recordings, and whatever is uncertain drawn from rng.
//
// Placeholder: predicts that nothing changes. The checker measures how far
// that is from the truth.
func Step(w *World, moves game.Moves, rng *rand.Rand) *World {
	return w
}
