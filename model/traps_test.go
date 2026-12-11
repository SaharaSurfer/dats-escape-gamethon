package model

import (
	"slices"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

func TestTrapMemory(t *testing.T) {
	w := NewWorld()
	update := func(raw string) {
		t.Helper()
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	update(`{"roundId":"a","turnNo":8,"trapEvents":[
		{"type":"teleport","position":[1,2]},
		{"type":"hatch","position":[2,1]},
		{"type":"ball","position":[1,2]}]}`)
	before := *w
	update(`{"roundId":"a","turnNo":13}`)
	trap := w.Traps[Cell{1, 2}]
	if trap.Type != "teleport" || trap.FiredTurn != 7 ||
		trap.Active(11) || !trap.Active(12) || w.Traps[Cell{2, 1}].Type != "hatch" {
		t.Fatal(w.Traps)
	}
	update(`{"roundId":"a","turnNo":14,"trapEvents":[
		{"type":"teleport","position":[1,2]}]}`)
	if w.Traps[Cell{1, 2}].FiredTurn != 13 || before.Traps[Cell{1, 2}] != trap {
		t.Fatal("snapshot or latest firing lost")
	}
	update(`{"roundId":"b","turnNo":14}`)
	if len(w.Traps) != 0 {
		t.Fatal("traps leaked across rounds")
	}
}

func TestBallSweep(t *testing.T) {
	w := NewWorld()
	if err := w.Update([]byte(`{"roundId":"a","turnNo":2,"walls":[[3,1]],
		"traps":[{"type":"ball","active":true,"position":[1,1],"facing":"right"},
		{"type":"ball","active":false,"position":[8,1],"facing":"left"}]
	}`)); err != nil {
		t.Fatal(err)
	}
	ball := w.State.Traps[0]
	want := []Cell{{1, 1}, {2, 1}, {1, 1}, {0, 1}, {-1, 1}, {-2, 1}, {-3, 1}}
	if got := w.BallPath(ball); !slices.Equal(got, want) {
		t.Fatalf("sweep %v, want %v", got, want)
	}
	next := Step(w, game.Moves{}, nil)
	active, off := next.State.Traps[0], next.State.Traps[1]
	if Cell(active.Position) != want[6] || active.Facing != "left" ||
		Cell(w.State.Traps[0].Position) != want[0] ||
		w.State.Traps[0].Facing != "right" ||
		len(w.BallPath(off)) != 0 || !slices.Equal(off.Position, []int{6, 1}) {
		t.Fatal(next.State.Traps)
	}
	w.Terrain[Cell{0, 1}] = Wall
	if got := w.BallPath(ball); !slices.Equal(got, []Cell{
		{1, 1}, {2, 1}, {1, 1}, {2, 1}, {1, 1}, {2, 1}, {1, 1},
	}) {
		t.Fatal(got)
	}
}

func TestTrapResultsAndUnseenBall(t *testing.T) {
	w := NewWorld()
	update := func(raw string) {
		t.Helper()
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	update(`{"roundId":"r","turnNo":143,"mice":[{"id":"a","position":[2,1]}],
		"cells":[[1,2],[2,2],[3,2]],
		"traps":[{"position":[2,2],"type":"ball","facing":"right","active":true}]}`)
	w.RecordMoves(game.Moves{RoundId: "r", TurnNo: 143, Mice: []game.CommandMouse{
		{Id: "a", Path: [][]int{{2, 2}, {3, 2}, {4, 2}}},
	}})
	update(`{"roundId":"r","turnNo":144,"moves":[
		{"mouseId":"a","reason":"teleport","steps":2,"position":[9,9]},
		{"mouseId":"b","reason":"trap","position":[1,1]},
		{"mouseId":"c","reason":"trap","position":[2,2]}],
		"trapEvents":[{"mouseId":"c","type":"ball","position":[2,2]}]}`)
	if len(w.Traps) != 2 || w.Traps[Cell{3, 2}].Type != "teleport" ||
		w.Traps[Cell{1, 1}].Type != "hatch" {
		t.Fatal(w.Traps)
	}
	tr := w.Balls[0]
	if tr.SeenTurn != 143 || Cell(tr.Current.Position) != (Cell{8, 2}) ||
		!slices.Contains(w.BallDanger(tr), Cell{3, 2}) {
		t.Fatal(tr, w.BallDanger(tr))
	}
	update(`{"roundId":"r","turnNo":146,
		"traps":[{"position":[1,2],"type":"ball","facing":"left","active":true}]}`)
	if len(w.Balls) != 1 || w.Balls[0].SeenTurn != 146 ||
		Cell(tr.LastSeen.Position) != (Cell{2, 2}) {
		t.Fatal(w.Balls)
	}
	update(`{"roundId":"new","turnNo":146}`)
	if len(w.Balls) != 0 || len(w.Traps) != 0 {
		t.Fatal("round memory leaked")
	}
}

func TestUnseenBallLaneCrossesUnknownUntilWallOrReach(t *testing.T) {
	w := NewWorld()
	w.State.TurnNo = 21
	w.Terrain = map[Cell]Terrain{
		{20, 20}: Floor, {23, 20}: Floor, {24, 20}: Wall,
	}
	b := game.DtoVisibleTrap{Type: "ball", Position: []int{20, 20},
		Facing: "left", Active: true}
	track := BallTrack{LastSeen: b, Current: b, SeenTurn: 20}
	danger := w.BallDanger(track)
	// One turn unseen plus the coming turn gives a reach of twelve.
	for x := 8; x <= 23; x++ {
		if !slices.Contains(danger, Cell{x, 20}) {
			t.Fatalf("missed lane cell %d", x)
		}
	}
	if len(danger) != 16 {
		t.Fatal(danger)
	}
	// If neither end could reach unknown floor, only the next sweep matters.
	for x := 8; x < 24; x++ {
		w.Terrain[Cell{x, 20}] = Floor
	}
	if !slices.Equal(w.BallDanger(track), w.BallPath(b)) {
		t.Fatal("widened a predictable sweep")
	}
}
