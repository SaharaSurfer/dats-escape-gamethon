package model

import "github.com/saharasurfer/dats-escape-gamethon/game"

// Server logs through round 18556 include offsets (8,6), but none outside
// dx²+dy² <= 100. The throw crosses walls and may land in unexplored fog.
const throwRadius = 10

func withinThrow(from, to Cell) bool {
	dx, dy := to[0]-from[0], to[1]-from[1]
	return (dx != 0 || dy != 0) && dx*dx+dy*dy <= throwRadius*throwRadius
}

// thrownFrom is the teleport that threw a visible enemy last turn: its
// walked path ends 2 or more cells from its position, within a throw. A
// path ending next to the enemy proves nothing (postmortem README 2).
func thrownFrom(e game.DtoEnemyMouse) (Cell, bool) {
	if len(e.Walked) == 0 {
		return Cell{}, false
	}
	from, to := Cell(e.Walked[len(e.Walked)-1]), Cell(e.Position)
	dx, dy := to[0]-from[0], to[1]-from[1]
	return from, max(dx, -dx, dy, -dy) >= 2 && withinThrow(from, to)
}

// LandingCell is a possible destination given the terrain and mice known
// at decision time. Swept and SweptNext include uncertain ball forecasts.
type LandingCell struct {
	KnownFloor, Swept, SweptNext bool
}

// LandingRisk counts distinct cells, not equiprobable outcomes.
// Either counts the union across the two turns; KnownEither restricts
// that union to known floor. len(Cells)-KnownFloor is unresolved terrain.
type LandingRisk struct {
	Cells                    map[Cell]LandingCell
	Swept, SweptNext, Either int
	KnownFloor, KnownEither  int
}

// TeleportLandingRisk forecasts a throw on absolute decision turn, before
// that turn's ball damage. False means past turn, unknown entrance or
// cooling trap. Wait off the entrance: an armed teleport can fire under
// a waiting mouse. Recheck on approach as terrain and occupancy change.
func (w *World) TeleportLandingRisk(entrance Cell, turn int,
	mouseID string) (LandingRisk, bool) {
	trap := w.Traps[entrance]
	if turn < w.State.TurnNo || trap.Type != "teleport" || !trap.Active(turn) {
		return LandingRisk{}, false
	}
	return w.throwRisk(entrance, turn, mouseID), true
}

func (w *World) throwRisk(entrance Cell, turn int, mouseID string) LandingRisk {
	cells := make(map[Cell]LandingCell)
	size := w.State.Size
	for x := entrance[0] - throwRadius; x <= entrance[0]+throwRadius; x++ {
		for y := entrance[1] - throwRadius; y <= entrance[1]+throwRadius; y++ {
			c := Cell{x, y}
			if !withinThrow(entrance, c) || x < 0 || y < 0 ||
				len(size) == 2 && (x >= size[0] || y >= size[1]) ||
				w.Terrain[c] == Wall {
				continue
			}
			cells[c] = LandingCell{KnownFloor: w.Terrain[c] == Floor}
		}
	}
	// The thrower vacates its old cell. Other mice may move too; only
	// their current visible positions are available to this forecast.
	for _, m := range w.State.Mice {
		if m.Id != mouseID && len(m.Position) == 2 {
			delete(cells, Cell(m.Position))
		}
	}
	for _, m := range w.State.Enemy {
		if len(m.Position) == 2 {
			delete(cells, Cell(m.Position))
		}
	}
	forecast := *w
	for _, track := range w.Balls {
		axis := laneAxis(track.LastSeen.Facing)
		if axis < 0 || len(track.LastSeen.Position) != 2 {
			continue
		}
		offset := track.LastSeen.Position[1-axis] - entrance[1-axis]
		if offset < -throwRadius || offset > throwRadius {
			continue
		}
		for range turn - w.State.TurnNo {
			track.Current = w.advance(track.Current, track.lane)
		}
		for phase := range 2 {
			forecast.State.TurnNo = turn + phase
			for _, c := range forecast.BallDanger(track) {
				if landing, ok := cells[c]; ok {
					if phase == 0 {
						landing.Swept = true
					} else {
						landing.SweptNext = true
					}
					cells[c] = landing
				}
			}
			if phase == 0 {
				track.Current = w.advance(track.Current, track.lane)
			}
		}
	}
	r := LandingRisk{Cells: cells}
	for _, c := range cells {
		if c.Swept {
			r.Swept++
		}
		if c.SweptNext {
			r.SweptNext++
		}
		if c.KnownFloor {
			r.KnownFloor++
		}
		if c.Swept || c.SweptNext {
			r.Either++
			if c.KnownFloor {
				r.KnownEither++
			}
		}
	}
	return r
}
