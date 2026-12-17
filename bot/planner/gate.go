package planner

import (
	"cmp"
	"maps"
	"math"
	"slices"
	"strings"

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

// gating remembers, for one round, how often each mouse has taken a
// teleport on purpose, and which mice were sent to one last turn. Where
// each teleport has put our mice is World.Throws, which a restart keeps
// (ticket 28).
var gating struct {
	round string
	tries map[string]int
	sent  map[string]bool
	// waited are the mice that stood on a teleport last turn for its
	// throw: the server reports no move for such a throw.
	waited map[string]cell
	// senders are the mice that went for a gate last turn (D25).
	senders map[string]bool
}

// gates are the teleports worth a try and the mice left behind that
// should take one, and whether the gates came from chain. known is the
// grid of seen floor, toExit the way to the exit, built only once a
// teleport has thrown a mouse, spine the turn's spine test (D46) or nil.
// D48: a mouse in outOf, which a throw took
// out of a likelier component, is ahead of no one: in round 18893-cf356a
// the teleport on [410,268] threw the leader off the spine on turn 526,
// and two mates on the spine queued for it and took it on turns 534 and
// 543, into the same pocket.
func gates(
	w *model.World,
	known grid,
	toExit func() *field,
	live []game.DtoMouse,
	spine *spines,
	outOf map[string]cell,
) (map[cell]bool, map[string]bool, bool) {
	s := &w.State
	if gating.round != s.RoundId {
		gating.round, gating.tries = s.RoundId, map[string]int{}
		gating.sent, gating.waited, gating.senders = nil, nil, nil
	}
	for _, r := range s.Moves {
		if r.Reason != "teleport" || len(r.Position) != 2 {
			continue
		}
		if gating.sent[r.MouseId] {
			gating.tries[r.MouseId]++
		}
		delete(gating.waited, r.MouseId) // counted once
	}
	// In round 18547-8cac0d the teleport on [427,403] threw our mice 18
	// times, 14 of them a mouse waiting on it, with no move to report
	// (model/analysis/round-18547.md). Such a throw is a try too: in round
	// 18564-53787c, turns 340-640, four mice took [408,184] 50 times
	// between them.
	for _, mo := range live {
		if c, ok := gating.waited[mo.Id]; ok && cell(mo.Position) != c &&
			gating.sent[mo.Id] {
			gating.tries[mo.Id]++
		}
	}
	gating.sent, gating.waited = map[string]bool{}, map[string]cell{}
	if len(w.Throws) == 0 {
		return nil, nil, false
	}
	if worth, left := chain(known, w.Throws, live); worth != nil {
		return worth, left, true
	}
	f := toExit()
	best, bestD := -1, 0
	for i, mo := range live {
		if _, out := outOf[mo.Id]; out {
			continue
		}
		if d := f.distance(cell(mo.Position)); d >= 0 &&
			(best < 0 || d < bestD) {
			best, bestD = i, d
		}
	}
	if best < 0 {
		return nil, nil, false
	}
	left := map[string]bool{}
	var home map[cell]bool
	for _, mo := range live {
		at := cell(mo.Position)
		if f.distance(at) <= bestD ||
			gating.tries[mo.Id] >= gateTries ||
			!spine.behind(cell(live[best].Position), at) {
			continue
		}
		if home == nil {
			home = flood(known, cell(live[best].Position), regroupSearchNodes)
		}
		if !home[at] {
			left[mo.Id] = true
		}
	}
	if len(left) == 0 {
		return nil, nil, false
	}
	worth := map[cell]bool{}
	for c, landings := range w.Throws {
		for _, to := range landings {
			if home[to] {
				worth[c] = true
			}
		}
	}
	return worth, left, false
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
func chain(known grid, throws map[cell][]cell,
	live []game.DtoMouse) (map[cell]bool, map[string]bool) {
	home := map[cell]bool{}
	for x := -game.ExitRadius; x <= game.ExitRadius; x++ {
		for y := -game.ExitRadius; y <= game.ExitRadius; y++ {
			if c := (cell{exit[0] + x, exit[1] + y}); !home[c] &&
				open(known, c) {
				maps.Copy(home, flood(known, c, regroupSearchNodes))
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
		for c, landings := range throws {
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
			maps.Copy(reach, flood(known, c, regroupSearchNodes))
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

// flood is every cell of g a mouse on from can walk to, up to nodes of
// them.
func flood(g grid, from cell, nodes int) map[cell]bool {
	in := map[cell]bool{from: true}
	queue := []cell{from}
	for len(queue) > 0 && len(in) < nodes {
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

// groundNodes bounds the floods that tell whether two landings of one
// teleport lie on the same ground.
const groundNodes = 1000

// landing is a cell a teleport has thrown a mouse of ours onto, and the
// expected price of getting there by its throws, in units.
type landing struct {
	to   cell
	cost int
}

// priced is the landings of the entrances of jumps that use admits, each at
// its expected price: throw steps a try, times the tries a landing on its
// ground takes, all the entrance's landings over those joined to it by
// known floor. A throw lands at random within gateRadius (in rounds
// 18561-18564, 109 of 213 beside the entrance), so an entrance that once
// put a mouse beyond a wall is a lottery, not a step (ticket 28).
func priced(known grid, jumps map[cell][]cell, throw float64,
	use func(cell) bool) map[cell][]landing {
	out := map[cell][]landing{}
	for c, landings := range jumps {
		if !use(c) {
			continue
		}
		cost := map[cell]int{}
		for _, to := range landings {
			if _, ok := cost[to]; ok {
				continue
			}
			ground := flood(known, to, groundNodes)
			on := 0
			for _, l := range landings {
				if ground[l] {
					on++
				}
			}
			price := int(math.Round(throw * unit * float64(len(landings)) /
				float64(on)))
			for _, l := range landings {
				if ground[l] {
					cost[l] = price
				}
			}
		}
		for _, to := range landings { // each once, in the order thrown
			if price, ok := cost[to]; ok {
				out[c] = append(out[c], landing{to, price})
				delete(cost, to)
			}
		}
	}
	return out
}

// senders are the first of each gate's queue: a mouse left behind queues
// for the gate nearest it. In round 18653-84d0ee, turn 349, the mice left
// stood on two grounds over 150 cells apart, each with its own gate
// (ticket 28).
func senders(live []game.DtoMouse, left map[string]bool, gate map[cell]bool,
	last map[string]bool) map[string]bool {
	by := map[cell]map[string]bool{} // left by the gate nearest each
	for _, mo := range live {
		if !left[mo.Id] {
			continue
		}
		d, near := math.MaxInt, cell{}
		for c := range gate {
			if e := manhattan(cell(mo.Position), c); e < d ||
				e == d && cmp.Or(c[0]-near[0], c[1]-near[1]) < 0 {
				d, near = e, c
			}
		}
		if by[near] == nil {
			by[near] = map[string]bool{}
		}
		by[near][mo.Id] = true
	}
	out := map[string]bool{}
	for _, l := range by {
		out[queue(live, l, gate, last)[0].Id] = true
	}
	return out
}

// queue orders the mice left behind for the gates' throws, one a throw:
// coin carriers first, then the mouse on a gate, the one that went for it
// last turn, the one carrying most coins, the one nearest a gate, the
// lowest ID (DECISIONS, Squad shape). Replayed on round 18674-62b6ef,
// turns 429-480, two carriers of 7 coins each took the turn from each
// other as they walked, hence the one that went last turn.
func queue(live []game.DtoMouse, left map[string]bool, gate map[cell]bool,
	last map[string]bool) []game.DtoMouse {
	near := func(mo game.DtoMouse) int {
		d := math.MaxInt
		for c := range gate {
			d = min(d, manhattan(cell(mo.Position), c))
		}
		return d
	}
	is := func(b bool) int {
		if b {
			return 0
		}
		return 1
	}
	var q []game.DtoMouse
	for _, mo := range live {
		if left[mo.Id] {
			q = append(q, mo)
		}
	}
	slices.SortFunc(q, func(a, b game.DtoMouse) int {
		return cmp.Or(
			cmp.Compare(is(a.Pocket.Coins > 0), is(b.Pocket.Coins > 0)),
			cmp.Compare(is(near(a) == 0), is(near(b) == 0)),
			cmp.Compare(is(last[a.Id]), is(last[b.Id])),
			cmp.Compare(b.Pocket.Coins, a.Pocket.Coins),
			cmp.Compare(near(a), near(b)), strings.Compare(a.Id, b.Id))
	})
	return q
}

// behind reports whether the mouse on at, farther from the exit than its
// mate on mate by the field, is left behind by it, by the spine test s
// (D46), nil for none.
// The field takes unseen cells as open, so a mate thrown into a pocket
// near the exit reads nearer it than the mice on the spine. Inside ring 2
// a mouse is left behind only by a mate on a component that joins the
// exit, is at least as likely a spine as not, or is likelier one than the
// mouse's own. In rounds 18891-18916, 8 throws of mice queued after a mate
// in a pocket took them off the spine (round 18900, turn 161: mate at
// odds -6.6, mice at -0.9; 18911, turn 272: mate at -1.3, mouse at 1.2).
// In round 18895, turns 248-266, the mate stood on the spine at odds -0.7
// and drew the mice, at -3.8, through [451,260] onto it.
func (s *spines) behind(mate, at cell) bool {
	if s == nil {
		return true
	}
	k, ok := s.at(mate)
	if !ok || k.certain || k.odds >= 0 {
		return true
	}
	own, ok := s.at(at)
	return ok && k.odds > own.odds
}
