package model

import (
	"maps"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

// laneRecord is one ball line kept for the whole round (postmortem/
// DECISIONS.md, Balls): the span balls were seen to cover on one row or
// column, whether a turnaround closed either end, and the period once a
// ball's schedule there is known. Every cell of the span is floor a ball
// rolled over. Tracks come and go with their sightings; records only grow.
type laneRecord struct {
	axis, fixed        int
	lo, hi             int
	closedLo, closedHi bool
	period             int // turns there and back, 0 while unknown
}

func (r laneRecord) cell(v int) Cell {
	var c Cell
	c[r.axis], c[1-r.axis] = v, r.fixed
	return c
}

// touches reports whether two spans on one line overlap or meet.
func (r laneRecord) touches(o laneRecord) bool {
	return r.axis == o.axis && r.fixed == o.fixed &&
		r.lo <= o.hi+1 && o.lo <= r.hi+1
}

// merged is the union of two touching spans. An end that moves outward
// takes the flag of the span that moved it; equal ends keep either flag.
// A period holds only for the span it was learned on.
func (r laneRecord) merged(o laneRecord) laneRecord {
	out := r
	switch {
	case o.lo < r.lo:
		out.lo, out.closedLo = o.lo, o.closedLo
	case o.lo == r.lo:
		out.closedLo = r.closedLo || o.closedLo
	}
	switch {
	case o.hi > r.hi:
		out.hi, out.closedHi = o.hi, o.closedHi
	case o.hi == r.hi:
		out.closedHi = r.closedHi || o.closedHi
	}
	switch {
	case o.period > 0 && o.lo == out.lo && o.hi == out.hi:
		out.period = o.period
	case r.lo != out.lo || r.hi != out.hi:
		out.period = 0
	}
	return out
}

// trackLane is what a track knows of its line, if anything.
func trackLane(t BallTrack) (laneRecord, bool) {
	axis := laneAxis(t.LastSeen.Facing)
	if t.lane == nil || axis < 0 || len(t.LastSeen.Position) != 2 {
		return laneRecord{}, false
	}
	r := laneRecord{axis: axis, fixed: t.LastSeen.Position[1-axis],
		lo: t.lane.lo, hi: t.lane.hi,
		closedLo: t.lane.closedLo, closedHi: t.lane.closedHi}
	if len(t.cycle.options) == 1 {
		c := t.cycle.options[0]
		twice := 2 * (c.hi - c.lo)
		if c.lo == r.lo && c.hi == r.hi && twice > 0 {
			r.period = twice / gcd(twice, ballSpeed)
		}
	}
	return r, true
}

// keepLanes folds this turn's tracks into the round's lane records. World
// snapshots share the slice, so a change writes a fresh one.
func (w *World) keepLanes() {
	lanes, private := w.lanes, false
	for _, t := range w.Balls {
		r, ok := trackLane(t)
		if !ok {
			continue
		}
		var hits []int
		for i, old := range lanes {
			if old.touches(r) {
				hits = append(hits, i)
			}
		}
		if len(hits) == 1 && lanes[hits[0]].merged(r) == lanes[hits[0]] {
			continue
		}
		if !private {
			lanes, private = slices.Clone(lanes), true
		}
		// Fold every touched record into the first, oldest first.
		for _, i := range hits {
			r = lanes[i].merged(r)
		}
		if len(hits) == 0 {
			lanes = append(lanes, r)
			continue
		}
		lanes[hits[0]] = r
		for k := len(hits) - 1; k > 0; k-- {
			lanes = slices.Delete(lanes, hits[k], hits[k]+1)
		}
	}
	w.lanes = lanes
}

// Lanes returns every ball line seen this round. An end counts as seen
// when a ball turned there or a wall lies just past it.
func (w *World) Lanes() []contracts.BallLane {
	out := make([]contracts.BallLane, 0, len(w.lanes))
	for _, r := range w.lanes {
		lo, hi := r.cell(r.lo), r.cell(r.hi)
		out = append(out, contracts.BallLane{
			Lo: [2]int(lo), Hi: [2]int(hi), Vertical: r.axis == 1,
			LoSeen: r.closedLo || w.Terrain[r.cell(r.lo-1)] == Wall,
			HiSeen: r.closedHi || w.Terrain[r.cell(r.hi+1)] == Wall,
			Period: r.period,
		})
	}
	return out
}

// NextSweeps returns, as [x1, y1, x2, y2], the cells each ball with a known
// schedule covers from this turn to the next: one swept interval of its
// line, reflections included.
func (w *World) NextSweeps() [][4]int {
	var out [][4]int
	for _, t := range w.Balls {
		if len(t.cycle.options) != 1 {
			continue
		}
		cells := t.cycleDanger(w.State.TurnNo)
		lo, hi := cells[0], cells[0]
		for _, c := range cells {
			lo = Cell{min(lo[0], c[0]), min(lo[1], c[1])}
			hi = Cell{max(hi[0], c[0]), max(hi[1], c[1])}
		}
		out = append(out, [4]int{lo[0], lo[1], hi[0], hi[1]})
	}
	return out
}

// PredictedBalls returns the cell each ball with a known schedule is on
// this turn, in sight or not, in the order of NextSweeps.
func (w *World) PredictedBalls() [][2]int {
	var out [][2]int
	for _, t := range w.Balls {
		if len(t.cycle.options) == 1 {
			out = append(out, t.cycleDanger(w.State.TurnNo)[0])
		}
	}
	return out
}

// dropBallCrushes forgets each hatch known only from a fatal stop once it
// lies on a ball line: no hatch lies on one (postmortem/research/
// trap-spacing), so the stop was a ball crush.
func (w *World) dropBallCrushes() {
	var line map[Cell]bool
	private := false
	for c, t := range w.Traps {
		if !t.crush {
			continue
		}
		if line == nil {
			line, _ = w.ballLines()
		}
		if !line[c] {
			continue
		}
		if !private {
			w.Traps, private = maps.Clone(w.Traps), true
		}
		delete(w.Traps, c)
	}
}

// laneCells lists a lane's cells from Lo to Hi.
func laneCells(l contracts.BallLane) []Cell {
	axis := 0
	if l.Vertical {
		axis = 1
	}
	c := Cell(l.Lo)
	out := make([]Cell, 0, l.Hi[axis]-l.Lo[axis]+1)
	for v := l.Lo[axis]; v <= l.Hi[axis]; v++ {
		c[axis] = v
		out = append(out, c)
	}
	return out
}
