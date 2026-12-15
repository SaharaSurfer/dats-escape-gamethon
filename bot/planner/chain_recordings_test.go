package planner

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// RECORDINGS=$PWD/recordings go test ./bot/planner -run TestExitChain
// replays round 18653-84d0ee as the bot that restarted on turn 335 did
// (ticket 28). Its world is rebuilt from the recordings before the
// restart, as recorder.restore does, and it keeps the three throws that
// took 3c3074 in on turns 296-324. Planning from turn 335 on, with the
// recorded states, its leader heads on turn 349 for the entrance
// [385,359] of that chain, not out into the unseen.
func TestExitChainOnRound18653(t *testing.T) {
	dir := os.Getenv("RECORDINGS")
	if dir == "" {
		t.Skip("RECORDINGS is not set")
	}
	files, err := filepath.Glob(filepath.Join(dir, "test-2*-18653-84d0ee.jsonl"))
	if err != nil || len(files) != 3 {
		t.Skipf("round 18653 is not in %s: %v %v", dir, files, err)
	}
	presets, err := LoadPresets("../presets.json")
	if err != nil {
		t.Fatal(err)
	}
	w := model.NewWorld()
	for i, file := range files { // the timestamp sorts them
		_, turns, err := contracts.ReadRecording(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, tu := range turns {
			if err := w.UpdateRecorded(tu); err != nil {
				t.Fatal(err)
			}
			if i < 2 {
				continue // before the restart: no plan
			}
			_, debug := Plan(w, presets[tu.Preset], 100*time.Millisecond)
			if w.State.TurnNo == 349 {
				lead := squadLead.id[0]
				if !strings.Contains(debug.Note,
					lead+": teleport [385,359]") {
					t.Fatalf("turn 349: leader %s, want it heading for "+
						"[385,359]; note %q", lead, debug.Note)
				}
				return
			}
		}
		if i == 1 {
			for entrance, landing := range map[cell]cell{
				{385, 359}: {392, 356}, // turn 296
				{408, 383}: {414, 376}, // turn 306
				{423, 407}: {423, 403}, // turn 324
			} {
				if !slices.Contains(w.Throws[entrance], landing) {
					t.Fatalf("restart on turn %d: throws %v, want %v to %v",
						w.State.TurnNo+1, w.Throws, entrance, landing)
				}
			}
		}
	}
	t.Fatal("no turn 349")
}
