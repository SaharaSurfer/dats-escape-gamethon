// lattice (Q3, Q4): hatch and teleport rates on first entries by position in
// the period-4 lattice, by wall neighbours, by room degree, by coordinate
// parity, and by offset from the nearest other known trap; plus 4×4 blocks
// holding two known traps.
//
// Cell classes (td.Class): room R (both coords ≡ 0,3 mod 4), passage G
// (mixed), pillar P (both ≡ 1,2). Room degree = number of the room's four
// sides whose two passage cells next to the room are both seen floor (sides
// with a cell unseen make the degree unknown). Wall neighbours use the
// whole-round terrain union.
//
// go run ./cmd/lattice <cache.gob>
package main

import (
	"fmt"
	"os"
	"sort"

	"ra/td"
)

type Cell = td.Cell

type cnt struct{ n, h, t int }

type tab struct {
	keys []string
	m    map[string]*cnt
}

func newTab() *tab { return &tab{m: map[string]*cnt{}} }
func (t *tab) add(k string, e td.Entry) {
	c := t.m[k]
	if c == nil {
		c = &cnt{}
		t.m[k] = c
		t.keys = append(t.keys, k)
	}
	c.n++
	if e.Hatch {
		c.h++
	}
	if e.TP {
		c.t++
	}
}
func (t *tab) print(title string) {
	fmt.Println("## " + title)
	fmt.Println("key\tfirst_entries\thatches\trate%\tlower95%\tupper95%\tteleports\ttp_rate%\ttp_upper95%")
	sort.Strings(t.keys)
	for _, k := range t.keys {
		c := t.m[k]
		fmt.Printf("%s\t%d\t%d\t%.2f\t%.2f\t%.2f\t%d\t%.2f\t%.2f\n", k, c.n, c.h, td.Pct(c.h, c.n),
			100*td.Lower95(c.h, c.n), 100*td.Upper95(c.h, c.n), c.t, td.Pct(c.t, c.n), 100*td.Upper95(c.t, c.n))
	}
	fmt.Println()
}

// side reports whether the passage on one side of a room is open (1), closed
// (0) or unknown (-1), from the two passage cells adjacent to the room.
func side(r *td.Round, a, b Cell) int {
	la, lb := r.At(a), r.At(b)
	if la == td.Floor && lb == td.Floor {
		return 1
	}
	if la == td.Unseen || lb == td.Unseen {
		return -1
	}
	return 0
}

func roomDegree(r *td.Round, c Cell) int {
	bk := td.Block(c)
	x0, y0 := 4*bk[0]-1, 4*bk[1]-1 // room cells x0..x0+1, y0..y0+1
	sides := [][2]Cell{
		{{x0 + 2, y0}, {x0 + 2, y0 + 1}}, // east
		{{x0 - 1, y0}, {x0 - 1, y0 + 1}}, // west
		{{x0, y0 + 2}, {x0 + 1, y0 + 2}}, // south
		{{x0, y0 - 1}, {x0 + 1, y0 - 1}}, // north
	}
	deg := 0
	for _, s := range sides {
		v := side(r, s[0], s[1])
		if v < 0 {
			return -1
		}
		deg += v
	}
	return deg
}

