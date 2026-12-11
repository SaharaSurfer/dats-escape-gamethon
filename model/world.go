// Package model tracks observed terrain and predicts ordinary squad movement.
package model

import (
	"encoding/json"
	"fmt"
	"maps"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

type Cell [2]int

type Terrain uint8

const (
	Unknown Terrain = iota
	Floor
	Wall
)

// State is the latest arena. Terrain also retains cells outside current vision.
type World struct {
	State   game.State
	Terrain map[Cell]Terrain
	// FirstSeen stores the first observed position in each current mouse life.
	FirstSeen map[string]Cell
}

func NewWorld() *World { return &World{} }

// Update replaces the observation and shares unchanged terrain with snapshots.
func (w *World) Update(raw json.RawMessage) error {
	var state game.State
	if err := json.Unmarshal(raw, &state); err != nil {
		return err
	}
	if state.RoundId == "" {
		return fmt.Errorf("arena is missing roundId")
	}
	terrain := w.Terrain
	reset := terrain == nil || state.RoundId != w.State.RoundId ||
		state.TurnNo < w.State.TurnNo
	private := reset
	if reset {
		terrain = make(map[Cell]Terrain)
	}
	for _, layer := range []struct {
		kind   Terrain
		points [][]int
	}{{Floor, state.Cells}, {Wall, state.Walls}} {
		kind := layer.kind
		for _, point := range layer.points {
			if len(point) != 2 {
				return fmt.Errorf("terrain cell must have two coordinates")
			}
			p := Cell(point)
			if terrain[p] != kind {
				if !private {
					terrain = maps.Clone(terrain)
					private = true
				}
				terrain[p] = kind
			}
		}
	}
	first := make(map[string]Cell, len(state.Mice))
	for _, mouse := range state.Mice {
		if len(mouse.Position) != 2 {
			return fmt.Errorf("mouse %s must have two coordinates", mouse.Id)
		}
		p, seen := w.FirstSeen[mouse.Id]
		if reset || !seen {
			p = Cell(mouse.Position)
		}
		first[mouse.Id] = p
	}
	*w = World{State: state, Terrain: terrain, FirstSeen: first}
	return nil
}
