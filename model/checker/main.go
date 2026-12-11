// Checker reports recording statistics and deterministic movement mismatches.
//
//	go run ./model/checker model/testdata/wall.jsonl
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func main() {
	for _, src := range os.Args[1:] {
		_, turns, err := contracts.ReadRecording(src)
		if err != nil {
			log.Fatal(err)
		}
		if err := report(src, turns); err != nil {
			log.Fatalf("%s: %v", src, err)
		}
	}
}

type expeditionStats struct {
	evacuated, cargo, dead, recalled, unknown int
}

// OQ4: use the result cell, or the last sighting if no result was sent.
// Previous pocket contents are the last observation before the deposit.
func (s *expeditionStats) observe(before, after game.State, recall bool) {
	size := after.Size
	if len(size) != 2 {
		size = before.Size
	}
	active := map[string]bool{}
	for _, mouse := range after.Mice {
		active[mouse.Id] = true
	}
	outcomes := map[string]game.DtoMoveResult{}
	for _, m := range after.Moves {
		outcomes[m.MouseId] = m
	}
	for _, m := range before.Mice {
		if active[m.Id] {
			continue
		}
		r, reported := outcomes[m.Id]
		switch {
		case r.Reason == "recalled" || r.Action == "recall":
			s.recalled++
		case r.Reason == "dead" || (!r.Alive && r.Reason == "trap"):
			s.dead++
		case r.Alive && game.InExit(r.Position, size...),
			!reported && !recall && game.InExit(m.Position, size...):
			s.evacuated++
			s.cargo += m.Pocket.Coins
		default:
			s.unknown++
		}
	}
}

// A recording is one round. Results for skipped observations still describe
// the previous game tick, but those commands cannot be reconstructed here.
func report(src string, turns []contracts.Turn) error {
	w := model.NewWorld()
	reasons := map[string]int{}
	misses := map[string]int{}
	var first, skipped, pairs, results int
	var trips expeditionStats
	for i, t := range turns {
		prev := *w
		if err := w.UpdateRecorded(t); err != nil {
			return fmt.Errorf("frame %d: %w", i, err)
		}
		repeat := i > 0 && w.State.TurnNo == prev.State.TurnNo
		if i > 0 && (w.State.RoundId != prev.State.RoundId ||
			w.State.TurnNo < prev.State.TurnNo) {
			return fmt.Errorf("frame %d changes round or rewinds", i)
		}
		if !repeat {
			for _, r := range w.State.Moves {
				if r.Reason != "" {
					reasons[r.Reason]++
				}
				results++
			}
		}
		if i == 0 {
			first = w.State.TurnNo
			continue
		}
		gap := w.State.TurnNo - prev.State.TurnNo
		skipped += max(0, gap-1)
		if gap != 1 {
			continue
		}
		var cmd game.Moves
		raw := turns[i-1].Moves
		if len(raw) != 0 {
			if err := json.Unmarshal(raw, &cmd); err != nil {
				return fmt.Errorf("frame %d command: %w", i-1, err)
			}
		}
		played := cmd.RoundId == prev.State.RoundId &&
			cmd.TurnNo == prev.State.TurnNo
		trips.observe(prev.State, w.State, played && cmd.Recall)
		if !played {
			continue
		}
		pairs++
		rules := map[string]bool{}
		for _, m := range model.Check(&prev, cmd, w.State) {
			rules[m.Rule] = true
		}
		for rule := range rules {
			misses[rule]++
		}
	}
	fmt.Printf("%s: %d frames\n", src, len(turns))
	if len(turns) == 0 {
		return nil
	}
	coins := 0
	for _, m := range w.State.Mice {
		coins += m.Pocket.Coins
	}
	fmt.Printf("round %s turns %d..%d, skipped %d, carried coins %d\n",
		w.State.RoundId, first, w.State.TurnNo, skipped, coins)
	fmt.Printf("inferred evacuations %d, estimated coins delivered %d\n",
		trips.evacuated, trips.cargo)
	fmt.Printf("observed deaths %d, recalls %d, unclassified exits %d\n",
		trips.dead, trips.recalled, trips.unknown)
	fmt.Printf("%d move results, reasons %v\n", results, reasons)
	fmt.Printf("mismatching pairs by rule %v / %d adjacent command pairs\n",
		misses, pairs)
	return nil
}
