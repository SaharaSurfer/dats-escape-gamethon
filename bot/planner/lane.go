package planner

import (
	"maps"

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
func blockedLanes(w *model.World) map[cell]bool { return lanes(w, false) }

// noRest are the cells no turn can end on while an exactly predicted ball
// rolls there: on every turn the ball sweeps them either that turn or the
// next (D28). In round 18548-2b9508, turns 536-741, a ball rolled over
// [204,727..736] and back every 3 turns; the leader kept the frontier
// [204,727] on its lane, each turn either its first step was swept or
// every cell of its path was swept the turn after, and the squad stood
// for 200 turns until enemies killed it.
func noRest(w *model.World) map[cell]bool { return lanes(w, true) }

// lanes are the cells each exactly predicted ball sweeps on every turn to
// laneHorizon turns on; with pairs set, on every turn or the one after.
func lanes(w *model.World, pairs bool) map[cell]bool {
	out := map[cell]bool{}
	for _, d := range dangers(w) {
		if len(d) < 2 || len(d) > exactSweep {
			continue
		}
		var always map[cell]bool
		last := map[cell]bool{}
		for _, c := range d {
			last[c] = true
		}
		if !pairs {
			always = maps.Clone(last)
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
			if always == nil {
				always = maps.Clone(last)
				maps.Copy(always, swept)
			}
			for c := range always {
				if !swept[c] && (!pairs || !last[c]) {
					delete(always, c)
				}
			}
			last = swept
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

// ballLines are the cells of every ball line we know: the floor we have
// seen along each ball's axis from where we last saw it, up to a wall or
// the unseen, for the whole round, and every cell a ball's sweep may cross
// this turn. A ball takes 75 HP wherever on its line it meets a mouse.
// OQ5: a ball can turn before visible floor ends, so a line may run past
// its lane.
func ballLines(w *model.World) map[cell]bool {
	out := sweeps(w)
	for _, b := range w.Balls {
		d, ok := dirs[b.LastSeen.Facing]
		if !ok {
			continue
		}
		from := cell(b.LastSeen.Position)
		out[from] = true
		for _, k := range []int{1, -1} {
			for c := add(from, d, k); w.Terrain[c] == model.Floor; c = add(c, d, k) {
				out[c] = true
			}
		}
	}
	return out
}
