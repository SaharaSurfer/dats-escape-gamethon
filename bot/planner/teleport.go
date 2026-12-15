package planner

import (
	"maps"
	"math"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// D27: the teleport policy (ticket 20), by the distance of a teleport from
// the map's centre. Walking gains 0.51 / 0.39 / 0.24 / 0.36 / 0.14 cells of
// depth a turn at radius >300 / 205-300 / 100-205 / 30-100 / <=30, and 99
// of 109 mouse-lives that reached the inner ring got there after a throw
// (postmortem/README.md, section 2, Teleports). So outside the preset's
// walkOut the squad walks. Within it, once no mouse has got nearer the exit
// for the preset's stall turns, the leader takes a known teleport: by the
// way its frontier search judges best, else the nearest one up to
// stuckWalk cells off. Inside reuseIn its search takes known throws from
// the start. A leader at throwHP HP or less takes none after a stall.
// D25 brings its mates after it when the throw put it ahead of them.
const stuckWalk = 120

// radius is how far c lies from the map's centre, the exit.
func radius(c cell) float64 {
	return math.Hypot(float64(c[0]-exit[0]), float64(c[1]-exit[1]))
}

// reusable reports whether the leader may take the teleport on c: inside
// reuseIn always, inside walkOut once the squad has stalled.
func reusable(c cell, p Preset, stuck bool) bool {
	r := radius(c)
	return r <= p["reuseIn"] || stuck && r <= p["walkOut"]
}

// progress remembers, for one round, each mouse's nearest approach to the
// exit, the turn it made it, and where it stood last turn.
var progress struct {
	round string
	best  map[string]int
	since map[string]int
	at    map[string]cell
	// throws counts our throws (World.Throws) when the stall began.
	throws int
}

// stalled reports whether no mouse of live has got nearer the exit for
// turns turns. Under an order the clocks restart. A throw restarts the
// mouse's clock when the squad keeps its landing: one nearer the centre
// than where the mouse stood, or one with no way over known floor back.
// Otherwise the clock runs on, and the leader steps back on a teleport,
// to be thrown again once it is armed (5 turns, docs/RULES.md). After
// gateTries throws in one stall every clock restarts and the squad looks
// round again: with no such limit, on bench map 2 the leader stepped on
// [603,455] and its neighbours on most turns from 263 to 900, its squad
// standing by, and no mouse got out (167 throws, against 25 and 11 out
// before; ticket 28).
func stalled(w *model.World, known grid, live []game.DtoMouse,
	marching bool, turns int) bool {
	s := &w.State
	if progress.round != s.RoundId {
		progress.round, progress.throws = s.RoundId, 0
		progress.best, progress.since = map[string]int{}, map[string]int{}
		progress.at = map[string]cell{}
	}
	thrown := map[string]bool{}
	for _, r := range s.Moves {
		thrown[r.MouseId] = thrown[r.MouseId] || r.Reason == "teleport"
	}
	still := len(live) > 0
	for _, mo := range live {
		at := cell(mo.Position)
		// A throw of a mouse waiting on an entrance has no move (D31).
		was, ok := progress.at[mo.Id]
		if c, waited := gating.waited[mo.Id]; waited && c != at {
			thrown[mo.Id] = true
		}
		kept := ok && thrown[mo.Id] && (radius(at) < radius(was) ||
			nearest(known, at, map[cell]bool{was: true},
				lootSearchNodes) == nil)
		progress.at[mo.Id] = at
		d := manhattan(at, exit)
		if best, ok := progress.best[mo.Id]; !ok || d < best || kept ||
			marching {
			progress.best[mo.Id], progress.since[mo.Id] = d, s.TurnNo
		}
		still = still && s.TurnNo-progress.since[mo.Id] >= turns
	}
	throws := 0
	for _, landings := range w.Throws {
		throws += len(landings)
	}
	if still && throws-progress.throws >= gateTries {
		for _, mo := range live {
			progress.since[mo.Id] = s.TurnNo
		}
		still = false
	}
	if !still {
		progress.throws = throws
	}
	return turns > 0 && still
}

// teleports are the teleports we know of: the server hides them, so those
// that have thrown a mouse of ours or an enemy (ticket 18).
func teleports(w *model.World) map[cell]bool {
	at := map[cell]bool{}
	for c, t := range w.Traps {
		if t.Type == "teleport" {
			at[c] = true
		}
	}
	return at
}

// through is g with the cells of at open to a mouse, unless a ball sweeps
// one this turn.
func through(g grid, at, sweep map[cell]bool) grid {
	g.hazard = maps.Clone(g.hazard)
	for c := range at {
		if !sweep[c] {
			delete(g.hazard, c)
		}
	}
	return g
}
