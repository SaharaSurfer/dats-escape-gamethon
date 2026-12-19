// spokerun: replay a recording open-loop with a preset and print, per turn,
// the planner's spoke line, the first mouse's planned goal line, the
// recorded least radius, and the planning time.
// usage: spokerun <presets.json> <preset> <recording> [from to]
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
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
	from, to := 0, 1<<30
	if len(os.Args) > 5 {
		from, _ = strconv.Atoi(os.Args[4])
		to, _ = strconv.Atoi(os.Args[5])
	}
	w := model.NewWorld()
	for _, t := range turns {
		if err := w.UpdateRecorded(t); err != nil {
			log.Fatal(err)
		}
		start := time.Now()
		_, dbg := planner.Plan(w, preset, 300*time.Millisecond)
		ms := time.Since(start).Milliseconds()
		s := &w.State
		if s.TurnNo > to {
			break
		}
		if s.TurnNo < from {
			continue
		}
		minR, n := 1e9, 0
		for _, mo := range s.Mice {
			if mo.Hp > 0 && len(mo.Position) == 2 {
				n++
				c := float64(s.Size[0] / 2)
				minR = math.Min(minR, math.Hypot(float64(mo.Position[0])-c,
					float64(mo.Position[1])-c))
			}
		}
		spoke, first := "", ""
		for _, l := range strings.Split(dbg.Note, "\n") {
			if strings.HasPrefix(l, "spoke:") {
				spoke = l
			} else if first == "" && strings.Contains(l, ": ") &&
				!strings.HasPrefix(l, "spine:") {
				first = l
			}
		}
		rec := ""
		var recDbg struct{ Note string }
		_ = json.Unmarshal(t.Debug, &recDbg)
		for _, l := range strings.Split(recDbg.Note, "\n") {
			if strings.Contains(l, ": ") {
				rec = l
				break
			}
		}
		fmt.Printf("%d\t%d\t%.0f\t%d\t%s\t%s\t%s\n", s.TurnNo, n, minR, ms,
			spoke, first, rec)
	}
}
