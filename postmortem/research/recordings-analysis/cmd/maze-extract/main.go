// maze-extract: one pass over the recordings -> maze.gob (observed terrain per round).
// go run ./cmd/maze-extract <recordings dir> maze.gob
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"

	"ra/maze"
	"ra/rec"
)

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
	var rs []*maze.Round
	for _, id := range list {
		rounds, err := rec.LoadAll(dir, map[string]bool{id: true})
		if err != nil {
			panic(err)
		}
		r := rounds[id]
		m := &maze.Round{ID: id, Size: r.Size}
		m.Lab = make([]uint8, r.Size*r.Size)
		m.Turn = make([]uint16, r.Size*r.Size)
		for _, fr := range r.Frames {
			if fr.TurnNo > m.MaxTurn {
				m.MaxTurn = fr.TurnNo
			}
			put := func(c rec.Cell, l uint8) {
				if !m.In(c[0], c[1]) {
					return
				}
				i := m.Idx(c[0], c[1])
				if m.Lab[i] == 0 {
					m.Lab[i] = l
					m.Turn[i] = uint16(fr.TurnNo)
				} else if m.Lab[i] != l {
					m.Conf++
				}
			}
			for _, c := range fr.State.Cells {
				put(c, maze.Floor)
			}
			for _, c := range fr.State.Walls {
				put(c, maze.Wall)
			}
			for _, mo := range fr.State.Mice {
				m.MiceAt = append(m.MiceAt, [2]int{mo.Position[0], mo.Position[1]})
			}
		}
		n := 0
		for _, l := range m.Lab {
			if l != 0 {
				n++
			}
		}
		fmt.Printf("%s size=%d frames=%d maxTurn=%d observed=%d conflicts=%d\n", id, r.Size, len(r.Frames), m.MaxTurn, n, m.Conf)
		rs = append(rs, m)
		rounds = nil
		runtime.GC()
	}
	if err := maze.Save(out, rs); err != nil {
		panic(err)
	}
}
