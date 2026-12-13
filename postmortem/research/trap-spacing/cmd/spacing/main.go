// spacing (Q1): trap-to-trap distances vs a walked-cells null.
//
// Per round, the known traps in the eligible zones (mid / inner ring / inner,
// i.e. not the outer ring, spawn band or exit) are compared with the same
// number of cells drawn uniformly at random, without replacement, from the
// eligible cells our mice walked in that round (a trap is only ever known
// where we walked). Statistic: number of trap pairs at each distance d, pooled
// over rounds; observed vs the Monte Carlo null (mean, 2.5–97.5 %, one-sided
// p). Also the nearest-neighbour distance per trap and the distance from each
// trap to the nearest known ball-lane cell (null: all walked cells).
//
// go run ./cmd/spacing <cache.gob> [sims]
package main

import (
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"

	"ra/td"
)

type Cell = td.Cell

const maxD = 20

type pairHist [maxD + 1]int

// pairs adds pair counts between a and b (same set if same) by metric.
func pairs(h *pairHist, a, b []Cell, same bool, f func(x, y Cell) int) {
	for i := range a {
		j0 := 0
		if same {
			j0 = i + 1
		}
		for j := j0; j < len(b); j++ {
			d := f(a[i], b[j])
			if d <= maxD {
				h[d]++
			}
		}
	}
}

// nn adds each a-cell's nearest-neighbour distance (to b, excluding itself if same).
func nn(h *pairHist, a, b []Cell, same bool, f func(x, y Cell) int) {
	for i := range a {
		best := 1 << 30
		for j := range b {
			if same && i == j {
				continue
			}
			if d := f(a[i], b[j]); d < best {
				best = d
			}
		}
		if best <= maxD {
			h[best]++
		}
	}
}

type rd struct {
	id   string
	w    []Cell
	h, t []Cell
	lane map[Cell]bool
}

func main() {
	rs := td.Load(os.Args[1])
	sims := 1000
	if len(os.Args) > 2 {
		sims, _ = strconv.Atoi(os.Args[2])
	}
	var data []rd
	nh, nt, overlap := 0, 0, 0
	for _, r := range rs {
		d := rd{id: r.ID, lane: map[Cell]bool{}}
		inW := map[Cell]bool{}
		for _, c := range r.Walked {
			if r.Eligible(c) {
				d.w = append(d.w, c)
				inW[c] = true
			}
		}
		hs := map[Cell]bool{}
		for _, k := range r.Hatches {
			if inW[k.Cell] {
				d.h = append(d.h, k.Cell)
				hs[k.Cell] = true
			}
		}
		for _, k := range r.TPs {
			if inW[k.Cell] {
				d.t = append(d.t, k.Cell)
				if hs[k.Cell] {
					overlap++
				}
			}
		}
		for _, l := range r.Lanes {
			for _, c := range l.Cells() {
				d.lane[c] = true
			}
		}
		nh += len(d.h)
		nt += len(d.t)
		data = append(data, d)
	}
	fmt.Printf("rounds %d, eligible known hatches %d, teleports %d, cells both hatch and teleport %d, sims %d\n\n", len(data), nh, nt, overlap, sims)

	type kind struct {
		name string
		a, b func(d rd) []Cell
		same bool
	}
	H := func(d rd) []Cell { return d.h }
	T := func(d rd) []Cell { return d.t }
	kinds := []kind{{"hatch-hatch", H, H, true}, {"hatch-teleport", H, T, false}, {"teleport-teleport", T, T, true}}

	rng := rand.New(rand.NewSource(1))
	for _, m := range td.Metrics {
		// observed
		obsP := make([]pairHist, len(kinds))
		obsN := make([]pairHist, len(kinds))
		for _, d := range data {
			for i, k := range kinds {
				pairs(&obsP[i], k.a(d), k.b(d), k.same, m.F)
				nn(&obsN[i], k.a(d), k.b(d), k.same, m.F)
			}
		}
		// null
		simP := make([][]pairHist, len(kinds))
		simN := make([][]pairHist, len(kinds))
		for i := range kinds {
			simP[i] = make([]pairHist, sims)
			simN[i] = make([]pairHist, sims)
		}
		for s := 0; s < sims; s++ {
			for _, d := range data {
				perm := rng.Perm(len(d.w))
				sd := rd{}
				for i := 0; i < len(d.h); i++ {
					sd.h = append(sd.h, d.w[perm[i]])
				}
				for i := len(d.h); i < len(d.h)+len(d.t) && i < len(perm); i++ {
					sd.t = append(sd.t, d.w[perm[i]])
				}
				for i, k := range kinds {
					pairs(&simP[i][s], k.a(sd), k.b(sd), k.same, m.F)
					nn(&simN[i][s], k.a(sd), k.b(sd), k.same, m.F)
				}
			}
		}
		for i, k := range kinds {
			fmt.Printf("## %s, metric %s: pairs at distance d (cumulative pairs at <= d in brackets)\n", k.name, m.Name)
			report(obsP[i], simP[i])
			fmt.Printf("## %s, metric %s: nearest-neighbour distance per trap (first set to second)\n", k.name, m.Name)
			report(obsN[i], simN[i])
		}
	}

	// distance to the nearest ball-lane cell (Chebyshev), exact null over walked cells
	fmt.Println("## distance from trap to the nearest ball-lane cell (Chebyshev; 0 = on a lane), null = all eligible walked cells of the round")
	fmt.Println("d\thatches\texp_hatches\tteleports\texp_teleports\twalked_cells")
	var oh, ot, eh, et, wc [12]float64
	for _, d := range data {
		var lanes []Cell
		for c := range d.lane {
			lanes = append(lanes, c)
		}
		dist := func(c Cell) int {
			b := 11
			for _, l := range lanes {
				if x := td.Cheb(c, l); x < b {
					b = x
				}
			}
			return b
		}
		var frac [12]float64
		for _, c := range d.w {
			frac[dist(c)]++
		}
		for i := range frac {
			wc[i] += frac[i]
			frac[i] /= float64(len(d.w))
			eh[i] += frac[i] * float64(len(d.h))
			et[i] += frac[i] * float64(len(d.t))
		}
		for _, c := range d.h {
			oh[dist(c)]++
		}
		for _, c := range d.t {
			ot[dist(c)]++
		}
	}
	for i := 0; i < 12; i++ {
		lab := strconv.Itoa(i)
		if i == 11 {
			lab = ">10"
		}
		fmt.Printf("%s\t%.0f\t%.1f\t%.0f\t%.1f\t%.0f\n", lab, oh[i], eh[i], ot[i], et[i], wc[i])
	}
}

func report(obs pairHist, sim []pairHist) {
	fmt.Println("d\tobserved\tnull_mean\tnull_2.5%\tnull_97.5%\tP(null<=obs)\tP(null>=obs)\tcum_obs\tcum_null_mean")
	co, cn := 0, 0.0
	for d := 1; d <= maxD; d++ {
		var v []int
		sum := 0
		le, ge := 0, 0
		for _, s := range sim {
			v = append(v, s[d])
			sum += s[d]
			if s[d] <= obs[d] {
				le++
			}
			if s[d] >= obs[d] {
				ge++
			}
		}
		sort.Ints(v)
		n := len(v)
		mean := float64(sum) / float64(n)
		co += obs[d]
		cn += mean
		fmt.Printf("%d\t%d\t%.1f\t%d\t%d\t%.3f\t%.3f\t%d\t%.1f\n", d, obs[d], mean, v[n*25/1000], v[n*975/1000], float64(le)/float64(n), float64(ge)/float64(n), co, cn)
	}
	fmt.Println()
}
