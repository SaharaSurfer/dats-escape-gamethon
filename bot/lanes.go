package main

import (
	"cmp"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// laneLayer sends the ball-lane layer: the model's lane list and the
// planner's predicted lanes whole when either changed and every fullEvery
// turns, and each turn the cells the planner holds swept this turn and
// next (planner.BallHazards). hit are the lanes the planner learnt from
// ball hits (Debug.HitLanes), sent among the predicted lanes as LaneHit.
// The zero value sends the lists first.
type laneLayer struct {
	sent  []contracts.BallLane
	paths []contracts.LaneRun
	any   bool
	turns int
}

func (l *laneLayer) next(
	w *model.World,
	hit []contracts.BallLane,
) *contracts.BallLanes {
	now := w.Lanes()
	out := &contracts.BallLanes{}
	var paths []contracts.LaneRun
	var swept, next []model.Cell
	for _, h := range planner.BallHazards(w) {
		paths = append(paths, h.Lane...)
		swept = append(swept, h.Now...)
		next = append(next, h.Next...)
		if h.At != nil {
			out.At = append(out.At, [2]int(*h.At))
		}
	}
	for _, h := range hit {
		paths = append(paths, contracts.LaneRun{
			Run:  [4]int{h.Lo[0], h.Lo[1], h.Hi[0], h.Hi[1]},
			Kind: contracts.LaneHit,
		})
	}
	slices.SortFunc(paths, func(a, b contracts.LaneRun) int {
		return cmp.Or(slices.Compare(a.Run[:], b.Run[:]), cmp.Compare(a.Kind, b.Kind))
	})
	paths = slices.Compact(paths)
	out.Now, out.Next = runs(swept), runs(next)
	out.Full = !l.any || l.turns%fullEvery == 0 ||
		!slices.Equal(now, l.sent) || !slices.Equal(paths, l.paths)
	if out.Full {
		out.Lanes, out.Paths = now, paths
	}
	l.sent, l.paths, l.any = now, paths, true
	l.turns++
	if !out.Full && len(out.Now) == 0 && len(out.Next) == 0 {
		return nil
	}
	return out
}

// runs writes a set of cells as the fewest runs along rows, then columns:
// [x1, y1, x2, y2] with x1 <= x2 and y1 <= y2. A cell alone on its row
// and column is a run of one.
func runs(cells []model.Cell) [][4]int {
	set := make(map[model.Cell]bool, len(cells))
	for _, c := range cells {
		set[c] = true
	}
	sorted := make([]model.Cell, 0, len(set))
	for c := range set {
		sorted = append(sorted, c)
	}
	var out [][4]int
	for axis := range 2 {
		// Cells in order along the axis, line by line.
		slices.SortFunc(sorted, func(a, b model.Cell) int {
			return cmp.Or(cmp.Compare(a[1-axis], b[1-axis]),
				cmp.Compare(a[axis], b[axis]))
		})
		for i := 0; i < len(sorted); {
			j := i
			for j+1 < len(sorted) && sorted[j+1][1-axis] == sorted[i][1-axis] &&
				sorted[j+1][axis] == sorted[j][axis]+1 {
				j++
			}
			// A lone cell waits for the columns, unless they are done.
			if j > i || axis == 1 {
				out = append(out, [4]int{sorted[i][0], sorted[i][1],
					sorted[j][0], sorted[j][1]})
				for _, c := range sorted[i : j+1] {
					delete(set, c)
				}
			}
			i = j + 1
		}
		sorted = sorted[:0]
		for c := range set {
			sorted = append(sorted, c)
		}
	}
	return out
}
