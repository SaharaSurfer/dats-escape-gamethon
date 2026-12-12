// tpenemy: infer teleports from visible enemies whose walked[] path ends away
// from their position; validate against entrances that threw our mice.
package main

import (
	"fmt"
	"os"

	"ra/an"
	"ra/rec"
)

func cheb(a, b rec.Cell) int {
	dx, dy := a[0]-b[0], a[1]-b[1]
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if dx > dy {
		return dx
	}
	return dy
}

func main() {
	rounds, _ := rec.LoadAll(os.Args[1], nil)
	h := map[string]int{}
	inferred, confirmed, earlier, hatchy := 0, 0, 0, 0
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		ix := an.NewIndex(r)
		first := map[rec.Cell]int{}
		for _, t := range ix.Teleports() {
			if _, ok := first[t.Entrance]; !ok {
				first[t.Entrance] = t.Turn
			}
		}
		hatch := map[rec.Cell]bool{}
		for _, x := range ix.Hatches() {
			hatch[x.Cell] = true
		}
		seen := map[rec.Cell]bool{}
		for _, fr := range r.Frames {
			for _, e := range fr.State.Enemy {
				if len(e.Walked) == 0 {
					continue
				}
				l := e.Walked[len(e.Walked)-1]
				d := cheb(l, e.Position)
				switch {
				case d == 0:
					h["ends on position"]++
				case d == 1:
					h["adjacent"]++
				case d <= 10:
					h["jump 2-10"]++
				default:
					h["jump >10"]++
				}
				if d >= 2 && d <= 10 && !seen[l] {
					seen[l] = true
					inferred++
					bd := 9999
					for _, m := range fr.State.Mice {
						if d := cheb(m.Position, l); d < bd {
							bd = d
						}
					}
					fmt.Println("INF", r.ID, fr.TurnNo, l, "->", e.Position, "ourDist", bd, "r", int(r.Dist(l)))
					if f, ok := first[l]; ok {
						confirmed++
						if fr.TurnNo < f {
							earlier++
						}
						if os.Getenv("V") != "" {
							fmt.Println("CONF", r.ID, fr.TurnNo, l, "->", e.Position, "ourFirstThrow", f)
						}
					}
					if hatch[l] {
						hatchy++
					}
				}
			}
		}
	}
	fmt.Println(h)
	fmt.Printf("distinct inferred enemy-teleport entrances %d; also threw our mice %d (inferred before our first throw: %d); are known hatch cells %d\n", inferred, confirmed, earlier, hatchy)
}
