package planner

import (
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// seenCorridor lays seen floor from a to b, one straight line, between
// seen walls.
func seenCorridor(t map[cell]model.Terrain, a, b cell) {
	dx, dy := sign(b[0]-a[0]), sign(b[1]-a[1])
	for c := a; ; c = (cell{c[0] + dx, c[1] + dy}) {
		t[c] = model.Floor
		for _, side := range [2]cell{{c[0] + dy, c[1] + dx}, {c[0] - dy, c[1] - dx}} {
			if t[side] == model.Unknown {
				t[side] = model.Wall
			}
		}
		if c == b {
			return
		}
	}
}

func sign(x int) int { return min(max(x, -1), 1) }

func fanMouse(id string, at cell) game.DtoMouse {
	return game.DtoMouse{Id: id, Position: at[:], Hp: maxHP, Speed: baseSpeed}
}

func fanGrids(terrain map[cell]model.Terrain) (grid, field, grid) {
	g := grid{terrain: terrain}
	known := g
	known.seenOnly = true
	return g, newField(g, exit, game.ExitRadius), known
}

func TestFanOutSplitsAtAFork(t *testing.T) {
	// A corridor from the east meets a fork at [500,450]: one branch
	// runs north to unseen ground beyond [500,444], one south beyond
	// [500,456]; the corridor ends in walls. Each way on is as long.
	exit = cell{450, 450}
	terrain := map[cell]model.Terrain{}
	seenCorridor(terrain, cell{506, 450}, cell{501, 450})
	seenCorridor(terrain, cell{500, 444}, cell{500, 456})
	terrain[cell{499, 450}], terrain[cell{507, 450}] = model.Wall, model.Wall
	g, f, known := fanGrids(terrain)
	startAims("split")
	live := []game.DtoMouse{fanMouse("a", cell{502, 450}),
		fanMouse("b", cell{503, 450})}
	sq, _ := fanOut(Preset{"fan": 20}, 1, "split", live, g, f, known)
	if len(sq.head) != 2 {
		t.Fatalf("want two scouts, got %v", sq.head)
	}
	a, ok := keeping("b", "frontier", 1)
	if !ok || a.at != (cell{500, 457}) {
		t.Fatalf("want b to take the south branch [500,457], got %v", a)
	}
	// With one frontier only, the squad stays one group.
	terrain[cell{500, 457}] = model.Wall
	g, f, known = fanGrids(terrain)
	startAims("one way")
	sq, _ = fanOut(Preset{"fan": 20}, 1, "one way", live, g, f, known)
	if len(sq.head) != 1 {
		t.Fatalf("one way on: want one scout, got %v", sq.head)
	}
}

func TestFanOutRetreatsToTheDeeperScout(t *testing.T) {
	// A corridor of seen floor from [500,450] to [600,450], unseen at
	// both ends. Scout b at its west end is 90 nearer the exit than
	// scout a at its east end.
	exit = cell{450, 450}
	terrain := map[cell]model.Terrain{}
	seenCorridor(terrain, cell{500, 450}, cell{600, 450})
	g, f, known := fanGrids(terrain)
	live := []game.DtoMouse{fanMouse("a", cell{595, 450}),
		fanMouse("b", cell{505, 450})}
	two := func(round string) {
		startAims(round)
		fanning.round, fanning.next = round, 2
		fanning.group = map[string]int{"a": 0, "b": 1}
		fanning.head = map[int]string{0: "a", 1: "b"}
		fanning.going = map[string]bool{}
	}
	two("wide")
	sq, _ := fanOut(Preset{"fan": 100}, 1, "wide", live, g, f, known)
	if len(sq.head) != 2 {
		t.Fatalf("margin 100: want both scouts kept, got %v", sq.head)
	}
	two("narrow")
	sq, order := fanOut(Preset{"fan": 20}, 1, "narrow", live, g, f, known)
	if len(sq.head) != 1 || sq.head[1] != "b" || !sq.going["a"] ||
		order[0].Id != "b" {
		t.Fatalf("margin 20: want a to join b, got heads %v going %v",
			sq.head, sq.going)
	}
	if lead, to := sq.lead("a", game.Moves{}); lead || to != (cell{505, 450}) {
		t.Fatalf("want a to walk to b at [505,450], got %v %v", lead, to)
	}
	// It keeps going, and does not split off again, until it is near b.
	live[0] = fanMouse("a", cell{520, 450})
	sq, _ = fanOut(Preset{"fan": 20}, 2, "narrow", live, g, f, known)
	if len(sq.head) != 1 || !sq.going["a"] {
		t.Fatalf("on its way: want a still going to b, got heads %v going %v",
			sq.head, sq.going)
	}
	live[0] = fanMouse("a", cell{508, 450})
	sq, _ = fanOut(Preset{"fan": 20}, 3, "narrow", live, g, f, known)
	if sq.going["a"] {
		t.Fatalf("near b: want a in b's group, got going %v", sq.going)
	}
}
