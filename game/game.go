// Package game holds DatsEscape's wire types from contracts/openapi.yml.
package game

import "encoding/json"

// State is a GET /api/arena response.
type State = DtoPlayerResponse

// Moves is the squad's POST /api/move command.
type Moves = CommandPlayer

// MarshalJSON includes the observed turn even when the first turn is zero.
func (m CommandPlayer) MarshalJSON() ([]byte, error) {
	type wire CommandPlayer
	return json.Marshal(struct {
		wire
		Turn int `json:"turnNo"`
	}{wire(m), m.TurnNo})
}
