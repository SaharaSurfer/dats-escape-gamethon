// Package planner chooses the live bot's moves. The round loop and the
// replay harness call the same Plan.
package planner

import (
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
}

// Rules constants, from contracts/rules-source.md.
const (
	baseSpeed    = 5
	coinCapacity = 5
	beltBonus    = 2
	maxHP        = 100
	cheeseHeal   = 50
)

// Search limits keep one mouse's planning cheap.
const (
	lootSearchNodes = 4000
)

type cell = model.Cell

// str writes a cell as the API does, [x,y].
func str(c cell) string { return fmt.Sprintf("[%d,%d]", c[0], c[1]) }

// exit is the centre of the evacuation zone. OQ2: the organisers say it
// never moves; test round 18510-1e793d puts the rim at radius 450.4 around
// it (cell [664,847]) and every cell seen within [0, 900].
var exit = cell{game.ExitCenter, game.ExitCenter}

// Plan returns the moves for the current turn. It does no network I/O and
// returns its best plan once budget has passed.
//
// An empty, healthy mouse dashes at an enemy it can hit from behind or the
// side, or flanks a visible enemy to get behind it (D6, D8, D9). Each mouse
// stocks a piece of cheese (D16), then walks to the nearest
// visible coin while it has room (D1). Otherwise a team leader heads for
// the exit and its followers walk behind it (D17). D12: walking off at
// once leaves the spawn.
func Plan(
	w *model.World,
	p Preset,
	budget time.Duration,
) (game.Moves, Debug) {
	s := &w.State
	moves := game.Moves{RoundId: s.RoundId, TurnNo: s.TurnNo}

	g := grid{terrain: w.Terrain, hazard: hazards(w)}
	// D13: a carrier pays extra for a cell no mouse has walked, since only
	// such a cell can hide a hatch that never fired. The paths its empty
	// teammates plan this turn count as walked: they go first.
	careful := g
	careful.walked = maps.Clone(w.Walked)
	if careful.walked == nil {
		careful.walked = map[cell]bool{}
	}
	careful.untested = int(p["untested"])
	exitFields := map[bool]*field{} // by carrier
	coins, cheese := map[cell]bool{}, map[cell]bool{}
	for _, c := range s.Coins {
		coins[cell{c[0], c[1]}] = true
	}
	for _, c := range s.Cheese {
		cheese[cell{c[0], c[1]}] = true
	}
	ends := map[cell]bool{} // end cells already claimed this turn
	var note strings.Builder
	var live []game.DtoMouse
	for _, mo := range s.Mice {
		if mo.Hp > 0 && len(mo.Position) == 2 {
			live = append(live, mo)
		}
	}
	// Each team's leader plans first; its followers walk to where it ends
	// this turn.
	team := teamOf(s.RoundId, live)
	slices.SortFunc(live, func(a, b game.DtoMouse) int {
		return strings.Compare(a.Id, b.Id)
	})
	// D13: the leader scouts the cells its followers step on next, so the
	// member carrying fewest coins leads, the lowest ID of equals.
	leaders := map[int]string{}
	cargo := map[int]int{}
	for _, mo := range live {
		t := team[mo.Id]
		if _, ok := leaders[t]; !ok || mo.Pocket.Coins < cargo[t] {
			leaders[t], cargo[t] = mo.Id, mo.Pocket.Coins
		}
	}
	slices.SortStableFunc(live, func(a, b game.DtoMouse) int {
		la, lb := leaders[team[a.Id]] == a.Id, leaders[team[b.Id]] == b.Id
		switch {
		case la && !lb:
			return -1
		case lb && !la:
			return 1
		}
		return 0
	})
	led := map[int]cell{} // where each team's leader ends this turn
	for _, mo := range live {
		from := cell{mo.Position[0], mo.Position[1]}
		isLeader := leaders[team[mo.Id]] == mo.Id
		if isLeader {
			led[team[mo.Id]] = from // until it plans a path
		}
		leader := led[team[mo.Id]]
		// D16: a hatch takes half of max HP, so heal before the next one
		// can kill; at this HP no piece of cheese is wasted.
		if mo.Hp <= maxHP-cheeseHeal && mo.Pocket.Cheese > 0 {
			ends[from] = true
			fmt.Fprintf(&note, "%s: heal at %s\n", mo.Id, str(from))
			moves.Mice = append(moves.Mice,
				game.CommandMouse{Id: mo.Id, Heal: 1})
			continue
		}
		carrier := mo.Pocket.Coins > 0
		mg := g
		if carrier {
			mg = careful
		}
		capacity := coinCapacity + beltBonus*mo.Equipment.Belt // D2
		speed := mo.Speed
		if speed == 0 {
			speed = baseSpeed
		}
		var path []cell
		var loot map[cell]bool
		goal := "flank"
		if fighter(mo) {
			if cmd := dash(g, mo, from, s.Enemy, ends); cmd != nil {
				t := cmd.Path[len(cmd.Path)-1]
				strike := add(cell{t[0], t[1]}, dirs[mo.Facing], -1)
				ends[strike] = true
				if isLeader {
					led[team[mo.Id]] = strike
				}
				fmt.Fprintf(&note, "%s: dash at %s\n", mo.Id, cmd.Target)
				moves.Mice = append(moves.Mice, *cmd)
				continue
			}
			path = flank(g, from, s.Enemy)
		}
		if path == nil && mo.Pocket.Cheese == 0 {
			goal, loot = "cheese", cheese
			path = nearest(mg, from, cheese, lootSearchNodes) // D16
		}
		if path == nil && mo.Pocket.Coins < capacity {
			goal, loot = "coin", coins
			path = nearest(mg, from, coins, lootSearchNodes)
		}
		var end cell
		if path != nil {
			end = path[len(path)-1]
			delete(loot, end) // D3: one mouse per coin or cheese; nil for a flank
		} else if !isLeader {
			goal, end = "follow", leader
			path = nearest(mg, from, map[cell]bool{leader: true},
				lootSearchNodes)
		}
		if path == nil {
			goal, end = "exit", exit
			if exitFields[carrier] == nil {
				f := newField(mg, exit, game.ExitRadius)
				exitFields[carrier] = &f
			}
			path = exitFields[carrier].descend(mg, from, speed)
		}
		if len(path) == 0 {
			fmt.Fprintf(&note, "%s: wait at %s\n", mo.Id, str(from))
			continue
		}
		path = path[:min(len(path), speed)]
		// Ties for an end cell cost every claimant a step, so two mice on
		// one path never move: stop short of a claimed cell.
		for len(path) > 0 && ends[path[len(path)-1]] {
			path = path[:len(path)-1]
		}
		if len(path) == 0 {
			ends[from] = true
			fmt.Fprintf(&note, "%s: blocked at %s\n", mo.Id, str(from))
			continue
		}
		ends[path[len(path)-1]] = true
		if !carrier {
			for _, c := range path {
				careful.walked[c] = true
			}
		}
		if isLeader {
			led[team[mo.Id]] = path[len(path)-1]
		}
		fmt.Fprintf(&note, "%s: %s %s via %s\n",
			mo.Id, goal, str(end), str(path[len(path)-1]))
		cmd := game.CommandMouse{Id: mo.Id}
		for _, c := range path {
			cmd.Path = append(cmd.Path, []int{c[0], c[1]})
		}
		moves.Mice = append(moves.Mice, cmd)
	}
	// D15: a whole squad respawns only once none of ours is left, so recall
	// the last mouse unless it carries coins, which a recall burns. The
	// server skips its path.
	if len(live) == 1 && live[0].Pocket.Coins == 0 {
		moves.Recall = true
		fmt.Fprintf(&note, "recall the last mouse\n")
	}
	spawns.sent = map[string][]cell{}
	for _, m := range moves.Mice {
		for _, c := range m.Path {
			spawns.sent[m.Id] = append(spawns.sent[m.Id], cell{c[0], c[1]})
		}
	}
	return moves, Debug{Note: note.String()}
}

