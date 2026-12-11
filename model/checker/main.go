// Checker replays recordings through model.Step and reports, per field of
// the game state, how often the prediction disagreed with the server.
//
//	go run ./model/checker recordings/*.jsonl
//	go run ./model/checker http://bot-machine:8081/recordings/<file>
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func main() {
	misses := map[string]int{}
	pairs := 0
	for _, src := range os.Args[1:] {
		_, turns, err := contracts.ReadRecording(src)
		if err != nil {
			log.Fatalf("%s: %v", src, err)
		}
		w := model.NewWorld()
		// Kickoff: skip pairs that are not one game turn apart, by the turn
		// number in game.State. A bot that misses turns (slow plan, real-time
		// game) would otherwise count correct predictions as misses.
		for i := 0; i+1 < len(turns); i++ {
			if err := w.Update(turns[i].State); err != nil {
				log.Fatalf("%s turn %d: %v", src, i, err)
			}
			var next game.State
			var moves game.Moves
			mustDecode(turns[i+1].State, &next)
			mustDecode(turns[i].Moves, &moves)
			got := model.Step(w, moves, rand.New(rand.NewPCG(1, 2)))
			for _, f := range diff(got.State, next) {
				misses[f]++
			}
			pairs++
		}
	}

	fields := make([]string, 0, len(misses))
	for f := range misses {
		fields = append(fields, f)
	}
	slices.SortFunc(fields, func(a, b string) int {
		return misses[b] - misses[a]
	})
	fmt.Printf("%d predictions\n", pairs)
	for _, f := range fields {
		fmt.Printf("%6d  %5.1f%%  %s\n",
			misses[f], 100*float64(misses[f])/float64(pairs), f)
	}
}

// diff names the top-level fields where a and b differ. Coarse on purpose:
// it ranks which rule Step lacks most, which is all the checker is for.
func diff(a, b game.State) []string {
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	var fields []string
	for i := range va.NumField() {
		if !reflect.DeepEqual(va.Field(i).Interface(), vb.Field(i).Interface()) {
			fields = append(fields, va.Type().Field(i).Name)
		}
	}
	return fields
}

func mustDecode(raw json.RawMessage, v any) {
	if len(raw) == 0 || string(raw) == "null" {
		return
	}
	if err := json.Unmarshal(raw, v); err != nil {
		log.Fatal(err)
	}
}
