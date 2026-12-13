package main

import (
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// laneLayer sends the model's ball-lane layer: the whole lane list when
// it changed and every fullEvery turns, and each turn the cells the balls
// with a known schedule cover next. The zero value sends the list first.
type laneLayer struct {
	sent  []contracts.BallLane
	any   bool
	turns int
}

func (l *laneLayer) next(w *model.World) *contracts.BallLanes {
	now := w.Lanes()
	out := &contracts.BallLanes{
		Full: !l.any || l.turns%fullEvery == 0 || !slices.Equal(now, l.sent),
		Next: w.NextSweeps(),
		At:   w.PredictedBalls(),
	}
	if out.Full {
		out.Lanes = now
	}
	l.sent, l.any = now, true
	l.turns++
	if !out.Full && len(out.Next) == 0 {
		return nil
	}
	return out
}
