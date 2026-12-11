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
