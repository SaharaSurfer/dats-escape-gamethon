package planner

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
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
	p, _, _ := frontierPath(g, f, from, 5, 1, cell{}, false, 1, nil)
	if len(p) == 0 || p[0][1] != 437 {
		t.Fatalf("margin 1: want a step south, got %v", p)
	}
	p, _, _ = frontierPath(g, f, from, 5, 20, cell{}, false, 1, nil)
	if len(p) < 2 || p[0] != (cell{500, 435}) || p[1] != (cell{500, 434}) {
		t.Fatalf("margin 20: want the unseen cell north, got %v", p)
	}
}

func TestFrontierPathLeavesADeadEnd(t *testing.T) {
	// The north end is walled: no frontier is local, so the mouse walks
	// back to the one it left behind, whatever the margin.
	g, f := corridor()
	g.terrain[cell{500, 434}] = model.Wall
	p, _, _ := frontierPath(g, f, cell{500, 435}, 5, 1000, cell{}, false, 1, nil)
	if len(p) < 5 || p[4] != (cell{500, 440}) {
		t.Fatalf("want 5 steps south, got %v", p)
	}
}

func TestFrontierPathLeavesAClosedHole(t *testing.T) {
	// The north end is walled, and beside the corridor near it lies one
	// unseen cell, [499,437], walled on its other three sides. Whatever
	// it holds leads nowhere new, so the mouse walks back south rather
	// than step into it: in round 18540-3271a9, turns 293-337, the leader
	// went back into the sealed pocket by the inner ring for such holes.
	g, _ := corridor()
	g.terrain[cell{500, 434}] = model.Wall
	delete(g.terrain, cell{499, 437})
	for _, c := range []cell{{498, 437}, {499, 436}, {499, 438}} {
		g.terrain[c] = model.Wall
	}
	f := newField(g, exit, game.ExitRadius)
	p, _, _ := frontierPath(g, f, cell{500, 436}, 5, 20, cell{}, false, 1, nil)
	if len(p) < 5 || p[4] != (cell{500, 441}) {
		t.Fatalf("want 5 steps south, got %v", p)
	}
	// D26: nor does it keep walking to the hole once it chose it.
	p, unseen, _ := frontierPath(g, f, cell{500, 436}, 5, 20, cell{499, 437},
		true, 1, nil)
	if len(p) < 5 || p[4] != (cell{500, 441}) || unseen == (cell{499, 437}) {
		t.Fatalf("kept the hole: want 5 steps south, got %v to %v", p, unseen)
	}
	// Opened to unseen ground beyond, the cell is a frontier again.
	delete(g.terrain, cell{498, 437})
	f = newField(g, exit, game.ExitRadius)
	p, _, _ = frontierPath(g, f, cell{500, 436}, 5, 20, cell{}, false, 1, nil)
	if len(p) < 2 || p[1] != (cell{499, 437}) {
		t.Fatalf("open: want the unseen cell west, got %v", p)
	}
}

func TestFrontierPathLooksAtAProbableWallTheWayLeadsThrough(t *testing.T) {
	// Seen walls box in the corridor and the exit. The only way to the
	// exit the field knows leads west through [499,442], an unseen cell
	// the predicted map takes for a wall; the unseen lane north of the
	// corridor leads out of the box, so its way to the exit comes back the
	// same way.
	// The mouse goes to look at [499,442] rather than walk north, so the
	// field stops leading through it unseen: in round 18540-3271a9, turns
	// 229-360, every frontier in the pocket by the inner ring looked near
	// the exit through [251,535], behind a seen wall.
	g := boxedLane()
	g.guess = guessing(901, map[cell]float64{{499, 442}: 0.1})
	f := newField(g, exit, game.ExitRadius)
	// It stops on the floor beside the cell, which shows it: in round
	// 18543-02caaf, turn 385, the leader was ordered on into such a cell,
	// a wall. Beside it and still not seeing it, the mouse tries the step.
	p, unseen, _ := frontierPath(g, f, cell{500, 438}, 5, 20, cell{}, false,
		1, nil)
	if unseen != (cell{499, 442}) || len(p) != 4 || p[3] != (cell{500, 442}) {
		t.Fatalf("want 4 steps south to [500,442], got %v to %v", p, unseen)
	}
	p, unseen, _ = frontierPath(g, f, cell{500, 442}, 5, 20, cell{}, false, 1, nil)
	if unseen != (cell{499, 442}) || len(p) == 0 || p[0] != (cell{499, 442}) {
		t.Fatalf("want a step onto [499,442], got %v to %v", p, unseen)
	}
}

