// Package planner chooses the live bot's moves. The round loop and the
// replay harness call the same Plan.
package planner

import (
	"encoding/json"
	"fmt"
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
)

// Search limits keep one mouse's planning cheap.
const (
	coinSearchNodes = 4000
)

type cell = model.Cell

// str writes a cell as the API does, [x,y].
func str(c cell) string { return fmt.Sprintf("[%d,%d]", c[0], c[1]) }

// rimRadius is the radius R of the smallest map whose rim passes through
// c.
//
// OQ2: assumes the round map fills the square [0, 2R] on both axes, so the
// centre is (R, R). Solving (x-R)^2 + (y-R)^2 = R^2 for the smaller root
// gives R; for a cell on the map it is at most the true R, and exact on the
// rim.
func rimRadius(c cell) int {
	x, y := float64(c[0]), float64(c[1])
	return int(math.Round(x + y - math.Sqrt(2*x*y)))
}

// bound is the largest rimRadius seen in a round. A spawn deep in a corner
// pins R where one on an axis does not, so it carries over respawns.
var bound struct {
	round string
	r     int
}

// exitGuess is the map centre (R, R), R being the largest rimRadius over
// every cell and mouse on the map seen this round.
func exitGuess(w *model.World) cell {
	if bound.round != w.State.RoundId {
		bound.round, bound.r = w.State.RoundId, 0
	}
	for c, t := range w.Terrain {
		if t == model.Floor {
			bound.r = max(bound.r, rimRadius(c))
		}
	}
	for _, mo := range w.State.Mice {
		if len(mo.Position) == 2 {
			bound.r = max(bound.r, rimRadius(cell(mo.Position)))
		}
	}
	return cell{bound.r, bound.r}
}

// Plan returns the moves for the current turn. It does no network I/O and
// returns its best plan once budget has passed.
//
// Tracer bullet: each mouse with room walks to the nearest visible coin,
// otherwise to the exit. D1: coins are the score. D12: walking off at once
// leaves the spawn.
func Plan(
	w *model.World,
	p Preset,
	budget time.Duration,
) (game.Moves, Debug) {
	s := &w.State
	moves := game.Moves{RoundId: s.RoundId, TurnNo: s.TurnNo}

	g := grid{w.Terrain, hazards(w)}
	exit := exitGuess(w)
	var exitField *field
	coins := map[cell]bool{}
	for _, c := range s.Coins {
		coins[cell{c[0], c[1]}] = true
	}
	ends := map[cell]bool{} // end cells already claimed this turn
	var note strings.Builder
	for _, mo := range s.Mice {
		if mo.Hp <= 0 || len(mo.Position) != 2 {
			continue
		}
		from := cell{mo.Position[0], mo.Position[1]}
		capacity := coinCapacity + beltBonus*mo.Equipment.Belt // D2
		speed := mo.Speed
		if speed == 0 {
			speed = baseSpeed
		}
		var path []cell
		goal := "coin"
		var end cell
		if mo.Pocket.Coins < capacity {
			path = nearest(g, from, coins, coinSearchNodes)
		}
		if path != nil {
			end = path[len(path)-1]
			delete(coins, end) // D3: one mouse per coin
		} else {
			goal, end = "exit", exit
			if exitField == nil {
				f := newField(g, exit)
				exitField = &f
			}
			path = exitField.descend(from, speed)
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
		fmt.Fprintf(&note, "%s: %s %s via %s\n",
			mo.Id, goal, str(end), str(path[len(path)-1]))
		cmd := game.CommandMouse{Id: mo.Id}
		for _, c := range path {
			cmd.Path = append(cmd.Path, []int{c[0], c[1]})
		}
		moves.Mice = append(moves.Mice, cmd)
	}
	spawns.sent = map[string][]cell{}
	for _, m := range moves.Mice {
		for _, c := range m.Path {
			spawns.sent[m.Id] = append(spawns.sent[m.Id], cell{c[0], c[1]})
		}
	}
	return moves, Debug{Note: note.String()}
}

// grid is what the searches step over: the known terrain and the cells a
// mouse must not enter this turn.
type grid struct {
	terrain map[cell]model.Terrain
	hazard  map[cell]bool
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

// nearest is the shortest path from `from` to the closest goal cell, or nil
// when none is within limit searched cells.
func nearest(
	g grid,
	from cell,
	goals map[cell]bool,
	limit int,
) []cell {
	if len(goals) == 0 {
		return nil
	}
	prev := map[cell]cell{from: from}
	queue := []cell{from}
	for len(queue) > 0 && len(prev) < limit {
		c := queue[0]
		queue = queue[1:]
		if goals[c] && c != from {
			return unwind(prev, from, c)
		}
		for _, n := range neighbours(c) {
			if _, seen := prev[n]; !seen && open(g, n) {
				prev[n] = c
				queue = append(queue, n)
			}
		}
	}
	return nil
}

// field is the walking distance to one goal from each cell of the square
// [0, 2R] that holds the round map (OQ2), taking unseen cells as open.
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

// newField runs one breadth-first search out from goal, the map centre
// (R, R).
func newField(g grid, goal cell) field {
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
	i := f.at(goal)
	if i < 0 {
		return f
	}
	f.dist[i] = 0
	queue := []cell{goal}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		d := f.dist[f.at(c)] + 1
		for _, n := range neighbours(c) {
			if j := f.at(n); j >= 0 && !blocked[j] && f.dist[j] < 0 {
				f.dist[j] = d
				queue = append(queue, n)
			}
		}
	}
	return f
}

// descend is the path downhill from `from` toward the goal, up to steps
// long, or nil when the goal is out of reach.
func (f field) descend(from cell, steps int) []cell {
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
		next := c
		for _, n := range neighbours(c) {
			if j := f.at(n); j >= 0 && f.dist[j] >= 0 && f.dist[j] < d {
				next, d = n, f.dist[j]
			}
		}
		if next == c {
			break
		}
		path = append(path, next)
		c = next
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
