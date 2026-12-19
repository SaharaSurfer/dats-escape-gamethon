// notes: replay a recording open-loop with a preset and print the planner's
// note lines of the turns from..to, those holding the substring if given,
// then the planning time.
// usage: notes <presets.json> <preset> <recording> <from> <to> [substring]
package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func main() {
	all, err := planner.LoadPresets(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	preset := all[os.Args[2]]
	_, turns, err := contracts.ReadRecording(os.Args[3])
	if err != nil {
		log.Fatal(err)
	}
	from, _ := strconv.Atoi(os.Args[4])
	to, _ := strconv.Atoi(os.Args[5])
	want := ""
	if len(os.Args) > 6 {
		want = os.Args[6]
	}
	w := model.NewWorld()
	var ms []int
	for _, t := range turns {
		if err := w.UpdateRecorded(t); err != nil {
			log.Fatal(err)
		}
		if w.State.TurnNo > to {
			break
		}
		start := time.Now()
		_, dbg := planner.Plan(w, preset, 300*time.Millisecond)
		ms = append(ms, int(time.Since(start).Milliseconds()))
		if w.State.TurnNo < from {
			continue
		}
		for _, l := range strings.Split(dbg.Note, "\n") {
			if l != "" && strings.Contains(l, want) {
				fmt.Printf("%d\t%s\n", w.State.TurnNo, l)
			}
		}
	}
	sort.Ints(ms)
	fmt.Fprintf(os.Stderr, "plan ms: n %d p50 %d p90 %d p99 %d max %d\n",
		len(ms), ms[len(ms)/2], ms[len(ms)*9/10], ms[len(ms)*99/100],
		ms[len(ms)-1])
}
