package model

import (
	"maps"
	"math/rand/v2"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

func unit(v []int) bool {
	if len(v) != 3 {
		return false
	}
	axes := 0
	for _, n := range v {
		switch n {
		case -1, 1:
			axes++
		case 0:
		default:
			return false
		}
	}
	return axes == 1
}

func advance(s game.ViewSnake, moves game.Moves, food map[Cell]game.ViewFood,
) game.ViewSnake {
	if !hasHead(s) {
		return s
	}
	head := Cell(s.Geometry[0])
	dir := s.Direction
	if !unit(dir) {
		dir = s.OldDirection
	}
	for _, m := range moves.Snakes {
		if m.Id != s.Id || !unit(m.Direction) {
			continue
		}
		v := m.Direction
		dest := Cell{head[0] + v[0], head[1] + v[1], head[2] + v[2]}
		if len(s.Geometry) > 1 && slices.Equal(dest[:], s.Geometry[1]) {
			continue
		}
		dir = v
	}
	if !unit(dir) {
		return s
	}
	for i := range head {
		head[i] += dir[i]
	}
	body := s.Geometry
	if _, eats := food[head]; !eats {
		body = body[:len(body)-1]
	}
	s.Geometry = append([][]int{head[:]}, body...)
	s.OldDirection, s.Direction = dir, dir
	return s
}

// Step predicts own movement, growth and collisions with known terrain and
// friendly snakes. Enemy commands, respawns and score are not predicted.
func Step(w *World, moves game.Moves, _ *rand.Rand) *World {
	next := *w
	next.State.Turn++
	next.State.Snakes = slices.Clone(w.State.Snakes)
	occupied := map[Cell]int{}
	for i, s := range w.State.Snakes {
		s = advance(s, moves, w.Food)
		next.State.Snakes[i] = s
		if hasHead(s) {
			for _, p := range s.Geometry {
				if len(p) == 3 {
					occupied[Cell(p)]++
				}
			}
		}
	}
	ate, broken := map[Cell]bool{}, map[Cell]bool{}
	for i := range next.State.Snakes {
		s := &next.State.Snakes[i]
		if !hasHead(*s) {
			continue
		}
		p := Cell(s.Geometry[0])
		// OQ2: two friendly heads in the same cell both die.
		dead := occupied[p] > 1 || w.Fences[p]
		for axis, size := range w.State.MapSize {
			if axis < len(p) && (p[axis] < 0 || p[axis] >= size) {
				dead = true
			}
		}
		if w.Fences[p] {
			broken[p] = true
		}
		if dead {
			s.Status = game.ViewSnakeStatusDead
			s.Geometry = nil
			s.DeathCount++
			continue
		}
		if _, ok := w.Food[p]; ok {
			ate[p] = true
		}
	}
	if len(ate) > 0 {
		next.Food = maps.Clone(w.Food)
		for p := range ate {
			delete(next.Food, p)
		}
		next.State.Food = slices.DeleteFunc(slices.Clone(w.State.Food),
			func(f game.ViewFood) bool { return at(ate, f.C) })
		sf := &next.State.SpecialFood
		sf.Golden = without(sf.Golden, ate)
		sf.Suspicious = without(sf.Suspicious, ate)
	}
	if len(broken) > 0 {
		next.Fences = maps.Clone(w.Fences)
		for p := range broken {
			delete(next.Fences, p)
		}
		next.State.Fences = without(w.State.Fences, broken)
	}
	return &next
}

func at(cells map[Cell]bool, p []int) bool {
	return len(p) == 3 && cells[Cell(p)]
}

func without(points [][]int, removed map[Cell]bool) [][]int {
	return slices.DeleteFunc(slices.Clone(points),
		func(p []int) bool { return at(removed, p) })
}
