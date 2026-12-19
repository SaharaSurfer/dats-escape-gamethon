// Package planner chooses the live bot's moves. The round loop and the
// replay harness call the same Plan.
package planner

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// Preset is a named set of knobs that tune the planner. A missing knob
// reads as zero.
type Preset map[string]float64

// LoadPresets reads every preset from a presets file.
func LoadPresets(path string) (map[string]Preset, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var all map[string]Preset
	return all, json.Unmarshal(b, &all)
}

// Debug is what the planner tells the viewer about its choice.
type Debug struct {
	Note string `json:"note"`
	// Waypoint is where our human has sent the squad, while it walks
	// there: the first of Orders.
	Waypoint []int `json:"waypoint,omitempty"`
	// Orders are the orders the mice walk by this turn, empty when none
	// stands.
	Orders []Order `json:"orders"`
	// Teams is each live mouse's team, 0 or 1, while the squad walks as
	// two (D33).
	Teams map[string]int `json:"teams,omitempty"`
	// Frontier is the frontier the first leader walks to this turn.
	Frontier *Frontier `json:"frontier,omitempty"`
	// HitLanes are the lanes balls hit our mice on this round (hitLanes):
	// each cell costs a step more, no mouse eats on one, and no move of a
	// mouse a ball kills ends on one when it can end before it, nor enters
	// one it can walk round (D43).
	HitLanes []contracts.BallLane `json:"hitLanes,omitempty"`
}

// Order is a waypoint order and the live mice that walk by it.
type Order struct {
	Position [2]int   `json:"position"`
	Mice     []string `json:"mice"`
}

// Frontier is a leader's choice of frontier, for the viewer: the seen
// floor cell beside the unseen one it heads for, the steps to it over
// floor we know, and whether it kept the unseen cell from a turn before.
type Frontier struct {
	MouseID string `json:"mouseId"`
	Cell    [2]int `json:"cell"`
	Kept    bool   `json:"kept"`
	Cost    int    `json:"cost"`
}

// Rules constants, from contracts/rules-source.md.
const (
	baseSpeed      = 8 // 5 until the balance change of 2026-12-12
	coinCapacity   = 5
	cheeseCapacity = 2
	beltBonus      = 2
	maxHP          = 100
	cheeseHeal     = 50
)

// Search limits keep one mouse's planning cheap.
const (
	lootSearchNodes = 4000
	// regroupSearchNodes reaches a leader a teleport put far around a wall.
	regroupSearchNodes = 40000
)

type cell = model.Cell

// str writes a cell as the API does, [x,y].
func str(c cell) string { return fmt.Sprintf("[%d,%d]", c[0], c[1]) }

// exit is the centre of the evacuation zone. OQ2: assumes it is the centre
// of the map, read from each state: the outer ring fits centre (455,455) on
// the maps of 911 cells and (411,411) on the map of 823 (ModelZone, round
// 18516-6b9e20). No mouse of ours has come within 250 cells of it yet. A
// state without a size keeps the first guess, (450,450).
var exit = cell(game.MapCenter(nil))

func locateExit(s *game.State) { exit = cell(game.MapCenter(s.Size)) }

