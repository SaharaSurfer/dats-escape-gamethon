package planner

import (
	"maps"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// D27: a squad that gets no nearer the exit tries a teleport. In round
// 18532-230dd9, turns 313-629, no mouse got nearer the centre than it had
// been, while teleports threw our mice 30 times by chance, over walls no
// known way led round. Once no mouse has got nearer the exit for the
// preset's "stuck" turns, each column's leader walks up to stuckWalk cells
// to the nearest teleport we know and steps on it. D25 brings its mates
// after it when the throw put it ahead of them.
const stuckWalk = 120

// progress remembers, for one round, each mouse's nearest approach to the
// exit and the turn it made it. A teleport landing restarts its clock.
var progress struct {
	round string
	best  map[string]int
	since map[string]int
}

// stalled reports whether no mouse of live has got nearer the exit for
// turns turns. Under an order the clocks restart.
func stalled(s *game.State, live []game.DtoMouse, marching bool,
	turns int) bool {
	if progress.round != s.RoundId {
		progress.round = s.RoundId
		progress.best, progress.since = map[string]int{}, map[string]int{}
	}
	thrown := map[string]bool{}
	for _, r := range s.Moves {
		thrown[r.MouseId] = thrown[r.MouseId] || r.Reason == "teleport"
	}
	still := len(live) > 0
	for _, mo := range live {
		d := manhattan(cell(mo.Position), exit)
		if best, ok := progress.best[mo.Id]; !ok || d < best ||
			thrown[mo.Id] || marching {
			progress.best[mo.Id], progress.since[mo.Id] = d, s.TurnNo
		}
		still = still && s.TurnNo-progress.since[mo.Id] >= turns
	}
	return turns > 0 && still
}

// teleports are the teleports we know of: the server hides them, so those
// that have thrown a mouse of ours.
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
