// maze-symmetry: is a map a dihedral image / lattice shift of itself
// (within-map) or of another map (cross-map)? And polar k-fold symmetry.
// go run ./cmd/maze-symmetry out/maze.gob
//
// Unit = passage block (2x2 cells between two rooms) in the interior (inner
// and mid bands), state open/closed by maze.PassageState on the map's final
// observed terrain (reused-map groups merged). Block coordinates relative
// to the centre room block; dihedral elements act about it, shifts are
// multiples of 2 blocks (4 cells) in [-4,4], so lattice is preserved and
// passages map to passages. Within-map pairs that map a unit to itself are
// skipped. kappa = (agree - chance) / (1 - chance), chance from marginals.
//
// Polar: for every interior observed cell (any class) and rotation angle a
// in 1..359 deg about the centre, compare with the cell nearest to the
// rotated point. Peaks of agreement above the median over angles would
// reveal k-fold rotational structure.
package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"sync"

	"ra/maze"
)

const R = 220 // block half-range

type unit struct {
	u, v int
	s    uint8
}

type grid struct {
	id    string
	units []unit
	g     []uint8
}

func (g *grid) at(u, v int) uint8 {
	if u < -R || u > R || v < -R || v > R {
		return 0
	}
	return g.g[(v+R)*(2*R+1)+u+R]
}

var Ls = [8][4]int{{1, 0, 0, 1}, {-1, 0, 0, 1}, {1, 0, 0, -1}, {-1, 0, 0, -1}, {0, 1, 1, 0}, {0, -1, -1, 0}, {0, -1, 1, 0}, {0, 1, -1, 0}}
var Lname = [8]string{"id", "mirrorX", "mirrorY", "rot180", "diag", "antidiag", "rot90", "rot270"}

type res struct{ L, tx, ty, n, ag, oa, ob int }

func (r res) agree() float64 { return float64(r.ag) / float64(r.n) }
func (r res) kappa() float64 {
	if r.n == 0 {
		return 0
	}
	pa, pb := float64(r.oa)/float64(r.n), float64(r.ob)/float64(r.n)
	c := pa*pb + (1-pa)*(1-pb)
	if c >= 1 {
		return 0
	}
	return (r.agree() - c) / (1 - c)
}

func build(r *maze.Round) *grid {
	g := &grid{id: r.ID, g: make([]uint8, (2*R+1)*(2*R+1))}
	b := r.Blocks()
	K := func(x, y int) uint8 { return r.At(x, y) }
	bc := r.BC()
	for by := 0; by < b.N; by++ {
		for bx := 0; bx < b.N; bx++ {
			if maze.BlockKind(bx, by) != 'G' {
				continue
			}
			bd := r.BandOfBlock(bx, by)
			if bd != "inner" && bd != "mid" {
				continue
			}
			s := maze.PassageState(K, bx, by)
			if s == 0 {
				continue
			}
			u, v := bx-bc, by-bc
			g.units = append(g.units, unit{u, v, s})
			g.g[(v+R)*(2*R+1)+u+R] = s
		}
	}
	return g
}

func compare(A, B *grid, L, tx, ty int, self bool) res {
	m := Ls[L]
	o := res{L: L, tx: tx, ty: ty}
	for _, c := range A.units {
		u, v := m[0]*c.u+m[1]*c.v+tx, m[2]*c.u+m[3]*c.v+ty
		if self && u == c.u && v == c.v {
			continue
		}
		lb := B.at(u, v)
		if lb == 0 {
			continue
		}
		o.n++
		if lb == c.s {
			o.ag++
		}
		if c.s == 1 {
			o.oa++
		}
		if lb == 1 {
			o.ob++
		}
	}
	return o
}

func search(A, B *grid, self bool) (best res, all []res) {
	best.n = -1
	for L := 0; L < 8; L++ {
		for tx := -4; tx <= 4; tx += 2 {
			for ty := -4; ty <= 4; ty += 2 {
				if self && L == 0 && tx == 0 && ty == 0 {
					continue
				}
				r := compare(A, B, L, tx, ty, self)
				all = append(all, r)
				if r.n >= 30 && (best.n < 0 || r.kappa() > best.kappa()) {
					best = r
				}
			}
		}
	}
	return
}

