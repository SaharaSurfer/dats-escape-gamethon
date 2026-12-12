// pos: per round, per turn, own mice positions -> out/pos.gob
// go run ./cmd/pos /path/recordings out/pos.gob
package main

import (
	"encoding/gob"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"

	"ra/rec"
)

type TP struct {
	Turn int
	Mice [][2]int
}

func main() {
	dir, out := os.Args[1], os.Args[2]
	files, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	re := regexp.MustCompile(`(\d{5}-[0-9a-f]{6})\.jsonl$`)
	ids := map[string]bool{}
	for _, f := range files {
		if m := re.FindStringSubmatch(f); m != nil {
			ids[m[1]] = true
		}
	}
	var list []string
	for id := range ids {
		list = append(list, id)
	}
	sort.Strings(list)
	res := map[string][]TP{}
	for _, id := range list {
		rounds, err := rec.LoadAll(dir, map[string]bool{id: true})
		if err != nil {
			panic(err)
		}
		for _, fr := range rounds[id].Frames {
			tp := TP{Turn: fr.TurnNo}
			for _, mo := range fr.State.Mice {
				tp.Mice = append(tp.Mice, [2]int{mo.Position[0], mo.Position[1]})
			}
			res[id] = append(res[id], tp)
		}
		rounds = nil
		runtime.GC()
	}
	f, _ := os.Create(out)
	defer f.Close()
	if err := gob.NewEncoder(f).Encode(res); err != nil {
		panic(err)
	}
}
