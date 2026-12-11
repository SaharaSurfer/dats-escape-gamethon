package model

import (
	"encoding/json"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

func observe(t *testing.T, w *World, s game.State) {
	t.Helper()
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Update(raw); err != nil {
		t.Fatal(err)
	}
}

func TestStepAndCheck(t *testing.T) {
	w := NewWorld()
	s := game.ViewSnake{
		Id: "a", Status: game.ViewSnakeStatusAlive, Direction: []int{1, 0, 0},
		Geometry: [][]int{{2, 0, 0}, {1, 0, 0}},
	}
	dst := []int{3, 0, 0}
	observe(t, w, game.State{
		Turn: 9, MapSize: []int{10, 10, 10}, Snakes: []game.ViewSnake{s},
		Food:        []game.ViewFood{{C: dst}},
		SpecialFood: game.ViewSpecialFood{Golden: [][]int{dst}},
		Fences:      [][]int{{4, 0, 0}},
	})
	reverse := game.Moves{Snakes: []game.CommandSnake{
		{Id: "a", Direction: []int{-1, 0, 0}},
	}}
	n := Step(w, reverse, nil)
	got := n.State.Snakes[0].Geometry
	if len(got) != 3 || got[0][0] != 3 || len(n.Food) != 0 ||
		len(n.State.SpecialFood.Golden) != 0 || n.State.Turn != 10 {
		t.Fatalf("growth on turn: %+v", n)
	}
	if len(w.Food) != 1 || w.State.Snakes[0].Geometry[0][0] != 2 {
		t.Fatal("prediction mutated original observation")
	}
	if misses := Check(w, reverse, n.State); len(misses) > 0 {
		t.Fatal(misses)
	}
	wrong := n.State
	wrong.Snakes = []game.ViewSnake{s}
	if misses := Check(w, reverse, wrong); len(misses) != 1 ||
		misses[0].Rule != "movement" || misses[0].SnakeID != "a" {
		t.Fatal(misses)
	}
	wrong.Turn++
	if len(Check(w, reverse, wrong)) != 0 {
		t.Fatal("checked across a skipped tick")
	}
	crash := Step(n, game.Moves{}, nil)
	if crash.State.Snakes[0].Status != game.ViewSnakeStatusDead ||
		len(crash.Fences) != 0 || len(n.Fences) != 1 {
		t.Fatal("fence collision", crash)
	}
}

func TestStationaryAndMemory(t *testing.T) {
	w := NewWorld()
	s := game.State{
		MapSize: []int{180, 90, 60},
		Snakes: []game.ViewSnake{{
			Id: "a", Status: game.ViewSnakeStatusAlive, Geometry: [][]int{{1, 0, 0}},
		}},
		Food: []game.ViewFood{{C: []int{1, 1, 0}}},
	}
	observe(t, w, s)
	if Step(w, game.Moves{}, nil).State.Snakes[0].Geometry[0][0] != 1 {
		t.Fatal("unsteered spawn moved")
	}
	s.Turn++
	s.Snakes[0].Geometry[0][0] = 120
	s.Food = nil
	observe(t, w, s)
	if len(w.Food) != 1 {
		t.Fatal("lost offscreen food")
	}
	s.Snakes[0].Geometry[0][0] = 0
	observe(t, w, s)
	if len(w.Food) != 0 {
		t.Fatal("kept food after cell returned to view")
	}
}

func TestSimultaneousBodies(t *testing.T) {
	a := game.ViewSnake{
		Id: "a", Status: game.ViewSnakeStatusAlive, Direction: []int{1, 0, 0},
		Geometry: [][]int{{0, 1, 0}},
	}
	b := game.ViewSnake{
		Id: "b", Status: game.ViewSnakeStatusAlive, Direction: []int{0, 1, 0},
		Geometry: [][]int{{1, 2, 0}, {1, 1, 0}},
	}
	s := game.State{Snakes: []game.ViewSnake{a, b}, MapSize: []int{4, 4, 4}}
	w := NewWorld()
	observe(t, w, s)
	if got := Step(w, game.Moves{}, nil).State.Snakes[0]; !hasHead(got) {
		t.Fatal("vacated tail killed a snake", got)
	}
	s.Food = []game.ViewFood{{C: []int{1, 3, 0}}}
	observe(t, w, s)
	got := Step(w, game.Moves{}, nil).State.Snakes
	if hasHead(got[0]) || !hasHead(got[1]) || len(got[1].Geometry) != 3 {
		t.Fatal("collision with retained tail", got)
	}
}
