// steps: per mouse-turn requested vs actual steps, and bag contents visibility.
// go run . <recordings> <outdir>
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"

	"ph/seg"
	"ra/rec"
)

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	out := os.Args[2]
	f, _ := os.Create(filepath.Join(out, "steps.tsv"))
	w := bufio.NewWriterSize(f, 1<<20)
	defer w.Flush()
	fmt.Fprintln(w, "round\ttrip\tturn\tmouse\tspeed\tboots\thp\trequested\tsteps\tcompleted\treason\tdist\tpathLen\theal\tsquad")
	fb, _ := os.Create(filepath.Join(out, "bags_seen.tsv"))
	wb := bufio.NewWriterSize(fb, 1<<20)
	defer wb.Flush()
	fmt.Fprintln(wb, "round\tturn\tbagX\tbagY\tcheese\tcoins\tboots\tbelt\tarmor\tcap\tminChebToOwnMouse")
	for _, r := range rec.Sorted(rounds) {
		trips := seg.Trips(r)
		for i, fr := range r.Frames {
			if i+1 >= len(r.Frames) {
				break
			}
			next := r.Frames[i+1]
			if next.TurnNo != fr.TurnNo+1 {
				continue
			}
			t := trips[i]
			if t == 0 {
				continue
			}
			// command issued at frame i; results in next.State.Moves
			req := map[string]int{}
			heal := map[string]int{}
			for _, cm := range fr.Command.Mice {
				req[cm.ID] = len(cm.Path)
				heal[cm.ID] = cm.Heal
			}
			mv := map[string]rec.MoveResult{}
			for _, m := range next.State.Moves {
				mv[m.MouseID] = m
			}
			for _, m := range fr.State.Mice {
				x, ok := mv[m.ID]
				if !ok {
					continue
				}
				fmt.Fprintf(w, "%s\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%v\t%s\t%.0f\t%d\t%d\t%d\n", r.ID, t, fr.TurnNo, m.ID, m.Speed, m.Equipment.Boots, m.HP, x.Requested, x.Steps, x.Completed, x.Reason, r.Dist(m.Position), req[m.ID], heal[m.ID], len(fr.State.Mice))
			}
			for _, b := range fr.State.Bags {
				mc := 9999
				for _, m := range fr.State.Mice {
					dx, dy := abs(m.Position[0]-b.Position[0]), abs(m.Position[1]-b.Position[1])
					if dx < dy {
						dx = dy
					}
					if dx < mc {
						mc = dx
					}
				}
				fmt.Fprintf(wb, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", r.ID, fr.TurnNo, b.Position[0], b.Position[1], b.Cheese, b.Coins, b.Boots, b.Belt, b.Armor, b.Cap, mc)
			}
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