func main() {
	maps := maze.Maps(maze.Load(os.Args[1]))
	var gs []*grid
	tot := 0
	for _, r := range maps {
		g := build(r)
		gs = append(gs, g)
		tot += len(g.units)
	}
	fmt.Printf("# %d maps, %d interior passage units with known state\n", len(gs), tot)

	fmt.Println("\n## within-map, pooled over maps, per transform (shift in blocks; 2 blocks = 4 cells)")
	pool := map[[3]int]*res{}
	for _, g := range gs {
		_, all := search(g, g, true)
		for _, r := range all {
			k := [3]int{r.L, r.tx, r.ty}
			if pool[k] == nil {
				pool[k] = &res{L: r.L, tx: r.tx, ty: r.ty}
			}
			p := pool[k]
			p.n += r.n
			p.ag += r.ag
			p.oa += r.oa
			p.ob += r.ob
		}
	}
	var ps []res
	for _, p := range pool {
		ps = append(ps, *p)
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].kappa() > ps[j].kappa() })
	fmt.Println("L\ttx\tty\tpairs\tagree\tkappa")
	for i, r := range ps {
		if i < 8 || (r.tx == 0 && r.ty == 0) || i >= len(ps)-3 {
			fmt.Printf("%s\t%d\t%d\t%d\t%.3f\t%+.3f\n", Lname[r.L], r.tx, r.ty, r.n, r.agree(), r.kappa())
		}
	}
	fmt.Println("\n## within-map best transform per map (n>=30 unit pairs)")
	for _, g := range gs {
		b, _ := search(g, g, true)
		if b.n < 0 {
			continue
		}
		fmt.Printf("%s\t%s(%d,%d)\tn=%d\tagree=%.3f\tkappa=%+.2f\n", g.id, Lname[b.L], b.tx, b.ty, b.n, b.agree(), b.kappa())
	}

	fmt.Println("\n## cross-map: identity (no transform), and best of 200 transforms per pair (n>=30)")
	type pr struct {
		a, b string
		id   res
		best res
	}
	var prs []pr
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan bool, 16)
	for i := range gs {
		for j := i + 1; j < len(gs); j++ {
			wg.Add(1)
			sem <- true
			go func(i, j int) {
				defer wg.Done()
				defer func() { <-sem }()
				b, _ := search(gs[i], gs[j], false)
				id := compare(gs[i], gs[j], 0, 0, 0, false)
				mu.Lock()
				prs = append(prs, pr{gs[i].id, gs[j].id, id, b})
				mu.Unlock()
			}(i, j)
		}
	}
	wg.Wait()
	var idp res
	hist := map[int]int{}
	nb := 0
	for _, p := range prs {
		idp.n += p.id.n
		idp.ag += p.id.ag
		idp.oa += p.id.oa
		idp.ob += p.id.ob
		if p.best.n >= 30 {
			nb++
			hist[int(math.Floor(p.best.kappa()*10))]++
		}
	}
	fmt.Printf("identity, pooled over %d map pairs: %d unit pairs, agree %.3f, kappa %+.3f\n", len(prs), idp.n, idp.agree(), idp.kappa())
	fmt.Printf("pairs with some transform at n>=30: %d; histogram of best kappa:\n", nb)
	for k := -10; k <= 10; k++ {
		if hist[k] > 0 {
			fmt.Printf("  [%.1f,%.1f): %d\n", float64(k)/10, float64(k+1)/10, hist[k])
		}
	}
	sort.Slice(prs, func(i, j int) bool { return prs[i].best.kappa() > prs[j].best.kappa() })
	fmt.Println("top 10 pairs by best kappa:")
	for i := 0; i < 10; i++ {
		p := prs[i]
		fmt.Printf("  %s %s %s(%d,%d) n=%d agree=%.3f kappa=%+.2f\n", p.a, p.b, Lname[p.best.L], p.best.tx, p.best.ty, p.best.n, p.best.agree(), p.best.kappa())
	}

	// polar rotation, cell level
	fmt.Println("\n## polar rotation by a degrees, cell level, interior cells, pooled over maps")
	type pa struct{ n, ag int }
	ang := make([]pa, 360)
	var wg2 sync.WaitGroup
	var mu2 sync.Mutex
	for _, r := range maps {
		wg2.Add(1)
		go func(r *maze.Round) {
			defer wg2.Done()
			loc := make([]pa, 360)
			c := r.C()
			for i, l := range r.Lab {
				if l == 0 {
					continue
				}
				x, y := i%r.Size, i/r.Size
				d := r.Dist(x, y)
				if d < 12 || d >= r.Outer()-9 || math.Abs(d-r.Inner()) <= 10 {
					continue
				}
				for a := 1; a < 360; a++ {
					s, co := math.Sincos(float64(a) * math.Pi / 180)
					dx, dy := float64(x)-c, float64(y)-c
					nx := int(math.Round(c + co*dx - s*dy))
					ny := int(math.Round(c + s*dx + co*dy))
					lb := r.At(nx, ny)
					if lb == 0 {
						continue
					}
					loc[a].n++
					if lb == l {
						loc[a].ag++
					}
				}
			}
			mu2.Lock()
			for a := range ang {
				ang[a].n += loc[a].n
				ang[a].ag += loc[a].ag
			}
			mu2.Unlock()
		}(r)
	}
	wg2.Wait()
	var ags []float64
	for a := 1; a < 360; a++ {
		ags = append(ags, float64(ang[a].ag)/float64(ang[a].n))
	}
	sorted := append([]float64{}, ags...)
	sort.Float64s(sorted)
	med := sorted[len(sorted)/2]
	fmt.Printf("median agreement over angles %.4f (min %.4f, max %.4f)\n", med, sorted[0], sorted[len(sorted)-1])
	type ap struct {
		a  int
		ag float64
		n  int
	}
	var aps []ap
	for a := 1; a < 360; a++ {
		aps = append(aps, ap{a, ags[a-1], ang[a].n})
	}
	sort.Slice(aps, func(i, j int) bool { return aps[i].ag > aps[j].ag })
	fmt.Println("top 12 angles:")
	for i := 0; i < 12; i++ {
		fmt.Printf("  %d deg: agree %.4f on %d pairs\n", aps[i].a, aps[i].ag, aps[i].n)
	}
	for _, a := range []int{30, 45, 60, 72, 90, 120, 180} {
		fmt.Printf("  at %d deg: agree %.4f on %d pairs\n", a, ags[a-1], ang[a].n)
	}
}