func main() {
	rs := td.Load(os.Args[1])
	class, resid, walls, deg, parity, offs, zone := newTab(), newTab(), newTab(), newTab(), newTab(), newTab(), newTab()
	// floor share per residue (lattice phase check), eligible seen cells
	var fl, seen [4][4]int
	type pairRec struct {
		round  string
		a, b   td.Known
		ka, kb string
	}
	var blockPairs []pairRec
	nBlocksWithTrap := 0
	for _, r := range rs {
		for y := 0; y < r.Size; y++ {
			for x := 0; x < r.Size; x++ {
				c := Cell{x, y}
				l := r.At(c)
				if l == td.Unseen || !r.Eligible(c) {
					continue
				}
				seen[td.Mod4(x)][td.Mod4(y)]++
				if l == td.Floor {
					fl[td.Mod4(x)][td.Mod4(y)]++
				}
			}
		}
		type kt struct {
			k    td.Known
			kind string
		}
		var traps []kt
		for _, k := range r.Hatches {
			traps = append(traps, kt{k, "H"})
		}
		for _, k := range r.TPs {
			traps = append(traps, kt{k, "T"})
		}
		blocks := map[[2]int][]kt{}
		for _, k := range traps {
			if r.Eligible(k.k.Cell) {
				b := td.Block(k.k.Cell)
				blocks[b] = append(blocks[b], k)
			}
		}
		nBlocksWithTrap += len(blocks)
		for _, v := range blocks {
			for i := 0; i < len(v); i++ {
				for j := i + 1; j < len(v); j++ {
					blockPairs = append(blockPairs, pairRec{r.ID, v[i].k, v[j].k, v[i].kind, v[j].kind})
				}
			}
		}
		for _, e := range r.Entries {
			if !r.Eligible(e.Cell) {
				continue
			}
			c := e.Cell
			zone.add(r.Zone(c), e)
			cl := string(td.Class(c))
			class.add(cl, e)
			resid.add(fmt.Sprintf("x%d y%d (%s)", td.Mod4(c[0]), td.Mod4(c[1]), cl), e)
			parity.add(fmt.Sprintf("x%%2=%d y%%2=%d", td.Mod4(c[0])%2, td.Mod4(c[1])%2), e)
			nw, unk := 0, 0
			for _, n := range [4]Cell{{c[0] + 1, c[1]}, {c[0] - 1, c[1]}, {c[0], c[1] + 1}, {c[0], c[1] - 1}} {
				switch r.At(n) {
				case td.Wall:
					nw++
				case td.Unseen:
					unk++
				}
			}
			if unk > 0 {
				walls.add(cl+" walls=unknown", e)
			} else {
				walls.add(fmt.Sprintf("%s walls=%d", cl, nw), e)
			}
			if cl == "R" {
				d := roomDegree(r, c)
				if d < 0 {
					deg.add("room degree unknown", e)
				} else {
					deg.add(fmt.Sprintf("room degree %d", d), e)
				}
			}
			// offset from the nearest other trap (whole round, Chebyshev <= 4)
			best, bo := 99, ""
			for _, k := range traps {
				if k.k.Cell == c {
					continue
				}
				d := td.Cheb(c, k.k.Cell)
				if d < best {
					dx, dy := td.Abs(c[0]-k.k.Cell[0]), td.Abs(c[1]-k.k.Cell[1])
					if dx < dy {
						dx, dy = dy, dx
					}
					best, bo = d, fmt.Sprintf("(%d,%d)", dx, dy)
				}
			}
			if best <= 4 {
				offs.add(bo, e)
			}
		}
	}
	fmt.Println("## lattice phase check: floor share of seen eligible cells by (x mod 4, y mod 4)")
	fmt.Println("y\\x\t0\t1\t2\t3")
	for y := 0; y < 4; y++ {
		fmt.Printf("%d", y)
		for x := 0; x < 4; x++ {
			fmt.Printf("\t%.3f", float64(fl[x][y])/float64(seen[x][y]))
		}
		fmt.Println()
	}
	fmt.Println()
	zone.print("first entries by zone")
	class.print("by lattice class (R room, G passage, P pillar)")
	resid.print("by residue (x mod 4, y mod 4)")
	parity.print("by coordinate parity")
	walls.print("by class and number of wall neighbours (4-neighbourhood, whole-round terrain)")
	deg.print("room cells by room degree (open sides; 1 = dead end)")
	offs.print("offset (|dx|,|dy|) sorted, larger first, from the nearest other known trap (hatch or teleport, whole round), Chebyshev <= 4")
	fmt.Printf("## 4×4 lattice blocks (room + east/south passage + pillar) holding known traps: %d blocks, %d pairs in a shared block\n", nBlocksWithTrap, len(blockPairs))
	for _, p := range blockPairs {
		fmt.Printf("%s\t%s[%d,%d] t%d\t%s[%d,%d] t%d\tcheb %d\n", p.round, p.ka, p.a.Cell[0], p.a.Cell[1], p.a.Turn, p.kb, p.b.Cell[0], p.b.Cell[1], p.b.Turn, td.Cheb(p.a.Cell, p.b.Cell))
	}
}