// Plan returns the moves for the current turn. It does no network I/O and
// returns its best plan once budget has passed.
//
// The squad heads for the exit in one column behind its leader (D4, D17),
// picking up cheese (D16) and coins (D1) only on the way. A healthy mouse
// dashes only at an enemy attacking our mice, or at an idle one the hit
// kills (D9, D10). D12: walking off at once leaves the spawn. D33: with
// the preset's "split" set, the squad walks as two such columns.
func Plan(
	w *model.World,
	p Preset,
	budget time.Duration,
) (game.Moves, Debug) {
	locateExit(&w.State)
	s := &w.State
	startAims(s.RoundId)
	var note strings.Builder
	var live []game.DtoMouse
	for _, mo := range s.Mice {
		if mo.Hp > 0 && len(mo.Position) == 2 {
			live = append(live, mo)
		}
	}
	// A waypoint from the viewer stands in for the exit until the squad
	// arrives there, over every preset: the mice walk there round walls
	// and hazards, and neither fight nor pick up loot.
	// D33: each team walks by its own order.
	dest := [2]cell{exit, exit}
	destReach := [2]int{game.ExitRadius, game.ExitRadius}
	destName := [2]string{"exit", "exit"}
	debug := Debug{Orders: []Order{}}
	team, march := ordered(w, live, int(p["split"]), &note)
	if team != nil {
		debug.Teams = map[string]int{}
	}
	for t, m := range march {
		if !m.on {
			continue
		}
		dest[t], destReach[t], destName[t] = m.at, 0, "waypoint"
		o := Order{Position: m.at, Mice: []string{}}
		for _, mo := range live {
			if team[mo.Id] == t {
				o.Mice = append(o.Mice, mo.Id)
			}
		}
		if team != nil || t == 0 {
			debug.Orders = append(debug.Orders, o)
		}
		if debug.Waypoint == nil {
			debug.Waypoint = m.at[:]
		}
	}
	for _, mo := range live {
		if team != nil {
			debug.Teams[mo.Id] = team[mo.Id]
		}
	}
	marching := march[0].on || march[1].on
	moves := game.Moves{RoundId: s.RoundId, TurnNo: s.TurnNo}

	// D36: a cell costs its hatch risk, an unseen one its guess too. In
	// round 18521-02c86e 15 of 34 hatch falls were members off the cells
	// their leader had tried. The cells a mate walks this turn count as
	// walked where it gets there first: a hatch there fires under it.
	safe := w.SafeCells()
	struck, drawn := hitLanes(w)
	debug.HitLanes = drawn
	g := grid{terrain: w.Terrain, hazard: hazards(w), walked: w.Walked,
		mates: map[cell]int{}, hit: int(p["hatch"]), safe: safe, hitLanes: struck,
		guess:   predicted(w, p["wallBet"], p["probableWall"]),
		pinched: pinched(w.Terrain), foes: nearFoes(s),
		rimTax: int(p["rimTax"]), rimWidth: int(p["rimWidth"]),
		laneTax: int(p["laneTax"])}
	g.board = newBoard(g)
	// D42: near the exit the leader looks round it, not back out.
	g.exitSlack = p["exitSlack"]
	g.exitFence = exitFence(s, live, p["nearExit"], g.exitSlack)
	// By where it leads, whether a hatch kills the mouse and whether it
	// pays the rim tax.
	type fieldKey struct {
		dest         cell
		frail, fence bool
		rimTax       int
	}
	exitFields := map[fieldKey]*field{}
	recent := recentTrail(w)
	// The way to the exit avoids only the hazards that stay put: a ball's
	// sweep moves each turn and would swing the way from one corridor to
	// another. The move takes a downhill step clear of it, or stops.
	still := standing(w)
	maps.Copy(still, blockedLanes(w)) // a cell a ball sweeps every turn
	coins, cheese, bags := remembered(s)
	ends := map[cell]bool{} // end cells already claimed this turn
	// A mouse walks through any other mouse (round 18510-1e793d, turn
	// 496), but a standing one keeps its cell: a move that ends on an
	// enemy loses its last step.
	for _, e := range s.Enemy {
		if len(e.Position) == 2 {
			ends[cell(e.Position)] = true
		}
	}
	// D17: the squad walks as one column. Its leader plans first; the others
	// walk to where it ends this turn, and stop short of claimed cells, so
	// they fall in single file behind it on the cells it has just tried.
	// D13: the leader scouts and meets the traps first. A mouse gives the
	// lead to one fitter to meet them: one with more gear, of equals one
	// wearing a cap (D11: it takes one trap's damage), then one with more
	// HP, then one with more cheese to heal with. It gives it only to one
	// close by: the others walk to the leader, and a lead passing between
	// mice far apart turns them round. Of the rest the most geared leads,
	// then the mouse carrying fewest coins, the lowest ID of equals.
	for _, c := range idle(s) {
		g.hazard[c], still[c] = true, true
	}
	// An order through a teleport opens it, unless a ball sweeps it.
	sweep := sweeps(w)
	next := nextSweeps(w) // D28: no turn ends where a ball rolls next
	rest := noRest(w)     // nor, ever, where one rolls this turn or the next
	// D13: a trap fires under a mouse that starts the next turn on it
	// once it is armed again (round 18540-3271a9, turn 83).
	armed := func(c cell) bool {
		t, ok := w.Traps[c]
		return ok && t.Active(s.TurnNo+1)
	}
	// D16: a mouse eats before a step a trap there could kill it on.
	lines := ballLines(w)
	maps.Copy(lines, struck)
	unproven := func(c cell) bool { return hatchRisk(safe[c]) > 0 }
	for t, m := range march {
		if m.thrown != nil && !sweep[dest[t]] {
			delete(g.hazard, dest[t])
			delete(still, dest[t])
		}
	}
	// D27: a squad that gets no nearer the exit tries a teleport.
	known := grid{terrain: w.Terrain, seenOnly: true, walked: w.Walked}
	stuck := stalled(w, known, live, marching, int(p["stall"])) && !marching
	// D46: the spine test. D48: the mice a throw took out of a component
	// likelier a spine, by the entrance that threw them.
	g.spine = newSpines(g, p["spineBet"])
	outOf := map[string]cell{}
	for _, mo := range live {
		if g.spine == nil {
			break
		}
		if e, ok := g.spine.outOf(cell(mo.Position), w.Throws); ok {
			outOf[mo.Id] = e
		}
	}
	// D25: a mouse left behind takes the teleport that threw a mate on.
	// gates counts each mouse's tries even under an order.
	var gate map[cell]bool
	var leftBehind map[string]bool
	var chained bool // the gates lead on to the exit
	toGate := g      // seen floor, with the gates open
	if len(live) > 0 {
		gate, leftBehind, chained = gates(w, known, func() *field {
			eg := g // the field most mice use this turn
			eg.hazard, eg.trail = still, recent
			f := newField(eg, dest[0], destReach[0])
			exitFields[fieldKey{dest[0], eg.frail, eg.fence, eg.rimTax}] = &f
			return &f
		}, live, g.spine, outOf)
		if marching {
			gate, leftBehind = nil, nil
		}
		// A mouse stepped on each gate, seen or not.
		toGate.seenOnly, toGate.walked = true, maps.Clone(w.Walked)
		toGate.mates = nil
		toGate.hazard = maps.Clone(g.hazard)
		for c := range gate {
			delete(toGate.hazard, c)
			toGate.walked[c] = true
		}
	}
	// D27: the throws the leader's way by frontiers may take, judged by
	// where they lead: inside reuseIn always, inside walkOut once stalled.
	jumps := priced(known, w.Throws, p["throw"],
		func(c cell) bool { return reusable(c, p, false) })
	stalledJumps := jumps
	if stuck {
		stalledJumps = priced(known, w.Throws, p["throw"],
			func(c cell) bool { return reusable(c, p, true) })
	}
	// D25: one mouse at a time takes each gate, the first of its queue;
	// its mates look round their own ground meanwhile.
	sender := senders(live, leftBehind, gate, gating.senders)
	gating.senders = map[string]bool{}
	// A ball's sweep cuts no mouse off: it moves on. In round
	// 18525-68941e, turns 444-498, a ball's lane lay between the leader
	// and its mate. The mate was cut off on 3 turns of 4 and walked away;
	// on the fourth it was a straggler again, and the leader waited for
	// it on the one turn it could cross the lane.
	steady := g
	steady.hazard = still
	// D44: the floor we know that joins the exit, and the exit's cells.
	seenWay := steady
	seenWay.seenOnly, seenWay.mates = true, nil
	exitCells, joined := map[cell]bool{}, map[cell]bool{}
	for x := -game.ExitRadius; x <= game.ExitRadius; x++ {
		for y := -game.ExitRadius; y <= game.ExitRadius; y++ {
			exitCells[cell{exit[0] + x, exit[1] + y}] = true
		}
	}
	for c := range exitCells {
		if !joined[c] && open(seenWay, c) {
			maps.Copy(joined, flood(seenWay, c, regroupSearchNodes))
		}
	}
	// D49: which mice on floor joined to the exit leave now and which
	// fill their pockets first, and the way out of each.
	leaving, fillers, outWays := fillOrLeave(s, live, marching,
		int(p["fillFrom"]), func(from cell) []cell {
			if !joined[from] {
				return nil
			}
			return nearest(seenWay, from, exitCells, regroupSearchNodes)
		})
	// D25: a mouse left behind leads no one.
	relieved := maps.Clone(leftBehind)
	if relieved == nil {
		relieved = map[string]bool{}
	}
	// D49: nor does one that leaves: it waits for no one and no one
	// follows it out.
	maps.Copy(relieved, leaving)
	for _, a := range live {
		for _, b := range live {
			if team[a.Id] == team[b.Id] && fitter(b, a) > 0 && !leaving[b.Id] &&
				manhattan(cell(a.Position),
					cell(b.Position)) <= regroupSpread {
				relieved[a.Id] = true
			}
		}
	}
	order := func(a, b game.DtoMouse) int {
		return cmp.Or(gear(b)-gear(a), a.Pocket.Coins-b.Pocket.Coins,
			strings.Compare(a.Id, b.Id))
	}
	// D48: nor does one a throw took out of a likelier component while a
	// mate stands there: the lead passes to the first of those mates that
	// may lead, not to a mouse elsewhere (a first build passed it to one 90
	// cells off on the ring in round 18914-4ad8d8, turn 227), and they do
	// not follow it out.
	for _, a := range live {
		e, ok := outOf[a.Id]
		if !ok {
			continue
		}
		heir := -1
		for i, b := range live {
			if team[a.Id] == team[b.Id] && !relieved[b.Id] &&
				g.spine.id(cell(b.Position)) == g.spine.id(e) &&
				(heir < 0 || order(b, live[heir]) < 0) {
				heir = i
			}
		}
		if heir >= 0 {
			relieved[a.Id] = true
			if squadLead.id[team[a.Id]] == a.Id {
				squadLead.id[team[a.Id]] = live[heir].Id
			}
		}
	}
	// The leader keeps the lead until it dies, is left behind or a fitter
	// mouse stands within reach: in round 18535-fe9445, turns 404-500, the
	// lead passed to and fro as a less fit mouse drifted 18 cells off its
	// mates, each leader waited for the other, and no mouse moved.
	// D33: under a split the first team comes first, each team behind
	// the leader it had.
	keeps := func(mo game.DtoMouse) bool {
		return squadLead.round == s.RoundId && !relieved[mo.Id] &&
			squadLead.id[team[mo.Id]] == mo.Id
	}
	slices.SortFunc(live, func(a, b game.DtoMouse) int {
		if team[a.Id] != team[b.Id] {
			return team[a.Id] - team[b.Id]
		}
		if keeps(a) != keeps(b) {
			if keeps(a) {
				return -1
			}
			return 1
		}
		if leaving[a.Id] != leaving[b.Id] { // D49: a leaver last
			if leaving[a.Id] {
				return 1
			}
			return -1
		}
		if relieved[a.Id] != relieved[b.Id] {
			if relieved[a.Id] {
				return 1
			}
			return -1
		}
		return order(a, b)
	})
	if len(live) > 0 {
		squadLead.round, squadLead.id[0] = s.RoundId, live[0].Id
	}
	// D46: inside ring 2 the leader looks for the spine, and D42 holds no
	// squad in a pocket.
	if g.spine != nil && len(live) > 0 {
		k, ok := g.spine.at(cell(live[0].Position))
		if ok && !k.certain && k.odds < 0 {
			g.exitFence = 0
		}
	}
	aim := cell{-1, -1} // D46: the unseen cell the first leader heads for
	// A teleport can drop the leader beyond a wall. The members cut off
	// from it walk as a second column behind the first of them. Each
	// column regroups: its leader slows while a member straggles, and
	// waits while one is far behind.
	var led [2]cell // where each column's leader ends this turn
	column := make([]int, len(live))
	head := [2]int{0, -1}
	// Under a waypoint order a member with no way to the leader over
	// floor we know walks to the waypoint itself, and no leader waits
	// for it: the squad meets there. Same round, turns 416-443: a
	// teleport took the leader 15 cells off, and its mate, 3 cells from
	// the waypoint, left it to chase the leader through walls it had not
	// seen.
	// So does a member nearer the waypoint, over floor we know, than its
	// leader. In round 18552-0487ab, turn 78, the teleport on [315,40]
	// threw the leader to [311,33], 50 steps round; its four mates, 4 to
	// 8 steps from the waypoint [315,38], walked 15 turns round to it.
	solo := make([]bool, len(live))
	if len(live) > 0 {
		led[0] = cell(live[0].Position)
		known := steady
		known.seenOnly, known.mates = true, nil
		for i, mo := range live[1:] {
			at := cell(mo.Position)
			if team[mo.Id] == 1 { // D33: the second team is a column
				column[i+1] = 1
				if head[1] < 0 {
					head[1], led[1], squadLead.id[1] = i+1, at, mo.Id
					continue
				}
			}
			lead := led[column[i+1]]
			to := map[cell]bool{lead: true}
			if at == lead {
				continue
			}
			if dest := dest[column[i+1]]; march[column[i+1]].on {
				way := nearest(known, at, to, regroupSearchNodes)
				there := nearest(known, at, map[cell]bool{dest: true},
					regroupSearchNodes)
				solo[i+1] = way == nil ||
					there != nil && len(there) < len(way)
			}
			if team == nil &&
				nearest(steady, at, to, regroupSearchNodes) == nil {
				column[i+1] = 1
				if head[1] < 0 {
					head[1], led[1] = i+1, at
				}
			}
		}
	}
	// D23: with gap set, each member leaves that many empty cells between
	// it and the one ahead, so one ball sweep covers fewer of them and
	// mates block each other less (round 18522-7a4240: 159 moves lost to
	// a mate's cell in 320 turns). The column is that much longer before
	// the leader slows for it.
	gap := int(p["gap"])
	scout := p["scout"] > 0
	var columnSize [2]int
	var trail [2]columnStep
	fresh := map[cell]bool{}
	slack := gap * (len(live) - 1)
	var rank [2]int     // the members planned so far, per column
	var straggle [2]int // how far each column's last member is behind
	for i, mo := range live {
		col := column[i]
		d := manhattan(cell(mo.Position), led[col])
		if scout {
			d -= columnSize[col] * (gap + 1)
		}
		columnSize[col]++
		if solo[i] || leftBehind[mo.Id] || leaving[mo.Id] {
			continue // no leader waits for it
		}
		straggle[column[i]] = max(straggle[column[i]], d)
	}
	if scout {
		slack = 0
	} // straggle already discounts the desired formation
	waiting, slowing := regrouping(s.RoundId, s.TurnNo, live, head, straggle,
		regroupSpread+slack)
	targets := targets(w)
	kept := reserveCheese(g, live, cheese)
	jam := jammed(s, live, team)
	// The others of a jam stand this turn, so the one mover ends off them
	// and walks round them: a path cut short on a standing mate loses
	// every step again. In round 18522-7a4240, turns 360-481, the leader
	// behind a mate sent one such path for 122 turns.
	for _, mo := range live {
		if _, ok := jam[mo.Id]; ok {
			c := cell(mo.Position)
			ends[c], g.hazard[c], still[c] = true, true, true
		}
	}
	// D40: joint kills, planned before any mouse walks so that none ends
	// on a strike cell. D9: a column's leader never fights, nor a mouse
	// that would eat, nor one marching to an order, nor one a teleport
	// throws before it acts.
	var fighters []game.DtoMouse
	for i, mo := range live {
		at := cell(mo.Position)
		t := w.Traps[at]
		_, stuck := jam[mo.Id]
		if mo.Hp > maxHP-cheeseHeal && float64(mo.Hp) > p["eatAnywhere"] &&
			!march[column[i]].on &&
			i != head[column[i]] && !stuck &&
			(t.Type != "teleport" || !t.Active(s.TurnNo)) {
			fighters = append(fighters, mo)
		}
	}
	joint := strikes(g, fighters, targets, ends, next)
	// freed reports that a mouse of that jam has its command this turn;
	// one that only turns to look round stays put.
	freed := func(j int) bool {
		return slices.ContainsFunc(moves.Mice, func(c game.CommandMouse) bool {
			k, ok := jam[c.Id]
			return ok && k == j && c.Facing == ""
		})
	}
	tried := map[int]cell{} // the last mouse of each jam that tried to move
	var drained [2]bool     // D49: no frontier left for a column's fillers
	for i, mo := range live {
		from := cell{mo.Position[0], mo.Position[1]}
		col := column[i]
		previous := trail[col]
		trail[col] = columnStep{from: from}
		// A teleport throws the mouse standing on it the turn it is
		// armed again, before the mouse acts: the server drops its
		// command (836 of 839 such mice; postmortem/README.md, section
		// 2, Teleports). So it gets none, and with no command the
		// server reports no move: gates learns the landing from where
		// the mouse waited. Its cell is free before a mate moves.
		if t := w.Traps[from]; t.Type == "teleport" && t.Active(s.TurnNo) {
			gating.sent[mo.Id] = leftBehind[mo.Id]
			gating.waited[mo.Id] = from
			fmt.Fprintf(&note, "%s: thrown by the teleport on %s\n",
				mo.Id, str(from))
			continue
		}
		j, alone := jam[mo.Id]
		if alone && freed(j) {
			fmt.Fprintf(&note, "%s: hold at %s after a jam\n", mo.Id, str(from))
			continue
		}
		if alone {
			// A mouse with no way round its mates leaves the move to
			// the next one.
			if last, ok := tried[j]; ok {
				g.hazard[last], still[last] = true, true
			}
			tried[j] = from
			delete(g.hazard, from)
			delete(still, from)
			clear(exitFields)
		}
		dest, destReach, destName := dest[col], destReach[col], destName[col]
		marching, thrown := march[col].on, march[col].thrown
		isLeader := i == head[col]
		leader := led[col]
		formation := scout && !marching && !alone && !solo[i] && !leftBehind[mo.Id] &&
			manhattan(leader, dest) > formationSpread &&
			manhattan(from, dest) > formationSpread
		inFile := formation && !isLeader
		behind := straggle[col]
		// D16: eating takes the mouse's turn. A hatch takes half of max HP
		// and a ball three quarters, so a mouse eats at the preset's
		// eatAnywhere HP or less, under a waypoint order too (our human,
		// 2026-12-12), and at its eatAhead HP or less before a step onto
		// unproven ground or a ball's line, or instead of standing (below).
		// D14: a ball crushes a mouse that eats on its sweep (same round,
		// turn 827, twice), so a mouse on a ball's line moves first; D28:
		// on next turn's sweep too. D13: and on a trap armed again next
		// turn: in round 18538-1751b2 a mouse ate on the hatch [423,140] on
		// turns 423 and 424, and it fired under the mouse again on turn 425.
		canEat := mo.Pocket.Cheese > 0 && !lines[from] && !g.hazard[from] &&
			!next[from] && !armed(from)
		eat := func() {
			ends[from] = true
			fmt.Fprintf(&note, "%s: heal at %s\n", mo.Id, str(from))
			moves.Mice = append(moves.Mice,
				game.CommandMouse{Id: mo.Id, Heal: pieces(mo, p["eatAhead"])})
		}
		if canEat && float64(mo.Hp) <= p["eatAnywhere"] {
			eat()
			continue
		}
		carrier := mo.Pocket.Coins > 0
		// D4: near the exit a carrier waits for no one, and takes no coin
		// or bag off its way (D42).
		home := carrier && dest == exit &&
			manhattan(from, exit) <= exitNear
		// D44: a carrier on floor we know joins the exit walks out over
		// it, ahead of its column, its leader's frontiers and any gate. In
		// round 18851-ca4b41 the teleport on [296,412] threw 65fc3a (turn
		// 492) and 8af227 (turn 497), 7 coins each, onto the ground three
		// mates had walked out over, 153 known steps from the exit; both
		// followed their leader back through the unseen and never got out.
		// A mouse with no coins walks it too, and takes the loot beside it:
		// in round 18904-e694a8 the squad of turn 320 spawned on floor
		// joined to the exit, followed a leader with no coins in, and left
		// on turns 457-483 with 0, 0, 0, 1, 1, 1 and 5 coins.
		var wayOut []cell
		if dest == exit && !marching && joined[from] {
			if way, ok := outWays[mo.Id]; ok && len(jam) == 0 {
				wayOut = way // D49: the same search, before the column
			} else {
				wayOut = nearest(seenWay, from, exitCells, regroupSearchNodes)
			}
		}
		// D49: a mouse that fills its pockets plays as if it knew no way
		// out, but takes no teleport and never steps into the exit.
		_, filling := fillers[mo.Id]
		filling = filling && wayOut != nil
		fillWay := wayOut
		if filling {
			wayOut, home = nil, false
			fmt.Fprintf(&note, "%s: fills until turn %d (way %d)\n",
				mo.Id, fillers[mo.Id], len(fillWay))
		}
		home = home || wayOut != nil
		mg := g
		if hardy(mo) == 0 {
			// The next hatch kills it: 4 of the 7 mice hatches killed
			// in that round were frail members off tried cells.
			mg.hit, mg.frail = int(p["hatchDeath"]), true
		}
		if mo.ImmunityTurns > 0 {
			mg.rimTax = 0 // D37: it crosses the rim while immune
		}
		// Ticket 31: a mouse inside ring 2 does not walk back out, nor
		// follow its leader out.
		mg.fence = !outsideRing2(from)
		kills := mo.Hp <= ballDamage && mo.Equipment.Cap == 0  // by a ball
		capacity := coinCapacity + beltBonus*mo.Equipment.Belt // D2
		speed := speedOf(mo)
		toExit := func() *field {
			key := fieldKey{dest, mg.frail, mg.fence, mg.rimTax}
			if exitFields[key] == nil {
				eg := mg
				eg.hazard, eg.trail = still, recent
				f := newField(eg, dest, destReach)
				exitFields[key] = &f
			}
			return exitFields[key]
		}
		var path []cell
		sought := cell{-1, -1} // D39: the unseen cell a frontier way heads for
		var loot map[cell]bool
		var goal string
		if cmd, ok := joint[mo.Id]; ok {
			fmt.Fprintf(&note, "%s: strikes %s with mates\n", mo.Id, cmd.Target)
			moves.Mice = append(moves.Mice, cmd)
			continue
		}
		// D9: a blocker is struck by any mouse but a leader.
		if mo.Hp > maxHP-cheeseHeal && !marching && !isLeader {
			if cmd := dash(g, mo, from, targets, ends, next); cmd != nil {
				t := cmd.Path[len(cmd.Path)-1]
				strike := add(cell{t[0], t[1]}, dirs[mo.Facing], -1)
				ends[strike] = true
				fmt.Fprintf(&note, "%s: dash at %s\n", mo.Id, cmd.Target)
				moves.Mice = append(moves.Mice, *cmd)
				continue
			}
		}
		// D27: a leader at throwHP HP or less takes no teleport after a
		// stall: no mouse that crossed ring 2 under 100 HP evacuated
		// (postmortem/README.md, section 3).
		// D46: nor one inside ring 2's outer edge, its corridor included:
		// there the spine rule leads. The stall clock counts steps to the
		// exit, so a leader walking the ring to an axis, or out of a pocket,
		// is stalled, and its walk to a teleport passes no spine test: in
		// rounds 18891-18916 such walks made 48 throws inside radius 210,
		// none onto a spine, and in round 18905, turns 286-841, the leader
		// on the corridor at [601,462] turned between the way on and the
		// teleport on [609,414] every turn or two, and nobody got out.
		tries := stuck && isLeader && float64(mo.Hp) > p["throwHP"] &&
			(mg.spine == nil || outsideRing2(from))
		// D26, D31: the leader's way by frontiers, found once a turn.
		var frontier func() ([]cell, cell, cell)
		byFrontier := func() ([]cell, cell, cell) {
			if frontier == nil {
				k, ok := keeping(mo.Id, "frontier", s.TurnNo)
				fg := mg
				fg.jumps, fg.noRest, fg.room = jumps, rest, int(p["room"])
				fg.forage = filling // D49
				if tries {
					fg.jumps = stalledJumps
				}
				if at, ok := headed(1-col, s.TurnNo); ok && team != nil {
					fg.apart = &at // D33
				}
				path, unseen, via := frontierPath(fg, *toExit(), from, speed,
					int(p["frontier"]), k.at, ok, max(1, int(p["ahead"])),
					still)
				if i == 0 {
					aim = unseen
				}
				if team != nil && unseen != (cell{-1, -1}) {
					heading(col, unseen, s.TurnNo)
				}
				frontier = func() ([]cell, cell, cell) {
					return path, unseen, via
				}
			}
			return frontier()
		}
		// A mouse an order's teleport threw holds where it landed while
		// its mates come through.
		hold := thrown[mo.Id]
		// The teleports the mouse may step on this turn, and the grid
		// and the walk that take it there.
		var jump map[cell]bool
		var jg grid
		var look []cell // D25: the way of a mouse looking round
		var lookAt cell
		walk := regroupSearchNodes
		switch {
		case wayOut != nil: // D44: it walks out, through no teleport
		case filling: // D49: a throw may cost it its known way out
		case leftBehind[mo.Id]: // D25
			jump, jg, walk = gate, toGate, gateWalk
			jg.fence = mg.fence
			// Ticket 28: a chain of throws that got a mate out is the
			// way, however far: every mouse left heads for it and queues
			// beside its gate. In round 18653, turns 349-898, two mice
			// never had a seen way to the exit while both evacuees got in
			// by five throws.
			if chained {
				walk = regroupSearchNodes
			}
			// D46: but inside ring 2 only over floor we know: through the
			// unseen the way to the entrance takes pockets for open, and
			// the mouse looks round as a leader would instead. In round
			// 18906, turns 830-899, two mice walked for [556,374], one
			// with 7 coins that burned; in round 18892 two mice walked 237
			// mouse-turns for [423,411].
			blind := chained && mg.spine != nil && mg.fence &&
				nearest(jg, from, jump, lootSearchNodes) == nil
			if blind || !sender[mo.Id] && (!chained || jump[from]) {
				// A throw takes one mouse every five turns, and a mate
				// beside the gate only stands: it looks round instead,
				// for a way the gate does not lead. One on the gate
				// steps off for the first of the queue.
				// D31 would lead it to the gate again, so no throw is
				// part of its way.
				k, ok := keeping(mo.Id, "frontier", s.TurnNo)
				fg := mg
				fg.noRest, fg.room = rest, int(p["room"])
				if way, unseen, _ := frontierPath(fg, *toExit(), from, speed,
					int(p["frontier"]), k.at, ok, max(1, int(p["ahead"])),
					still); len(way) > 0 {
					look, lookAt, jump = way, unseen, nil
				}
				if blind {
					jump = nil
				}
			}
		case thrown != nil && !thrown[mo.Id]: // an order through one
			jump, jg = map[cell]bool{dest: true}, mg
		case isLeader && !marching && len(w.Throws[from]) > 0:
			// D31: on an entrance its way takes, it waits for the throw.
			if _, _, via := byFrontier(); via == from {
				jump = map[cell]bool{from: true}
			}
		case tries && !marching: // D27
			jump = teleports(w)
			maps.DeleteFunc(jump, func(c cell, _ bool) bool {
				return !reusable(c, p, true)
			})
			jg, walk = through(mg, jump, sweep), stuckWalk
		}
		if jump[from] {
			// It fires under the mouse once it is armed again; till then
			// the mouse looks round. It has had its chance to dash.
			ends[from] = true
			if sender[mo.Id] {
				gating.senders[mo.Id] = true
			}
			gating.sent[mo.Id] = leftBehind[mo.Id]
			gating.waited[mo.Id] = from
			fmt.Fprintf(&note, "%s: teleport %s, waiting on it\n",
				mo.Id, str(from))
			moves.Mice = append(moves.Mice, lookRound(mo))
			continue
		}
		if jump != nil {
			path = nearest(jg, from, jump, lootSearchNodes)
			if leftBehind[mo.Id] && (path == nil || len(path) > walk) {
				// No seen floor, or none short, may join the gate's ground
				// to the mouse's: it walks there through unseen cells, as
				// D27 does. In round 18674-62b6ef, turns 429-480, the way
				// from the squad to [408,440] was 43 to 123 steps, every
				// one through the unseen.
				path = nearest(through(mg, jump, sweep), from, jump,
					regroupSearchNodes)
				if !chained {
					walk = stuckWalk
				}
			}
			if len(path) > walk {
				path = nil
			}
			if path != nil {
				goal, gating.sent[mo.Id] = "teleport", leftBehind[mo.Id]
				if sender[mo.Id] {
					gating.senders[mo.Id] = true
				}
			}
		}
		// D4: the exit comes first; loot only on the way there. D17: the
		// others keep their place in the column and pick up only loot
		// beside it.
		// D24: cheese and bags within near cells are fetched off the way
		// too, by a member as well.
		// D37: while immune, a mouse takes loot only if it can still get
		// past the outer ring corridor before immunity ends: the way to
		// the loot and on in at most the steps it has left.
		late := func(l cell, steps int) bool {
			return mo.ImmunityTurns > 0 &&
				steps+wayIn(l) > mo.ImmunityTurns*speed
		}
		inTime := func(path []cell) bool {
			return len(path) == 0 || !late(path[len(path)-1], len(path))
		}
		// D44: a mouse with room and a known way out judges loot by that
		// way, not by the field, which takes unseen cells for open: on a
		// winding known way almost nothing lay on the field's way. It
		// takes what lies within wayLoot steps of the way over floor we
		// know, not through the exit, which takes it out; a mouse the next
		// hatch kills only over floor that hides none.
		// Round 18900, turns 385-395: 54da0b, 6 of 7 coins, passed
		// [405,568] and [400,583], 9-10 steps off its way.
		var beside map[cell]bool
		besideWay := func(loot map[cell]bool) map[cell]bool {
			if beside == nil {
				on := []cell{from}
				for _, c := range wayOut {
					if !exitCells[c] {
						on = append(on, c)
					}
				}
				beside = nearWay(seenWay, on, wayLoot, func(c cell) bool {
					return !exitCells[c] && (!mg.frail || !unproven(c))
				})
			}
			out := map[cell]bool{}
			for l := range loot {
				if beside[l] {
					out[l] = true
				}
			}
			return out
		}
		reach := func(all map[cell]bool, detour, near int) []cell {
			if marching {
				return nil
			}
			// D28: loot on a cell no turn can end on is no target: the
			// mouse would wait beside it for good. In round 18552-0487ab
			// the bags of mice a ball had crushed lay on its lane, on
			// [764,412] and [72,525]; the leader stood one step from
			// them on turns 274-322 and 696-898 and its column behind it.
			// D43: nor, to a mouse a ball kills, on a hit lane, where its
			// move does not end (trim): in rounds 18808-18832 17 of 36 ball
			// hits on a mouse fetching a bag fell on the line it lay on,
			// dropped there by a mate the ball had crushed.
			all = maps.Clone(all)
			maps.DeleteFunc(all, func(c cell, _ bool) bool {
				return rest[c] || kills && struck[c] ||
					late(c, manhattan(from, c))
			})
			// D42: near the exit a carrier takes only the coins and bags
			// on its way. In round 18819-821e6e, turns 284-300, the leader
			// at radius 13 with 33 coins in the squad took a coin, a bag
			// and a coin round the exit, ended at radius 38, and the squad
			// never got out.
			byWay := home && goal != "cheese" && wayOut != nil &&
				mo.Pocket.Coins < capacity
			// D49: a mouse that fills its pockets takes a coin or a bag
			// fillReach steps off over floor we know, wherever it lies.
			forage := filling && goal != "cheese"
			if byWay {
				all, near = besideWay(all), 0
			} else if home && goal != "cheese" {
				all, near = onTheWay(all, *toExit(), from, 0), 0
			}
			// D28: loot a ball only rolls over stays a target, and the
			// mouse waits beside it for the turn it can end there. In
			// round 18550-af2473, turns 196-235, the bag on [403,91] lay
			// on a ball's lane: on one turn in three it was in the sweep
			// and no target, so the leader left for the exit, and came
			// back for it the turn after, 6 steps off and one too many.
			toLoot := func(goals map[cell]bool) []cell {
				lg := mg
				if inFile {
					lg.triedOnly, lg.mates = true, nil
					goals = maps.Clone(goals)
					maps.DeleteFunc(goals, func(c cell, _ bool) bool {
						return !w.Walked[c] || manhattan(c, previous.end()) < gap+1 ||
							manhattan(c, previous.end()) > gap+1+formationSpread
					})
				}
				lg.seenOnly, lg.forage = forage, forage
				lg.hazard = maps.Clone(mg.hazard)
				for c := range goals {
					if !still[c] {
						delete(lg.hazard, c)
					}
				}
				return nearest(lg, from, goals, lootSearchNodes)
			}
			// D26: a target still there is kept, on or off the way from
			// here, while the way to it grows no longer.
			if a, ok := keeping(mo.Id, goal, s.TurnNo); ok && all[a.at] {
				path := toLoot(map[cell]bool{a.at: true})
				// A ball that turns within its own sweep is on the target
				// every turn: in round 18561-68a7eb, turns 249-899, a mouse
				// with 4 coins stood a step from the cheese on [419,275].
				swept := len(path) <= speed && (sweep[a.at] || next[a.at])
				if path != nil && len(path) <= a.length && !swept &&
					inTime(path) {
					return path
				}
				giveUp(mo.Id, a.at, s.TurnNo)
			}
			loot := all // byWay: judged by the known way already
			if !byWay && !forage {
				loot = onTheWay(all, *toExit(), from, detour)
			}
			if !isLeader && !byWay && !forage {
				// Loot beside the mouse itself is one move away, even
				// for a member far behind its leader.
				for l := range loot {
					if manhattan(l, leader) > regroupSpread &&
						manhattan(l, from) > formationSpread {
						delete(loot, l)
					}
				}
			}
			for l := range all {
				if manhattan(l, from) <= near {
					loot[l] = true
				}
			}
			// D28: no move ends on a cell a ball rolls on now or next, so loot
			// there is out of reach this turn: in round 18536-35ca1a,
			// turns 403-420, two mice walked up to two bags on a ball's
			// lane and back, stopping a cell short each time.
			for l := range loot {
				if givenUp(mo.Id, l, s.TurnNo) || next[l] || sweep[l] {
					delete(loot, l)
				}
			}
			// The straight line may hide a wall: a long way round is
			// no detour.
			path := toLoot(loot)
			if forage && len(path) > fillReach ||
				!forage && len(path) > 2*detour || !inTime(path) {
				return nil
			}
			return path
		}
		free := map[cell]bool{} // the cheese not kept for a mate
		for c := range cheese {
			if id, ok := kept[c]; !ok || id == mo.Id {
				free[c] = true
			}
		}
		if path == nil && mo.Pocket.Cheese == 0 {
			goal, loot = "cheese", cheese
			path = reach(free, lootDetour, lootNear) // D16
			if path == nil && frail(mo) && !marching {
				// The next hatch kills it: it leaves the way and the
				// column for the piece kept for it.
				own := map[cell]bool{}
				for c, id := range kept {
					own[c] = id == mo.Id
				}
				if path = nearest(mg, from, own, lootSearchNodes); !inTime(path) {
					path = nil
				}
			}
		}
		// D24: a second piece heals a second hatch, so a mouse with room
		// takes a free one before any bag.
		if path == nil &&
			mo.Pocket.Cheese < cheeseCapacity+beltBonus*mo.Equipment.Belt {
			goal, loot = "cheese", cheese
			path = reach(free, lootDetour, lootNear)
		}
		// D41: a carrier that knows a way to the exit over floor no hatch
		// can lie under takes no bag at all: it has coins and a safe way
		// to bring them out.
		clearHome := func() bool {
			if !carrier || dest != exit {
				return false
			}
			f := toExit()
			way := f.descend(mg, from, math.MaxInt32)
			if len(way) == 0 || f.distance(way[len(way)-1]) != 0 {
				return false
			}
			for _, c := range way {
				if !game.InExit(c[:], s.Size...) &&
					(mg.terrain[c] != model.Floor || unproven(c)) {
					return false
				}
			}
			return true
		}
		if path == nil && !clearHome() {
			// D2. D21: a body lies where a trap fired, so its bag is
			// worth the walk only to a mouse that can use what is in
			// it and gets there before the trap is armed again.
			// A bag that turned up where a mouse died hides a hatch 9%
			// of the time (hatchRisk), so a mouse that hatch would kill
			// leaves it alone (D36).
			goal, loot = "bag", map[cell]bool{}
			for c := range bags {
				t, trap := w.Traps[c]
				if mg.shunned(c) {
					continue
				}
				if wants(mo, seen.holds[c]) && !still[c] && (!trap ||
					manhattan(from, c) <=
						speed*(t.FiredTurn+trapRest-1-s.TurnNo)) {
					loot[c] = true
				}
			}
			detour, near := bagDetour, lootNear
			if mo.Pocket.Coins >= capacity || mg.fence {
				// D41: a full carrier, or a mouse inside ring 2, takes
				// only a bag on its way, as a coin, and no kept one off it.
				loot = onTheWay(loot, *toExit(), from, lootDetour)
				detour, near = lootDetour, 0
			}
			path = reach(loot, detour, near)
			if path != nil {
				end := path[len(path)-1]
				if t, ok := w.Traps[end]; ok && len(path) >
					speed*(t.FiredTurn+trapRest-1-s.TurnNo) {
					path = nil
				} else {
					delete(bags, end)
				}
			}
		}
		if path == nil && mo.Pocket.Coins < capacity {
			goal, loot = "coin", coins
			path = reach(coins, lootDetour, 0)
		} else if goal == "teleport" && mo.Pocket.Coins < capacity {
			// D25, D27: a mouse with room on its way to a teleport takes a
			// coin it reaches in one move first. In round 18900-aaa0b1,
			// turns 222-332, de1422 with 1 of 7 coins walked to and queued
			// for teleports for 181 turns with coins 1-8 steps off on
			// [383,450], [383,418] and [387,444].
			goal, loot = "coin", coins
			if way := reach(coins, lootDetour, speed); way != nil &&
				len(way) <= speed {
				path = way
			} else {
				goal, loot = "teleport", nil
			}
		}
		// D49: a mouse that fills its pockets with nothing left to forage
		// leaves: no coin in reach and, for its column, no frontier.
		lost := func() bool {
			_, unseen, _ := byFrontier()
			return unseen == cell{-1, -1}
		}
		if path == nil && filling && !hold &&
			(drained[col] || isLeader && lost()) {
			drained[col], filling, wayOut, home = true, false, fillWay, true
			fill.out[mo.Id] = true
		}
		if path == nil && wayOut != nil && !hold { // D44
			if way := clearOf(wayOut, g.hazard, len(wayOut)); len(way) > 0 {
				goal, path = "out", way
			}
		}
		// D48: a leader a throw took out of a likelier component walks back
		// to it, over floor we know before any way through unseen cells,
		// round the teleport while it is armed.
		if e, ok := outOf[mo.Id]; ok && path == nil && isLeader &&
			!marching && !hold && look == nil {
			back := g.spine.cells(e)
			kg := mg
			kg.seenOnly = true
			if path = nearest(kg, from, back, regroupSearchNodes); path == nil {
				path = nearest(mg, from, back, regroupSearchNodes)
			}
			if path != nil {
				goal = "back"
			}
		}
		var end cell
		if path != nil {
			end = path[len(path)-1]
			delete(loot, end) // D3: one mouse per coin or cheese
		} else if inFile && !hold {
			goal, end = "follow", previous.end()
			path = previous.follow(mg, still, w.Walked, fresh, from, gap+1, speed)
		} else if !isLeader && !solo[i] && !hold && look == nil {
			// When the only way to the leader crosses a ball's lane,
			// the member walks up to the sweep and crosses once it
			// has moved on.
			goal, end = "follow", leader
			to := map[cell]bool{leader: true}
			// The leader walked there, so a way over seen floor comes
			// before a shorter one through unseen cells, even one a
			// sweep lies across: in round 18529-a773f4, turn 41, two
			// members took a gap one cell wide that was a wall.
			for _, seenOnly := range [2]bool{true, false} {
				fg := mg
				fg.seenOnly, fg.forage = seenOnly, filling
				if path = nearest(fg, from, to, regroupSearchNodes); path != nil {
					break
				}
				fg.hazard = still
				path = nearest(fg, from, to, regroupSearchNodes)
				if k := slices.IndexFunc(path, func(c cell) bool {
					return g.hazard[c]
				}); k >= 0 {
					path = path[:k]
				}
				if path != nil {
					break
				}
			}
			rank[col]++
			place := rank[col]
			// At the exit or a waypoint the column closes up: every mouse
			// must reach it. A path cut at a sweep keeps its length: no
			// mate stands at its end. In round 18535-fe9445, turns
			// 404-500, the last member's path up to a sweep, 10 cells,
			// lost 9 to the gap, and it never crossed the lane.
			if cut := (gap + 1) * place; gap > 0 && len(path) > 0 &&
				path[len(path)-1] == leader &&
				manhattan(leader, dest) > formationSpread {
				path = path[:max(0, len(path)-cut)]
			}
		}
		aimed := false // D26: the leader keeps a frontier cell
		if path == nil && look != nil {
			goal, path, end, sought = "look", look, look[len(look)-1], lookAt
			if i := slices.Index(path, lookAt); i >= 0 {
				commit(mo.Id, "frontier", lookAt, s.TurnNo, i+1, speed)
			}
			aimed = true
		}
		if path == nil && hold {
			goal, end = "hold", from
		} else if path == nil {
			goal, end = destName, dest
			if isLeader && dest != exit && toExit().distance(from) < 0 {
				dropWaypoint(&note, team[mo.Id], team == nil,
					"dropped: no known way there")
			}
			// An order is walked over floor we know when a way there is
			// known, up to a sweep that lies across it: the field takes
			// every unseen cell for open and leads off to try them. Same
			// round, turns 82-101: the leader, 70 known steps from the
			// waypoint [315,36], walked west and south for a shorter way
			// and found none.
			var way []cell
			if marching {
				kg := steady
				kg.seenOnly, kg.mates = true, nil
				way = nearest(kg, from, map[cell]bool{dest: true},
					regroupSearchNodes)
			}
			if way != nil {
				path = clearOf(way, g.hazard, speed)
			} else if margin := int(p["frontier"]); (margin > 0 || filling) &&
				isLeader && !marching {
				k, ok := keeping(mo.Id, "frontier", s.TurnNo)
				var unseen, via cell
				path, unseen, via = byFrontier()
				sought = unseen
				if n := len(path); n > 0 && path[n-1] == via {
					// D31: the way takes this teleport's throw.
					goal, end = "teleport", via
					jump = map[cell]bool{via: true}
				}
				if i := slices.Index(path, unseen); i >= 0 {
					commit(mo.Id, "frontier", unseen, s.TurnNo, i+1, speed)
					aimed = true
				} else if ok && unseen == k.at {
					aimed = true // it waits for a sweep to pass
				}
				if debug.Frontier == nil && unseen != (cell{-1, -1}) {
					kg := steady
					kg.seenOnly, kg.mates = true, nil
					beside := map[cell]bool{}
					for _, n := range neighbours(unseen) {
						beside[n] = true
					}
					at := from
					way := nearest(kg, from, beside, regroupSearchNodes)
					if len(way) > 0 {
						at = way[len(way)-1]
					}
					if way != nil || beside[from] {
						debug.Frontier = &Frontier{MouseID: mo.Id, Cell: at,
							Kept: ok && unseen == k.at, Cost: len(way)}
					}
				}
			} else {
				// D39: two turns of it, for the way on past this one.
				path = toExit().descend(mg, from, 2*speed)
			}
		}
		switch goal {
		case "cheese", "bag", "coin":
			commit(mo.Id, goal, end, s.TurnNo, len(path), speed)
		default:
			if !aimed {
				delete(aims.of, mo.Id)
			}
		}
		planned := len(path) > 0
		// D39: the way on past this turn's move, with the unseen cell a
		// frontier way stops short of (D29).
		whole := path
		if sought != (cell{-1, -1}) && !slices.Contains(path, sought) {
			whole = append(slices.Clone(path), sought)
		}
		path = path[:min(len(path), speed)]
		if k := slices.IndexFunc(path, inExit); filling && k >= 0 {
			path = path[:k] // D49: it never steps into the exit
		}
		// D4: near the exit a carrier waits for no one. In round
		// 18540-3271a9, turns 843-851, a leader with 7 coins 23 cells
		// from the exit stood 9 turns for a mate, then followed it off
		// after a bag, and nobody got out.
		if goal == "teleport" || home {
			// It neither waits for the column nor slows for it (D25).
		} else if i == head[col] && waiting[col] {
			path = nil // wait for the column to regroup
		} else if isLeader && (slowing[col] || behind > formationSpread+slack &&
			behind <= regroupSpread) {
			// Let the column close up, at half pace.
			path = path[:min(len(path), speed/2)]
		}
		// Ties for an end cell cost every claimant a step, so two mice on
		// one path never move: stop short of a claimed cell.
		// A move that ends on cheese picks it up, so it also stops short
		// of a piece kept for a mate.
		// A trap fires under a mouse standing on it when it is armed again
		// (same round, turn 398), so no move ends on one armed by then.
		// D28: nor on a cell a ball sweeps this turn or the next.
		// D25: nor on a gate, but for its sender: one mouse at a time.
		// D40: a lone mouse one hit kills ends its move out of the sight
		// and reach of every ready enemy we see, unless it stands in them.
		shy := lone(mo, live) && mo.Hp <= backHit &&
			mo.Equipment.Armor == 0 && !exposed(from, targets)
		taken := func(c cell) bool {
			id, ok := kept[c]
			return ends[c] || next[c] || sweep[c] || ok && id != mo.Id ||
				shy && exposed(c, targets) ||
				armed(c) && (goal != "teleport" || !jump[c]) ||
				gate[c] && leftBehind[mo.Id] && !sender[mo.Id]
		}
		// Nor, for a mouse a ball kills, on the lane of a ball that hit a
		// mouse of ours, unless the move steps on no cell off such lanes
		// before: then it has no other way on, along the lane or onto it
		// (D14), and goes on. Replayed on rounds 18657-18667, of the moves
		// our mice made that ended on such a lane, 8 of 43 were hit at 75 HP
		// or less, 2 of 145 above.
		offLane := func(c cell) bool { return !struck[c] }
		trim := func(path []cell) []cell {
			for n := len(path); n > 0 && (taken(path[n-1]) ||
				kills && struck[path[n-1]] &&
					slices.ContainsFunc(path[:n-1], offLane)); n = len(path) {
				path = path[:n-1]
			}
			return path
		}
		// D43: and its move enters no such cell it can walk round: a ball
		// hits a mouse on any cell it enters, and in rounds 18808-18832 13
		// of 19 mice a second hit killed died on a cell of these lanes.
		// Each such cell costs it two moves more, so of the ways to the
		// same end within its steps it takes the one entering fewest.
		sg := mg
		if kills {
			sg.hitTax = 2 * speed
		}
		struckOn := func(path []cell) int {
			n := 0
			for _, c := range path {
				if struck[c] {
					n++
				}
			}
			return n
		}
		path = trim(path)
		if n := struckOn(path); kills && n > 0 {
			to := map[cell]bool{path[len(path)-1]: true}
			if way := nearest(sg, from, to, lootSearchNodes); len(way) > 0 &&
				len(way) <= speed && struckOn(way) < n {
				path = way
			}
		}
		// D16: a mouse that would eat anywhere but stands where a ball hit
		// a mouse steps off the ball's lines, to eat beside them next turn.
		// D43: so does a mouse a ball kills that would stand there.
		hungry := mo.Pocket.Cheese > 0 && float64(mo.Hp) <= p["eatAnywhere"] &&
			struck[from]
		if hungry || len(path) == 0 && (g.hazard[from] || next[from] ||
			armed(from) || kills && struck[from]) {
			// D14: step off the sweep, whatever the mouse was doing. In
			// that round, turns 795 and 797, a member stood blocked on a
			// sweep it had 5 steps to leave.
			// D13: and off a trap before it is armed again. In round
			// 18540-3271a9, turns 79-83, a mouse stood blocked on the
			// hatch [171,584] that had halved it, and the hatch killed it.
			cg := g
			cg.fence, cg.hitTax = mg.fence, sg.hitTax
			safe := cover(cg, from, speed)
			for c := range safe {
				if taken(c) || hungry && lines[c] {
					delete(safe, c)
				}
			}
			off := nearest(cg, from, safe, lootSearchNodes)
			off = off[:min(len(off), speed)]
			// D43: a mouse a ball kills takes cover off the hit lanes, on
			// a way that enters no more of their cells than the way to the
			// nearest cover.
			if kills {
				clean := maps.Clone(safe)
				maps.DeleteFunc(clean, func(c cell, _ bool) bool {
					return struck[c]
				})
				way := nearest(cg, from, clean, lootSearchNodes)
				way = way[:min(len(way), speed)]
				if len(way) > 0 && struckOn(way) <= struckOn(off) {
					off = way
				}
			}
			off = trim(off)
			// A hungry mouse with no cover in reach walks on.
			if len(off) > 0 || len(path) == 0 {
				goal, path, end = "cover", off, from
				if len(path) > 0 {
					end = path[len(path)-1]
				}
			}
		}
		// A mouse that would stand eats for free.
		if canEat && float64(mo.Hp) <= p["eatAhead"] && (len(path) == 0 ||
			slices.ContainsFunc(path, func(c cell) bool {
				return lines[c] || unproven(c)
			})) {
			eat()
			continue
		}
		if len(path) == 0 {
			ends[from] = true // or a follower walks into this mouse
			state := "wait"
			if planned {
				state = "blocked"
			}
			fmt.Fprintf(&note, "%s: %s at %s\n", mo.Id, state, str(from))
			if goal == "teleport" { // its turn at the teleport is to come
				moves.Mice = append(moves.Mice, lookRound(mo))
			}
			continue
		}
		// D38: a way that leads first into an unseen cell behind the
		// mouse that is probably a wall: the mouse turns to see it rather
		// than walk to it, unless it must leave where it stands.
		if u := firstUnseen(g, path); u != nil && outOfSight(mo, *u) &&
			g.guess.floor(*u) < p["lookBehind"] && goal != "cover" &&
			goal != "teleport" && !g.hazard[from] && !next[from] &&
			!armed(from) {
			ends[from] = true
			fmt.Fprintf(&note, "%s: turns to look at %s\n", mo.Id, str(*u))
			moves.Mice = append(moves.Mice, lookRound(mo))
			continue
		}
		// D39: a move that leaves the next turn's first unseen cell behind
		// the mouse ends facing it, if an equal walk to the same end over
		// seen floor does so at no greater price.
		if p["faceAhead"] > 0 && goal != "cover" && goal != "teleport" {
			// The way on starts past the move's end: D43 may have taken
			// another, longer walk there (a pilot's simulated round panicked
			// slicing whole by the move's length).
			on := []cell(nil)
			if k := slices.Index(whole, path[len(path)-1]); k >= 0 {
				on = whole[k+1 : min(len(whole), k+1+speed)]
			}
			if u := firstUnseen(g, on); u != nil {
				if way := faceOn(mg, from, path, *u); way != nil &&
					len(trim(way)) == len(way) {
					path = way
					fmt.Fprintf(&note, "%s: faces %s for %s\n", mo.Id,
						facing(path[len(path)-2], path[len(path)-1]), str(*u))
				}
			}
		}
		ends[path[len(path)-1]] = true
		trail[col].path = path
		if scout {
			for _, c := range path {
				if !w.Walked[c] {
					fresh[c] = true
				}
			}
		}
		if !scout {
			for k, c := range path {
				if at, ok := g.mates[c]; !ok || k+1 < at {
					g.mates[c] = k + 1
				}
			}
		}
		if isLeader {
			led[col] = path[len(path)-1]
		}
		fmt.Fprintf(&note, "%s: %s %s via %s\n",
			mo.Id, goal, str(end), str(path[len(path)-1]))
		cmd := game.CommandMouse{Id: mo.Id}
		for _, c := range path {
			cmd.Path = append(cmd.Path, []int{c[0], c[1]})
		}
		moves.Mice = append(moves.Mice, cmd)
	}
	if g.spine != nil && len(live) > 0 &&
		!outsideRing2(cell(live[0].Position)) {
		note.WriteString(g.spine.note(cell(live[0].Position), aim)) // D46
	}
	rememberPaths(moves)
	debug.Note = note.String()
	return moves, debug
}