// firstTeam is how many mice walk in the first team; the rest of the squad
// forms the second.
const firstTeam = 2

// teams remembers each mouse's team for one round. A squad respawns with
// the same IDs, so a mouse keeps its team across trips.
var teams struct {
	round string
	of    map[string]int
}

// teamOf splits the squad by ID once its mice first appear: the lowest
// firstTeam IDs form team 0, the rest team 1.
func teamOf(round string, live []game.DtoMouse) map[string]int {
	if teams.round != round {
		teams.round, teams.of = round, map[string]int{}
	}
	var ids []string
	fresh := false
	for _, mo := range live {
		ids = append(ids, mo.Id)
		if _, ok := teams.of[mo.Id]; !ok {
			fresh = true
		}
	}
	if fresh {
		slices.Sort(ids)
		for i, id := range ids {
			teams.of[id] = min(i/firstTeam, 1)
		}
	}
	return teams.of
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
}

// cost is the price of standing on c on the way to a goal.
func (g grid) cost(c cell) int {
	if g.untested == 0 || g.walked[c] {
		return 1
	}
	return 1 + g.untested
}

// hazards are the cells that hurt or stop a mouse this turn. D14: a ball
// hits any mouse whose path crosses its sweep, seen or projected, so the
// sweep is banned. D13: an armed hatch or teleport we know of is banned. A
// spawn cell stops any mouse that has left its spawn.
func hazards(w *model.World) map[cell]bool {
	h := map[cell]bool{}
	for _, b := range w.Balls {
		for _, c := range w.BallDanger(b) {
			h[c] = true
		}
	}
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

// spawns remembers, for one round, the spawn cells the server stopped our
// mice at and the paths we sent last turn.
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
		if r.Reason == "spawn" && r.Steps < len(p) {
			spawns.cells[p[r.Steps]] = true
		}
	}
	return spawns.cells
}

// open reports whether a mouse may try to step on c: anything not known to
// be a wall or a hazard. The server cuts a path short at a wall it did not
// show us.
func open(g grid, c cell) bool {
	return c[0] >= 0 && c[1] >= 0 && g.terrain[c] != model.Wall && !g.hazard[c]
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

// newField prices the way to every cell within reach of goal, the map
// centre (R, R), searching out from that zone.
func newField(g grid, goal cell, reach int) field {
	f := field{size: 2*goal[0] + 1}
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
	for i := range f.dist {
		f.dist[i] = -1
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
				nd := d + g.cost(n)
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
// stopped by it stops the mice behind it too.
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
			if j < 0 || f.dist[j] < 0 || f.dist[j] >= d {
				continue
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
