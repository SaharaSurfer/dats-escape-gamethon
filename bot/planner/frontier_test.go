package planner

import (
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// A corridor runs north from [500,450] to [500,435] between seen walls.
// Its south end has unseen ground to the west, toward the exit at
// [450,450]; its north end has unseen ground farther north.
func corridor() (grid, field) {
	exit = cell{450, 450}
	g := grid{terrain: map[cell]model.Terrain{}}
	for y := 435; y <= 450; y++ {
		g.terrain[cell{500, y}] = model.Floor
		g.terrain[cell{501, y}] = model.Wall
		if y < 450 {
			g.terrain[cell{499, y}] = model.Wall
		}
	}
	g.terrain[cell{500, 451}] = model.Wall
	return g, newField(g, exit, game.ExitRadius)
}

func TestFrontierPathStaysWithTheLocalFrontier(t *testing.T) {
	// From the north end the way on by the south end, 14 steps back, is
	// 1 step shorter.
	// A small margin turns the mouse back; a larger one keeps it going.
	g, f := corridor()
	from := cell{500, 436}
	p, _ := frontierPath(g, f, from, 5, 1, cell{}, false)
	if len(p) == 0 || p[0][1] != 437 {
		t.Fatalf("margin 1: want a step south, got %v", p)
	}
	p, _ = frontierPath(g, f, from, 5, 20, cell{}, false)
	if len(p) < 2 || p[0] != (cell{500, 435}) || p[1] != (cell{500, 434}) {
		t.Fatalf("margin 20: want the unseen cell north, got %v", p)
	}
}

func TestFrontierPathLeavesADeadEnd(t *testing.T) {
	// The north end is walled: no frontier is local, so the mouse walks
	// back to the one it left behind, whatever the margin.
	g, f := corridor()
	g.terrain[cell{500, 434}] = model.Wall
	p, _ := frontierPath(g, f, cell{500, 435}, 5, 1000, cell{}, false)
	if len(p) < 5 || p[4] != (cell{500, 440}) {
		t.Fatalf("want 5 steps south, got %v", p)
	}
}

func TestFrontierPathEndsFacingTheUnseen(t *testing.T) {
	// At the south end the field leads west into the unseen cell: the
	// path steps onto it.
	g, f := corridor()
	p, _ := frontierPath(g, f, cell{500, 448}, 3, 20, cell{}, false)
	want := []cell{{500, 449}, {500, 450}, {499, 450}}
	if len(p) < 3 || p[0] != want[0] || p[1] != want[1] || p[2] != want[2] {
		t.Fatalf("want %v, got %v", want, p)
	}
}

func TestFrontierPathKeepsItsUnseenCell(t *testing.T) {
	// D26: midway along the corridor the south end lies nearer the exit,
	// but the mouse chose the unseen cell north and keeps walking to it.
	g, f := corridor()
	from := cell{500, 441}
	p, _ := frontierPath(g, f, from, 5, 20, cell{}, false)
	if len(p) == 0 || p[0][1] != 442 {
		t.Fatalf("no target: want a step south, got %v", p)
	}
	p, unseen := frontierPath(g, f, from, 5, 20, cell{500, 434}, true)
	if len(p) == 0 || p[0][1] != 440 || unseen != (cell{500, 434}) {
		t.Fatalf("kept north: want a step north to [500,434], got %v to %v",
			p, unseen)
	}
	g.terrain[cell{500, 434}] = model.Wall
	p, _ = frontierPath(g, f, from, 5, 20, cell{500, 434}, true)
	if len(p) == 0 || p[0][1] != 442 {
		t.Fatalf("seen a wall: want a step south, got %v", p)
	}
}

func TestFrontierPathWaitsOutASweepToItsUnseenCell(t *testing.T) {
	// D26: a ball sweeps the corridor at [500,438] this turn, between the
	// mouse and the unseen cell north it chose. It walks up to the sweep
	// and keeps the cell, rather than turning south.
	g, f := corridor()
	g.hazard = map[cell]bool{{500, 438}: true}
	p, unseen := frontierPath(g, f, cell{500, 441}, 5, 20, cell{500, 434}, true)
	if unseen != (cell{500, 434}) || len(p) != 2 || p[1] != (cell{500, 439}) {
		t.Fatalf("want 2 steps north to [500,439] keeping [500,434], got %v to %v",
			p, unseen)
	}
}