func rememberPaths(moves game.Moves) {
	spawns.sent = map[string][]cell{}
	for _, m := range moves.Mice {
		for _, c := range m.Path {
			spawns.sent[m.Id] = append(spawns.sent[m.Id], cell{c[0], c[1]})
		}
	}
}

// formationSpread is how far, in cells, a member strays from the leader
// for loot.
const (
	formationSpread = 6
	// regroupSpread is how far behind a member makes its leader wait,
	// past the column's slack (D23). With 7
	// mice and speed 8 a column in good order is itself 18 cells long: in
	// rounds 18558-993201 and 18559-03e935 the leader sent 2 steps or
	// none on 27 and 24 % of its turns, on 4 in 5 of them with a mate
	// over 18 cells off, against 12 % in round 18557-a11840 at speed 5.
	regroupSpread = 18
	// exitNear is how close to the exit a carrier leads on at full pace.
	exitNear = 40
)

// cover is the cells within steps of from that no hazard touches.
func cover(g grid, from cell, steps int) map[cell]bool {
	safe := map[cell]bool{}
	for dx := -steps; dx <= steps; dx++ {
		for dy := abs(dx) - steps; dy <= steps-abs(dx); dy++ {
			if c := (cell{from[0] + dx, from[1] + dy}); open(g, c) {
				safe[c] = true
			}
		}
	}
	return safe
}

