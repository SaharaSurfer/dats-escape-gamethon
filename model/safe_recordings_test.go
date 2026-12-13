package model

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

// TestSafeRulesOnRecordings replays every recording in $RECORDINGS and
// checks that no hatch fires on a first entry into a cell the layer marked
// safe by the square or lane rule the turn before. A hatch counts when the
// round's team log confirms it: without a ball trap event the model takes
// a ball crush for a hatch, until a ball line through the cell shows it.
func TestSafeRulesOnRecordings(t *testing.T) {
	dir := os.Getenv("RECORDINGS")
	if dir == "" {
		t.Skip("RECORDINGS is not set")
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var entries, hatches [contracts.ClassTrapRing + 1]int
	rounds, unconfirmed := map[string]bool{}, 0
	var logged, roundLogged map[Cell]bool
	// At the end of a round with a team log, held counts the hatches its
	// world holds that the log does not confirm, kept those it confirms.
	held, kept := 0, 0
	endRound := func(w *World) {
		for c, trap := range w.Traps {
			switch {
			case roundLogged == nil || trap.Type != "hatch":
			case roundLogged[c]:
				kept++
			default:
				held++
			}
		}
	}
	w := NewWorld()
	for _, file := range files { // the timestamp sorts a round's files
		if strings.HasSuffix(file, ".logs.jsonl") {
			continue
		}
		h, frames, err := contracts.ReadRecording(file)
		if err != nil {
			t.Logf("%s: %v (kept the frames before)", file, err)
		}
		logged = loggedHatches(t, filepath.Join(dir,
			h.Server+"-"+h.Round+".logs.jsonl"))
		for _, f := range frames {
			before := *w
			classes := w.SafeCells()
			if err := w.UpdateRecorded(f); err != nil {
				t.Fatal(file, err)
			}
			if w.State.RoundId != before.State.RoundId {
				endRound(&before)
			}
			roundLogged = logged
			if w.State.RoundId != before.State.RoundId ||
				w.State.TurnNo != before.State.TurnNo+1 {
				continue
			}
			rounds[w.State.RoundId] = logged != nil
			for c := range w.Walked {
				if !before.Walked[c] {
					entries[classes[c]]++
				}
			}
			for c, trap := range w.Traps {
				if _, known := before.Traps[c]; known || trap.Type != "hatch" {
					continue
				}
				if !logged[c] {
					unconfirmed++
					continue
				}
				k := classes[c]
				entries[k]++
				hatches[k]++
				if k == contracts.ClassNearTrap || k == contracts.ClassNearLane {
					t.Errorf("%s turn %d: hatch %v in class %d",
						w.State.RoundId, before.State.TurnNo, c, k)
				}
			}
		}
	}
	endRound(w)
	n := 0
	for _, ok := range rounds {
		if ok {
			n++
		}
	}
	t.Logf("%d rounds with a team log of %d; %d model hatches unconfirmed",
		n, len(rounds), unconfirmed)
	t.Logf("at the end of rounds with a log: %d hatches unconfirmed, "+
		"%d confirmed", held, kept)
	for k := range entries {
		t.Logf("class %d: %d first entries, %d hatches",
			k, entries[k], hatches[k])
	}
}

var hatchLog = regexp.MustCompile(
	`(?:fell into a hatch|absorbing hatch trap) at \[(\d+) (\d+)\]`)

// loggedHatches reads the hatch cells a team log names, nil without one.
func loggedHatches(t *testing.T, path string) map[Cell]bool {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	out := map[Cell]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var l struct{ Message string }
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		if m := hatchLog.FindStringSubmatch(l.Message); m != nil {
			var c Cell
			_, _ = fmt.Sscan(m[1], &c[0])
			_, _ = fmt.Sscan(m[2], &c[1])
			out[c] = true
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
