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
		w := model.NewWorld()
		misses := map[string]int{}
		var prev game.Moves
		pairs, missed := 0, 0
		for i, t := range turns {
			before := *w
			if err := w.Update(t.State); err != nil {
				log.Fatalf("%s turn %d: %v", src, i, err)
			}
			if i > 0 {
				gap := w.State.Turn - before.State.Turn
				if gap > 1 {
					missed += gap - 1
				}
				if gap == 1 {
					pairs++
					seen := map[string]bool{}
					for _, m := range model.Check(&before, prev, w.State) {
						seen[m.Rule] = true
					}
					for r := range seen {
						misses[r]++
					}
				}
			}
			prev = game.Moves{}
			if len(t.Moves) > 0 {
				if err := json.Unmarshal(t.Moves, &prev); err != nil {
					log.Fatalf("%s moves %d: %v", src, i, err)
				}
			}
		}
		fmt.Printf("%s: %d frames, %d skipped turns, %d adjacent pairs\n",
			src, len(turns), missed, pairs)
		if len(turns) > 0 {
			fmt.Printf("last observed score: %d\n", w.State.Points)
		}
		for _, rule := range []string{"movement", "body"} {
			fmt.Printf("%s mismatching pairs: %d/%d\n", rule, misses[rule], pairs)
		}
	}
}
