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

func TestRimRadius(t *testing.T) {
	for _, tc := range []struct {
		c    cell
		want int
	}{
		{cell{100, 0}, 100},
		{cell{0, 100}, 100},
		{cell{171, 29}, 100}, // rim at 45 degrees
		{cell{24, 449}, 326}, // test spawn inside the rim of R = 450
	} {
		if got := rimRadius(tc.c); got != tc.want {
			t.Errorf("rimRadius(%v) = %v, want %v", tc.c, got, tc.want)
		}
	}
}
