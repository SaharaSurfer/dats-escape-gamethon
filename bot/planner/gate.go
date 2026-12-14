package planner

import (
	"maps"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// D25: a teleport throws a mouse to a free cell within gateRadius
// (docs/RULES.md), at no cost in HP, and that may be beyond a wall. In
// round 18528-fa04ec, turn 559, the teleport on [650,264] put one mouse
// in the next corridor, the only way on we ever found there; its mate
// walked the dead ends behind for 130 turns and died.
//
// So a mouse left behind takes the teleport too. It is left behind when no
// way over seen floor leads to the mouse of ours nearest the exit, and
// that one is nearer: once a teleport has put a mouse ahead, its mates
// follow (our human, 2026-12-12). A teleport is worth a try when it has
// thrown a mouse of ours onto that mouse's ground before; the mouse walks
// up to gateWalk cells to it, and gives up after gateTries landings
// elsewhere.
const (
	gateRadius = 10
	gateTries  = 8
	gateWalk   = 60
)

// gating remembers, for one round, where each teleport has put our mice,
// how often each mouse has taken one on purpose, and which mice were sent
// to one last turn.
var gating struct {
	round string
	jumps map[cell][]cell // landings by entrance
	tries map[string]int
	sent  map[string]bool
	// waited are the mice that stood on a teleport last turn for its
	// throw: the server reports no move for such a throw.
	waited map[string]cell
	// sender is the mouse that went for a gate last turn (D25).
	sender string
}

// gates are the teleports worth a try and the mice left behind that
// should take one. known is the grid of seen floor, toExit the way to the
// exit, built only once a teleport has thrown a mouse.
func gates(
	w *model.World,
	known grid,
	toExit func() *field,
	live []game.DtoMouse,
) (map[cell]bool, map[string]bool) {
	s := &w.State
	if gating.round != s.RoundId {
		gating.round, gating.tries = s.RoundId, map[string]int{}
		gating.jumps, gating.sent = map[cell][]cell{}, nil
		gating.waited, gating.sender = nil, ""
	}
	for _, r := range s.Moves {
		if r.Reason != "teleport" || len(r.Position) != 2 {
			continue
		}
		if gating.sent[r.MouseId] {
			gating.tries[r.MouseId]++
		}
		// The model dates the entrance to the turn of the move.
		to := cell(r.Position)
		for c, t := range w.Traps {
			if t.Type == "teleport" && t.FiredTurn == s.TurnNo-1 &&
				max(abs(c[0]-to[0]), abs(c[1]-to[1])) <= gateRadius {
				gating.jumps[c] = append(gating.jumps[c], to)
			}
		}
		delete(gating.waited, r.MouseId) // counted once
	}
	// In round 18547-8cac0d the teleport on [427,403] threw our mice 18
	// times, 14 of them a mouse waiting on it, with no move to report
	// (model/analysis/round-18547.md).
	for _, mo := range live {
		if c, ok := gating.waited[mo.Id]; ok && cell(mo.Position) != c {
			gating.jumps[c] = append(gating.jumps[c], cell(mo.Position))
			// Such a throw is a try too: in round 18564-53787c, turns
			// 340-640, four mice took [408,184] 50 times between them.
			if gating.sent[mo.Id] {
				gating.tries[mo.Id]++
			}
		}
	}
	gating.sent, gating.waited = map[string]bool{}, map[string]cell{}
	if len(gating.jumps) == 0 {
		return nil, nil
	}
	if worth, left := chain(known, live); worth != nil {
		return worth, left
	}
	f := toExit()
	best, bestD := -1, 0
	for i, mo := range live {
		if d := f.distance(cell(mo.Position)); d >= 0 &&
			(best < 0 || d < bestD) {
			best, bestD = i, d
		}
	}
	if best < 0 {
		return nil, nil
	}
	left := map[string]bool{}
	var home map[cell]bool
	for _, mo := range live {
		at := cell(mo.Position)
		if f.distance(at) <= bestD ||
			gating.tries[mo.Id] >= gateTries {
			continue
		}
		if home == nil {
			home = flood(known, cell(live[best].Position))
		}
		if !home[at] {
			left[mo.Id] = true
		}
	}
	if len(left) == 0 {
		return nil, nil
	}
	worth := map[cell]bool{}
	for c, landings := range gating.jumps {
		for _, to := range landings {
			if home[to] {
				worth[c] = true
			}
		}
	}
	return worth, left
}

// chain is the teleports that lead, by one throw or more, onto seen floor
// joined to the exit, and the mice with no such floor under them, once
// any teleport does: a mate that got out through a throw shows the way,
// and it no longer counts as the mouse nearest the exit once it is gone.
// In round 18674-62b6ef the teleport on [408,440] threw df14b0 to
// [416,440] on turn 425, east of the wall that sealed the squad's
// corridor; it walked out on turn 434. Its three mates, 18 to 24 cells
// off with 7 coins each, then stood on one seen ground with no mouse
// ahead of them, gates sent none of them, and they ended the round alive
// with 21 coins. A mouse thrown the wrong side walks back and tries again,
// gateTries times.
func chain(known grid, live []game.DtoMouse) (map[cell]bool, map[string]bool) {
	home := map[cell]bool{}
	for x := -game.ExitRadius; x <= game.ExitRadius; x++ {
		for y := -game.ExitRadius; y <= game.ExitRadius; y++ {
			if c := (cell{exit[0] + x, exit[1] + y}); !home[c] &&
				open(known, c) {
				maps.Copy(home, flood(known, c))
			}
		}
	}
	if len(home) == 0 {
		return nil, nil
	}
	// The ground a teleport of the chain is walked to from leads on too. A
	// teleport on such ground already is no gate: its mouse walks on.
	worth := map[cell]bool{}
	reach := maps.Clone(home)
	for {
		var next []cell
		for c, landings := range gating.jumps {
			if !reach[c] && slices.ContainsFunc(landings,
				func(to cell) bool { return reach[to] }) {
				next = append(next, c)
			}
		}
		if len(next) == 0 {
			break
		}
		for _, c := range next {
			worth[c] = true
			maps.Copy(reach, flood(known, c))
		}
	}
	left := map[string]bool{}
	for _, mo := range live {
		if !home[cell(mo.Position)] && gating.tries[mo.Id] < gateTries {
			left[mo.Id] = true
		}
	}
	if len(worth) == 0 || len(left) == 0 {
		return nil, nil
	}
	return worth, left
}

// flood is every cell of g a mouse on from can walk to, up to
// regroupSearchNodes of them.
func flood(g grid, from cell) map[cell]bool {
	in := map[cell]bool{from: true}
	queue := []cell{from}
	for len(queue) > 0 && len(in) < regroupSearchNodes {
		c := queue[0]
		queue = queue[1:]
		for _, n := range neighbours(c) {
			if !in[n] && open(g, n) {
				in[n] = true
				queue = append(queue, n)
			}
		}
	}
	return in
}
