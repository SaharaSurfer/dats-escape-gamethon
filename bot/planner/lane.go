package planner

import (
	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// laneHorizon is how many turns ahead blockedLanes follows each ball:
// longer than a ball takes to roll there and back in a lane short enough
// to have a cell it sweeps every turn.
const laneHorizon = 8

// blockedLanes are the cells an exactly predicted ball (D28) sweeps on
// every turn from this one to laneHorizon turns on. No mouse ever crosses
// such a cell, so it is a wall while the ball rolls there, not a sweep
// to wait out (D14, D17). In round 18535-fe9445, turns 404-500, a ball
// rolled over [771..780,332], swept [774,332] every turn, and the squad
// waited on both sides of it for 95 turns.
func blockedLanes(w *model.World) map[cell]bool {
	out := map[cell]bool{}
	for _, d := range dangers(w) {
		if len(d) < 2 || len(d) > exactSweep {
			continue
		}
		always := map[cell]bool{}
		for _, c := range d {
			always[c] = true
		}
		for range laneHorizon {
			n := len(d)
			var facing string
			for name, dir := range dirs {
				if add(d[n-2], dir, 1) == d[n-1] {
					facing = name
				}
			}
			d = w.BallPath(game.DtoVisibleTrap{Type: "ball", Active: true,
				Position: d[n-1][:], Facing: facing})
			swept := map[cell]bool{}
			for _, c := range d {
				swept[c] = true
			}
			for c := range always {
				if !swept[c] {
					delete(always, c)
				}
			}
			if len(always) == 0 || len(d) < 2 {
				break
			}
		}
		for c := range always {
			out[c] = true
		}
	}
	return out
}
