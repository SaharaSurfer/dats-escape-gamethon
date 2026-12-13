package model

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

// TestLanesOnRecordings replays every recording in $RECORDINGS. No lane
// cell may leave the layer before its round ends. For each ball with a
// known schedule it compares where the model says the ball ends next turn
// with the next frame: a ball there with the predicted facing, the cell in
// view and empty, or out of view.
func TestLanesOnRecordings(t *testing.T) {
	dir := os.Getenv("RECORDINGS")
	if dir == "" {
		t.Skip("RECORDINGS is not set")
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var lanes, scheduled, hit, wrongFacing, empty, unseen, outside int
	w := NewWorld()
	for _, file := range files {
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
				lanes += len(before.lanes)
			}
			if w.State.RoundId != before.State.RoundId ||
				w.State.TurnNo != before.State.TurnNo+1 {
				continue
			}
			line, _ := w.ballLines()
			was, _ := before.ballLines()
			for c := range was {
				if !line[c] {
					t.Errorf("%s turn %d: lane cell %v dropped",
						w.State.RoundId, w.State.TurnNo, c)
				}
			}
			visible := map[Cell]bool{}
			for _, p := range w.State.Cells {
				visible[Cell(p)] = true
			}
			sweeps := before.NextSweeps()
			for _, b := range before.Balls {
				if len(b.cycle.options) != 1 {
					continue
				}
				scheduled++
				pos, sign := b.cycle.options[0].at(
					sighting(b.LastSeen, b.SeenTurn), w.State.TurnNo)
				axis := laneAxis(b.LastSeen.Facing)
				end := Cell(b.LastSeen.Position)
				end[axis] = pos
				if !slices.ContainsFunc(sweeps, func(s [4]int) bool {
					return end[0] >= s[0] && end[0] <= s[2] &&
						end[1] >= s[1] && end[1] <= s[3]
				}) {
					outside++
				}
				found := false
				for _, now := range w.State.Traps {
					if now.Type != "ball" || len(now.Position) != 2 ||
						Cell(now.Position) != end {
						continue
					}
					found = true
					if laneAxis(now.Facing) == axis && forward(now.Facing) == sign {
						hit++
					} else {
						wrongFacing++
					}
				}
				switch {
				case found:
				case visible[end]:
					empty++
					t.Logf("%s turn %d: no ball at predicted %v",
						w.State.RoundId, w.State.TurnNo, end)
				default:
					unseen++
				}
			}
		}
	}
	lanes += len(w.lanes)
	t.Logf("%d lanes kept; %d scheduled ball-turns: %d at the predicted "+
		"cell and facing, %d at the cell facing otherwise, %d predicted "+
		"cell in view and empty, %d out of view; %d ends outside the sweep",
		lanes, scheduled, hit, wrongFacing, empty, unseen, outside)
	if outside > 0 {
		t.Error("a predicted end lies outside its sweep")
	}
}
