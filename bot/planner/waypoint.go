package planner

import (
	"fmt"
	"maps"
	"strings"
	"sync"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// The squad has arrived at a waypoint once one mouse stands on it and the
// others are within formationSpread cells of it. A mouse cut off from the
// rest may never come: the order ends waypointPatience turns after the
// first mouse arrived.
const waypointPatience = 10

// waypoint is where our human has sent the squad of one round from the
// viewer. It stands in for the exit until a mouse arrives; the preset
// plays on in every other way. The viewer's goroutine sets it.
//
// A waypoint on a teleport sends the squad through it (our human,
// 2026-12-12): every mouse steps on it, and one it has thrown holds where
// it landed. The order ends once it has thrown them all, or
// waypointPatience turns after it threw the first.
var waypoint struct {
	sync.Mutex
	round string
	at    cell
	set   bool
	// arrived is the turn the first mouse stood on it, or the teleport on
	// it threw one, 0 before that.
	arrived int
	// thrown are the mice the teleport on it has thrown.
	thrown map[string]bool
	// cancelled is true until the next turn's note has said so.
	cancelled bool
}

// SetWaypoint sends the squad of that round to at. A new order replaces
// the one before it; the standing order given again is cancelled.
func SetWaypoint(round string, at cell) {
	waypoint.Lock()
	defer waypoint.Unlock()
	again := waypoint.set && waypoint.round == round && waypoint.at == at
	waypoint.round, waypoint.at, waypoint.set = round, at, !again
	waypoint.arrived, waypoint.cancelled = 0, again
	waypoint.thrown = map[string]bool{}
}

func dropWaypoint(note *strings.Builder, at cell, why string) {
	waypoint.Lock()
	defer waypoint.Unlock()
	if waypoint.set && waypoint.at == at {
		waypoint.set = false
	}
	fmt.Fprintf(note, "waypoint %s %s\n", str(at), why)
}

// ordered is the waypoint the squad walks to this turn, if one stands, and
// the mice its teleport has thrown, nil when no teleport is on it. The
// order ends with the round, with the squad, and when the squad arrives.
func ordered(w *model.World, live []game.DtoMouse,
	note *strings.Builder) (cell, bool, map[string]bool) {
	s := &w.State
	waypoint.Lock()
	at, round, set := waypoint.at, waypoint.round, waypoint.set
	gate := set && teleports(w)[at]
	on, near := false, true
	for _, mo := range live {
		d := manhattan(cell(mo.Position), at)
		on, near = on || d == 0, near && d <= formationSpread
	}
	if gate {
		// The model dates the entrance to the turn of the move.
		fired := w.Traps[at].FiredTurn == s.TurnNo-1
		for _, r := range s.Moves {
			if fired && r.Reason == "teleport" && len(r.Position) == 2 &&
				max(abs(r.Position[0]-at[0]),
					abs(r.Position[1]-at[1])) <= gateRadius {
				waypoint.thrown[r.MouseId] = true
			}
		}
		on, near = len(waypoint.thrown) > 0, true
		for _, mo := range live {
			near = near && waypoint.thrown[mo.Id]
		}
	}
	if set && on && waypoint.arrived == 0 {
		waypoint.arrived = s.TurnNo
	}
	arrived, cancelled := waypoint.arrived, waypoint.cancelled
	thrown := maps.Clone(waypoint.thrown)
	waypoint.cancelled = false
	waypoint.Unlock()
	if cancelled {
		fmt.Fprintf(note, "waypoint %s cancelled by our human\n", str(at))
	}
	if !set {
		return cell{}, false, nil
	}
	switch {
	case round != s.RoundId:
		dropWaypoint(note, at, "dropped: it was for round "+round)
	case len(live) == 0:
		dropWaypoint(note, at, "dropped: no mouse is on the map")
	case on && near && gate:
		dropWaypoint(note, at, "reached: the teleport threw every mouse")
	case on && near:
		dropWaypoint(note, at, "reached")
	case arrived > 0 && s.TurnNo-arrived >= waypointPatience:
		dropWaypoint(note, at, "reached: the squad did not close up")
	case gate:
		return at, true, thrown
	default:
		return at, true, nil
	}
	return cell{}, false, nil
}
