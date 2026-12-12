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
// first mouse arrived. Through a teleport the squad waits as long for its
// mates after the first throw.
const waypointPatience = 10

// waypoint is where our human has sent the squad of one round from the
// viewer. It stands in for the exit until a mouse arrives; the preset
// plays on in every other way. The viewer's goroutine sets it.
//
// A waypoint on a teleport sends each squad through it (our human,
// 2026-12-12): every live mouse it has not served steps on it, and one it
// has thrown holds where it landed. Once it has thrown them all, or
// waypointPatience turns after it threw the first, it releases the squad
// to the preset. The order stands until our human cancels it, so the next
// squad goes through as well.
var waypoint struct {
	sync.Mutex
	round string
	at    cell
	set   bool
	// arrived is the turn the first mouse stood on it, or the teleport on
	// it first threw a mouse of this squad, 0 before that.
	arrived int
	// served are the live mice the teleport on it is done with: those it
	// has thrown and, once it has released the squad, the whole squad.
	served map[string]bool
	// released is true once the teleport on it is done with this squad.
	released bool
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
	waypoint.served, waypoint.released = map[string]bool{}, false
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
// order ends with the round. One on a plain cell ends with the squad too,
// and when the squad arrives; one on a teleport stands, and the squad it
// has released walks to none.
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
	var served map[string]bool
	released := ""
	if gate && round == s.RoundId {
		served, released = serve(s, at, w.Traps[at].FiredTurn, live)
	}
	if set && on && waypoint.arrived == 0 && !gate {
		waypoint.arrived = s.TurnNo
	}
	arrived, cancelled := waypoint.arrived, waypoint.cancelled
	waypoint.cancelled = false
	waypoint.Unlock()
	if cancelled {
		fmt.Fprintf(note, "waypoint %s cancelled by our human\n", str(at))
	}
	note.WriteString(released)
	if !set {
		return cell{}, false, nil
	}
	switch {
	case round != s.RoundId:
		dropWaypoint(note, at, "dropped: it was for round "+round)
	case gate && served == nil:
		return cell{}, false, nil
	case gate:
		return at, true, served
	case len(live) == 0:
		dropWaypoint(note, at, "dropped: no mouse is on the map")
	case on && near:
		dropWaypoint(note, at, "reached")
	case arrived > 0 && s.TurnNo-arrived >= waypointPatience:
		dropWaypoint(note, at, "reached: the squad did not close up")
	default:
		return at, true, nil
	}
	return cell{}, false, nil
}

// serve counts this turn's throws by the teleport at an order stands on,
// which fired last on turn fired. It returns the mice the teleport has
// served, nil once it has released the squad, and the note that says it
// has, on the turn it does. The caller holds the lock.
func serve(s *game.State, at cell, fired int,
	live []game.DtoMouse) (map[string]bool, string) {
	alive := map[string]bool{}
	for _, mo := range live {
		alive[mo.Id] = true
	}
	// A mouse that died or left comes back under its id (round
	// 18531-a8b623: b5ffdac8 died on turn 570 and came back on turn 583),
	// and the teleport has not served it again yet.
	for id := range waypoint.served {
		if !alive[id] {
			delete(waypoint.served, id)
		}
	}
	for _, r := range s.Moves {
		if r.Reason == "spawn" {
			delete(waypoint.served, r.MouseId)
		}
	}
	// A mouse it has not served sends the teleport to work again.
	for id := range alive {
		if waypoint.released && !waypoint.served[id] {
			waypoint.released, waypoint.arrived = false, 0
		}
	}
	if waypoint.released {
		return nil, ""
	}
	// The model dates the entrance to the turn of the move.
	for _, r := range s.Moves {
		if fired == s.TurnNo-1 && r.Reason == "teleport" &&
			len(r.Position) == 2 && max(abs(r.Position[0]-at[0]),
			abs(r.Position[1]-at[1])) <= gateRadius {
			waypoint.served[r.MouseId] = true
			if waypoint.arrived == 0 {
				waypoint.arrived = s.TurnNo
			}
		}
	}
	all := len(live) > 0
	for id := range alive {
		all = all && waypoint.served[id]
	}
	why := "the teleport threw every mouse"
	switch {
	case all:
	case waypoint.arrived > 0 && s.TurnNo-waypoint.arrived >=
		waypointPatience:
		why = "the squad did not close up"
	default:
		return maps.Clone(waypoint.served), ""
	}
	waypoint.released = true
	maps.Copy(waypoint.served, alive)
	return nil, fmt.Sprintf("waypoint %s served: %s; the order stands\n",
		str(at), why)
}
