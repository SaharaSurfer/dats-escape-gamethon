// Package model holds the world memory and Step, our prediction of the game.
package model

import (
	"encoding/json"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// World is everything we know about the game.
//
// Kickoff: add a memory of what earlier game states showed, so the bot
// remembers what the latest one no longer shows.
type World struct {
	State game.State
}

// NewWorld returns an empty world.
func NewWorld() *World {
	return &World{}
}

// Update merges a raw game state into the world.
func (w *World) Update(raw json.RawMessage) error {
	var s game.State
	if err := json.Unmarshal(raw, &s); err != nil {
		return err
	}
	w.State = s
	return nil
}
