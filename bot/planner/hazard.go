package planner

import (
	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// BallHazard is what the planner holds of one ball this turn, for the
// viewer: the very cells it bans, from the functions that ban them.
type BallHazard struct {
	// Now is the cells the ball may sweep this turn (dangers): no path
	// crosses them.
	Now []cell
	// Next is the cells it sweeps next turn while Now is exact
	// (nextSweeps): no move ends on them. Empty otherwise.
	Next []cell
	// At is where the ball stands this turn while Next is known.
	At *cell
	// Lane is the ball's predicted lane: the seen floor line ballLines
	// holds through its last sighting, and past each end of it the
	// unseen cells up to a seen wall as probable lane.
	Lane []contracts.LaneRun
}

// BallHazards returns, for each ball the world tracks, the hazards the
// planner draws from it this turn. A pure function of w: called on the
// world Plan saw, it gives the sets Plan avoided.
func BallHazards(w *model.World) []BallHazard {
	out := make([]BallHazard, 0, len(w.Balls))
	for _, b := range w.Balls {
		h := BallHazard{Now: danger(w, b)}
		h.Next = nextSweep(w, h.Now)
		if len(h.Next) > 0 && len(b.Current.Position) == 2 {
			at := cell(b.Current.Position)
			h.At = &at
		}
		if d, ok := dirs[b.LastSeen.Facing]; ok && len(b.LastSeen.Position) == 2 {
			h.Lane = predictedLane(w, cell(b.LastSeen.Position), d)
		}
		out = append(out, h)
	}
	return out
}

// longLane is the most cells a predicted lane spans: of the 3,311 lanes
// with both ends seen in our recordings up to round 18687, half span 14
// cells or fewer, 99% 43 or fewer, the longest 109.
const longLane = 48

// predictedLane is the lane of a ball last seen on from, rolling along d:
// the seen floor along marks for ballLines, and past each of its ends the
// cells up to the first seen wall or the map's edge as probable lane,
// when that wall closes the lane within longLane cells.
func predictedLane(w *model.World, from, d cell) []contracts.LaneRun {
	line := map[cell]bool{}
	n, _ := along(w, from, d, line)
	ends := [2]cell{from, from}
	for i, k := range []int{-1, 1} {
		for line[add(ends[i], d, k)] {
			ends[i] = add(ends[i], d, k)
		}
	}
	out := []contracts.LaneRun{laneRun(ends[0], ends[1], contracts.LaneSeen)}
	for i, k := range []int{-1, 1} {
		first := add(ends[i], d, k)
		c, steps := first, 0
		for ; !laneWall(w, c) && n+steps < longLane; c = add(c, d, k) {
			steps++
		}
		if steps > 0 && laneWall(w, c) {
			out = append(out, laneRun(first, add(c, d, -k), contracts.LaneProbable))
		}
	}
	return out
}

// laneWall reports a seen wall or a cell off the map.
func laneWall(w *model.World, c cell) bool {
	s := w.State.Size
	if len(s) == 2 && (c[0] < 0 || c[1] < 0 || c[0] >= s[0] || c[1] >= s[1]) {
		return true
	}
	return w.Terrain[c] == model.Wall
}

// laneRun is the run of a lane from a to b, both on one row or column, as
// the contract writes it: the lesser end first.
func laneRun(a, b cell, kind string) contracts.LaneRun {
	if b[0] < a[0] || b[1] < a[1] {
		a, b = b, a
	}
	return contracts.LaneRun{Run: [4]int{a[0], a[1], b[0], b[1]}, Kind: kind}
}