// squadLead remembers, for one round, the mouse that led each team last
// turn; without a split (D33) the one squad is team 0.
var squadLead struct {
	round string
	id    [2]string
}

// regroupPatience is how many turns a leader waits for a gap that does not
// close: the way back to it may run through dead ends the followers have
// yet to see (round 18513-cb8b3a, turns 551-625).
const regroupPatience = 5

// regroup remembers, per column, the narrowest gap behind its leader since
// the column began to regroup, the turn it began and the turn it last
// narrowed.
var regroup struct {
	round  string
	leader [2]string
	best   [2]int
	start  [2]int
	turn   [2]int
}

// regrouping reports, per column, whether its leader waits for the column
// or walks on slowly: a member is over spread behind and the gap
// has narrowed within regroupPatience turns. While the gap narrows (this
// turn or the last) the leader walks on at half pace, since the straggler
// closes in anyway; it stands while the gap holds or grows. In round
// 18540-3271a9, turns 843-851, a leader 23 steps from the exit stood 9
// turns while its mate closed from 69 cells to 19, and in round
// 18542-eb0a10, turns 87-97, one stood 11 turns while a mate came back
// from cheese 39 cells off: each turn the gap narrowed restarted the
// patience.
func regrouping(
	round string,
	turn int,
	live []game.DtoMouse,
	head [2]int,
	straggle [2]int,
	spread int,
) (wait, slow [2]bool) {
	if regroup.round != round {
		regroup.round, regroup.leader = round, [2]string{}
	}
	for col, i := range head {
		if i < 0 || straggle[col] <= spread {
			regroup.leader[col] = ""
			continue
		}
		if regroup.leader[col] != live[i].Id {
			regroup.leader[col], regroup.start[col] = live[i].Id, turn
			regroup.best[col], regroup.turn[col] = straggle[col], turn
		} else if straggle[col] < regroup.best[col] {
			regroup.best[col], regroup.turn[col] = straggle[col], turn
		}
		closing := regroup.turn[col] > regroup.start[col] &&
			turn-regroup.turn[col] <= 1
		wait[col] = !closing && turn-regroup.turn[col] < regroupPatience
		slow[col] = closing
	}
	return wait, slow
}

