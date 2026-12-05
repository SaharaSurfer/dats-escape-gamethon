// Package game holds the game's API types: generated from
// contracts/openapi.json, or written by hand when there is no spec.
package game

// State is one game state as the server sends it.
//
// Kickoff: alias the generated type, e.g. type State = PlayerResponse.
type State struct{}

// Moves is what the bot sends in one turn.
//
// Kickoff: alias the generated type, e.g. type Moves = MoveCommand.
type Moves struct{}
