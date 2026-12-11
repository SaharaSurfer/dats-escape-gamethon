// Replay runs the planner over recordings and reports, per turn, how long it
// took and whether it chose what the recorded bot sent. The planner stops
// on a time budget, so its search depth depends on machine load: "same
// moves" hints at a change in behaviour rather than proving one.
//
//	go run ./model/replay -preset default recordings/<file>.jsonl
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func main() {
	presets := flag.String("presets", "bot/presets.json", "presets file")
	name := flag.String("preset", "frontier", "preset to plan with")
	budget := flag.Duration("budget", 200*time.Millisecond, "planning budget")
	verbose := flag.Bool("v", false, "print every turn")
	flag.Parse()

	all, err := planner.LoadPresets(*presets)
	if err != nil {
		log.Fatal(err)
	}
	preset, ok := all[*name]
	if !ok {
		log.Fatalf("no preset %q in %s", *name, *presets)
	}

	for _, src := range flag.Args() {
		h, turns, err := contracts.ReadRecording(src)
		if err != nil {
			log.Fatalf("%s: %v", src, err)
		}
		w := model.NewWorld()
		var total, worst time.Duration
		same := 0
		for i, t := range turns {
			if err := w.UpdateRecorded(t); err != nil {
				log.Fatalf("%s turn %d: %v", src, i, err)
			}
			start := time.Now()
			moves, _ := planner.Plan(w, preset, *budget)
			took := time.Since(start)
			total += took
			worst = max(worst, took)
			got, err := json.Marshal(moves)
			if err != nil {
				log.Fatal(err)
			}
			match := sameJSON(got, t.Moves)
			if match {
				same++
			}
			if *verbose {
				fmt.Printf("%5d  %8v  same=%v\n", i, took, match)
			}
		}
		n := max(len(turns), 1)
		fmt.Printf("%s (%s, %s): %d turns, same moves %d, "+
			"plan avg %v worst %v\n",
			src, h.Server, h.Revision, len(turns), same,
			total/time.Duration(n), worst)
	}
}

func sameJSON(a, b []byte) bool {
	var x, y bytes.Buffer
	if json.Compact(&x, a) != nil || json.Compact(&y, b) != nil {
		return false
	}
	return bytes.Equal(x.Bytes(), y.Bytes())
}
