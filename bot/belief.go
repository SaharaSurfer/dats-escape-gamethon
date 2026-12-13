package main

import (
	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// debugOut is the planner's debug output with the predicted map's change
// since the last turn sent (the planner does not use it yet).
type debugOut struct {
	planner.Debug
	Belief *contracts.Belief `json:"belief,omitempty"`
}

func withBelief(d planner.Debug, w *model.World) debugOut {
	return debugOut{Debug: d, Belief: w.Belief.Delta()}
}
