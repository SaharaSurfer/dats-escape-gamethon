// Package game holds DatsEscape's wire types from contracts/openapi.yml.
package game

import "encoding/json"

const (
	// ExitCenter is the historical estimate for recordings without size.
	ExitCenter = 450
	ExitRadius = 2
)

func MapCenter(size []int) [2]int {
	if len(size) == 2 && size[0] > 0 && size[1] > 0 {
		return [2]int{(size[0] - 1) / 2, (size[1] - 1) / 2}
	}
	return [2]int{ExitCenter, ExitCenter}
}

// InExit uses the central 5x5 square (OQ2). Size was absent in older rounds.
func InExit(pos []int, size ...int) bool {
	c := MapCenter(size)
	return len(pos) == 2 &&
		pos[0] >= c[0]-ExitRadius && pos[0] <= c[0]+ExitRadius &&
		pos[1] >= c[1]-ExitRadius && pos[1] <= c[1]+ExitRadius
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
