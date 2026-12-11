package planner

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func plan(t *testing.T, state string) map[string][][]int {
	t.Helper()
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(state)); err != nil {
		t.Fatal(err)
	}
	moves, _ := Plan(w, nil, 100*time.Millisecond)
	paths := map[string][][]int{}
	for _, m := range moves.Mice {
		paths[m.Id] = m.Path
	}
	return paths
}

func TestWalksToNearestCoinAroundWall(t *testing.T) {
	// The coin is two cells right, with a wall between.
	got := plan(t, `{"roundId":"r1","turnNo":3,
		"mice":[{"id":"a","position":[10,10],"hp":100,"speed":5}],
		"walls":[[11,10]],
		"coins":[[12,10,1]]}`)
	path := got["a"]
	if len(path) != 4 || path[3][0] != 12 || path[3][1] != 10 {
		t.Fatalf("path %v, want 4 steps around the wall to [12,10]", path)
	}
}

func TestFullPocketHeadsForExit(t *testing.T) {
	// Spawned on the rim at (R, 0) with R = 100: the exit is (100, 100).
	got := plan(t, `{"roundId":"r2","turnNo":1,
		"mice":[{"id":"a","position":[100,0],"hp":100,"speed":5,
			"pocket":{"coins":5}}],
		"coins":[[101,0,1]]}`)
	path := got["a"]
	if len(path) != 5 || path[4][0] != 100 || path[4][1] != 5 {
		t.Fatalf("path %v, want 5 steps toward [100,100]", path)
	}
}

func TestExitGuess(t *testing.T) {
	for _, tc := range []struct{ spawn, want cell }{
		{cell{100, 0}, cell{100, 100}},
		{cell{0, 100}, cell{100, 100}},
		{cell{171, 29}, cell{100, 100}}, // rim at 45 degrees
	} {
		if got := exitGuess(tc.spawn); got != tc.want {
			t.Errorf("exitGuess(%v) = %v, want %v", tc.spawn, got, tc.want)
		}
	}
}

func TestMiceOnOnePathEndApart(t *testing.T) {
	// Both mice route up the same corridor; equal paths to one end cell
	// would cost both every step.
	got := plan(t, `{"roundId":"r3","turnNo":1,
		"mice":[{"id":"a","position":[100,1],"hp":100,"speed":5},
			{"id":"b","position":[100,1],"hp":100,"speed":5}],
		"walls":[[99,0],[101,0],[99,1],[101,1]]}`)
	a, b := got["a"], got["b"]
	if len(a) == 0 || len(b) == 0 {
		t.Fatalf("paths %v and %v, want both to move", a, b)
	}
	if a[len(a)-1][0] == b[len(b)-1][0] && a[len(a)-1][1] == b[len(b)-1][1] {
		t.Fatalf("paths %v and %v end on one cell", a, b)
	}
}

func TestAvoidsBallSweep(t *testing.T) {
	// A ball at (10,8) rolls right across row 8; the coin lies beyond it.
	got := plan(t, `{"roundId":"r4","turnNo":1,
		"mice":[{"id":"a","position":[12,10],"hp":100,"speed":5}],
		"traps":[{"type":"ball","active":true,"position":[10,8],
			"facing":"right"}],
		"coins":[[12,6,1]]}`)
	for _, c := range got["a"] {
		if c[1] == 8 && c[0] >= 10 && c[0] <= 14 {
			t.Fatalf("path %v crosses the ball's sweep", got["a"])
		}
	}
	if len(got["a"]) == 0 {
		t.Fatal("mouse waits instead of walking around the sweep")
	}
}
