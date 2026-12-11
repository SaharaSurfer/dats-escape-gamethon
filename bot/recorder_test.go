package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func TestRestoreReplaysTheRoundsRecordings(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	// An earlier run saw a wall; another round's file must be ignored, and
	// a line cut short by a crash ends its file.
	write("test-20261211-160000-r1.jsonl",
		`{"header":{"round":"r1"}}
{"turn":{"state":{"roundId":"r1","turnNo":3,"walls":[[5,5]]}}}
{"turn":{"state":{"roundId":"r1",`)
	write("test-20261211-160000-r2.jsonl",
		`{"turn":{"state":{"roundId":"r2","turnNo":3,"walls":[[6,6]]}}}`)
	w := model.NewWorld()
	r := &recorder{dir: dir}
	if err := r.restore("test", "r1", w); err != nil {
		t.Fatal(err)
	}
	if w.State.TurnNo != 3 || w.Terrain[model.Cell{5, 5}] != model.Wall ||
		w.Terrain[model.Cell{6, 6}] == model.Wall {
		t.Fatalf("turn %d terrain %v, want round r1's wall at turn 3",
			w.State.TurnNo, w.Terrain)
	}
}
