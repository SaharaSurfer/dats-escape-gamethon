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

type cell [3]int

func (c cell) add(d cell) cell {
	return cell{c[0] + d[0], c[1] + d[1], c[2] + d[2]}
}

func dist(a, b cell) int {
	return abs(a[0]-b[0]) + abs(a[1]-b[1]) + abs(a[2]-b[2])
}

func abs(x int) int { return max(x, -x) }

func toCell(p []int) cell { return cell{p[0], p[1], p[2]} }

var dirs = []cell{
	{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1},
}

// Plan returns the moves for the current turn. It does no network I/O and
// returns its best plan once budget has passed.
//
// Tracer bullet: each snake steps greedily toward the best points per
// distance among visible mandarins, never into a fence, a snake, the map
// edge or a cell an enemy head can reach this turn.
func Plan(
	w *model.World,
	p Preset,
	budget time.Duration,
) (game.Moves, Debug) {
	s := w.State
	if len(s.MapSize) < 3 {
		return game.Moves{}, Debug{Note: "no map"}
	}
	size := toCell(s.MapSize)
	blocked := map[cell]bool{}
	for _, f := range s.Fences {
		blocked[toCell(f)] = true
	}
	for _, sn := range s.Snakes {
		for _, g := range sn.Geometry {
			blocked[toCell(g)] = true
		}
	}
	danger := map[cell]bool{}
	for _, e := range s.Enemies {
		for _, g := range e.Geometry {
			blocked[toCell(g)] = true
		}
		if e.Status == game.ViewEnemyStatusAlive && len(e.Geometry) > 0 {
			h := toCell(e.Geometry[0])
			for _, d := range dirs {
				danger[h.add(d)] = true
			}
		}
	}
	// OQ1: suspicious mandarins show 0 points and average 0; skip them.
	var food []game.ViewFood
	for _, f := range s.Food {
		if f.Points > 0 && len(f.C) == 3 {
			food = append(food, f)
		}
	}
	free := func(c cell) bool {
		for i := range 3 {
			if c[i] < 0 || c[i] >= size[i] {
				return false
			}
		}
		return !blocked[c]
	}

	var moves game.Moves
	var notes []string
	for _, sn := range s.Snakes {
		if sn.Status != game.ViewSnakeStatusAlive || len(sn.Geometry) == 0 {
			continue
		}
		head := toCell(sn.Geometry[0])
		best, bestScore, why := cell{}, math.Inf(-1), "trapped"
		for _, d := range dirs {
			next := head.add(d)
			if !free(next) {
				continue
			}
			score, target := 0.0, "none"
			for _, f := range food {
				v := float64(f.Points) / float64(dist(next, toCell(f.C))+1)
				if v > score {
					score, target = v, fmt.Sprint(f.C, f.Points)
				}
			}
			exits := 0
			for _, e := range dirs {
				if n := next.add(e); n != head && free(n) {
					exits++
				}
			}
			if exits == 0 {
				score -= 1e6
			}
			if danger[next] {
				score -= 1e3
			}
			if score > bestScore {
				best, bestScore, why = d, score, target
			}
		}
		if why == "trapped" {
			notes = append(notes, sn.Id[:8]+": trapped")
			continue
		}
		// Later snakes must not step into this one's next cell.
		blocked[head.add(best)] = true
		moves.Snakes = append(moves.Snakes, game.CommandSnake{
			Id: sn.Id, Direction: best[:],
		})
		notes = append(notes, fmt.Sprintf("%s: %v -> %s score %.2f",
			sn.Id[:8], best, why, bestScore))
	}
	return moves, Debug{Note: strings.Join(notes, "\n")}
}
