// Package game holds DatsEscape's wire types from contracts/openapi.yml.
package game

import "encoding/json"

// The evacuation zone is a square centered on (ExitCenter, ExitCenter).
const (
	ExitCenter = 450
	ExitRadius = 2
)

func InExit(pos []int) bool {
	const lo, hi = ExitCenter - ExitRadius, ExitCenter + ExitRadius
	return len(pos) == 2 && pos[0] >= lo && pos[0] <= hi &&
		pos[1] >= lo && pos[1] <= hi
}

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
