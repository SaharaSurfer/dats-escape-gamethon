package model

import (
	"iter"
	"maps"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

// observeItems keeps the coins, cheese and bags last seen on each cell. A
// cell in view without one drops it.
func (w *World) observeItems() {
	prev := w.Items
	items := make(map[Cell]string, len(prev))
	visible := make(map[Cell]bool, len(w.State.Cells))
	for _, p := range w.State.Cells {
		if len(p) == 2 {
			visible[Cell(p)] = true
		}
	}
	for c, kind := range prev {
		if !visible[c] {
			items[c] = kind
		}
	}
	for _, layer := range []struct {
		kind   string
		points [][]int
	}{{"coin", w.State.Coins}, {"cheese", w.State.Cheese}} {
		for _, p := range layer.points {
			if len(p) >= 2 {
				items[Cell{p[0], p[1]}] = layer.kind
			}
		}
	}
	for _, b := range w.State.Bags {
		if len(b.Position) == 2 {
			items[Cell(b.Position)] = "bag"
		}
	}
	w.Items = items
}

// SafeCells classes cells by hatch risk from what the world knows this
// turn (postmortem/DECISIONS.md, Hatches and safe cells). Known trap cells
// and walls take no class.
func (w *World) SafeCells() map[Cell]int {
	trapDist := distances(maps.Keys(w.Traps))
	line, lane := w.ballLines()
	laneDist := distances(maps.Keys(lane))
	out := make(map[Cell]int)
	class := func(c Cell) {
		if _, done := out[c]; done {
			return
		}
		if _, trap := w.Traps[c]; trap || w.Terrain[c] == Wall {
			return
		}
		td, near := trapDist[c]
		ld, nearLane := laneDist[c]
		switch {
		case w.Walked[c]:
			out[c] = contracts.ClassWalked
		case near && td <= 2:
			out[c] = contracts.ClassNearTrap
		case nearLane && ld <= 2:
			out[c] = contracts.ClassNearLane
		// A bag where a mouse died standing lies on walked floor. Not
		// known yet: who dropped a bag a mouse died in mid-step.
		case w.Items[c] == "bag" && !line[c]:
			out[c] = contracts.ClassSuspectBag
		case w.Items[c] == "coin" || w.Items[c] == "cheese":
			out[c] = contracts.ClassLoot
		case near || nearLane:
			out[c] = contracts.ClassTrapRing
		}
	}
	for c := range w.Walked {
		class(c)
	}
	for c := range trapDist {
		class(c)
	}
	for c := range laneDist {
		class(c)
	}
	for c := range w.Items {
		class(c)
	}
	return out
}

// distances maps each cell within 3 (Chebyshev) of a source to its
// distance from the nearest one.
func distances(sources iter.Seq[Cell]) map[Cell]int {
	out := make(map[Cell]int)
	for s := range sources {
		for dx := -3; dx <= 3; dx++ {
			for dy := -3; dy <= 3; dy++ {
				c := Cell{s[0] + dx, s[1] + dy}
				d := max(abs(dx), abs(dy))
				if old, ok := out[c]; !ok || d < old {
					out[c] = d
				}
			}
		}
	}
	return out
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// ballLines returns the cells of every ball line the tracks know, and
// those of lanes with an end we saw: a turnaround, or a wall just past
// the span. OQ5: a ball can turn before visible floor ends, so a lane
// never extends past the span the ball was seen to cover.
func (w *World) ballLines() (line, lane map[Cell]bool) {
	line, lane = map[Cell]bool{}, map[Cell]bool{}
	for _, t := range w.Balls {
		axis := laneAxis(t.LastSeen.Facing)
		if t.lane == nil || axis < 0 {
			continue
		}
		c := Cell(t.LastSeen.Position)
		lo, hi := c, c
		lo[axis], hi[axis] = t.lane.lo-1, t.lane.hi+1
		ended := t.lane.closedLo || t.lane.closedHi ||
			w.Terrain[lo] == Wall || w.Terrain[hi] == Wall
		for v := t.lane.lo; v <= t.lane.hi; v++ {
			c[axis] = v
			line[c] = true
			if ended {
				lane[c] = true
			}
		}
	}
	return line, lane
}
