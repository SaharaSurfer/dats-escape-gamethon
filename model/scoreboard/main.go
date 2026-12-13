// Scoreboard prints the dense numbers of each round, one JSON line per
// round, from a recording or a directory of recordings. A recording stands
// for its whole round: the other files of the round and its team log are
// read from the same directory.
//
//	go run ./model/scoreboard recordings
//	go run ./model/scoreboard recordings/final-20261212-140001-18569-25af83.jsonl
package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/model/dense"
)

func main() {
	out := json.NewEncoder(os.Stdout)
	for _, src := range os.Args[1:] {
		dir, keys := src, []string{}
		if info, err := os.Stat(src); err != nil {
			log.Fatal(err)
		} else if info.IsDir() {
			rounds, err := dense.Rounds(src)
			if err != nil {
				log.Fatal(err)
			}
			for k := range rounds {
				keys = append(keys, k)
			}
			slices.Sort(keys)
		} else if k := dense.RoundOf(src); k == "" {
			log.Fatalf("%s: not a recording name", src)
		} else {
			dir, keys = filepath.Dir(src), []string{k}
		}
		for _, k := range keys {
			r, err := dense.ReadRound(dir, k)
			if err != nil {
				log.Fatalf("%s: %v", k, err)
			}
			if err := out.Encode(r); err != nil {
				log.Fatal(err)
			}
		}
	}
}
