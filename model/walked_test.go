package model

import (
	"encoding/json"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

func TestWalkedFromRecording(t *testing.T) {
	w := NewWorld()
	frame := func(state, cmd string) {
		t.Helper()
		err := w.UpdateRecorded(contracts.Turn{
			State: json.RawMessage(state), Moves: json.RawMessage(cmd),
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	frame(`{"roundId":"a","turnNo":8,"enemy":[{"id":"e","position":[8,1]}],
		"mice":[{"id":"a","position":[0,1]}],"cells":[[9,9]]}`,
		`{"roundId":"a","turnNo":8,"mice":[
			{"id":"a","path":[[1,1],[2,1],[3,1]]},
			{"id":"b","path":[[3,2],[4,2],[5,2]]},
			{"id":"c","path":[[3,3],[4,3],[5,3]],"target":"e"}]}`)
	before := *w
	frame(`{"roundId":"a","turnNo":9,"mice":[{"id":"b","position":[9,2]}],
		"moves":[{"action":"move","mouseId":"a","steps":2,"reason":"trap",
		"position":[2,1]},{"action":"move","mouseId":"b","steps":2,
		"reason":"teleport","position":[9,2]},{"action":"dash","mouseId":"c",
		"steps":2,"position":[4,3]}]}`, "")
	for _, p := range []Cell{
		{0, 1}, {8, 1}, {1, 1}, {3, 2}, {9, 2}, {3, 3}, {4, 3},
	} {
		if !w.Walked[p] || w.Terrain[p] != Floor {
			t.Errorf("missing %v", p)
		}
	}
	if before.Terrain[Cell{1, 1}] != Unknown || w.Terrain[Cell{5, 3}] != Unknown {
		t.Fatal("snapshot or unconfirmed step marked as floor")
	}
	if len(w.Walked) != 7 || len(before.Walked) != 2 {
		t.Fatalf("walked %v, snapshot %v", w.Walked, before.Walked)
	}
	frame(`{"roundId":"b","turnNo":1}`, "")
	if len(w.Walked) != 0 {
		t.Fatal(w.Walked)
	}
}

// An enemy's walked path is walked floor. One that ends 2 or more cells
// from the enemy threw it from a teleport at its last cell.
func TestEnemyWalked(t *testing.T) {
	w := NewWorld()
	err := w.Update(json.RawMessage(`{"roundId":"a","turnNo":9,"enemy":[
		{"id":"walk","position":[3,5],"walked":[[1,5],[2,5],[3,5]]},
		{"id":"thrown","position":[15,13],"walked":[[10,10],[11,10]]},
		{"id":"next","position":[21,20],"walked":[[20,20]]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []Cell{
		{1, 5}, {2, 5}, {3, 5}, {10, 10}, {15, 13}, {20, 20}, {21, 20},
	} {
		if !w.Walked[p] || w.Terrain[p] != Floor {
			t.Errorf("missing %v", p)
		}
	}
	if w.Walked[Cell{11, 10}] || len(w.Walked) != 7 {
		t.Errorf("walked %v", w.Walked)
	}
	want := StationaryTrap{Type: "teleport", FiredTurn: 8, enemy: true}
	if w.Traps[Cell{11, 10}] != want || len(w.Traps) != 1 {
		t.Errorf("traps %v", w.Traps)
	}
}
