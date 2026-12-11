// Checker reports the share of consecutive turn pairs with a rule mismatch.
//
//	go run ./model/checker recordings/*.jsonl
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

// A move received in a later tick cannot change the end of the observed tick.
func movesForTick(t contracts.Turn, turn int) (game.Moves, bool, error) {
	var reply struct {
		Turn *int `json:"turn"`
	}
	if len(t.Reply) > 0 {
		if err := json.Unmarshal(t.Reply, &reply); err != nil {
			return game.Moves{}, false, err
		}
	}
	if reply.Turn != nil && *reply.Turn > turn {
		return game.Moves{}, true, nil
	}
	var moves game.Moves
	if len(t.Moves) > 0 {
		if err := json.Unmarshal(t.Moves, &moves); err != nil {
			return moves, false, err
		}
	}
	return moves, false, nil
}

func report(src string, turns []contracts.Turn) error {
	w := model.NewWorld()
	misses := map[string]int{}
	counts := map[string]int{}
	var firstTurn, firstScore, pairs, missed, late, deaths int
	for i, t := range turns {
		before := *w
		if err := w.Update(t.State); err != nil {
			return fmt.Errorf("frame %d: %w", i, err)
		}
		gap := w.State.Turn - before.State.Turn
		if i == 0 {
			firstTurn, firstScore = w.State.Turn, w.State.Points
		}
		if gap < 0 {
			clear(counts)
		}
		for _, s := range w.State.Snakes {
			if last, ok := counts[s.Id]; ok {
				deaths += max(0, s.DeathCount-last)
			}
			counts[s.Id] = s.DeathCount
		}
		if i == 0 {
			continue
		}
		missed += max(0, gap-1)
		if gap != 1 {
			continue
		}
		pairs++
		moves, wasLate, err := movesForTick(turns[i-1], before.State.Turn)
		if err != nil {
			return fmt.Errorf("commands for frame %d: %w", i-1, err)
		}
		if wasLate {
			late++
		}
		seen := map[string]bool{}
		for _, m := range model.Check(&before, moves, w.State) {
			seen[m.Rule] = true
		}
		for r := range seen {
			misses[r]++
		}
	}
	fmt.Printf("%s: %d frames, %d skipped turns, %d adjacent pairs\n",
		src, len(turns), missed, pairs)
	if len(turns) > 0 {
		fmt.Printf("turns %d..%d, last score %d, score delta %+d, deaths %d\n",
			firstTurn, w.State.Turn, w.State.Points,
			w.State.Points-firstScore, deaths)
	}
	fmt.Printf("adjacent pairs with late move receipts: %d/%d\n", late, pairs)
	for _, rule := range []string{"movement", "body"} {
		fmt.Printf("%s mismatching pairs: %d/%d\n", rule, misses[rule], pairs)
	}
	return nil
}
