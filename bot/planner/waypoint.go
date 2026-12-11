package planner

import (
	"fmt"
	"strings"
	"sync"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// The squad has arrived at a waypoint once one mouse stands on it and the
// others are within formationSpread cells of it. A mouse cut off from the
// rest may never come: the order ends waypointPatience turns after the
// first mouse arrived.
const waypointPatience = 10

// waypoint is where our human has sent the squad of one round from the
// viewer. It stands in for the exit until a mouse arrives; the preset
// plays on in every other way. The viewer's goroutine sets it.
var waypoint struct {
	sync.Mutex
	round string
	at    cell
	set   bool
	// arrived is the turn the first mouse stood on it, 0 before that.
	arrived int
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
}

func dropWaypoint(note *strings.Builder, at cell, why string) {
	waypoint.Lock()
	defer waypoint.Unlock()
	if waypoint.set && waypoint.at == at {
		waypoint.set = false
	}
	fmt.Fprintf(note, "waypoint %s %s\n", str(at), why)
}

// ordered is the waypoint the squad walks to this turn, if one stands. The
// order ends with the round, with the squad, and when the squad arrives.
func ordered(s *game.State, live []game.DtoMouse,
	note *strings.Builder) (cell, bool) {
	waypoint.Lock()
	at, round, set := waypoint.at, waypoint.round, waypoint.set
	on, near := false, true
	for _, mo := range live {
		d := manhattan(cell(mo.Position), at)
		on, near = on || d == 0, near && d <= formationSpread
	}
	if set && on && waypoint.arrived == 0 {
		waypoint.arrived = s.TurnNo
	}
	arrived, cancelled := waypoint.arrived, waypoint.cancelled
	waypoint.cancelled = false
	waypoint.Unlock()
	if cancelled {
		fmt.Fprintf(note, "waypoint %s cancelled by our human\n", str(at))
	}
	if !set {
		return cell{}, false
	}
	switch {
	case round != s.RoundId:
		dropWaypoint(note, at, "dropped: it was for round "+round)
	case len(live) == 0:
		dropWaypoint(note, at, "dropped: no mouse is on the map")
	case on && near:
		dropWaypoint(note, at, "reached")
	case arrived > 0 && s.TurnNo-arrived >= waypointPatience:
		dropWaypoint(note, at, "reached: the squad did not close up")
	default:
		return at, true
	}
	return cell{}, false
}
