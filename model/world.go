// Package model holds the world memory and the one-turn game prediction.
package model

import (
	"encoding/json"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// Cell is an integer XYZ position.
type Cell [3]int

// World keeps the latest observation and the last sightings outside vision.
type World struct {
	State  game.State
	Food   map[Cell]game.ViewFood
	Fences map[Cell]bool
}

func NewWorld() *World { return &World{} }

func sector(p Cell) Cell { return Cell{p[0] / 30, p[1] / 30, p[2] / 30} }

// Update replaces visible objects and retains sightings outside head vision.
func (w *World) Update(raw json.RawMessage) error {
	var s game.State
	if err := json.Unmarshal(raw, &s); err != nil {
		return err
	}
	visible := map[Cell]bool{}
	for _, snake := range s.Snakes {
		if !hasHead(snake) {
			continue
		}
		c := sector(Cell(snake.Geometry[0]))
		for x := -1; x <= 1; x++ {
			for y := -1; y <= 1; y++ {
				for z := -1; z <= 1; z++ {
					visible[Cell{c[0] + x, c[1] + y, c[2] + z}] = true
				}
			}
		}
	}
	food := make(map[Cell]game.ViewFood, len(s.Food))
	fences := make(map[Cell]bool, len(s.Fences))
	if s.Turn >= w.State.Turn && s.Name == w.State.Name &&
		slices.Equal(s.MapSize, w.State.MapSize) {
		for c, f := range w.Food {
			if !visible[sector(c)] {
				food[c] = f
			}
		}
		for c := range w.Fences {
			if !visible[sector(c)] {
				fences[c] = true
			}
		}
	}
	for _, f := range s.Food {
		if len(f.C) == 3 {
			food[Cell(f.C)] = f
		}
	}
	for _, c := range s.Fences {
		if len(c) == 3 {
			fences[Cell(c)] = true
		}
	}
	*w = World{State: s, Food: food, Fences: fences}
	return nil
}

func hasHead(s game.ViewSnake) bool {
	return s.Status == game.ViewSnakeStatusAlive &&
		len(s.Geometry) > 0 && len(s.Geometry[0]) == 3
}