func TestFrontierPathLooksBelowThePresetCut(t *testing.T) {
	// The way west leads through [499,442], floor 6 times in 10. Below a
	// cut of 0.75 the mouse stops beside it to look; of the unseen cells
	// our paths first stepped into in rounds 18657-18680, those of
	// levels 8-11 were floor only 41-65% of the time.
	g := boxedLane()
	g.guess = guessing(901, map[cell]float64{{499, 442}: 0.6})
	f := newField(g, exit, game.ExitRadius)
	from := cell{500, 438}
	p, _, _ := frontierPath(g, f, from, 5, 20, cell{}, false, 1, nil)
	if len(p) < 5 || p[4] != (cell{499, 442}) {
		t.Fatalf("cut 0.5: want 5 steps on into [499,442], got %v", p)
	}
	g.guess.cut = 0.75
	p, _, _ = frontierPath(g, f, from, 5, 20, cell{}, false, 1, nil)
	if len(p) != 4 || p[3] != (cell{500, 442}) {
		t.Fatalf("cut 0.75: want 4 steps to [500,442], got %v", p)
	}
}

// boxedLane boxes a corridor from [500,435] to [500,450] and the exit in
// seen walls. The only way to the exit leads west from [500,442] through
// the unseen lane on row 442; an unseen lane north of the corridor leads
// out of the box.
func boxedLane() grid {
	exit = cell{450, 450}
	g := grid{terrain: map[cell]model.Terrain{}}
	for x := 440; x <= 510; x++ {
		for y := 420; y <= 460; y++ {
			g.terrain[cell{x, y}] = model.Wall
		}
	}
	for y := 435; y <= 450; y++ {
		g.terrain[cell{500, y}] = model.Floor
	}
	for y := 420; y <= 434; y++ {
		delete(g.terrain, cell{500, y}) // the lane north, out of the box
	}
	for x := 448; x <= 499; x++ {
		delete(g.terrain, cell{x, 442}) // the lane west, to the exit
	}
	for x := 448; x <= 452; x++ {
		for y := 442; y <= 452; y++ {
			delete(g.terrain, cell{x, y})
		}
	}
	return g
}

func TestFrontierPathEndsFacingTheUnseen(t *testing.T) {
	// At the south end the field leads west into the unseen cell: the
	// path steps onto it.
	g, f := corridor()
	p, _, _ := frontierPath(g, f, cell{500, 448}, 3, 20, cell{}, false, 1, nil)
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
	p, _, _ := frontierPath(g, f, from, 5, 20, cell{}, false, 1, nil)
	if len(p) == 0 || p[0][1] != 442 {
		t.Fatalf("no target: want a step south, got %v", p)
	}
	p, unseen, _ := frontierPath(g, f, from, 5, 20, cell{500, 434}, true, 1, nil)
	if len(p) == 0 || p[0][1] != 440 || unseen != (cell{500, 434}) {
		t.Fatalf("kept north: want a step north to [500,434], got %v to %v",
			p, unseen)
	}
	g.terrain[cell{500, 434}] = model.Wall
	p, _, _ = frontierPath(g, f, from, 5, 20, cell{500, 434}, true, 1, nil)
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
	p, unseen, _ := frontierPath(g, f, cell{500, 441}, 5, 20, cell{500, 434},
		true, 1, nil)
	if unseen != (cell{500, 434}) || len(p) != 2 || p[1] != (cell{500, 439}) {
		t.Fatalf("want 2 steps north to [500,439] keeping [500,434], got %v to %v",
			p, unseen)
	}
}