func manhattan(a, b cell) int { return abs(a[0]-b[0]) + abs(a[1]-b[1]) }

// lootDetour is how many cells longer than the straight way to the exit a
// detour for a coin or cheese may make the trip, bagDetour one for a bag:
// it may hold a belt or boots (D2).
// D24: lootNear is how far off, in any direction, a mouse goes for cheese
// or a bag it can use.
const (
	lootDetour = 12
	bagDetour  = 24
	lootNear   = 12
)

// onTheWay is the loot a mouse on from can pick up on its way to the exit
// costing at most detour more, judged by straight-line distance to it.
func onTheWay(
	loot map[cell]bool,
	f field,
	from cell,
	detour int,
) map[cell]bool {
	way := map[cell]bool{}
	i := f.at(from)
	if i < 0 || f.dist[i] < 0 {
		return way
	}
	for l := range loot {
		j := f.at(l)
		if j >= 0 && f.dist[j] >= 0 &&
			manhattan(from, l)*unit+int(f.dist[j]-f.dist[i]) <= detour*unit {
			way[l] = true
		}
	}
	return way
}

// wayLoot is how many steps off its known way out a mouse with room goes
// for loot (D44). In rounds 18891-18916, of the coins we knew when an
// evacuee's way out became known, left lying within 25 known steps of
// that way, 11 lay within 12 (31 of 47 evacuee and coin pairs) and 5 at
// 13-25.
const wayLoot = 12

