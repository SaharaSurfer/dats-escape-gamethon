// Package game holds the Snake 3D demo API types.
package game

// State is the server response to POST /api/move.
type State = DtoMoveResponse

// Moves are the commands submitted for the current tick.
type Moves = CommandPlayer
