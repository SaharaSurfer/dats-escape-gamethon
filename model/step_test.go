package model

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
)

func TestDocumentedWall(t *testing.T) {
	_, turns, err := contracts.ReadRecording("testdata/wall.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	w := NewWorld()
	if err := w.Update(turns[0].State); err != nil {
		t.Fatal(err)
	}
	var cmd game.Moves
	if err := json.Unmarshal(turns[0].Moves, &cmd); err != nil {
		t.Fatal(err)
	}
	want := *w
	if err := want.Update(turns[1].State); err != nil {
		t.Fatal(err)
	}
	n := Step(w, cmd, nil)
	got := n.State.Mice[0]
	if !slices.Equal(got.Position, want.State.Mice[0].Position) ||
		got.Facing != "right" || n.State.TurnNo != want.State.TurnNo {
		t.Fatal(got)
	}
	if w.State.Mice[0].Position[0] != 10 || w.State.Mice[0].Facing != "up" {
		t.Fatal("Step mutated its input")
	}
	if misses := Check(w, cmd, want.State); len(misses) > 0 {
		t.Fatal(misses)
	}
	want.State.Moves[0].Position = []int{15, 7}
	if got := Check(w, cmd, want.State); len(got) != 1 ||
		got[0].Rule != "walk-position" {
		t.Fatal(got)
	}
	want.State.TurnNo++
	if len(Check(w, cmd, want.State)) != 0 {
		t.Fatal("compared across a missed tick")
	}
}

func TestValidationBeforeClipping(t *testing.T) {
	w := &World{Terrain: map[Cell]Terrain{{1, 0}: Wall}}
	m := game.DtoMouse{Position: []int{0, 0}, Speed: 5}
	for _, path := range [][][]int{
		{{0, 1}, {1, 0}},                                 // diagonal
		{{0, 1}, {0, 0}, {1, 0}, {9, 0}},                 // jump after wall
		{{0, 1}, {0, 2}, {0, 3}, {0, 4}, {0, 5}, {0, 6}}, // exceeds speed
	} {
		got := walk(w, m, game.CommandMouse{Path: path})
		if len(got) != 1 {
			t.Fatalf("accepted invalid path %v", path)
		}
	}
}

func TestDestinations(t *testing.T) {
	for _, tc := range []struct {
		name  string
		paths [][]Cell
		ends  []Cell
	}{
		{"tie", [][]Cell{{{0, 0}, {1, 0}}, {{2, 0}, {1, 0}}}, []Cell{{0, 0}, {2, 0}}},
		{"cross", [][]Cell{{{0, 0}, {1, 0}}, {{1, 0}, {0, 0}}},
			[]Cell{{1, 0}, {0, 0}}},
		{"cascade", [][]Cell{
			{{0, 0}, {1, 0}, {2, 0}}, {{3, 0}, {2, 0}}, {{1, 0}},
		}, []Cell{{0, 0}, {2, 0}, {1, 0}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resolve(tc.paths)
			for i, p := range tc.paths {
				if p[len(p)-1] != tc.ends[i] {
					t.Fatal(tc.paths)
				}
			}
		})
	}
}