// nearWay is the cells within off steps of a cell of way over g, stepping
// on from the cells ok allows: a cell it does not allow is reached but not
// stepped on from.
func nearWay(g grid, way []cell, off int, ok func(cell) bool) map[cell]bool {
	depth := map[cell]int{}
	var queue []cell
	for _, c := range way {
		if _, seen := depth[c]; !seen {
			depth[c] = 0
			queue = append(queue, c)
		}
	}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if d := depth[c]; d == off || d > 0 && !ok(c) {
			continue
		}
		for _, n := range neighbours(c) {
			if _, seen := depth[n]; !seen && open(g, n) {
				depth[n] = depth[c] + 1
				queue = append(queue, n)
			}
		}
	}
	near := make(map[cell]bool, len(depth))
	for c := range depth {
		near[c] = true
	}
	return near
}

// grid is what the searches step over: the known terrain and the cells a
// mouse must not enter this turn.
type grid struct {
	terrain map[cell]model.Terrain
	hazard  map[cell]bool
	// walked holds the cells some mouse has stood on or crossed: no
	// unfired hatch lies there. mates holds the cells mates walk this
	// turn, by the step at which the first gets there.
	walked map[cell]bool
	mates  map[cell]int
	// D36: safe classes cells by hatch risk (World.SafeCells), and a
	// hatch costs the mouse hit steps, 0 pricing every cell alike. A
	// frail mouse dies of a hatch: it never steps on a suspect bag.
	safe  map[cell]int
	hit   int
	frail bool
	// guess is the predicted map, nil without one: unseen cells are open.
	guess *guess
	// trail holds the cells our mice walked lately: retread is the extra
	// price of each, so the way to the exit turns to new ground.
	trail map[cell]bool
	// pinched holds the unseen cells between two seen walls inside the
	// spawn band: never is the extra price of each.
	pinched map[cell]bool
	// jumps holds, by entrance, where each teleport has thrown our mice
	// and the price of getting there (D31, priced). Only the leader's way
	// by frontiers takes them.
	jumps map[cell][]landing
	// foes holds the cells within a dash of an enemy we see (D9): wary is
	// the extra price of each.
	foes map[cell]bool
	// hitLanes holds the cells of the lanes balls hit our mice on (hitLanes):
	// each costs a step more, and hitTax steps more again (D43).
	hitLanes map[cell]bool
	hitTax   int
	// noRest holds the cells no turn can end on while a ball rolls there
	// (D28): none is a frontier, and laneTax is the extra price, in steps,
	// of each.
	noRest  map[cell]bool
	laneTax int
	// seenOnly keeps a search to the cells we know are floor: those seen
	// and those walked.
	seenOnly  bool
	triedOnly bool // restrict movement to confirmed footprints
	room      int  // maximum frontier penalty for a small unknown region
	// fence closes the cells outside ring 2 to a mouse inside it (ring.go).
	fence bool
	// forage closes the exit's cells to a mouse that fills its pockets
	// (D49), and sets frontierPath to look round, not for the exit.
	forage bool
	// exitFence is the radius the leader's frontiers keep within near the
	// exit, 0 for none, widened by exitSlack while none lies within (D42).
	exitFence, exitSlack float64
	// apart is the unseen cell the other team's leader heads for (D33): a
	// frontier within splitApart of it is left to that team.
	apart *cell
	// spine is the turn's spine test (D46), nil for none: inside ring 2 a
	// frontier's way on costs as much more as it is unlikely to lie on a
	// spine.
	spine *spines
	// rimTax is the extra price, in steps, of each cell of the rim: those
	// less than rimWidth inside the outer ring corridor, or outside it
	// (D37). 0 for none.
	rimTax, rimWidth int
	// board holds terrain and the sets above that stay put, dense, for
	// cost and newField; with none, cost reads the sets and newField
	// builds one.
	board *board
}

// A mouse that takes unseen cells as open sees a wall at the end of a
// corridor, turns back for the other way, and returns once that one shows
// a wall too; ModelZone counted 146 such retreading steps in round
// 18513-cb8b3a. The way to the exit prices the cells our mice walked in
// the last trailTurns turns retread more, so it tries new ground.
const (
	retread    = 2
	trailTurns = 30
)

