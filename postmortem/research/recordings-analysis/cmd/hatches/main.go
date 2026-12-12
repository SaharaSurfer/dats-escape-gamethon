// hatches: how often does a hatch sit under a coin / cheese / bag / empty cell?
//
// Denominator = first traversals: the first time one of our mice enters a
// cell during a round (reconstructed from command path[0:steps]). The loot
// category is what the squad had last seen on that cell at the start of
// the decision turn. A hatch "fires" if a hatch event (move result reason
// trap or team log) names that mouse, turn and cell.
//
// Second, independent sample: visible enemy mice whose HP dropped by exactly
// 50 between consecutive frames, with no dash of ours targeting them, no other
// enemy adjacent behind them and no ball on their row/column: their new
// position is taken as a hatch cell.
//
// go run ./cmd/hatches <recordings dir>
package main

import (
	"fmt"
	"math"
	"os"
	"sort"

	"ra/an"
	"ra/rec"
)

type key struct{ cat, band string }

type counter struct{ n, hatch int }

func band(r *rec.Round, c rec.Cell) string {
	// ring index: distance normalised to the outer radius, 10 bands.
	// 1.0 = outer ring corridor; 0.5 ~ inner ring; 0 = exit.
	d := r.Dist(c) / r.OuterRadius()
	b := int(math.Floor(d * 10))
	if b > 10 {
		b = 10
	}
	return fmt.Sprintf("%d.%d", b/10, b%10)
}

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	byCat := map[string]*counter{}
	byCatBand := map[key]*counter{}
	byZone := map[key]*counter{}
	byRad := map[key]*counter{}
	type hatchRec struct {
		round string
		turn  int
		cell  rec.Cell
		cat   string
		zone  string
		band  string
		src   string
	}
	var hatches []hatchRec
	distinct := map[string]map[rec.Cell]bool{}
	// enemy sample
	enemyEnd := map[key]*counter{}
	enemyHatch := map[string]*counter{}
	var enemyHatchList []hatchRec

	bump := func(m map[key]*counter, k key, hit bool) {
		c := m[k]
		if c == nil {
			c = &counter{}
			m[k] = c
		}
		c.n++
		if hit {
			c.hatch++
		}
	}
	bumpS := func(m map[string]*counter, k string, hit bool) {
		c := m[k]
		if c == nil {
			c = &counter{}
			m[k] = c
		}
		c.n++
		if hit {
			c.hatch++
		}
	}

	for _, r := range rec.Sorted(rounds) {
		ix := an.NewIndex(r)
		trav := ix.Traversals()
		byTurn := map[int][]an.Traversal{}
		for _, t := range trav {
			byTurn[t.Turn] = append(byTurn[t.Turn], t)
		}
		hatchAt := map[[2]int]map[rec.Cell]an.HatchEvent{} // (turn) -> cell -> event ; keyed by turn+mouse hash
		type hk struct {
			turn int
			id   string
		}
		hmap := map[hk]an.HatchEvent{}
		for _, h := range ix.Hatches() {
			hmap[hk{h.Turn, h.MouseID}] = h
		}
		_ = hatchAt
		distinct[r.ID] = map[rec.Cell]bool{}
		walked := map[rec.Cell]bool{}
		mem := an.NewLootMemory()
		firedSeen := map[rec.Cell]bool{}
		for _, fr := range r.Frames {
			mem.Step(fr)
			for _, m := range fr.State.Mice {
				walked[m.Position] = true
			}
			// placement sample: every distinct hatch cell, category at the
			// start of the turn it first fired under us.
			for _, t := range byTurn[fr.TurnNo] {
				h, fired := hmap[hk{t.Turn, t.MouseID}]
				for _, c := range t.Cells {
					first := !walked[c]
					walked[c] = true
					if !first {
						continue
					}
					st, _ := mem.Status(c)
					cat := st.String()
					hit := fired && h.Cell == c
					bumpS(byCat, cat, hit)
					bumpS(byCat, "ALL", hit)
					bumpS(byCat, "ALL-seen", hit && st != an.Unseen)
					if st != an.Unseen {
						if r.Size == 823 {
							bump(byRad, key{"seen", fmt.Sprintf("%03d", int(r.Dist(c))/10*10)}, hit)
						}
						bump(byCatBand, key{cat, band(r, c)}, hit)
						bump(byCatBand, key{"ALL", band(r, c)}, hit)
						bump(byZone, key{cat, r.Zone(c)}, hit)
						bump(byZone, key{"ALL", r.Zone(c)}, hit)
					}
				}
				if fired && !firedSeen[h.Cell] {
					firedSeen[h.Cell] = true
					st, _ := mem.Status(h.Cell)
					hatches = append(hatches, hatchRec{r.ID, t.Turn, h.Cell, st.String(), r.Zone(h.Cell), band(r, h.Cell), h.Source})
					distinct[r.ID][h.Cell] = true
				}
			}
			// log-only hatches (standing) not matched to a traversal
			for _, h := range ix.Hatches() {
				if h.Turn == fr.TurnNo && h.Standing && !firedSeen[h.Cell] {
					firedSeen[h.Cell] = true
					st, _ := mem.Status(h.Cell)
					hatches = append(hatches, hatchRec{r.ID, h.Turn, h.Cell, st.String(), r.Zone(h.Cell), band(r, h.Cell), "standing"})
					distinct[r.ID][h.Cell] = true
				}
			}
			// enemy sample: compare with next frame
			next := ix.ByTurn[fr.TurnNo+1]
			if next == nil {
				continue
			}
			targets := map[string]bool{}
			for _, c := range fr.Command.Mice {
				if c.Target != "" {
					targets[c.Target] = true
				}
			}
			prevE := map[string]rec.Mouse{}
			for _, e := range fr.State.Enemy {
				prevE[e.ID] = e
			}
			for _, e := range next.State.Enemy {
				p, ok := prevE[e.ID]
				if !ok || len(e.Walked) == 0 {
					continue
				}
				if e.Position == p.Position {
					continue // did not move: not an end-of-move sample
				}
				st, _ := mem.Status(e.Position) // loot known at start of turn
				if st == an.Unseen {
					continue
				}
				drop := p.HP - e.HP
				hatch := drop == 50 && !targets[e.ID]
				if hatch {
					// rule out another mouse adjacent (possible rear hit) and balls on the lane
					for _, o := range next.State.Enemy {
						if o.ID != e.ID && cheb(o.Position, e.Position) <= 1 {
							hatch = false
						}
					}
					for _, o := range next.State.Mice {
						if cheb(o.Position, e.Position) <= 1 {
							hatch = false
						}
					}
					for _, b := range next.State.Traps {
						if b.Position[0] == e.Position[0] || b.Position[1] == e.Position[1] {
							hatch = false
						}
					}
				}
				bump(enemyEnd, key{st.String(), r.Zone(e.Position)}, hatch)
				bump(enemyEnd, key{"ALL", r.Zone(e.Position)}, hatch)
				bumpS(enemyHatch, st.String(), hatch)
				bumpS(enemyHatch, "ALL", hatch)
				if hatch {
					enemyHatchList = append(enemyHatchList, hatchRec{r.ID, fr.TurnNo, e.Position, st.String(), r.Zone(e.Position), band(r, e.Position), "enemy"})
				}
			}
		}
	}

	fmt.Println("## A. First traversals by our mice, by loot category last seen on the cell at the start of the turn")
	fmt.Println("category\tfirst_traversals\thatch_fired\trate%")
	for _, k := range sortedKeys(byCat) {
		c := byCat[k]
		fmt.Printf("%s\t%d\t%d\t%.2f\n", k, c.n, c.hatch, pct(c.hatch, c.n))
	}
	fmt.Println()
	fmt.Println("## B. Same, by zone (spawn=outside outer ring, oring=outer ring +-3, mid=between rings, iring=inner ring +-3, inner=inside inner ring, exit)")
	fmt.Println("category\tzone\tfirst_traversals\thatch_fired\trate%")
	for _, k := range sortedKeys2(byZone) {
		c := byZone[k]
		fmt.Printf("%s\t%s\t%d\t%d\t%.2f\n", k.cat, k.band, c.n, c.hatch, pct(c.hatch, c.n))
	}
	fmt.Println()
	fmt.Println("## C. Same, by radial band (distance / outer radius, 0.1 steps; 1.0 = outer ring, ~0.5 = inner ring)")
	fmt.Println("category\tband\tfirst_traversals\thatch_fired\trate%")
	for _, k := range sortedKeys2(byCatBand) {
		c := byCatBand[k]
		fmt.Printf("%s\t%s\t%d\t%d\t%.2f\n", k.cat, k.band, c.n, c.hatch, pct(c.hatch, c.n))
	}
	fmt.Println()
	fmt.Println("## D. Distinct hatch cells revealed by our mice (one per round+cell), by loot category just before the first firing")
	cat := map[string]int{}
	catZone := map[key]int{}
	for _, h := range hatches {
		cat[h.cat]++
		catZone[key{h.cat, h.zone}]++
	}
	tot := 0
	for _, v := range cat {
		tot += v
	}
	fmt.Printf("total distinct hatch cells: %d over %d rounds\n", tot, len(rounds))
	for _, k := range sortedStr(cat) {
		fmt.Printf("%s\t%d\t%.1f%%\n", k, cat[k], pct(cat[k], tot))
	}
	fmt.Println("by zone:")
	for _, k := range sortedKeys2i(catZone) {
		fmt.Printf("%s\t%s\t%d\n", k.cat, k.band, catZone[k])
	}
	fmt.Println()
	fmt.Println("## E. Enemy end-of-move cells (visible enemies that moved), hatch inferred from an exact 50 HP drop with no attacker/ball nearby")
	fmt.Println("category\tenemy_end_cells\tinferred_hatch\trate%")
	for _, k := range sortedKeys(enemyHatch) {
		c := enemyHatch[k]
		fmt.Printf("%s\t%d\t%d\t%.2f\n", k, c.n, c.hatch, pct(c.hatch, c.n))
	}
	fmt.Println("by zone:")
	for _, k := range sortedKeys2(enemyEnd) {
		c := enemyEnd[k]
		fmt.Printf("%s\t%s\t%d\t%d\t%.2f\n", k.cat, k.band, c.n, c.hatch, pct(c.hatch, c.n))
	}
	fmt.Println()
	fmt.Println("## F. Hatch cells under loot (ours): evidence list (round, decision turn, cell, category, zone, source)")
	for _, h := range hatches {
		if h.cat == "coin" || h.cat == "cheese" {
			fmt.Printf("%s\tturn %d\t[%d,%d]\t%s\t%s\t%s\n", h.round, h.turn, h.cell[0], h.cell[1], h.cat, h.zone, h.src)
		}
	}
	fmt.Println()
	fmt.Println("## G. Enemy-inferred hatch cells under loot: evidence list (round, frame turn (drop seen in turn+1), cell, category, zone)")
	for _, h := range enemyHatchList {
		if h.cat == "coin" || h.cat == "cheese" {
			fmt.Printf("%s\tturn %d\t[%d,%d]\t%s\t%s\n", h.round, h.turn, h.cell[0], h.cell[1], h.cat, h.zone)
		}
	}
	fmt.Println()
	fmt.Println("## I. 823-maps only: first traversals of seen cells by 10-cell radius band (centre (411,411); inner ring ~199, outer ring ~393)")
	fmt.Println("radius_band\tfirst_traversals\thatch_fired\trate%")
	for _, k := range sortedKeys2(byRad) {
		c := byRad[k]
		fmt.Printf("%s\t%d\t%d\t%.2f\n", k.band, c.n, c.hatch, pct(c.hatch, c.n))
	}
	fmt.Println()
	fmt.Println("## H. Distinct hatch cells per round (ours)")
	for _, id := range sortedStrB(distinct) {
		fmt.Printf("%s\t%d\n", id, len(distinct[id]))
	}
}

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

func pct(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return 100 * float64(a) / float64(b)
}
func sortedKeys(m map[string]*counter) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
func sortedStr(m map[string]int) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
func sortedStrB(m map[string]map[rec.Cell]bool) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
func sortedKeys2(m map[key]*counter) []key {
	var ks []key
	for k := range m {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool {
		if ks[i].cat != ks[j].cat {
			return ks[i].cat < ks[j].cat
		}
		return ks[i].band < ks[j].band
	})
	return ks
}
func sortedKeys2i(m map[key]int) []key {
	var ks []key
	for k := range m {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool {
		if ks[i].cat != ks[j].cat {
			return ks[i].cat < ks[j].cat
		}
		return ks[i].band < ks[j].band
	})
	return ks
}
