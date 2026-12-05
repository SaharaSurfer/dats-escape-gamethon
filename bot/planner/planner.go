// Package planner chooses the live bot's moves. The round loop and the
// replay harness call the same Plan.
package planner

import (
	"encoding/json"
	"os"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// Preset is a named set of knobs that tune the planner. A missing knob
// reads as zero.
type Preset map[string]float64

// LoadPresets reads every preset from a presets file.
func LoadPresets(path string) (map[string]Preset, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var all map[string]Preset
	return all, json.Unmarshal(b, &all)
}

// Debug is what the planner tells the viewer about its choice.
type Debug struct {
	Note string `json:"note"`
}

// Plan returns the moves for the current turn. It does no network I/O and
// returns its best plan once budget has passed.
//
// Placeholder: sends no moves.
func Plan(
	w *model.World,
	p Preset,
	budget time.Duration,
) (game.Moves, Debug) {
	return game.Moves{}, Debug{Note: "placeholder: no moves"}
}