// The maze is a lattice with a period of 4 cells: rooms of 2x2 cells where
// both coordinates are 0 or 3 mod 4, and between two rooms a passage 2
// cells wide.

// roomLine reports whether the rooms lie on coordinate v.
func roomLine(v int) bool { return v%4 == 0 || v%4 == 3 }

// outerRing is how far inside the middle of the map's edge the outer ring
// corridor runs, and spawnBand how far the spawn band begins: ModelZone
// drew the band 8 cells inside the ring.
const (
	outerRing = 18
	spawnBand = outerRing + 8
)

// D37: a mouse is past the outer ring corridor once it is ringPast cells
// inside the ring's middle: the corridor's floor lies within 1.5 of it
// (docs/RULES.md, rounds 18536-18539).
const ringPast = 2

// wayIn is the fewest steps from c to past the outer ring corridor: the
// way straight to the centre, walked on the lattice.
func wayIn(c cell) int {
	dx, dy := float64(c[0]-exit[0]), float64(c[1]-exit[1])
	r := math.Hypot(dx, dy)
	gap := r - float64(exit[0]-outerRing-ringPast)
	if gap <= 0 {
		return 0
	}
	return int(math.Ceil(gap * (math.Abs(dx) + math.Abs(dy)) / r))
}

// never is the extra price of a cell in pinched: a way through one is
// taken only when every other way is closed.
const never = 1000

// pinched are the unseen cells between two seen walls on opposite sides,
// inside the spawn band: no way there is one cell wide, so the searches
// leave them out while any other way is open (our human, 2026-12-12). On
// the 32 maps of 823 cells to round 18546-b6c7c6, of such cells within
// 385 of the centre seen later, 4516 were walls and none floor; the one
// way one cell wide found there, [548,263] in round 18532-230dd9, showed
// its floor and its walls at once. In the spawn band 624 cells of floor
// lie between two walls (model/analysis/one-cell-passages-18546.md).
func pinched(terrain map[cell]model.Terrain) map[cell]bool {
	p := map[cell]bool{}
	r := exit[0] - spawnBand
	for c, t := range terrain {
		if t != model.Wall {
			continue
		}
		for _, d := range [2]cell{{1, 0}, {0, 1}} {
			m := add(c, d, 1)
			dx, dy := m[0]-exit[0], m[1]-exit[1]
			if terrain[m] == model.Unknown &&
				terrain[add(c, d, 2)] == model.Wall && dx*dx+dy*dy < r*r {
				p[m] = true
			}
		}
	}
	return p
}

// jammed maps each mouse that is jammed to its jam: one of its mice moves
// alone this turn, the others stand.
//
// A team is jammed when last turn none of its mice made a step and one
// was stopped by a tie for a cell. The server cuts each path at a wall or
// a spawn room first; mice cut at one place then tie, lose every step and
// are told "collision", so the obstacle stays unknown and they send the
// same paths again: 82 turns in round 18515-c97240. After a jam one mouse
// moves alone: it cannot tie, so its result names the obstacle.
//
// D33: each team jams apart from the other (team is nil for one squad).
// In round 18556-b24bc5, turns 343-378, the first team tied 36 turns
// running while the second walked on, and no jam was seen
// (model/analysis/first-split-18556.md).
//
// A mouse is jammed on its own when a tie cut the same path to no step
// two turns running, whatever its mates did; all such mice are one jam
// (ownJam). A turn it only looked round in between does not count: in
// round 18830-b4e0a0, turns 590-608, two mice tied on every other turn
// and turned to look on the others. In round 18809-61c552, turns 845-869,
// the leader and a member sent first steps onto one cell 25 turns running,
// both lost them and the
// two mates behind them stood, while two mates far off walked on, so the
// team never jammed; 4 cells from the exit with 40 coins, the squad never
// got out.
func jammed(
	s *game.State, live []game.DtoMouse, team map[string]int,
) map[string]int {
	if ties.round != s.RoundId {
		ties.round, ties.lost = s.RoundId, nil
	}
	var tied, stepped [2]bool
	jam := map[string]int{}
	lost := map[string][]cell{}
	for _, r := range s.Moves {
		if r.Action == "turn" { // D38: it looked round between two ties
			if p, ok := ties.lost[r.MouseId]; ok {
				lost[r.MouseId] = p
			}
			continue
		}
		if r.Action != "move" || r.Requested == 0 {
			continue
		}
		t := team[r.MouseId]
		stepped[t] = stepped[t] || r.Steps > 0
		tied[t] = tied[t] || r.Reason == "collision"
		if r.Steps == 0 && r.Reason == "collision" {
			p := spawns.sent[r.MouseId]
			if len(p) > 0 && slices.Equal(p, ties.lost[r.MouseId]) {
				jam[r.MouseId] = ownJam
			}
			lost[r.MouseId] = p
		}
	}
	ties.lost = lost
	for _, mo := range live {
		if t := team[mo.Id]; tied[t] && !stepped[t] {
			jam[mo.Id] = t
		}
	}
	return jam
}

// ownJam is the jam of the mice jammed on their own; a jammed team's jam
// is the team.
const ownJam = 2

// ties remembers, for one round, the paths a tie cut to no step last turn,
// by mouse. It is built anew from each turn's results, so a mouse that
// died and came back under its id, or one that did more than look round,
// starts afresh, and a restart forgets it: the bot remembers no paths it
// sent before.
var ties struct {
	round string
	lost  map[string][]cell
}

// gear is how many pieces of equipment a mouse wears.
func gear(mo game.DtoMouse) int {
	e := mo.Equipment
	return e.Armor + e.Belt + e.Boots + e.Cap
}

// fitter is positive when a is fitter to lead than b (D17), negative when
// b is fitter than a.
// A mouse the next hatch kills comes last, whatever its gear: in round
// 18538-1751b2, turns 210 and 497, leaders at 25 and 50 HP wearing more
// gear than their healthy mates close behind died on hatches.
func fitter(a, b game.DtoMouse) int {
	return cmp.Or(hardy(a)-hardy(b), gear(a)-gear(b),
		min(a.Equipment.Cap, 1)-min(b.Equipment.Cap, 1),
		a.Hp-b.Hp, a.Pocket.Cheese-b.Pocket.Cheese)
}

// hardy is 1 for a mouse that survives the next hatch: above half HP, or
// wearing a cap, which takes the trap's damage (D11).
func hardy(mo game.DtoMouse) int {
	if frail(mo) && mo.Equipment.Cap == 0 {
		return 0
	}
	return 1
}

// reserveCheese keeps each known piece of cheese for the mouse that
// needs it most. D16: a wounded mouse with none in its pocket cannot heal,
// so the most wounded chooses its nearest piece first, of equals the most
// geared, and the others neither fetch that piece nor end a move on it. A
// healthy mouse with none keeps a piece it can fetch, ahead of a mate's
// second one (D24).
func reserveCheese(
	g grid,
	live []game.DtoMouse,
	cheese map[cell]bool,
) map[cell]string {
	var needy []game.DtoMouse
	for _, mo := range live {
		if mo.Pocket.Cheese == 0 {
			needy = append(needy, mo)
		}
	}
	slices.SortStableFunc(needy, func(a, b game.DtoMouse) int {
		return cmp.Or(a.Hp-b.Hp, gear(b)-gear(a))
	})
	left := maps.Clone(cheese)
	kept := map[cell]string{}
	for _, mo := range needy {
		path := nearest(g, cell(mo.Position), left, lootSearchNodes)
		if len(path) == 0 || mo.Hp == maxHP && len(path) > 2*lootDetour {
			continue
		}
		end := path[len(path)-1]
		kept[end] = mo.Id
		delete(left, end)
	}
	return kept
}

// frail is a mouse the next hatch kills.
func frail(mo game.DtoMouse) bool { return mo.Hp <= maxHP/2 }

// trapRest is how many turns after it fired a hatch or teleport is armed
// again (model.StationaryTrap.Active).
const trapRest = 5

// seen remembers, for one round, the coins, cheese and bags our mice saw,
// what the bags hold where we know it, and the bags they have emptied:
// sight is the forward half only, so loot a mouse has turned from drops
// out of the game state.
var seen struct {
	round               string
	coins, cheese, bags map[cell]bool
	holds               map[cell]game.DtoLootBag
	opened              map[cell]bool
	mice                map[string]game.DtoMouse // alive last turn
}

// remembered are the coins, the cheese and the bags worth a visit, those
// in sight and those seen earlier. D2: from afar a bag shows only its
// position, and it
// may be a belt, boots or a dead mouse's coins. A mouse standing on one
// has taken what it can carry and sees what is left. D21: a mouse of ours
// that dies leaves what it carried in a bag where it fell. Loot is
// forgotten once its cell is in sight without it, or a mouse of ours
// stands there: taken, or gone before.
func remembered(s *game.State) (coins, cheese, bags map[cell]bool) {
	if seen.round != s.RoundId {
		seen.round = s.RoundId
		seen.coins, seen.bags = map[cell]bool{}, map[cell]bool{}
		seen.cheese = map[cell]bool{}
		seen.holds = map[cell]game.DtoLootBag{}
		seen.opened = map[cell]bool{}
		seen.mice = map[string]game.DtoMouse{}
	}
	listed := map[cell]game.DtoLootBag{}
	for _, b := range s.Bags {
		if len(b.Position) == 2 {
			listed[cell(b.Position)] = b
			seen.bags[cell(b.Position)] = true
			if !empty(b) {
				seen.holds[cell(b.Position)] = b
			}
		}
	}
	alive := map[string]game.DtoMouse{}
	for _, mo := range s.Mice {
		if len(mo.Position) != 2 || mo.Hp <= 0 {
			continue
		}
		alive[mo.Id] = mo
		at := cell(mo.Position)
		delete(seen.coins, at)
		delete(seen.cheese, at)
		if empty(listed[at]) {
			seen.opened[at] = true
			delete(seen.holds, at)
		}
	}
	for _, r := range s.Moves {
		mo, was := seen.mice[r.MouseId]
		_, is := alive[r.MouseId]
		if !was || is || len(r.Position) != 2 || r.Reason == "recalled" ||
			game.InExit(r.Position, s.Size...) {
			continue
		}
		body := game.DtoLootBag{Coins: mo.Pocket.Coins,
			Cheese: mo.Pocket.Cheese, Armor: mo.Equipment.Armor,
			Belt: mo.Equipment.Belt, Boots: mo.Equipment.Boots,
			Cap: mo.Equipment.Cap}
		if at := cell(r.Position); !empty(body) {
			seen.bags[at], seen.holds[at] = true, body
			delete(seen.opened, at)
		}
	}
	seen.mice = alive
	// A cell in sight shows all the loot on it: in rounds 18538-18543
	// every coin, cheese and bag listed lay on a cell in cells, and none
	// that left a cell in sight was back the next turn. So what is
	// remembered on a cell in sight and not listed there is gone, taken by
	// an enemy or a mate; loot in fog stays. In round 18541-ad903c, turns
	// 239-252, mouse 710d walked 14 turns to cheese at [802,371] that the
	// squad had seen gone on turn 227.
	for _, c := range s.Cells {
		at := cell{c[0], c[1]}
		delete(seen.coins, at)
		delete(seen.cheese, at)
		if _, ok := listed[at]; !ok {
			delete(seen.bags, at)
			delete(seen.holds, at)
			delete(seen.opened, at)
		}
	}
	for _, c := range s.Coins {
		seen.coins[cell{c[0], c[1]}] = true
	}
	for _, c := range s.Cheese {
		seen.cheese[cell{c[0], c[1]}] = true
	}
	coins, bags = maps.Clone(seen.coins), map[cell]bool{}
	for c := range seen.bags {
		if !seen.opened[c] {
			bags[c] = true
		}
	}
	return coins, maps.Clone(seen.cheese), bags
}