func TestFrontierPathWalksTheKnownWayToTheDeeperFrontier(t *testing.T) {
	// D30: from the north end the frontier at the south end is 14 steps
	// back over seen floor and 15 unseen steps nearer the exit. Unseen
	// steps counted alike, the margin keeps the mouse at the north end;
	// counted as 3 seen steps each, it walks back the way it knows.
	g, f := corridor()
	from := cell{500, 436}
	p, _, _ := frontierPath(g, f, from, 5, 20, cell{}, false, 1, nil)
	if len(p) == 0 || p[0][1] != 435 {
		t.Fatalf("unseen steps alike: want north, got %v", p)
	}
	p, _, _ = frontierPath(g, f, from, 5, 20, cell{}, false, 3, nil)
	if len(p) == 0 || p[0][1] != 437 {
		t.Fatalf("unseen steps thrice: want south, got %v", p)
	}
}

func TestFrontierPathTurnsFromNoFrontierForASweep(t *testing.T) {
	// D26: a ball sweeps [500,436] this turn, between the mouse and the
	// frontier at the north end, 2 steps off. The sweep has moved on next
	// turn, so the mouse chooses that frontier still and waits a turn,
	// rather than walk 13 steps south to the other one. A hazard that
	// stays put there does close the way.
	g, f := corridor()
	g.hazard = map[cell]bool{{500, 436}: true}
	p, unseen, _ := frontierPath(g, f, cell{500, 437}, 5, 20, cell{}, false,
		1, nil)
	if len(p) != 0 || unseen != (cell{500, 434}) {
		t.Fatalf("sweep: want a wait for [500,434], got %v to %v", p, unseen)
	}
	p, _, _ = frontierPath(g, f, cell{500, 437}, 5, 20, cell{}, false, 1, g.hazard)
	if len(p) == 0 || p[0][1] != 438 {
		t.Fatalf("standing hazard: want a step south, got %v", p)
	}
}

func TestPinchedCellsLieInsideTheSpawnBand(t *testing.T) {
	// D18: an unseen cell between two seen walls is left out of every way
	// inside the spawn band, and priced only by its guess in it.
	exit = cell{411, 411}
	terrain := map[cell]model.Terrain{}
	for _, x := range []int{300, 20} {
		terrain[cell{x, 410}] = model.Wall
		terrain[cell{x, 412}] = model.Wall
	}
	p := pinched(terrain)
	if !p[cell{300, 411}] || p[cell{20, 411}] {
		t.Fatalf("pinched %v, want [300,411] alone", p)
	}
	g := grid{terrain: terrain, pinched: p,
		guess: guessing(823, map[cell]float64{{300, 411}: 0.1, {20, 411}: 0.1})}
	in, out := g.cost(cell{300, 411}, 0), g.cost(cell{20, 411}, 0)
	if in <= never*unit || out != unit+int(g.guess.cost(cell{20, 411})) {
		t.Fatalf("prices %d inside and %d in the band", in, out)
	}
}

