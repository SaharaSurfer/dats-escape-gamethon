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

type cell [2]int

func (c cell) String() string { return fmt.Sprintf("[%d,%d]", c[0], c[1]) }

// memory is what the planner remembers within a round.
//
// It moves into model.World once the world remembers earlier states.
type memory struct {
	round string
	walls map[cell]bool
	// spawn is where each mouse was first seen.
	spawn map[string]cell
}

var mem memory

func (m *memory) update(s *game.State) {
	if s.RoundId != m.round {
		*m = memory{
			round: s.RoundId,
			walls: map[cell]bool{},
			spawn: map[string]cell{},
		}
	}
	for _, w := range s.Walls {
		m.walls[cell{w[0], w[1]}] = true
	}
	for _, mo := range s.Mice {
		if _, ok := m.spawn[mo.Id]; !ok && len(mo.Position) == 2 {
			m.spawn[mo.Id] = cell{mo.Position[0], mo.Position[1]}
		}
	}
}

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
// otherwise to the exit.
func Plan(
	w *model.World,
	p Preset,
	budget time.Duration,
) (game.Moves, Debug) {
	s := &w.State
	mem.update(s)
	moves := game.Moves{RoundId: s.RoundId, TurnNo: s.TurnNo}

	coins := map[cell]bool{}
	for _, c := range s.Coins {
		coins[cell{c[0], c[1]}] = true
	}
	var note strings.Builder
	for _, mo := range s.Mice {
		if mo.Hp <= 0 || len(mo.Position) != 2 {
			continue
		}
		from := cell{mo.Position[0], mo.Position[1]}
		capacity := coinCapacity + beltBonus*mo.Equipment.Belt
		var path []cell
		goal := "exit"
		if mo.Pocket.Coins < capacity {
			path = nearest(from, coins, coinSearchNodes)
			goal = "coin"
		}
		if path == nil {
			goal = "exit"
			path = route(from, exitGuess(mem.spawn[mo.Id]), exitSearchNodes)
		}
		if len(path) == 0 {
			fmt.Fprintf(&note, "%s: wait at %s\n", mo.Id, from)
			continue
		}
		end := path[len(path)-1]
		if goal == "coin" {
			delete(coins, end) // one mouse per coin
		}
		speed := mo.Speed
		if speed == 0 {
			speed = baseSpeed
		}
		path = path[:min(len(path), speed)]
		fmt.Fprintf(&note, "%s: %s %s via %s\n", mo.Id, goal, end, path[len(path)-1])
		cmd := game.CommandMouse{Id: mo.Id}
		for _, c := range path {
			cmd.Path = append(cmd.Path, []int{c[0], c[1]})
		}
		moves.Mice = append(moves.Mice, cmd)
	}
	return moves, Debug{Note: note.String()}
}

// open reports whether a mouse may try to step on c: anything not known to
// be a wall. The server cuts a path short at a wall it did not show us.
func open(c cell) bool {
	return c[0] >= 0 && c[1] >= 0 && !mem.walls[c]
}

func neighbours(c cell) [4]cell {
	return [4]cell{
		{c[0] + 1, c[1]}, {c[0] - 1, c[1]},
		{c[0], c[1] + 1}, {c[0], c[1] - 1},
	}
}

// nearest is the shortest path from `from` to the closest goal cell, or nil
// when none is within limit searched cells.
func nearest(from cell, goals map[cell]bool, limit int) []cell {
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
			if _, seen := prev[n]; !seen && open(n) {
				prev[n] = c
				queue = append(queue, n)
			}
		}
	}
	return nil
}

// route is a shortest path from `from` to `to` by A*, or the path to the
// searched cell closest to `to` when the search runs out of limit cells.
func route(from, to cell, limit int) []cell {
	dist := func(c cell) int { return abs(c[0]-to[0]) + abs(c[1]-to[1]) }
	g := map[cell]int{from: 0}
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
			if !open(n) {
				continue
			}
			if old, seen := g[n]; seen && old <= g[c]+1 {
				continue
			}
			g[n] = g[c] + 1
			prev[n] = c
			h.push(item{n, g[n] + dist(n)})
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