// empty is a bag that shows nothing in it: an emptied one, or one seen
// from afar.
func empty(b game.DtoLootBag) bool {
	return b.Coins+b.Cheese+b.Armor+b.Belt+b.Boots+b.Cap == 0
}

// wants is whether mo can use something of what the bag holds. A bag
// that shows nothing may hold anything, so only a mouse with full pockets
// and every piece of gear passes it by.
func wants(mo game.DtoMouse, b game.DtoLootBag) bool {
	e := mo.Equipment
	coins := mo.Pocket.Coins < coinCapacity+beltBonus*e.Belt
	cheese := mo.Pocket.Cheese < cheeseCapacity+beltBonus*e.Belt
	if empty(b) {
		return coins || cheese ||
			e.Armor == 0 || e.Belt == 0 || e.Boots == 0 || e.Cap == 0
	}
	return b.Coins > 0 && coins || b.Cheese > 0 && cheese ||
		b.Armor > e.Armor || b.Belt > e.Belt || b.Boots > e.Boots ||
		b.Cap > e.Cap
}

// trail remembers, for one round, the last turn our mice walked each cell.
var trail struct {
	round string
	at    map[cell]int
}

// recentTrail records the cells our mice walked last turn, the paths we
// sent cut to the steps the server let them take, and returns the cells
// walked within trailTurns.
func recentTrail(w *model.World) map[cell]bool {
	if trail.round != w.State.RoundId {
		trail.round, trail.at = w.State.RoundId, map[cell]int{}
	}
	for _, r := range w.State.Moves {
		p := spawns.sent[r.MouseId]
		for _, c := range p[:min(r.Steps, len(p))] {
			trail.at[c] = w.State.TurnNo
		}
	}
	recent := map[cell]bool{}
	for c, t := range trail.at {
		if w.State.TurnNo-t <= trailTurns {
			recent[c] = true
		} else {
			delete(trail.at, c)
		}
	}
	return recent
}

// hazards are the cells that hurt or stop a mouse this turn: the ball
// sweeps and the standing hazards.
func hazards(w *model.World) map[cell]bool {
	h := standing(w)
	maps.Copy(h, sweeps(w))
	return h
}

// staleBall is how many turns after its last sighting a ball still bans
// its whole danger zone, unless its prediction is exact. The danger zone
// of an unseen ball grows 6 cells a turn each way through unseen cells,
// so an old one bans its whole lane: in round 18516-6b9e20 a leader stood
// from turn 294 past turn 387 between two lanes last seen 23 and 47 turns
// before.
const staleBall = 6

// exactSweep is the most cells the prediction of a ball covers while it
// is exact: one sweep of 6 cells from where it stands, or the two ways one
// may bounce off an unseen wall. D28: in rounds 18522-18533, 49 of 118
// ball hits fell on the exact sweep of a ball last seen 7 to 528 turns
// before, which staleBall had dropped.
const exactSweep = 13

// dangers are the cells each ball may sweep this turn: all of its danger
// zone while it was seen within staleBall turns or its prediction is
// exact, and after that its likeliest sweep, from its last sighting on to
// seen walls, through unseen cells. D14: in rounds 18657-18687, 28 ball
// hits fell on that sweep of a ball staleBall had dropped, and a mouse
// entered such a sweep on 68 of 126,395 mouse-turns.
func dangers(w *model.World) [][]cell {
	var out [][]cell
	for _, b := range w.Balls {
		if d := danger(w, b); len(d) > 0 {
			out = append(out, d)
		}
	}
	return out
}

// danger is the cells one ball may sweep this turn (dangers).
func danger(w *model.World, b model.BallTrack) []cell {
	d := w.BallDanger(b)
	if len(d) > exactSweep && w.State.TurnNo-b.SeenTurn > staleBall {
		d = w.BallPath(b.Current)
	}
	return d
}

// sweeps are the cells a ball crosses this turn. D14: a ball hits any mouse
// whose path crosses its sweep, seen or projected, so the sweep is banned.
func sweeps(w *model.World) map[cell]bool {
	h := map[cell]bool{}
	for _, d := range dangers(w) {
		for _, c := range d {
			h[c] = true
		}
	}
	return h
}

// nextSweeps are the cells the balls with exact predictions cross next
// turn. D28: the server counts the cell a mouse starts its move on, so a
// mouse that ends this turn on one is hit whatever it does then: in round
// 18523-410818, turn 682, two mice stood where a ball rolled next.
func nextSweeps(w *model.World) map[cell]bool {
	h := map[cell]bool{}
	for _, d := range dangers(w) {
		for _, c := range nextSweep(w, d) {
			h[c] = true
		}
	}
	return h
}

// nextSweep is the cells a ball whose sweep this turn is d crosses next
// turn, while d is exact; none otherwise.
func nextSweep(w *model.World, d []cell) []cell {
	n := len(d)
	if n < 2 || n > exactSweep {
		return nil
	}
	return w.BallPath(game.DtoVisibleTrap{Type: "ball",
		Active: true, Position: d[n-1][:], Facing: facing(d[n-2], d[n-1])})
}

// standing are the hazards that stay put. D13: an armed hatch or teleport
// we know of is banned. A spawn cell stops any mouse that has left its
// spawn.
func standing(w *model.World) map[cell]bool {
	h := map[cell]bool{}
	for _, t := range w.State.Traps {
		if t.Type != "ball" && t.Active && len(t.Position) == 2 {
			h[cell(t.Position)] = true
		}
	}
	for c, t := range w.Traps {
		if t.Active(w.State.TurnNo) {
			h[c] = true
		}
	}
	for c := range spawnCells(w) {
		h[c] = true
	}
	return h
}

// spawns remembers, for one round, the spawn and wall cells the server
// stopped our mice at, the mice that have left their spawn and the paths
// we sent last turn.
var spawns struct {
	round string
	walls map[cell]bool
	doors map[cell]bool
	out   map[string]bool
	sent  map[string][]cell
}

// spawnCells are the cells no mouse of ours may enter: a move result with
// reason "spawn" or "wall" after s steps names the cell at index s of the
// path we sent that mouse. A spawn cell stops only a mouse that has left
// its spawn, so it is banned once every mouse alive has: the ban is one
// for the whole squad, and a refused cell may be the spawn's only door.
// In round 18686-95f4eb the server refused 80eab065 the cell [38,545] on
// turn 3, the door of the room three mates still stood in; with it banned
// they had no way out, waited from turn 6 and died of the spawn's damage
// on turn 20. A mouse is out once it has shown spawn immunity or was
// refused a spawn cell.
func spawnCells(w *model.World) map[cell]bool {
	s := &w.State
	if spawns.round != s.RoundId {
		spawns.round, spawns.walls = s.RoundId, map[cell]bool{}
		spawns.doors, spawns.out = map[cell]bool{}, map[string]bool{}
	}
	for _, r := range s.Moves {
		p := spawns.sent[r.MouseId]
		if r.Reason == "spawn" {
			spawns.out[r.MouseId] = true
		}
		if r.Steps >= len(p) {
			continue
		}
		switch r.Reason {
		case "spawn":
			spawns.doors[p[r.Steps]] = true
		case "wall":
			spawns.walls[p[r.Steps]] = true
		}
	}
	cells, inside := maps.Clone(spawns.walls), false
	out := map[string]bool{} // a dead mouse comes back in its spawn
	for _, m := range s.Mice {
		if m.Hp <= 0 {
			continue
		}
		if spawns.out[m.Id] || m.ImmunityTurns > 0 {
			out[m.Id] = true
		}
		inside = inside || !out[m.Id]
	}
	spawns.out = out
	if !inside {
		maps.Copy(cells, spawns.doors)
	}
	return cells
}

// open reports whether a mouse may try to step on c: anything not known to
// be a wall or a hazard. The server cuts a path short at a wall it did not
// show us.
func open(g grid, c cell) bool {
	return c[0] >= 0 && c[1] >= 0 && g.terrain[c] != model.Wall &&
		!g.hazard[c] && !g.shunned(c) && !g.fenced(c) &&
		(!g.triedOnly || g.tried(c)) &&
		(!g.seenOnly || g.terrain[c] == model.Floor || g.tried(c))
}

// tried reports that a mouse of ours has walked c, or a mate walks it this
// turn.
func (g grid) tried(c cell) bool {
	_, ok := g.mates[c]
	return ok || g.walked[c]
}

func neighbours(c cell) [4]cell {
	return [4]cell{
		{c[0] + 1, c[1]}, {c[0] - 1, c[1]},
		{c[0], c[1] + 1}, {c[0], c[1] - 1},
	}
}

// nearest is the cheapest path from `from` to the closest goal cell, or
// nil when none is within limit searched cells.
func nearest(
	g grid,
	from cell,
	goals map[cell]bool,
	limit int,
) []cell {
	if len(goals) == 0 {
		return nil
	}
	// Each cell reached: the price of the cheapest way there, its steps
	// and the cell before.
	type reached struct {
		price, steps int
		prev         cell
	}
	seen := map[cell]reached{from: {prev: from}}
	buckets := [][]cell{{from}} // cells by price so far
	for d := 0; d < len(buckets); d++ {
		for _, c := range buckets[d] {
			at := seen[c]
			if at.price != d {
				continue // reached more cheaply since
			}
			if goals[c] && c != from {
				var path []cell
				for ; c != from; c = seen[c].prev {
					path = append(path, c)
				}
				slices.Reverse(path)
				return path
			}
			if len(seen) >= limit {
				return nil
			}
			for _, n := range neighbours(c) {
				// A step costs a unit at least.
				old, ok := seen[n]
				if ok && old.price <= d+unit || !open(g, n) {
					continue
				}
				nd := d + g.cost(n, at.steps+1)
				if ok && old.price <= nd {
					continue
				}
				seen[n] = reached{nd, at.steps + 1, c}
				for len(buckets) <= nd {
					buckets = append(buckets, nil)
				}
				buckets[nd] = append(buckets[nd], n)
			}
		}
	}
	return nil
}

// unwind is the path from `from` (excluded) to `to` (included).
func unwind(prev map[cell]cell, from, to cell) []cell {
	var path []cell
	for c := to; c != from; c = prev[c] {
		path = append(path, c)
	}
	slices.Reverse(path)
	return path
}
