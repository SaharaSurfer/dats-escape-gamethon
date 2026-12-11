package main

import (
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

func TestDisappearingMice(t *testing.T) {
	before := game.State{Mice: []game.DtoMouse{
		{Id: "exit", Pocket: game.DtoMousePocket{Coins: 4}},
		{Id: "fatal-trap"}, {Id: "dead"}, {Id: "recall"},
		{Id: "unknown"}, {Id: "stays"},
	}}
	after := game.State{
		Mice: []game.DtoMouse{{Id: "stays"}},
		Moves: []game.DtoMoveResult{
			{MouseId: "exit", Alive: true},
			{MouseId: "dead", Reason: "dead"},
			{MouseId: "fatal-trap", Reason: "trap", Alive: false},
			{MouseId: "recall", Reason: "recalled"},
		},
	}
	var s expeditionStats
	s.observe(before, after)
	want := expeditionStats{
		evacuated: 1, cargo: 4, dead: 2, recalled: 1, unknown: 1,
	}
	if s != want {
		t.Fatal(s)
	}
}