func TestFrontierPathTakesATeleportThatThrewUs(t *testing.T) {
	// D31: the north end is walled, and the teleport on [500,438] has
	// thrown a mouse to [460,450], floor 10 cells from the exit. The way
	// by that throw is shorter than the walk to the south end, so the
	// path ends on the entrance, armed as it is; without the throw known
	// the mouse stops before it.
	g, _ := corridor()
	g.terrain[cell{500, 434}] = model.Wall
	g.terrain[cell{460, 450}] = model.Floor
	f := newField(g, exit, game.ExitRadius)
	gate, from := cell{500, 438}, cell{500, 436}
	armed := map[cell]bool{gate: true}
	g.hazard = armed
	p, _, via := frontierPath(g, f, from, 5, 20, cell{}, false, 1, armed)
	if slices.Contains(p, gate) || via != (cell{-1, -1}) {
		t.Fatalf("no throw known: want a stop before it, got %v by %v", p, via)
	}
	g.jumps = map[cell][]landing{gate: {{cell{460, 450}, 20 * unit}}}
	p, _, via = frontierPath(g, f, from, 5, 20, cell{}, false, 1, armed)
	if via != gate || len(p) != 2 || p[1] != gate {
		t.Fatalf("want 2 steps onto %v, got %v by %v", gate, p, via)
	}
	// On the entrance it waits for the throw.
	p, _, via = frontierPath(g, f, gate, 5, 20, cell{}, false, 1, nil)
	if via != gate || len(p) != 0 {
		t.Fatalf("on it: want a wait by %v, got %v by %v", gate, p, via)
	}
}

func TestFrontierPathTakesAnEntranceNeverSeen(t *testing.T) {
	// Ticket 28, after round 18653: the entrance [408,383] threw our mice
	// yet no game state ever showed it as floor. Here the corridor's cell
	// [500,438] is never shown, and the teleport on it throws a, sent
	// there from [500,437], to [460,450]: the way from the north end
	// takes that throw.
	g, _ := corridor()
	g.terrain[cell{500, 434}] = model.Wall
	g.terrain[cell{460, 450}] = model.Floor
	gate := cell{500, 438}
	var cells, walls []string
	for c, k := range g.terrain {
		s := fmt.Sprintf("[%d,%d]", c[0], c[1])
		switch {
		case c == gate:
		case k == model.Floor:
			cells = append(cells, s)
		default:
			walls = append(walls, s)
		}
	}
	w := model.NewWorld()
	update := func(turn int, at, moves string) {
		t.Helper()
		if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"r28",
			"turnNo":%d,"mice":[{"id":"a","position":%s,"hp":100}],
			"cells":[%s],"walls":[%s],"moves":[%s]}`, turn, at,
			strings.Join(cells, ","), strings.Join(walls, ","),
			moves))); err != nil {
			t.Fatal(err)
		}
	}
	update(1, "[500,437]", "")
	w.RecordMoves(game.Moves{RoundId: "r28", TurnNo: 1,
		Mice: []game.CommandMouse{{Id: "a", Path: [][]int{{500, 438}}}}})
	update(2, "[460,450]", `{"mouseId":"a","action":"move","requested":1,
		"steps":1,"reason":"teleport","alive":true,"position":[460,450]}`)
	if w.Terrain[gate] != model.Floor || w.Walked[gate] {
		t.Fatalf("entrance %v: terrain %v, walked %v, want floor not walked",
			gate, w.Terrain[gate], w.Walked[gate])
	}
	g = grid{terrain: w.Terrain, hazard: map[cell]bool{gate: true}}
	g.jumps = priced(grid{terrain: w.Terrain, seenOnly: true}, w.Throws, 20,
		func(cell) bool { return true })
	f := newField(g, exit, game.ExitRadius)
	p, _, via := frontierPath(g, f, cell{500, 436}, 5, 20, cell{}, false, 1,
		g.hazard)
	if via != gate || len(p) != 2 || p[1] != gate {
		t.Fatalf("want 2 steps onto %v, got %v by %v", gate, p, via)
	}
}

// guessing is a guess over a map of side n that every unseen cell is
// floor but those of p, at a bet of 8 steps, with probable walls below
// 1 in 2.
func guessing(n int, p map[cell]float64) *guess {
	q := &guess{size: n, cut: 0.5, p: make([]float32, n*n),
		price: make([]int32, n*n)}
	for i := range q.p {
		q.p[i] = 1
	}
	for c, v := range p {
		q.set(index(n, c), v, 8)
	}
	return q
}
