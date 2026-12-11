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
			{MouseId: "exit", Alive: true, Position: []int{448, 452}},
			{MouseId: "dead", Reason: "dead"},
			{MouseId: "fatal-trap", Reason: "trap", Alive: false},
			{MouseId: "recall", Reason: "recalled"},
		},
	}
	var s expeditionStats
	s.observe(before, after, false)
	want := expeditionStats{
		evacuated: 1, cargo: 4, dead: 2, recalled: 1, unknown: 1,
	}
	if s != want {
		t.Fatal(s)
	}
}

func TestExitBoundaryAndMissingResult(t *testing.T) {
	before := game.State{Mice: []game.DtoMouse{
		{Id: "last-seen-inside", Position: []int{452, 448}},
		{Id: "reported-outside", Position: []int{450, 450}},
		{Id: "last-seen-outside", Position: []int{447, 450}},
		{Id: "fatal-at-exit", Position: []int{450, 450}},
	}}
	after := game.State{Moves: []game.DtoMoveResult{
		{MouseId: "reported-outside", Alive: true, Position: []int{450, 453}},
		{MouseId: "fatal-at-exit", Reason: "trap", Position: []int{451, 450}},
	}}
	for _, recall := range []bool{false, true} {
		var got expeditionStats
		got.observe(before, after, recall)
		want := expeditionStats{evacuated: 1, dead: 1, unknown: 2}
		if recall {
			want.evacuated, want.unknown = 0, 3
		}
		if got != want {
			t.Fatalf("recall %v: got %+v, want %+v", recall, got, want)
		}
	}
}
