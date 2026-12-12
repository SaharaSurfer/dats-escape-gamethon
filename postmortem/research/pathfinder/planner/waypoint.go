package planner

import (
	"fmt"
	"maps"
	"slices"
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

// order is where our human has sent one team from the viewer. It stands
// in for the exit until a mouse arrives; the preset plays on in every
// other way.
//
// A waypoint on a teleport sends each squad through it (our human,
// 2026-12-12): every live mouse it has not served steps on it, and one it
// has thrown holds where it landed. Once it has thrown them all, or
// waypointPatience turns after it threw the first, it releases the team
// to the preset. The order stands until our human cancels it, so the next
// squad goes through as well.
type order struct {
	at  cell
	set bool
	// arrived is the turn the first mouse stood on it, or the teleport on
	// it first threw a mouse of this squad, 0 before that.
	arrived int
	// served are the live mice the teleport on it is done with: those it
	// has thrown and, once it has released the team, the whole team.
	served map[string]bool
	// released is true once the teleport on it is done with this team.
	released bool
}

// waypoint holds one round's standing orders, one for each team (our
// human, 2026-12-12: the two teams of a split take separate orders, and
// an order may name the mice that obey it). While the squad walks as one
// the two are the same order. The viewer's goroutine queues orders in
// given; the planner takes them up on its next turn.
var waypoint struct {
	sync.Mutex
	round  string
	orders [2]order
	given  []given
}

type given struct {
	round string
	at    cell
	mice  []string
}

// march is the order a team walks by this turn: where to, and the mice
// its teleport has thrown, nil when no teleport is on it.
type march struct {
	at     cell
	on     bool
	thrown map[string]bool
}

// SetWaypoint sends mice of that round's squad to at, the whole squad
// when it names none. A new order replaces the one those mice had; the
// standing order given again is cancelled.
func SetWaypoint(round string, at cell, mice []string) {
	waypoint.Lock()
	defer waypoint.Unlock()
	waypoint.given = append(waypoint.given, given{round, at, mice})
}

// dropWaypoint ends team's order, and the other team's with it when the
// squad walks as one.
func dropWaypoint(note *strings.Builder, team int, both bool, why string) {
	waypoint.Lock()
	defer waypoint.Unlock()
	fmt.Fprintf(note, "waypoint %s %s\n", str(waypoint.orders[team].at), why)
	waypoint.orders[team] = order{}
	if both {
		waypoint.orders[1-team] = order{}
	}
}

// ordered takes up the orders our human gave since the last turn and
// returns each live mouse's team (see split; first is the preset's
// "split") and the order each team walks by this turn. The orders end
// with the round. One on a plain cell ends with its team too, and when
// the team arrives; one on a teleport stands, and the team it has
// released walks by none.
func ordered(w *model.World, live []game.DtoMouse, first int,
	note *strings.Builder) (map[string]int, [2]march) {
	s := &w.State
	waypoint.Lock()
	defer waypoint.Unlock()
	if waypoint.round != s.RoundId {
		waypoint.round, waypoint.orders = s.RoundId, [2]order{}
	}
	o := &waypoint.orders
	apart := func() bool {
		return o[0].set != o[1].set || o[0].set && o[0].at != o[1].at
	}
	team := split(s.RoundId, live, first, apart())
	for _, g := range waypoint.given {
		team = give(g, s.RoundId, live, team, note)
	}
	waypoint.given = nil
	if team == nil && len(live) > 0 && teams.of[live[0].Id] == 1 {
		flip() // the first team has no mouse left: the second is the squad
		o[0], o[1] = o[1], o[0]
	}
	var by [2][]game.DtoMouse
	for _, mo := range live {
		by[team[mo.Id]] = append(by[team[mo.Id]], mo)
	}
	var out [2]march
	one := team == nil && !apart()
	out[0] = stand(w, 0, by[0], note)
	switch {
	case one:
		o[1] = o[0]
		out[1] = out[0]
	case team == nil:
		stand(w, 1, nil, note)
		out[1] = out[0] // a column cut off walks by the squad's order
	default:
		out[1] = stand(w, 1, by[1], note)
	}
	return team, out
}

// give takes up one order: for the whole squad, for the team its mice
// make, or, when they make none, for the second team it forms of them.
// The caller holds the lock.
func give(g given, round string, live []game.DtoMouse, team map[string]int,
	note *strings.Builder) map[string]int {
	named := map[string]bool{}
	for _, mo := range live {
		if slices.Contains(g.mice, mo.Id) {
			named[mo.Id] = true
		}
	}
	to := []int{0, 1}
	switch {
	case len(g.mice) == 0 || g.round != round || len(named) == len(live):
	case len(named) == 0:
		fmt.Fprintf(note, "waypoint %s dropped: none of its mice is on "+
			"the map\n", str(g.at))
		return team
	default:
		t, ok := teamOf(team, live, named)
		if !ok {
			team, t = form(live, named), 1
		}
		to = []int{t}
	}
	o := &waypoint.orders
	again := g.round == round
	for _, t := range to {
		again = again && o[t].set && o[t].at == g.at
	}
	for _, t := range to {
		o[t] = order{}
		if !again && g.round == round {
			o[t] = order{at: g.at, set: true, served: map[string]bool{}}
		}
	}
	switch {
	case g.round != round:
		fmt.Fprintf(note, "waypoint %s dropped: it was for round %s\n",
			str(g.at), g.round)
	case again:
		fmt.Fprintf(note, "waypoint %s cancelled by our human\n", str(g.at))
	}
	return team
}

// stand is the order team walks by this turn, of its live mice. The
// caller holds the lock.
func stand(w *model.World, team int, live []game.DtoMouse,
	note *strings.Builder) march {
	s := &w.State
	o := &waypoint.orders[team]
	if !o.set {
		return march{}
	}
	gate := teleports(w)[o.at]
	on, near := false, true
	for _, mo := range live {
		d := manhattan(cell(mo.Position), o.at)
		on, near = on || d == 0, near && d <= formationSpread
	}
	var served map[string]bool
	if gate {
		var released string
		served, released = o.serve(s, w.Traps[o.at].FiredTurn, live)
		note.WriteString(released)
	}
	if on && o.arrived == 0 && !gate {
		o.arrived = s.TurnNo
	}
	drop := func(why string) march {
		fmt.Fprintf(note, "waypoint %s %s\n", str(o.at), why)
		*o = order{}
		return march{}
	}
	switch {
	case gate && served == nil:
		return march{}
	case gate:
		return march{at: o.at, on: true, thrown: served}
	case len(live) == 0:
		return drop("dropped: no mouse is on the map")
	case on && near:
		return drop("reached")
	case o.arrived > 0 && s.TurnNo-o.arrived >= waypointPatience:
		return drop("reached: the squad did not close up")
	}
	return march{at: o.at, on: true}
}

// serve counts this turn's throws by the teleport at an order stands on,
// which fired last on turn fired. It returns the mice the teleport has
// served, nil once it has released the squad, and the note that says it
// has, on the turn it does. The caller holds the lock.
func (o *order) serve(s *game.State, fired int,
	live []game.DtoMouse) (map[string]bool, string) {
	alive := map[string]bool{}
	for _, mo := range live {
		alive[mo.Id] = true
	}
	// A mouse that died or left comes back under its id (round
	// 18531-a8b623: b5ffdac8 died on turn 570 and came back on turn 583),
	// and the teleport has not served it again yet.
	for id := range o.served {
		if !alive[id] {
			delete(o.served, id)
		}
	}
	for _, r := range s.Moves {
		if r.Reason == "spawn" {
			delete(o.served, r.MouseId)
		}
	}
	// A mouse it has not served sends the teleport to work again.
	for id := range alive {
		if o.released && !o.served[id] {
			o.released, o.arrived = false, 0
		}
	}
	if o.released {
		return nil, ""
	}
	// The model dates the entrance to the turn of the move.
	for _, r := range s.Moves {
		if fired == s.TurnNo-1 && r.Reason == "teleport" &&
			len(r.Position) == 2 && max(abs(r.Position[0]-o.at[0]),
			abs(r.Position[1]-o.at[1])) <= gateRadius {
			o.served[r.MouseId] = true
			if o.arrived == 0 {
				o.arrived = s.TurnNo
			}
		}
	}
	all := len(live) > 0
	for id := range alive {
		all = all && o.served[id]
	}
	why := "the teleport threw every mouse"
	switch {
	case all:
	case o.arrived > 0 && s.TurnNo-o.arrived >=
		waypointPatience:
		why = "the squad did not close up"
	default:
		return maps.Clone(o.served), ""
	}
	o.released = true
	maps.Copy(o.served, alive)
	return nil, fmt.Sprintf("waypoint %s served: %s; the order stands\n",
		str(o.at), why)
}
