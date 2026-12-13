package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

// TestEnemyTeleportsOnRecordings replays every recording in $RECORDINGS
// and counts the teleports inferred from enemy walked paths: distinct
// cells per round, those our own throws had already found, and those our
// throws confirm later in the round. No inferred cell may be a wall or a
// known hatch.
func TestEnemyTeleportsOnRecordings(t *testing.T) {
	dir := os.Getenv("RECORDINGS")
	if dir == "" {
		t.Skip("RECORDINGS is not set")
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	type site struct {
		round string
		cell  Cell
	}
	inferred, known := map[site]bool{}, map[site]bool{}
	rounds := map[string]bool{}
	confirmed := 0
	endRound := func(w *World) {
		for c, trap := range w.Traps {
			s := site{w.State.RoundId, c}
			if inferred[s] && !known[s] && !trap.enemy {
				confirmed++
			}
		}
	}
	w := NewWorld()
	for _, file := range files { // the timestamp sorts a round's files
		if strings.HasSuffix(file, ".logs.jsonl") {
			continue
		}
		_, frames, err := contracts.ReadRecording(file)
		if err != nil {
			t.Logf("%s: %v (kept the frames before)", file, err)
		}
		for _, f := range frames {
			before := *w
			if err := w.UpdateRecorded(f); err != nil {
				t.Fatal(file, err)
			}
			if w.State.RoundId != before.State.RoundId {
				endRound(&before)
			}
			for _, e := range w.State.Enemy {
				c, ok := thrownFrom(e)
				s := site{w.State.RoundId, c}
				if !ok || inferred[s] {
					continue
				}
				inferred[s] = true
				rounds[s.round] = true
				was := before.Traps[c]
				if was.Type == "teleport" && !was.enemy {
					known[s] = true
				}
				if was.Type == "hatch" || w.Terrain[c] == Wall {
					t.Errorf("%s turn %d: inferred teleport %v on %v %v",
						s.round, w.State.TurnNo, c, was.Type, w.Terrain[c])
				}
				t.Logf("%s turn %d: %v threw an enemy to %v", s.round,
					w.State.TurnNo, c, e.Position)
			}
		}
	}
	endRound(w)
	t.Logf("%d teleports inferred in %d rounds: %d known before, "+
		"%d confirmed later by our throws", len(inferred), len(rounds),
		len(known), confirmed)
}
