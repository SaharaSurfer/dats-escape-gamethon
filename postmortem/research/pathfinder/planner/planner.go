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
	// Shut are the unseen cells the planner takes for walls (see shut),
	// those beside seen floor, for the viewer to draw apart from the walls we saw.
	Shut [][2]int `json:"shut,omitempty"`
	// Frontier is the frontier the first leader walks to this turn.
	Frontier *Frontier `json:"frontier,omitempty"`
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
	Traces = map[string]*Trace{}

	g := grid{terrain: w.Terrain, hazard: hazards(w), shut: shut(w.Terrain),
		pinched: pinched(w.Terrain), pillars: pillars(w.Terrain),
		lined: lined(w.Terrain), foes: nearFoes(s)}
	debug.Shut = besideFloor(g.shut, w.Terrain)
	// D13: every mouse but the leader pays extra for a cell no mouse has
	// walked, since only such a cell can hide a hatch that never fired. In
	// round 18521-02c86e 15 of 34 hatch falls were members off the cells
	// their leader had tried. The paths empty teammates plan this turn
	// count as walked: they go first.
	careful := g
	careful.walked = maps.Clone(w.Walked)
	if careful.walked == nil {
		careful.walked = map[cell]bool{}
	}
	careful.untested = int(p["untested"])
	// By where it leads and the price of an untested cell.
	type fieldKey struct {
		dest     cell
		untested int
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
	for t, m := range march {
		if m.thrown != nil && !sweep[dest[t]] {
			delete(g.hazard, dest[t])
			delete(still, dest[t])
		}
	}
	// D27: a squad that gets no nearer the exit tries a teleport.
	stuck := stalled(s, live, marching, int(p["stuck"])) && !marching
	// D25: a mouse left behind takes the teleport that threw a mate on.
	// gates learns where each teleport throws our mice even under an
	// order.
	var gate map[cell]bool
	var leftBehind map[string]bool
	toGate := g // seen floor, with the gates open
	if len(live) > 0 {
		known := grid{terrain: w.Terrain, seenOnly: true, walked: w.Walked}
		gate, leftBehind = gates(w, known, func() *field {
			eg := careful // the field most mice use this turn
			eg.hazard, eg.trail = still, recent
			f := newField(eg, dest[0], destReach[0])
			exitFields[fieldKey{dest[0], eg.untested}] = &f
			return &f
		}, live)
		if marching {
			gate, leftBehind = nil, nil
		}
		// A mouse stepped on each gate, seen or not.
		toGate.seenOnly, toGate.walked = true, maps.Clone(w.Walked)
		toGate.hazard = maps.Clone(g.hazard)
		for c := range gate {
			delete(toGate.hazard, c)
			toGate.walked[c] = true
		}
	}
	// D25: one mouse at a time takes a gate, the one on it or nearest it;
	// its mates look round their own ground meanwhile.
	sender, senderAt := "", 0
	for _, mo := range live {
		if !leftBehind[mo.Id] {
			continue
		}
		d := math.MaxInt
		for c := range gate {
			d = min(d, manhattan(cell(mo.Position), c))
		}
		if sender == "" || d < senderAt || d == senderAt && mo.Id < sender {
			sender, senderAt = mo.Id, d
		}
	}
	// D25: a mouse left behind leads no one.
	relieved := maps.Clone(leftBehind)
	if relieved == nil {
		relieved = map[string]bool{}
	}
	for _, a := range live {
		for _, b := range live {
			if team[a.Id] == team[b.Id] && fitter(b, a) > 0 &&
				manhattan(cell(a.Position),
					cell(b.Position)) <= regroupSpread {
				relieved[a.Id] = true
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
		if relieved[a.Id] != relieved[b.Id] {
			if relieved[a.Id] {
				return 1
			}
			return -1
		}
		return cmp.Or(gear(b)-gear(a), a.Pocket.Coins-b.Pocket.Coins,
			strings.Compare(a.Id, b.Id))
	})
	if len(live) > 0 {
		squadLead.round, squadLead.id[0] = s.RoundId, live[0].Id
	}
	// A teleport can drop the leader beyond a wall. The members cut off
	// from it walk as a second column behind the first of them. Each
	// column regroups: its leader slows while a member straggles, and
	// waits while one is far behind.
	// A ball's sweep cuts no mouse off: it moves on. In round
	// 18525-68941e, turns 444-498, a ball's lane lay between the leader
	// and its mate. The mate was cut off on 3 turns of 4 and walked away;
	// on the fourth it was a straggler again, and the leader waited for
	// it on the one turn it could cross the lane.
	steady := g
	steady.hazard = still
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
		known.seenOnly, known.walked = true, w.Walked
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
		if solo[i] || leftBehind[mo.Id] {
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
	jam := jammed(s, team)
	// The others of a jammed team stand this turn, so the one mover ends
	// off them and walks round them: a path cut short on a standing mate
	// loses every step again. In round 18522-7a4240, turns 360-481, the
	// leader behind a mate sent one such path for 122 turns.
	for _, mo := range live {
		if c := cell(mo.Position); jam[team[mo.Id]] {
			ends[c], g.hazard[c], still[c] = true, true, true
		}
	}
	// freed reports that a mouse of that team has its command this turn.
	freed := func(t int) bool {
		return slices.ContainsFunc(moves.Mice, func(c game.CommandMouse) bool {
			return team[c.Id] == t
		})
	}
	for i, mo := range live {
		from := cell{mo.Position[0], mo.Position[1]}
		col := column[i]
		previous := trail[col]
		trail[col] = columnStep{from: from}
		alone := jam[team[mo.Id]]
		if alone && freed(team[mo.Id]) {
			fmt.Fprintf(&note, "%s: hold at %s after a jam\n", mo.Id, str(from))
			continue
		}
		if alone {
			// A mouse with no way round its mates leaves the move to
			// the next one.
			if i > 0 && team[live[i-1].Id] == team[mo.Id] {
				last := cell(live[i-1].Position)
				g.hazard[last], still[last] = true, true
			}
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
		// D16: a hatch takes half of max HP and a ball three quarters, so a
		// mouse below full HP eats before it moves, under a waypoint order
		// too (our human, 2026-12-12).
		// D14: a ball crushes a mouse that eats on its sweep (same round,
		// turn 827, twice), so there it moves first; D28: on next turn's
		// too. D13: and on a trap armed again next turn: in round
		// 18538-1751b2 a mouse ate on the hatch [423,140] on turns 423 and
		// 424, and it fired under the mouse again on turn 425.
		if mo.Hp < maxHP && mo.Pocket.Cheese > 0 && !g.hazard[from] &&
			!next[from] && !armed(from) {
			ends[from] = true
			fmt.Fprintf(&note, "%s: heal at %s\n", mo.Id, str(from))
			moves.Mice = append(moves.Mice,
				game.CommandMouse{Id: mo.Id, Heal: 1})
			continue
		}
		carrier := mo.Pocket.Coins > 0
		mg := g
		if carrier || !isLeader {
			mg = careful
		}
		if frail(mo) && !isLeader {
			// The next hatch kills it: 4 of the 7 mice hatches killed
			// in that round were frail members off tried cells.
			mg.untested = max(mg.untested, frailUntested)
		}
		capacity := coinCapacity + beltBonus*mo.Equipment.Belt // D2
		speed := mo.Speed
		if speed == 0 {
			speed = baseSpeed
		}
		toExit := func() *field {
			key := fieldKey{dest, mg.untested}
			if exitFields[key] == nil {
				eg := mg
				eg.hazard, eg.trail = still, recent
				f := newField(eg, dest, destReach)
				exitFields[key] = &f
			}
			return exitFields[key]
		}
		var path []cell
		var loot map[cell]bool
		var goal string
		// D9: fight only for a kill in one hit; a leader never.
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
		// D26, D31: the leader's way by frontiers, found once a turn.
		var frontier func() ([]cell, cell, cell)
		byFrontier := func() ([]cell, cell, cell) {
			if frontier == nil {
				k, ok := keeping(mo.Id, "frontier", s.TurnNo)
				fg := mg
				fg.jumps, fg.noRest, fg.room = gating.jumps, rest, int(p["room"])
				if at, ok := headed(1-col, s.TurnNo); ok && team != nil {
					fg.apart = &at // D33
				}
				path, unseen, via := frontierPath(fg, *toExit(), from, speed,
					int(p["frontier"]), k.at, ok, max(1, int(p["ahead"])),
					still)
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
		case leftBehind[mo.Id]: // D25
			jump, jg, walk = gate, toGate, gateWalk
			if mo.Id != sender && !jump[from] {
				// A throw takes one mouse every five turns, and a mate
				// beside the gate only stands: it looks round instead,
				// for a way the gate does not lead.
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
			}
		case thrown != nil && !thrown[mo.Id]: // an order through one
			jump, jg = map[cell]bool{dest: true}, mg
		case isLeader && !marching && len(gating.jumps[from]) > 0:
			// D31: on an entrance its way takes, it waits for the throw.
			if _, _, via := byFrontier(); via == from {
				jump = map[cell]bool{from: true}
			}
		case stuck && isLeader && !marching: // D27
			jump = teleports(w)
			jg, walk = through(mg, jump, sweep), stuckWalk
		}
		if jump[from] {
			// It fires under the mouse once it is armed again.
			ends[from] = true
			gating.sent[mo.Id] = leftBehind[mo.Id]
			gating.waited[mo.Id] = from
			fmt.Fprintf(&note, "%s: teleport %s, waiting on it\n",
				mo.Id, str(from))
			continue
		}
		if jump != nil {
			path = nearest(jg, from, jump, lootSearchNodes)
			if len(path) > walk {
				path = nil
			}
			if path != nil {
				goal, gating.sent[mo.Id] = "teleport", leftBehind[mo.Id]
			}
		}
		// D4: the exit comes first; loot only on the way there. D17: the
		// others keep their place in the column and pick up only loot
		// beside it.
		// D24: cheese and bags within near cells are fetched off the way
		// too, by a member as well.
		reach := func(all map[cell]bool, detour, near int) []cell {
			if marching {
				return nil
			}
			// D28: loot on a cell no turn can end on is no target: the
			// mouse would wait beside it for good. In round 18552-0487ab
			// the bags of mice a ball had crushed lay on its lane, on
			// [764,412] and [72,525]; the leader stood one step from
			// them on turns 274-322 and 696-898 and its column behind it.
			all = maps.Clone(all)
			maps.DeleteFunc(all, func(c cell, _ bool) bool { return rest[c] })
			// D28: loot a ball only rolls over stays a target, and the
			// mouse waits beside it for the turn it can end there. In
			// round 18550-af2473, turns 196-235, the bag on [403,91] lay
			// on a ball's lane: on one turn in three it was in the sweep
			// and no target, so the leader left for the exit, and came
			// back for it the turn after, 6 steps off and one too many.
			toLoot := func(goals map[cell]bool) []cell {
				lg := mg
				if inFile {
					lg.triedOnly, lg.walked = true, w.Walked
					goals = maps.Clone(goals)
					maps.DeleteFunc(goals, func(c cell, _ bool) bool {
						return !w.Walked[c] || manhattan(c, previous.end()) < gap+1 ||
							manhattan(c, previous.end()) > gap+1+formationSpread
					})
				}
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
				if path != nil && len(path) <= a.length && !swept {
					return path
				}
				giveUp(mo.Id, a.at, s.TurnNo)
			}
			loot := onTheWay(all, *toExit(), from, detour)
			if !isLeader {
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
			if len(path) > 2*detour {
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
				path = nearest(mg, from, own, lootSearchNodes)
			}
		}
		// D24: a second piece heals a second hatch, so a mouse with room
		// takes a free one before any bag.
		if path == nil &&
			mo.Pocket.Cheese < cheeseCapacity+beltBonus*mo.Equipment.Belt {
			goal, loot = "cheese", cheese
			path = reach(free, lootDetour, lootNear)
		}
		if path == nil {
			// D2. D21: a body lies where a trap fired, so its bag is
			// worth the walk only to a mouse that can use what is in
			// it and gets there before the trap is armed again.
			// A bag mostly lies where a mouse died, on a hatch: of 1,007
			// first walks onto a bag's cell 155 set off a hatch we did
			// not know, against 1.25 % for empty floor (ModelZone,
			// 2026-12-12). So a mouse that hatch would kill leaves a
			// bag on a cell no mouse has walked.
			goal, loot = "bag", map[cell]bool{}
			for c := range bags {
				t, trap := w.Traps[c]
				if frail(mo) && mo.Equipment.Cap == 0 && !trap && !w.Walked[c] {
					continue
				}
				if wants(mo, seen.holds[c]) && !still[c] && (!trap ||
					manhattan(from, c) <=
						speed*(t.FiredTurn+trapRest-1-s.TurnNo)) {
					loot[c] = true
				}
			}
			path = reach(loot, bagDetour, lootNear)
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
				fg.seenOnly = seenOnly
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
			goal, path, end = "look", look, look[len(look)-1]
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
				kg.seenOnly, kg.walked = true, w.Walked
				way = nearest(kg, from, map[cell]bool{dest: true},
					regroupSearchNodes)
			}
			if way != nil {
				path = clearOf(way, g.hazard, speed)
			} else if margin := int(p["frontier"]); margin > 0 && isLeader &&
				!marching {
				k, ok := keeping(mo.Id, "frontier", s.TurnNo)
				var unseen, via cell
				path, unseen, via = byFrontier()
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
					kg.seenOnly, kg.walked = true, w.Walked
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
				path = toExit().descend(mg, from, speed)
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
		path = path[:min(len(path), speed)]
		fw := ""
		if frontier != nil {
			fw = FrontierWhy
		}
		tr := &Trace{Goal: goal, Leader: isLeader, Speed: speed, Planned: len(path), TakenBy: map[string]int{}, Frontier: fw}
		Traces[mo.Id] = tr
		// D4: near the exit a carrier waits for no one. In round
		// 18540-3271a9, turns 843-851, a leader with 7 coins 23 cells
		// from the exit stood 9 turns for a mate, then followed it off
		// after a bag, and nobody got out.
		home := carrier && dest == exit &&
			manhattan(from, exit) <= exitNear
		if goal == "teleport" || home {
			// It neither waits for the column nor slows for it (D25).
		} else if i == head[col] && waiting[col] {
			path = nil // wait for the column to regroup
			tr.Regroup = "wait"
		} else if isLeader && (slowing[col] || behind > formationSpread+slack &&
			behind <= regroupSpread) {
			// Let the column close up, at half pace.
			path = path[:min(len(path), speed/2)]
			tr.Regroup = "slow"
		}
		// Ties for an end cell cost every claimant a step, so two mice on
		// one path never move: stop short of a claimed cell.
		// A move that ends on cheese picks it up, so it also stops short
		// of a piece kept for a mate.
		// A trap fires under a mouse standing on it when it is armed again
		// (same round, turn 398), so no move ends on one armed by then.
		// D28: nor on a cell a ball sweeps this turn or the next.
		taken := func(c cell) bool {
			id, ok := kept[c]
			return ends[c] || next[c] || sweep[c] || ok && id != mo.Id ||
				armed(c) && (goal != "teleport" || !jump[c])
		}
		tr.AfterRegroup = len(path)
		for len(path) > 0 && taken(path[len(path)-1]) {
			whyTaken(tr, path[len(path)-1], ends, next, sweep, kept, mo.Id, armed, s)
			path = path[:len(path)-1]
		}
		if len(path) == 0 && (g.hazard[from] || next[from] || armed(from)) {
			// D14: step off the sweep, whatever the mouse was doing. In
			// that round, turns 795 and 797, a member stood blocked on a
			// sweep it had 5 steps to leave.
			// D13: and off a trap before it is armed again. In round
			// 18540-3271a9, turns 79-83, a mouse stood blocked on the
			// hatch [171,584] that had halved it, and the hatch killed it.
			safe := cover(g, from, speed)
			for c := range safe {
				if taken(c) {
					delete(safe, c)
				}
			}
			tr.AfterTaken = -1
			tr.Cover = true
			goal, path = "cover", nearest(g, from, safe, lootSearchNodes)
			path = path[:min(len(path), speed)]
			for len(path) > 0 && taken(path[len(path)-1]) {
				path = path[:len(path)-1]
			}
			end = from
			if len(path) > 0 {
				end = path[len(path)-1]
			}
		}
		if !tr.Cover {
			tr.AfterTaken = len(path)
		}
		tr.Final = len(path)
		if len(path) == 0 {
			ends[from] = true // or a follower walks into this mouse
			state := "wait"
			if planned {
				state = "blocked"
			}
			fmt.Fprintf(&note, "%s: %s at %s\n", mo.Id, state, str(from))
			continue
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
		if !carrier && !scout {
			for _, c := range path {
				careful.walked[c] = true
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
			manhattan(from, l)+int(f.dist[j]-f.dist[i]) <= detour {
			way[l] = true
		}
	}
	return way
}

// grid is what the searches step over: the known terrain and the cells a
// mouse must not enter this turn.
type grid struct {
	terrain map[cell]model.Terrain
	hazard  map[cell]bool
	// walked holds the cells some mouse has stood on or crossed: no
	// unfired hatch lies there. untested is the extra price of any other
	// cell; zero prices every cell alike.
	walked   map[cell]bool
	untested int
	// trail holds the cells our mice walked lately: retread is the extra
	// price of each, so the way to the exit turns to new ground.
	trail map[cell]bool
	// shut holds the unseen cells that are almost surely walls: unlikely
	// is the extra price of each.
	shut map[cell]bool
	// pinched holds the unseen cells between two seen walls inside the
	// spawn band: never is the extra price of each.
	pinched map[cell]bool
	// pillars knows where the unseen cells between four rooms are almost
	// surely walls too, at the same price.
	pillars pillarSight
	// lined holds the unseen cells a seen wall probably runs on into:
	// doubtful is the extra price of each.
	lined map[cell]bool
	// jumps holds, by entrance, where each teleport has thrown our mice
	// (D31). Only the leader's way by frontiers takes them.
	jumps map[cell][]cell
	// foes holds the cells within a dash of an enemy we see (D9): wary is
	// the extra price of each.
	foes map[cell]bool
	// noRest holds the cells no turn can end on while a ball rolls there
	// (D28): none is a frontier.
	noRest map[cell]bool
	// seenOnly keeps a search to the cells we know are floor: those seen
	// and those walked.
	seenOnly  bool
	triedOnly bool // restrict movement to confirmed footprints
	room      int  // maximum frontier penalty for a small unknown region
	// apart is the unseen cell the other team's leader heads for (D33): a
	// frontier within splitApart of it is left to that team.
	apart *cell
}

// cost is the price of standing on c on the way to a goal.
func (g grid) cost(c cell) int {
	price := 1
	if g.trail[c] {
		price += retread
	}
	if g.shut[c] || g.terrain[c] == model.Unknown && g.pillars.wall(c) {
		price += unlikely
	}
	if g.lined[c] {
		price += doubtful
	}
	if g.pinched[c] {
		price += never
	}
	if g.foes[c] {
		price += wary
	}
	if g.noRest[c] {
		// D28: of two ways as short, the one off a ball's lane. In round
		// 18549-111de0, turns 551-618, the leader's way from [83,603] ran
		// down the lane on x 84 beside the free x 83, and every turn was
		// cut at this sweep or the next.
		price++
	}
	if g.untested == 0 || g.walked[c] {
		return price
	}
	return price + g.untested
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

// unlikely is the extra price of a cell in shut: enough that a mouse walks
// 40 cells round before it tries one.
const unlikely = 40

// The maze is a lattice with a period of 4 cells: rooms of 2x2 cells where
// both coordinates are 0 or 3 mod 4, and between two rooms a passage 2
// cells wide. A wall closes a passage over its full width: beside a wall
// cell in a passage, the cell across the width was a wall 1990 times of
// 2015 in round 18513-cb8b3a and 690 of 709 in 18514-4d0d4b.

// roomLine reports whether the rooms lie on coordinate v.
func roomLine(v int) bool { return v%4 == 0 || v%4 == 3 }

// across is the cell beside c over the width of the passage c lies in.
func across(c cell) (cell, bool) {
	mate := func(v int) int {
		if v%4 == 3 {
			return v + 1
		}
		return v - 1
	}
	switch xr, yr := roomLine(c[0]), roomLine(c[1]); {
	case xr && !yr:
		return cell{mate(c[0]), c[1]}, true
	case yr && !xr:
		return cell{c[0], mate(c[1])}, true
	}
	return c, false
}

// behind is the cell beside c along the length of the passage c lies in.
func behind(c cell) (cell, bool) {
	mate := func(v int) int {
		if v%4 == 1 {
			return v + 1
		}
		return v - 1
	}
	switch xr, yr := roomLine(c[0]), roomLine(c[1]); {
	case xr && !yr:
		return cell{c[0], mate(c[1])}, true
	case yr && !xr:
		return cell{mate(c[0]), c[1]}, true
	}
	return c, false
}

// shut are the unseen cells that are almost surely walls, so the searches
// price them out. One kind is a passage cell beside a seen wall across the
// width: a mouse heading for one finds a wall. That kind is left out when
// over an eighth of the seen pairs break the rule: the organisers may
// change how they build the maze. The other kind is a cell between two
// seen walls on opposite sides: no way in this maze is one cell wide. Of
// 1207 such cells seen later in 12 recordings to round 18527-d7235c, 1189
// were walls; in round 18525-68941e, turn 831, a mouse spent two turns on
// one that the pillar rule took for open.
// The same holds for a step from seen floor into an unseen cell where a
// seen wall stands on each side of the step, beside either cell: the gap
// stepped through is one cell wide. Of 579 such cells in those recordings
// 526 were walls; in round 18528-fa04ec, turn 76, the leader walked into
// one round a corridor's end.
// The last kind is a passage cell with a seen wall behind it along the
// passage: a wall that closes a passage is two cells thick, and where it
// is one, the cell before it is a dead end one cell deep. Of 1264 such
// cells stepped into from floor in 12 recordings of rounds 18534 to 18539,
// 1076 were walls, and 58 moves were cut on one in rounds 18536 to 18539.
func shut(terrain map[cell]model.Terrain) map[cell]bool {
	s := map[cell]bool{}
	var squeezed []cell
	walls, open := 0, 0
	wall := func(c cell) bool { return terrain[c] == model.Wall }
	for c, t := range terrain {
		if t == model.Floor {
			for _, d := range [4]cell{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				u, side := add(c, d, 1), cell{d[1], d[0]}
				if terrain[u] == model.Unknown &&
					(wall(add(u, side, 1)) || wall(add(c, side, 1))) &&
					(wall(add(u, side, -1)) || wall(add(c, side, -1))) {
					squeezed = append(squeezed, u)
				}
			}
		}
		if t != model.Wall {
			continue
		}
		for _, d := range [2]cell{{1, 0}, {0, 1}} {
			if m := add(c, d, 1); terrain[m] == model.Unknown &&
				terrain[add(c, d, 2)] == model.Wall {
				squeezed = append(squeezed, m)
			}
		}
		if b, ok := behind(c); ok && terrain[b] == model.Unknown {
			squeezed = append(squeezed, b)
		}
		m, ok := across(c)
		if !ok {
			continue
		}
		switch terrain[m] {
		case model.Unknown:
			s[m] = true
		case model.Wall:
			walls++
		default:
			open++
		}
	}
	if open*7 > walls {
		clear(s)
	}
	for _, c := range squeezed {
		s[c] = true
	}
	return s
}

// spawnBand is how far inside the middle of the map's edge the spawn band
// begins: the outer ring runs 18 cells inside it, and ModelZone drew the
// band 8 cells inside the ring.
const spawnBand = 26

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

// A mouse walking along a wall sees the floor far ahead and the wall only
// a cell ahead: the nearer wall cells hide the farther ones. So a wall
// seen to stand beside floor probably runs on beside that floor: of the
// unseen cells up to wallRun along such a line, 8961 of 13219 turned out
// walls in 12 recordings to round 18521-02c86e, against 3 in 10 of the
// other unseen cells beside floor, and 409 of the 482 moves a wall cut
// were cut on one. A mouse walks doubtful cells round before it tries one.
const (
	wallRun  = 12
	doubtful = 5
)

func lined(terrain map[cell]model.Terrain) map[cell]bool {
	l := map[cell]bool{}
	for w, t := range terrain {
		if t != model.Wall {
			continue
		}
		for _, side := range neighbours(cell{}) {
			if terrain[add(w, side, 1)] != model.Floor {
				continue
			}
			for _, along := range [2]cell{{side[1], side[0]}, {-side[1], -side[0]}} {
				for k := 1; k <= wallRun; k++ {
					c := add(w, along, k)
					if terrain[c] != model.Unknown ||
						terrain[add(c, side, 1)] != model.Floor {
						break
					}
					l[c] = true
				}
			}
		}
	}
	return l
}

// pillarSight is what the seen cells between four rooms, where neither
// coordinate lies on a room line, say about the unseen ones. Inside the
// maze they are walls: 473 of the 517 the squad headed for were (ModelZone,
// rounds to 18515-c97240). The outer 50 cells of the map are open ground,
// where 2 in 3 are floor, so the maze is judged in tiles of pillarTile
// cells: solid holds the tiles with pillarProof such cells seen as walls
// and at most a quarter of the seen ones open. The four cells between
// the same rooms are mostly alike, so holes holds the groups with a floor
// cell seen.
type pillarSight struct {
	solid, holes map[cell]bool
}

const (
	pillarTile  = 32
	pillarProof = 8
)

func pillarGroup(c cell) cell { return cell{c[0] / 4, c[1] / 4} }

func pillarTileOf(c cell) cell {
	return cell{c[0] / pillarTile, c[1] / pillarTile}
}

func pillars(terrain map[cell]model.Terrain) pillarSight {
	p := pillarSight{solid: map[cell]bool{}, holes: map[cell]bool{}}
	walls, open := map[cell]int{}, map[cell]int{}
	for c, t := range terrain {
		switch {
		case roomLine(c[0]) || roomLine(c[1]):
		case t == model.Wall:
			walls[pillarTileOf(c)]++
		case t != model.Unknown:
			open[pillarTileOf(c)]++
			p.holes[pillarGroup(c)] = true
		}
	}
	for tile, n := range walls {
		p.solid[tile] = n >= pillarProof && open[tile]*3 <= n
	}
	return p
}

// wall reports that the unseen cell c is almost surely a wall.
func (p pillarSight) wall(c cell) bool {
	return !roomLine(c[0]) && !roomLine(c[1]) &&
		p.solid[pillarTileOf(c)] && !p.holes[pillarGroup(c)]
}

// jammed reports that last turn no mouse made a step and one was stopped
// by a tie for a cell. The server cuts each path at a wall or a spawn room
// first; mice cut at one place then tie, lose every step and are told
// "collision", so the obstacle stays unknown and they send the same paths
// again: 82 turns in round 18515-c97240. After a jam one mouse moves
// alone: it cannot tie, so its result names the obstacle.
//
// D33: each team jams apart from the other (team is nil for one squad).
// In round 18556-b24bc5, turns 343-378, the first team tied 36 turns
// running while the second walked on, and no jam was seen
// (model/analysis/first-split-18556.md).
func jammed(s *game.State, team map[string]int) [2]bool {
	var tied, stepped [2]bool
	for _, r := range s.Moves {
		if r.Action != "move" || r.Requested == 0 {
			continue
		}
		t := team[r.MouseId]
		stepped[t] = stepped[t] || r.Steps > 0
		tied[t] = tied[t] || r.Reason == "collision"
	}
	return [2]bool{tied[0] && !stepped[0], tied[1] && !stepped[1]}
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

// frailUntested is the price of an untested cell to a frail member.
const frailUntested = 20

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

// wants is whether mo can use something of what the bag holds; a bag
// that shows nothing may hold anything.
func wants(mo game.DtoMouse, b game.DtoLootBag) bool {
	e := mo.Equipment
	return empty(b) ||
		b.Coins > 0 && mo.Pocket.Coins < coinCapacity+beltBonus*e.Belt ||
		b.Cheese > 0 && mo.Pocket.Cheese < cheeseCapacity+beltBonus*e.Belt ||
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
// cells, unless its prediction is exact. The danger zone of an unseen
// ball grows 6 cells a turn each way through unseen cells, so an old one
// bans its whole lane: in round 18516-6b9e20 a leader stood from turn 294
// past turn 387 between two lanes last seen 23 and 47 turns before.
const staleBall = 6

// exactSweep is the most cells the prediction of a ball covers while it
// is exact: one sweep of 6 cells from where it stands, or the two ways one
// may bounce off an unseen wall. D28: in rounds 18522-18533, 49 of 118
// ball hits fell on the exact sweep of a ball last seen 7 to 528 turns
// before, which staleBall had dropped.
const exactSweep = 13

// dangers are the cells each ball we still trust may sweep this turn: one
// seen within staleBall turns, or one whose prediction is exact.
func dangers(w *model.World) [][]cell {
	var out [][]cell
	for _, b := range w.Balls {
		d := w.BallDanger(b)
		if len(d) > 0 && (w.State.TurnNo-b.SeenTurn <= staleBall ||
			len(d) <= exactSweep) {
			out = append(out, d)
		}
	}
	return out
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
		n := len(d)
		if n < 2 || n > exactSweep {
			continue
		}
		var facing string
		for name, dir := range dirs {
			if add(d[n-2], dir, 1) == d[n-1] {
				facing = name
			}
		}
		for _, c := range w.BallPath(game.DtoVisibleTrap{Type: "ball",
			Active: true, Position: d[n-1][:], Facing: facing}) {
			h[c] = true
		}
	}
	return h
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
// stopped our mice at and the paths we sent last turn.
var spawns struct {
	round string
	cells map[cell]bool
	sent  map[string][]cell
}

// spawnCells are the cells a mouse that has left its spawn may not enter.
// A move result with reason "spawn" after s steps names the cell at
// index s of the path we sent that mouse.
func spawnCells(w *model.World) map[cell]bool {
	if spawns.round != w.State.RoundId {
		spawns.round, spawns.cells = w.State.RoundId, map[cell]bool{}
	}
	for _, r := range w.State.Moves {
		p := spawns.sent[r.MouseId]
		if (r.Reason == "spawn" || r.Reason == "wall") && r.Steps < len(p) {
			spawns.cells[p[r.Steps]] = true
		}
	}
	return spawns.cells
}

// open reports whether a mouse may try to step on c: anything not known to
// be a wall or a hazard. The server cuts a path short at a wall it did not
// show us.
func open(g grid, c cell) bool {
	return c[0] >= 0 && c[1] >= 0 && g.terrain[c] != model.Wall &&
		!g.hazard[c] && (!g.triedOnly || g.walked[c]) &&
		(!g.seenOnly || g.terrain[c] == model.Floor || g.walked[c])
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
	dist := map[cell]int{from: 0}
	prev := map[cell]cell{from: from}
	buckets := [][]cell{{from}} // cells by price so far
	for d := 0; d < len(buckets); d++ {
		for _, c := range buckets[d] {
			if dist[c] != d {
				continue // reached more cheaply since
			}
			if goals[c] && c != from {
				return unwind(prev, from, c)
			}
			if len(prev) >= limit {
				return nil
			}
			for _, n := range neighbours(c) {
				nd := d + g.cost(n)
				if old, seen := dist[n]; seen && old <= nd || !open(g, n) {
					continue
				}
				dist[n], prev[n] = nd, c
				for len(buckets) <= nd {
					buckets = append(buckets, nil)
				}
				buckets[nd] = append(buckets[nd], n)
			}
		}
	}
	return nil
}

// field is the price of the way to one goal from each cell of the square
// [0, 2R] that holds the map around its centre (R, R), taking unseen cells
// as open.
type field struct {
	size int
	dist []int32 // -1 where the goal is out of reach
}

func (f field) at(c cell) int {
	if c[0] < 0 || c[1] < 0 || c[0] >= f.size || c[1] >= f.size {
		return -1
	}
	return c[1]*f.size + c[0]
}

// newField prices the way to every cell within reach of goal, searching
// out from that zone over the square that holds the map.
//
// It reads each cell's price from a table, not from g.cost: a cell on a
// room line and in none of the grid's sets costs the plain price, so
// g.cost is asked once for each cell of a set and each cell between four
// rooms, not at every step of the search. With g.cost asked at every step
// the planner took 527 ms at the median over round 18550-af2473 and
// 1.2 s on turns 116-118, the server dropped those three commands as
// late, and two mice stood on a ball's lane until it killed them.
func newField(g grid, goal cell, reach int) field {
	f := field{size: 2*exit[0] + 1}
	f.dist = make([]int32, f.size*f.size)
	blocked := make([]bool, len(f.dist))
	for c, t := range g.terrain {
		if i := f.at(c); i >= 0 && t == model.Wall {
			blocked[i] = true
		}
	}
	for c := range g.hazard {
		if i := f.at(c); i >= 0 {
			blocked[i] = true
		}
	}
	price := make([]int32, len(f.dist)) // 0 where g.cost is yet to be asked
	plain := int32(1 + g.untested)
	for y := range f.size {
		for x := range f.size {
			i := y*f.size + x
			f.dist[i] = -1
			if roomLine(x) || roomLine(y) {
				price[i] = plain
			}
		}
	}
	for _, set := range []map[cell]bool{
		g.trail, g.shut, g.lined, g.pinched, g.noRest, g.walked,
	} {
		for c := range set {
			if i := f.at(c); i >= 0 {
				price[i] = 0
			}
		}
	}
	var buckets [][]cell // cells by price to the goal
	for dx := -reach; dx <= reach; dx++ {
		for dy := -reach; dy <= reach; dy++ {
			c := cell{goal[0] + dx, goal[1] + dy}
			if i := f.at(c); i >= 0 && !blocked[i] {
				f.dist[i] = 0
				if len(buckets) == 0 {
					buckets = append(buckets, nil)
				}
				buckets[0] = append(buckets[0], c)
			}
		}
	}
	for d := 0; d < len(buckets); d++ {
		for _, c := range buckets[d] {
			if int(f.dist[f.at(c)]) != d {
				continue // reached more cheaply since
			}
			for _, n := range neighbours(c) {
				j := f.at(n)
				if j < 0 || blocked[j] {
					continue
				}
				if price[j] == 0 {
					price[j] = int32(g.cost(n))
				}
				nd := d + int(price[j])
				if f.dist[j] >= 0 && int(f.dist[j]) <= nd {
					continue
				}
				f.dist[j] = int32(nd)
				for len(buckets) <= nd {
					buckets = append(buckets, nil)
				}
				buckets[nd] = append(buckets[nd], n)
			}
		}
	}
	return f
}

// descend is the path downhill from `from` toward the goal, up to steps
// long, or nil when the goal is out of reach. Of equally short steps it
// takes seen floor: an unseen side cell is often a wall, and a mouse
// stopped by it stops the mice behind it too. It never steps on a hazard
// of g, even one the field ignores.
func (f field) descend(g grid, from cell, steps int) []cell {
	i := f.at(from)
	if i < 0 {
		return nil
	}
	d := f.dist[i]
	if d < 0 {
		d = math.MaxInt32 // on a hazard: any reachable neighbour is downhill
	}
	var path []cell
	for c := from; len(path) < steps && d > 0; {
		next, nd := c, d
		for _, n := range neighbours(c) {
			j := f.at(n)
			if j < 0 || f.dist[j] < 0 || f.dist[j] >= d || g.hazard[n] {
				continue // D14: a sweep the field ignores still bans the step
			}
			if f.dist[j] < nd || next != c && f.dist[j] == nd &&
				g.terrain[n] == model.Floor && g.terrain[next] != model.Floor {
				next, nd = n, f.dist[j]
			}
		}
		if next == c {
			break
		}
		path = append(path, next)
		c, d = next, nd
	}
	return path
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

// besideFloor is the set's cells beside seen floor, where a mouse could
// step, in a fixed order, for the debug output. The rest, behind seen
// walls, would be thousands of cells a turn.
func besideFloor(set map[cell]bool, terrain map[cell]model.Terrain) [][2]int {
	var list [][2]int
	for c := range set {
		for _, d := range [4]cell{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if terrain[add(c, d, 1)] == model.Floor {
				list = append(list, [2]int(c))
				break
			}
		}
	}
	slices.SortFunc(list, func(a, b [2]int) int {
		return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1]))
	})
	return list
}
