// raster: ASCII map of a window of one round's observed terrain.
//
//	. floor  # wall  ? unseen  o cell one of our mice stood on  H hatch (fired under us)
//	T teleport entrance (threw us)  E exit cell (evacuationCells)  C centre
//
// go run ./cmd/raster <recordings dir> <round> <cx> <cy> <half> [maxTurn]
package main

import (
	"fmt"
	"os"
	"strconv"

	"ra/an"
	"ra/rec"
)

func main() {
	rounds, err := rec.LoadAll(os.Args[1], map[string]bool{os.Args[2]: true})
	if err != nil {
		panic(err)
	}
	r := rounds[os.Args[2]]
	cx, _ := strconv.Atoi(os.Args[3])
	cy, _ := strconv.Atoi(os.Args[4])
	half, _ := strconv.Atoi(os.Args[5])
	maxTurn := 1 << 30
	if len(os.Args) > 6 {
		maxTurn, _ = strconv.Atoi(os.Args[6])
	}
	ix := an.NewIndex(r)
	stood := map[rec.Cell]bool{}
	exit := map[rec.Cell]bool{}
	for _, fr := range r.Frames {
		if fr.TurnNo > maxTurn {
			break
		}
		for _, m := range fr.State.Mice {
			stood[m.Position] = true
		}
		for _, c := range fr.State.EvacuationCells {
			exit[c] = true
		}
	}
	hatch := map[rec.Cell]bool{}
	for _, h := range ix.Hatches() {
		if h.Turn <= maxTurn {
			hatch[h.Cell] = true
		}
	}
	tp := map[rec.Cell]bool{}
	for _, t := range ix.Teleports() {
		if t.Turn <= maxTurn {
			tp[t.Entrance] = true
		}
	}
	fmt.Printf("round %s window x %d..%d y %d..%d (y grows downward) through turn %d\n", r.ID, cx-half, cx+half, cy-half, cy+half, maxTurn)
	for y := cy - half; y <= cy+half; y++ {
		line := make([]byte, 0, 2*half+1)
		for x := cx - half; x <= cx+half; x++ {
			c := rec.Cell{x, y}
			ch := byte('?')
			if s, ok := ix.Terrain[c]; ok && s.Turn <= maxTurn {
				if s.Floor {
					ch = '.'
				} else {
					ch = '#'
				}
			}
			switch {
			case exit[c]:
				ch = 'E'
			case c == r.Centre():
				ch = 'C'
			case hatch[c]:
				ch = 'H'
			case tp[c]:
				ch = 'T'
			case stood[c] && ch == '.':
				ch = 'o'
			}
			line = append(line, ch)
		}
		fmt.Printf("%4d %s\n", y, line)
	}
}
