// ball-oracle: for lanes with both ends learned and one ball, propagate the
// first sighting to every recorded frame of the round and check that the
// ball is listed in traps exactly when its predicted cell is visible.
// usage: ball-oracle <recordings dir>
package main

import (
	"fmt"
	"os"

	"ra/bl"
	"ra/rec"
)

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	visListed, visMissing, hidListed, hidden := 0, 0, 0, 0
	listedWrong := 0
	lanes := 0
	t0 := map[string]int{}
	phase := map[int]int{}
	var ex []string
	for _, r := range rec.Sorted(rounds) {
		ix := bl.NewIndex(r)
		for _, l := range ix.Lanes() {
			if l.Multi || l.Ends[0] < 0 || l.Ends[1] < 0 {
				continue
			}
			lanes++
			p0, g0 := bl.PosAt(l.Sights[0], l.Ends[0], l.Ends[1], 0)
			k0 := "interior"
			if p0 == l.Ends[0] {
				k0 = "lo end"
			} else if p0 == l.Ends[1] {
				k0 = "hi end"
			}
			t0[fmt.Sprintf("%s sign%+d", k0, g0)]++
			off := p0 - l.Ends[0]
			if g0 < 0 {
				off = 2*(l.Ends[1]-l.Ends[0]) - off
			}
			phase[off*100/(2*(l.Ends[1]-l.Ends[0]))/10]++
			a := l.Line.Axis
			s0 := l.Sights[0]
			listed := map[int]bl.Sight{}
			for _, s := range l.Sights {
				listed[s.Turn] = s
			}
			for _, fr := range r.Frames {
				p, g := bl.PosAt(s0, l.Ends[0], l.Ends[1], fr.TurnNo)
				c := s0.Pos
				c[a] = p
				vis := false
				for _, v := range fr.State.Cells {
					if v == c {
						vis = true
						break
					}
				}
				s, ok := listed[fr.TurnNo]
				switch {
				case vis && ok:
					visListed++
					if s.Pos != c || s.Sign != g {
						listedWrong++
					}
				case vis && !ok:
					visMissing++
					if len(ex) < 15 {
						ex = append(ex, fmt.Sprintf("%s t%d lane %v [%d,%d] predicted %v visible but not listed", r.ID, fr.TurnNo, l.Line, l.Ends[0], l.Ends[1], c))
					}
				case ok:
					hidListed++
				default:
					hidden++
				}
			}
		}
	}
	fmt.Printf("lanes checked %d\n", lanes)
	fmt.Printf("ball state back-propagated to turn 0: %v\nphase decile along the 2L cycle at turn 0: %v\n", t0, phase)
	fmt.Printf("frames with predicted cell visible: listed %d (of which position/facing wrong %d), NOT listed %d\n", visListed, listedWrong, visMissing)
	fmt.Printf("frames with predicted cell not visible: listed anyway %d, not listed %d\n", hidListed, hidden)
	for _, e := range ex {
		fmt.Println("  ", e)
	}
}
