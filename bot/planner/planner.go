// Package planner chooses the live bot's moves. The round loop and the
// replay harness call the same Plan.
package planner

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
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
	exitSearchNodes = 30000
)

type cell = model.Cell

// str writes a cell as the API does, [x,y].
func str(c cell) string { return fmt.Sprintf("[%d,%d]", c[0], c[1]) }

// exitGuess is the map centre as seen from a spawn cell.
//
// OQ2: assumes the round map fills the square [0, 2R] on both axes, so the
// centre is (R, R) and a spawn on the rim lies R from it. Solving
// (x-R)^2 + (y-R)^2 = R^2 for the smaller root gives R.
func exitGuess(spawn cell) cell {
	x, y := float64(spawn[0]), float64(spawn[1])
	r := int(math.Round(x + y - math.Sqrt(2*x*y)))
	return cell{r, r}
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
		var path []cell
		goal := "exit"
		if mo.Pocket.Coins < capacity {
			path = nearest(g, from, coins, coinSearchNodes)
			goal = "coin"
		}
		if path == nil {
			goal = "exit"
			path = route(g, from, exitGuess(w.FirstSeen[mo.Id]),
				exitSearchNodes)
		}
		if len(path) == 0 {
			fmt.Fprintf(&note, "%s: wait at %s\n", mo.Id, str(from))
			continue
		}
		end := path[len(path)-1]
		if goal == "coin" {
			delete(coins, end) // D3: one mouse per coin
		}
		speed := mo.Speed
		if speed == 0 {
			speed = baseSpeed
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
	return moves, Debug{Note: note.String()}
}

// grid is what the searches step over: the known terrain and the cells a
// mouse must not enter this turn.
type grid struct {
	terrain map[cell]model.Terrain
	hazard  map[cell]bool
}

// hazards are the cells that hurt a mouse this turn. D14: a ball hits any
// mouse whose path crosses its sweep, so the sweep is banned. D13: an armed
// hatch or teleport we know of is banned.
func hazards(w *model.World) map[cell]bool {
	h := map[cell]bool{}
	for _, t := range w.State.Traps {
		if t.Type == "ball" {
			for _, c := range w.BallPath(t) {
				h[c] = true
			}
		} else if t.Active && len(t.Position) == 2 {
			h[cell(t.Position)] = true
		}
	}
	for c, t := range w.Traps {
		if t.Active(w.State.TurnNo) {
			h[c] = true
		}
	}
	return h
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

// route is a shortest path from `from` to `to` by A*, or the path to the
// searched cell closest to `to` when the search runs out of limit cells.
func route(g grid, from, to cell, limit int) []cell {
	dist := func(c cell) int { return abs(c[0]-to[0]) + abs(c[1]-to[1]) }
	cost := map[cell]int{from: 0}
	prev := map[cell]cell{from: from}
	h := &heap{}
	h.push(item{from, dist(from)})
	best := from
	for h.len() > 0 && len(prev) < limit {
		c := h.pop().c
		if dist(c) < dist(best) {
			best = c
		}
		if c == to {
			break
		}
		for _, n := range neighbours(c) {
			if !open(g, n) {
				continue
			}
			if old, seen := cost[n]; seen && old <= cost[c]+1 {
				continue
			}
			cost[n] = cost[c] + 1
			prev[n] = c
			h.push(item{n, cost[n] + dist(n)})
		}
	}
	return unwind(prev, from, best)
}

// unwind is the path from `from` (excluded) to `to` (included).
func unwind(prev map[cell]cell, from, to cell) []cell {
	var path []cell
	for c := to; c != from; c = prev[c] {
		path = append(path, c)
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

type item struct {
	c cell
	f int
}

// heap is a binary min-heap of cells by f.
type heap []item

func (h *heap) len() int { return len(*h) }

func (h *heap) push(x item) {
	*h = append(*h, x)
	a := *h
	for i := len(a) - 1; i > 0; {
		p := (i - 1) / 2
		if a[p].f <= a[i].f {
			break
		}
		a[p], a[i] = a[i], a[p]
		i = p
	}
}

func (h *heap) pop() item {
	a := *h
	top := a[0]
	n := len(a) - 1
	a[0] = a[n]
	a = a[:n]
	for i := 0; ; {
		l, r, m := 2*i+1, 2*i+2, i
		if l < n && a[l].f < a[m].f {
			m = l
		}
		if r < n && a[r].f < a[m].f {
			m = r
		}
		if m == i {
			break
		}
		a[m], a[i] = a[i], a[m]
		i = m
	}
	*h = a
	return top
}
