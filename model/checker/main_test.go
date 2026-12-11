package main

import (
	"encoding/json"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

func TestReceiptTurn(t *testing.T) {
	turn := contracts.Turn{
		Moves: json.RawMessage(`{"snakes":[{"id":"a","direction":[1,0,0]}]}`),
		Reply: json.RawMessage(`{"turn":3500}`),
	}
	for _, tick := range []int{3499, 3500} {
		moves, late, err := movesForTick(turn, tick)
		if err != nil || late != (tick == 3499) ||
			(len(moves.Snakes) == 0) != late {
			t.Fatalf("tick %d: moves %v, late %v, err %v", tick, moves, late, err)
		}
	}
}
