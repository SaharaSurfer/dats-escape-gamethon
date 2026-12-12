// analyze: cheese / gear / bag marginal-value tables from the mouse-turn panel.
// go run . <paneldir> <outdir>
package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type row struct {
	round                                    string
	trip, tripStart                          int
	mouse                                    string
	turn, age, hp, cheese, coins             int
	boots, belt, armor, cap, speed           int
	dist                                     float64
	zone                                     string
	squad, squadN0, endTurn                  int
	endCause                                 string
	surv50, surv100, surv200                 int
	futMin                                   float64
	reachIring, evac, coinsDeliv             int
	evHatch, evBall, evHit, evTp             int
	evPickCheese, evPickCoin, evPickGear     int
	evPickBag, evAte, evCapSave, evArmorSav  int
	evLeft                                   int
	nearCheese, nearCoin, nearBag, enemyNear int
	band                                     string // O M I C (outer/mid/inner third of the ring, centre)
}

type life struct {
	key  string
	rows []*row
	idx  map[int]int // turn -> index
}

var out string

func main() {
	panel, outDir := os.Args[1], os.Args[2]
	out = outDir
	os.MkdirAll(out, 0o755)
	rows := readMT(filepath.Join(panel, "mt.tsv"))
	fmt.Fprintln(os.Stderr, "rows", len(rows))
	// per-round ring radii from zone labels
	type rad struct{ oring, iring float64 }
	rads := map[string]*rad{}
	for _, r := range rows {
		rd := rads[r.round]
		if rd == nil {
			rd = &rad{oring: 1e9, iring: 0}
			rads[r.round] = rd
		}
		if r.zone == "oring" && r.dist < rd.oring {
			rd.oring = r.dist
		}
		if r.zone == "iring" && r.dist > rd.iring {
			rd.iring = r.dist
		}
	}
	for _, r := range rows {
		rd := rads[r.round]
		if rd.iring == 0 { // no iring rows seen; assume ratio 0.5
			rd.iring = rd.oring / 2
		}
		switch {
		case r.zone == "inner" || r.zone == "exit":
			r.band = "C"
		default:
			f := (r.dist - rd.iring) / (rd.oring - rd.iring)
			switch {
			case f > 0.66:
				r.band = "O"
			case f > 0.33:
				r.band = "M"
			default:
				r.band = "I"
			}
		}
	}
	lives := map[string]*life{}
	var lifeOrder []string
	byTT := map[string][]*row{} // round/trip/turn -> rows
	for _, r := range rows {
		k := r.round + "/" + strconv.Itoa(r.trip) + "/" + r.mouse
		l := lives[k]
		if l == nil {
			l = &life{key: k, idx: map[int]int{}}
			lives[k] = l
			lifeOrder = append(lifeOrder, k)
		}
		l.idx[r.turn] = len(l.rows)
		l.rows = append(l.rows, r)
		tk := r.round + "/" + strconv.Itoa(r.trip) + "/" + strconv.Itoa(r.turn)
		byTT[tk] = append(byTT[tk], r)
	}
	fmt.Fprintln(os.Stderr, "lives", len(lives))

	q1aCounterfactual(lives, lifeOrder)
	q1bPooled(rows)
	q1bMatched(byTT)
	q1cCheeseLifecycle(lives, lifeOrder)
	q2Cap(lives, lifeOrder)
	q3Armor(rows, lives, lifeOrder)
	q4Boots(rows, lives, byTT)
	q5Belt(lives, lifeOrder)
	q7Detour(lives, lifeOrder, byTT)
	q8Extras(panel, lives, lifeOrder, rows)
	q9EatValue(lives, lifeOrder)
}

// ---------- helpers

func hpBucket(hp int) string {
	switch {
	case hp <= 50:
		return "a<=50"
	case hp <= 75:
		return "b51-75"
	case hp < 100:
		return "c76-99"
	default:
		return "d100"
	}
}

func cheeseBucket(c int) string {
	switch {
	case c == 0:
		return "0"
	case c == 1:
		return "1"
	default:
		return "2+"
	}
}

func turnBucket(t int) string {
	switch {
	case t <= 300:
		return "t<=300"
	case t <= 600:
		return "t301-600"
	default:
		return "t>600"
	}
}

func dmgOf(cause string) int {
	switch cause {
	case "hatch":
		return 50
	case "ball":
		return 75
	}
	return 0
}

func w(name string) *bufio.Writer {
	f, err := os.Create(filepath.Join(out, name))
	if err != nil {
		panic(err)
	}
	return bufio.NewWriter(f)
}

func readMT(path string) []*row {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	sc.Scan() // header
	var rows []*row
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if len(p) < 43 {
			continue
		}
		ai := func(i int) int { v, _ := strconv.Atoi(p[i]); return v }
		af := func(i int) float64 { v, _ := strconv.ParseFloat(p[i], 64); return v }
		r := &row{round: p[0], trip: ai(1), tripStart: ai(2), mouse: p[3], turn: ai(4), age: ai(5), hp: ai(6), cheese: ai(7), coins: ai(8),
			boots: ai(9), belt: ai(10), armor: ai(11), cap: ai(12), speed: ai(13), dist: af(14), zone: p[15], squad: ai(16), squadN0: ai(17), endTurn: ai(18), endCause: p[19],
			surv50: ai(20), surv100: ai(21), surv200: ai(22), futMin: af(23), reachIring: ai(24), evac: ai(25), coinsDeliv: ai(26),
			evHatch: ai(27), evBall: ai(28), evHit: ai(29), evTp: ai(30), evPickCheese: ai(31), evPickCoin: ai(32), evPickGear: ai(33), evPickBag: ai(34), evAte: ai(35), evCapSave: ai(36), evArmorSav: ai(37), evLeft: ai(38),
			nearCheese: ai(39), nearCoin: ai(40), nearBag: ai(41), enemyNear: ai(42)}
		rows = append(rows, r)
	}
	return rows
}

type agg struct {
	n     int
	sum   map[string]float64
	lives map[string]bool
	trips map[string]bool
}

func newAgg() *agg {
	return &agg{sum: map[string]float64{}, lives: map[string]bool{}, trips: map[string]bool{}}
}
func (a *agg) add(r *row, kv map[string]float64) {
	a.n++
	for k, v := range kv {
		a.sum[k] += v
	}
	a.lives[r.round+"/"+strconv.Itoa(r.trip)+"/"+r.mouse] = true
	a.trips[r.round+"/"+strconv.Itoa(r.trip)] = true
}

func sortedKeys[T any](m map[string]T) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func quantiles(xs []float64) (med, q25, q75, mean float64) {
	if len(xs) == 0 {
		return
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	q := func(p float64) float64 { return s[int(math.Min(float64(len(s)-1), math.Floor(p*float64(len(s)))))] }
	sum := 0.0
	for _, x := range s {
		sum += x
	}
	return q(0.5), q(0.25), q(0.75), sum / float64(len(s))
}

// ---------- Q1a: counterfactual deaths (uses the panel's death frames: last row of a life with a death cause)

func q1aCounterfactual(lives map[string]*life, order []string) {
	f := w("q1a_counterfactual.tsv")
	defer f.Flush()
	fd := w("q1a_deaths_detail.tsv")
	defer fd.Flush()
	fmt.Fprintln(fd, "round\ttrip\tmouse\tdeathTurn\tcause\thpBefore\thp2before\thp3before\tcheese\tbelt\tband\tsurv1cheese\tburst\tcap\tarmor")
	type cnt struct {
		n, cheese0, cheese0Surv1, cheese0Surv1Burst, cheesePos, cheesePosSurv1, cheesePosNoSurv int
	}
	byCause := map[string]*cnt{}
	byCauseBand := map[string]*cnt{}
	for _, k := range order {
		l := lives[k]
		last := l.rows[len(l.rows)-1]
		c := last.endCause
		if c != "hatch" && c != "ball" && c != "hit" {
			continue
		}
		dmg := dmgOf(c)
		if c == "hit" {
			dmg = last.hp // a hit death: damage >= hp; one cheese (+50) survives any single hit (max 50)
			if dmg > 50 {
				dmg = 50
			}
		}
		// would one cheese eaten before this turn have survived the killing blow?
		hpAfterCheese := last.hp + 50
		if hpAfterCheese > 100 {
			hpAfterCheese = 100
		}
		surv1 := hpAfterCheese > dmg
		if c == "hit" {
			surv1 = true
		}
		hp2, hp3 := -1, -1
		if n := len(l.rows); n >= 2 {
			hp2 = l.rows[n-2].hp
		}
		if n := len(l.rows); n >= 3 {
			hp3 = l.rows[n-3].hp
		}
		// burst: HP fell by >= 50 within the two frames before the death frame (little time to eat)
		burst := hp3 >= 0 && hp3-last.hp >= 50
		b := byCause[c]
		if b == nil {
			b = &cnt{}
			byCause[c] = b
		}
		bb := byCauseBand[c+"\t"+last.band]
		if bb == nil {
			bb = &cnt{}
			byCauseBand[c+"\t"+last.band] = bb
		}
		for _, x := range []*cnt{b, bb} {
			x.n++
			if last.cheese == 0 {
				x.cheese0++
				if surv1 {
					x.cheese0Surv1++
					if burst {
						x.cheese0Surv1Burst++
					}
				}
			} else {
				x.cheesePos++
				if surv1 {
					x.cheesePosSurv1++
				} else {
					x.cheesePosNoSurv++
				}
			}
		}
		fmt.Fprintf(fd, "%s\t%d\t%s\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%s\t%v\t%v\t%d\t%d\n", last.round, last.trip, last.mouse, last.turn, c, last.hp, hp2, hp3, last.cheese, last.belt, last.band, surv1, burst, last.cap, last.armor)
	}
	fmt.Fprintln(f, "cause\tband\tdeaths\tcheese0\tcheese0_surv_with_1_cheese\t..of_which_burst(>=50HP_lost_in_prev_2_frames)\tcheesePos(unused_cheese)\tcheesePos_would_survive_if_eaten(bot_gap)\tcheesePos_no_help")
	for _, c := range sortedKeys(byCause) {
		b := byCause[c]
		fmt.Fprintf(f, "%s\tALL\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", c, b.n, b.cheese0, b.cheese0Surv1, b.cheese0Surv1Burst, b.cheesePos, b.cheesePosSurv1, b.cheesePosNoSurv)
	}
	for _, c := range sortedKeys(byCauseBand) {
		b := byCauseBand[c]
		fmt.Fprintf(f, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", c, b.n, b.cheese0, b.cheese0Surv1, b.cheese0Surv1Burst, b.cheesePos, b.cheesePosSurv1, b.cheesePosNoSurv)
	}
}

// ---------- Q1b pooled survival by HP x cheese x band x turn bucket (rows sampled every 10 turns)

func q1bPooled(rows []*row) {
	f := w("q1b_surv_pooled.tsv")
	defer f.Flush()
	fmt.Fprintln(f, "band\tturnB\thpB\tcheeseB\trows\tlives\ttrips\tP_surv100\tP_surv200\tP_reachIring\tP_evac\tmeanSquad")
	g := map[string]*agg{}
	for _, r := range rows {
		if r.turn%10 != 0 || r.band == "C" {
			continue
		}
		k := r.band + "\t" + turnBucket(r.turn) + "\t" + hpBucket(r.hp) + "\t" + cheeseBucket(r.cheese)
		a := g[k]
		if a == nil {
			a = newAgg()
			g[k] = a
		}
		a.add(r, map[string]float64{"s100": float64(r.surv100), "s200": float64(r.surv200), "ri": float64(r.reachIring), "ev": float64(r.evac), "sq": float64(r.squad)})
	}
	for _, k := range sortedKeys(g) {
		a := g[k]
		n := float64(a.n)
		fmt.Fprintf(f, "%s\t%d\t%d\t%d\t%.3f\t%.3f\t%.3f\t%.3f\t%.2f\n", k, a.n, len(a.lives), len(a.trips), a.sum["s100"]/n, a.sum["s200"]/n, a.sum["ri"]/n, a.sum["ev"]/n, a.sum["sq"]/n)
	}
	// collapsed: hp x cheese only (all bands, all turns)
	f2 := w("q1b_surv_pooled_hp_cheese.tsv")
	defer f2.Flush()
	fmt.Fprintln(f2, "hpB\tcheeseB\trows\tlives\ttrips\tP_surv100\tP_surv200\tP_reachIring\tP_evac")
	g2 := map[string]*agg{}
	for _, r := range rows {
		if r.turn%10 != 0 || r.band == "C" {
			continue
		}
		k := hpBucket(r.hp) + "\t" + cheeseBucket(r.cheese)
		a := g2[k]
		if a == nil {
			a = newAgg()
			g2[k] = a
		}
		a.add(r, map[string]float64{"s100": float64(r.surv100), "s200": float64(r.surv200), "ri": float64(r.reachIring), "ev": float64(r.evac)})
	}
	for _, k := range sortedKeys(g2) {
		a := g2[k]
		n := float64(a.n)
		fmt.Fprintf(f2, "%s\t%d\t%d\t%d\t%.3f\t%.3f\t%.3f\t%.3f\n", k, a.n, len(a.lives), len(a.trips), a.sum["s100"]/n, a.sum["s200"]/n, a.sum["ri"]/n, a.sum["ev"]/n)
	}
}

// ---------- Q1b matched: same round/trip/turn, same HP bucket, same band; cheese 0 vs >=1 (and 1 vs 2+)

func q1bMatched(byTT map[string][]*row) {
	f := w("q1b_surv_matched.tsv")
	defer f.Flush()
	fmt.Fprintln(f, "comparison\tstratum\tpairs\tsquadTurns\ttrips\tmean_surv100_lo\tmean_surv100_hi\tdiff_surv100\tmean_reachIring_lo\tmean_reachIring_hi\tdiff_reachIring\tdiff_surv200\tdiff_evac")
	type acc struct {
		pairs, st                              int
		trips                                  map[string]bool
		s100lo, s100hi, rilo, rihi, s200d, evd float64
	}
	res := map[string]*acc{}
	get := func(k string) *acc {
		a := res[k]
		if a == nil {
			a = &acc{trips: map[string]bool{}}
			res[k] = a
		}
		return a
	}
	for tk, rs := range byTT {
		// sample every 5th turn to limit autocorrelation
		parts := strings.Split(tk, "/")
		turn, _ := strconv.Atoi(parts[2])
		if turn%5 != 0 {
			continue
		}
		trip := parts[0] + "/" + parts[1]
		for _, cmp := range []struct {
			name   string
			lo, hi func(c int) bool
		}{
			{"cheese0_vs_1plus", func(c int) bool { return c == 0 }, func(c int) bool { return c >= 1 }},
			{"cheese1_vs_2plus", func(c int) bool { return c == 1 }, func(c int) bool { return c >= 2 }},
		} {
			// group by hpBucket+band
			groups := map[string][]*row{}
			for _, r := range rs {
				if r.band == "C" {
					continue
				}
				groups[hpBucket(r.hp)+"\t"+r.band] = append(groups[hpBucket(r.hp)+"\t"+r.band], r)
			}
			for stratum, g := range groups {
				var los, his []*row
				for _, r := range g {
					if cmp.lo(r.cheese) {
						los = append(los, r)
					} else if cmp.hi(r.cheese) {
						his = append(his, r)
					}
				}
				if len(los) == 0 || len(his) == 0 {
					continue
				}
				// one pair per squad-turn-stratum: compare group means (weights each squad-turn equally)
				mean := func(xs []*row, f func(*row) int) float64 {
					s := 0.0
					for _, x := range xs {
						s += float64(f(x))
					}
					return s / float64(len(xs))
				}
				for _, key := range []string{cmp.name + "\t" + stratum, cmp.name + "\tALL\tALL", cmp.name + "\t" + strings.Split(stratum, "\t")[0] + "\tallBands", cmp.name + "\tallHP\t" + strings.Split(stratum, "\t")[1]} {
					a := get(key)
					a.pairs += len(los) * len(his)
					a.st++
					a.trips[trip] = true
					a.s100lo += mean(los, func(r *row) int { return r.surv100 })
					a.s100hi += mean(his, func(r *row) int { return r.surv100 })
					a.rilo += mean(los, func(r *row) int { return r.reachIring })
					a.rihi += mean(his, func(r *row) int { return r.reachIring })
					a.s200d += mean(his, func(r *row) int { return r.surv200 }) - mean(los, func(r *row) int { return r.surv200 })
					a.evd += mean(his, func(r *row) int { return r.evac }) - mean(los, func(r *row) int { return r.evac })
				}
			}
		}
	}
	for _, k := range sortedKeys(res) {
		a := res[k]
		n := float64(a.st)
		fmt.Fprintf(f, "%s\t%d\t%d\t%d\t%.3f\t%.3f\t%+.3f\t%.3f\t%.3f\t%+.3f\t%+.3f\t%+.4f\n", k, a.pairs, a.st, len(a.trips), a.s100lo/n, a.s100hi/n, (a.s100hi-a.s100lo)/n, a.rilo/n, a.rihi/n, (a.rihi-a.rilo)/n, a.s200d/n, a.evd/n)
	}
}

// ---------- Q1c cheese lifecycle: FIFO pickup->eat, fate of each cheese, HP at eat, slot use

func q1cCheeseLifecycle(lives map[string]*life, order []string) {
	f := w("q1c_cheese_lifecycle.txt")
	defer f.Flush()
	fe := w("q1c_cheese_units.tsv")
	defer fe.Flush()
	fmt.Fprintln(fe, "round\ttrip\tmouse\tpickTurn\tpickBand\tslot\tfate\tfateTurn\tdelay\thpAtEat\tendCause")
	var delays []float64
	fate := map[string]int{}
	fateBySlot := map[string]int{}
	eatHP := map[int]int{}
	eatsPerLife := map[int]int{}
	picksPerLife := map[int]int{}
	maxHeldPerLife := map[int]int{}
	iringCheese := map[int]int{}
	iringN := 0
	var evacCheeseAtIring []int
	lifeN := 0
	deadWithCheese := 0
	deadWithCheeseUnits := 0
	eatByBand := map[string]int{}
	pickByBand := map[string]int{}
	// eat at HP>50 counts (wasted healing)
	wasteHP := 0
	eats := 0
	for _, k := range order {
		l := lives[k]
		lifeN++
		type unit struct {
			pickTurn int
			band     string
			slot     int
		}
		var held []unit
		picks, ate, maxHeld := 0, 0, 0
		seenIring := false
		for i, r := range l.rows {
			var prevCheese int
			if i > 0 {
				prevCheese = l.rows[i-1].cheese
			}
			// eats happen before pickups in the same turn (eat is a command; pickup during move)
			if r.evAte > 0 {
				for j := 0; j < r.evAte && len(held) > 0; j++ {
					u := held[0]
					held = held[1:]
					d := float64(r.turn - u.pickTurn)
					delays = append(delays, d)
					fate["eaten"]++
					fateBySlot[fmt.Sprintf("slot%d_eaten", u.slot)]++
					eatByBand[r.band]++
					hpB := -1
					if i > 0 {
						hpB = l.rows[i-1].hp
					}
					eatHP[hpB]++
					if hpB > 50 {
						wasteHP += 100 - hpB - 50 + 0 // HP overheal = (hpB+50)-100
					}
					eats++
					fmt.Fprintf(fe, "%s\t%d\t%s\t%d\t%s\t%d\teaten\t%d\t%.0f\t%d\t%s\n", r.round, r.trip, r.mouse, u.pickTurn, u.band, u.slot, r.turn, d, hpB, r.endCause)
					ate++
				}
			}
			// pickups: evPickCheese, or bag cheese -> use state delta to be robust
			gained := r.cheese - (prevCheese - r.evAte)
			if i == 0 {
				gained = r.cheese
			}
			for j := 0; j < gained; j++ {
				picks++
				held = append(held, unit{r.turn, r.band, len(held) + 1})
				pickByBand[r.band]++
			}
			if r.cheese > maxHeld {
				maxHeld = r.cheese
			}
			if !seenIring && (r.zone == "iring" || r.zone == "inner" || r.zone == "exit") {
				seenIring = true
				iringCheese[r.cheese]++
				iringN++
				if r.endCause == "evac" {
					evacCheeseAtIring = append(evacCheeseAtIring, r.cheese)
				}
			}
		}
		last := l.rows[len(l.rows)-1]
		for _, u := range held {
			ft := "end_" + last.endCause
			fate[ft]++
			fateBySlot[fmt.Sprintf("slot%d_%s", u.slot, ft)]++
			fmt.Fprintf(fe, "%s\t%d\t%s\t%d\t%s\t%d\t%s\t%d\t%d\t-1\t%s\n", last.round, last.trip, last.mouse, u.pickTurn, u.band, u.slot, ft, last.turn, last.turn-u.pickTurn, last.endCause)
		}
		if (last.endCause == "hatch" || last.endCause == "ball" || last.endCause == "hit" || last.endCause == "stay") && len(held) > 0 {
			deadWithCheese++
			deadWithCheeseUnits += len(held)
		}
		eatsPerLife[ate]++
		picksPerLife[picks]++
		maxHeldPerLife[maxHeld]++
	}
	med, q25, q75, mean := quantiles(delays)
	fmt.Fprintf(f, "lives=%d\n", lifeN)
	fmt.Fprintf(f, "cheese units picked (state delta): %d; eaten %d; delay pickup->eat turns: median %.0f q25 %.0f q75 %.0f mean %.1f (n=%d)\n", sum(picksPerLifeW(picksPerLife)), fate["eaten"], med, q25, q75, mean, len(delays))
	fmt.Fprintf(f, "delay distribution: <=5:%d 6-20:%d 21-50:%d 51-100:%d >100:%d\n", cntRange(delays, 0, 5), cntRange(delays, 6, 20), cntRange(delays, 21, 50), cntRange(delays, 51, 100), cntRange(delays, 101, 1e9))
	fmt.Fprintln(f, "fate of each picked cheese unit:")
	for _, k := range sortedKeys(fate) {
		fmt.Fprintf(f, "  %s\t%d\n", k, fate[k])
	}
	fmt.Fprintln(f, "fate by slot (slot = number held after pickup):")
	for _, k := range sortedKeys(fateBySlot) {
		fmt.Fprintf(f, "  %s\t%d\n", k, fateBySlot[k])
	}
	fmt.Fprintf(f, "lives that died with cheese in pocket: %d (units %d)\n", deadWithCheese, deadWithCheeseUnits)
	fmt.Fprintln(f, "HP before eating (frame before):")
	for _, hp := range sortedInts(eatHP) {
		fmt.Fprintf(f, "  hp=%d\t%d\n", hp, eatHP[hp])
	}
	fmt.Fprintf(f, "eats=%d; eats at HP>50 (overheal): %d\n", eats, countOver50(eatHP))
	fmt.Fprintln(f, "eats per life:")
	for _, k := range sortedInts(eatsPerLife) {
		fmt.Fprintf(f, "  ate=%d\t%d\n", k, eatsPerLife[k])
	}
	fmt.Fprintln(f, "picks per life:")
	for _, k := range sortedInts(picksPerLife) {
		fmt.Fprintf(f, "  picks=%d\t%d\n", k, picksPerLife[k])
	}
	fmt.Fprintln(f, "max cheese held per life:")
	for _, k := range sortedInts(maxHeldPerLife) {
		fmt.Fprintf(f, "  maxHeld=%d\t%d\n", k, maxHeldPerLife[k])
	}
	fmt.Fprintf(f, "lives reaching iring/inner: %d; cheese in pocket at first iring frame:\n", iringN)
	for _, k := range sortedInts(iringCheese) {
		fmt.Fprintf(f, "  cheese=%d\t%d\n", k, iringCheese[k])
	}
	fmt.Fprintf(f, "evacuees' cheese at first iring frame: %v\n", evacCheeseAtIring)
	fmt.Fprintln(f, "pickups by band / eats by band:")
	for _, b := range []string{"O", "M", "I", "C"} {
		fmt.Fprintf(f, "  %s\tpick=%d\teat=%d\n", b, pickByBand[b], eatByBand[b])
	}
}

func picksPerLifeW(m map[int]int) []int {
	var xs []int
	for k, v := range m {
		xs = append(xs, k*v)
	}
	return xs
}
func sum(xs []int) int {
	s := 0
	for _, x := range xs {
		s += x
	}
	return s
}
func cntRange(xs []float64, lo, hi float64) int {
	n := 0
	for _, x := range xs {
		if x >= lo && x <= hi {
			n++
		}
	}
	return n
}
func countOver50(m map[int]int) int {
	n := 0
	for hp, c := range m {
		if hp > 50 {
			n += c
		}
	}
	return n
}
func sortedInts(m map[int]int) []int {
	var ks []int
	for k := range m {
		ks = append(ks, k)
	}
	sort.Ints(ks)
	return ks
}

// ---------- Q2 cap: acquisition -> consumption; capsave counterfactuals

func q2Cap(lives map[string]*life, order []string) {
	f := w("q2_cap.txt")
	defer f.Flush()
	fu := w("q2_cap_units.tsv")
	defer fu.Flush()
	fmt.Fprintln(fu, "round\ttrip\tmouse\tgetTurn\tgetBand\tgetHP\tfate\tfateTurn\tdelay\thpAtSave\tsaveKind\tendCause\tband\tdeathPrevented")
	fate := map[string]int{}
	fateByBand := map[string]int{}
	fateByTurnB := map[string]int{}
	var delays []float64
	saveHP := map[string]int{}
	savePrevDeath := map[string]int{}
	saveN := map[string]int{}
	for _, k := range order {
		l := lives[k]
		have := false
		getTurn, getHP := -1, -1
		getBand := ""
		for i, r := range l.rows {
			prevCap := 0
			if i > 0 {
				prevCap = l.rows[i-1].cap
			}
			if r.evCapSave > 0 {
				// cap consumed this turn; it existed before
				hpB := -1
				if i > 0 {
					hpB = l.rows[i-1].hp
				}
				kind := "hatch"
				if r.evBall > 0 && r.evHatch == 0 {
					kind = "ball"
				}
				dmg := dmgOf(kind)
				prevented := hpB >= 0 && hpB <= dmg
				key := kind + "/" + r.band
				saveN[key]++
				saveN[kind+"/ALL"]++
				saveN[kind+"/"+turnBucket(r.turn)]++
				if prevented {
					savePrevDeath[key]++
					savePrevDeath[kind+"/ALL"]++
					savePrevDeath[kind+"/"+turnBucket(r.turn)]++
				}
				saveHP[fmt.Sprintf("%s/hp%d", kind, hpB)]++
				if have {
					d := float64(r.turn - getTurn)
					delays = append(delays, d)
					fate["consumed"]++
					fateByBand[getBand+"/consumed"]++
					fateByTurnB[turnBucket(getTurn)+"/consumed"]++
					fmt.Fprintf(fu, "%s\t%d\t%s\t%d\t%s\t%d\tconsumed\t%d\t%.0f\t%d\t%s\t%s\t%s\t%v\n", r.round, r.trip, r.mouse, getTurn, getBand, getHP, r.turn, d, hpB, kind, r.endCause, r.band, prevented)
				}
				have = false
				if r.cap == 1 { // picked a new one same turn
					have, getTurn, getHP, getBand = true, r.turn, r.hp, r.band
				}
				continue
			}
			if !have && r.cap == 1 && (prevCap == 0 || i == 0) {
				have, getTurn, getHP, getBand = true, r.turn, r.hp, r.band
			}
		}
		if have {
			last := l.rows[len(l.rows)-1]
			ft := "end_" + last.endCause
			fate[ft]++
			fateByBand[getBand+"/"+ft]++
			fateByTurnB[turnBucket(getTurn)+"/"+ft]++
			fmt.Fprintf(fu, "%s\t%d\t%s\t%d\t%s\t%d\t%s\t%d\t%d\t-1\t-\t%s\t%s\tfalse\n", last.round, last.trip, last.mouse, getTurn, getBand, getHP, ft, last.turn, last.turn-getTurn, last.endCause, last.band)
		}
	}
	med, q25, q75, mean := quantiles(delays)
	fmt.Fprintln(f, "cap acquisitions (state 0->1) fate:")
	tot := 0
	for _, k := range sortedKeys(fate) {
		fmt.Fprintf(f, "  %s\t%d\n", k, fate[k])
		tot += fate[k]
	}
	fmt.Fprintf(f, "  total\t%d\tP(consumed)=%.3f\n", tot, float64(fate["consumed"])/float64(tot))
	fmt.Fprintf(f, "delay acquisition->consumed: median %.0f q25 %.0f q75 %.0f mean %.1f (n=%d)\n", med, q25, q75, mean, len(delays))
	fmt.Fprintln(f, "fate by acquisition band:")
	for _, k := range sortedKeys(fateByBand) {
		fmt.Fprintf(f, "  %s\t%d\n", k, fateByBand[k])
	}
	fmt.Fprintln(f, "fate by acquisition turn bucket:")
	for _, k := range sortedKeys(fateByTurnB) {
		fmt.Fprintf(f, "  %s\t%d\n", k, fateByTurnB[k])
	}
	fmt.Fprintln(f, "cap saves: n, of which immediate death prevented (hpBefore<=dmg):")
	for _, k := range sortedKeys(saveN) {
		fmt.Fprintf(f, "  %s\tsaves=%d\tdeathPrevented=%d\n", k, saveN[k], savePrevDeath[k])
	}
	fmt.Fprintln(f, "cap saves by HP before:")
	for _, k := range sortedKeys(saveHP) {
		fmt.Fprintf(f, "  %s\t%d\n", k, saveHP[k])
	}
}

// ---------- Q3 armor

func q3Armor(rows []*row, lives map[string]*life, order []string) {
	f := w("q3_armor.txt")
	defer f.Flush()
	// hits by band x age bucket, with armor-share of rows in same stratum (armor state in previous frame)
	type c struct{ hits, saves, rows, armorRows int }
	strat := map[string]*c{}
	get := func(k string) *c {
		x := strat[k]
		if x == nil {
			x = &c{}
			strat[k] = x
		}
		return x
	}
	ageB := func(a int) string {
		switch {
		case a <= 20:
			return "age<=20"
		case a <= 60:
			return "age21-60"
		case a <= 150:
			return "age61-150"
		}
		return "age>150"
	}
	for _, k := range order {
		l := lives[k]
		for i, r := range l.rows {
			prevArmor := 0
			if i > 0 {
				prevArmor = l.rows[i-1].armor
			}
			for _, key := range []string{r.band + "\t" + ageB(r.age), "ALL\t" + ageB(r.age), r.band + "\tALL", "ALL\tALL"} {
				x := get(key)
				x.rows++
				x.armorRows += prevArmor
				x.hits += r.evHit
				x.saves += r.evArmorSav
			}
		}
	}
	fmt.Fprintln(f, "band\tageB\trows\tarmorShare\thits(unarmored)\tarmorSaves\tsavesShareOfAttacks")
	for _, k := range sortedKeys(strat) {
		x := strat[k]
		att := x.hits + x.saves
		fmt.Fprintf(f, "%s\t%d\t%.3f\t%d\t%d\t%.3f\n", k, x.rows, float64(x.armorRows)/float64(x.rows), x.hits, x.saves, safeDiv(x.saves, att))
	}
	// armor acquisition fate
	fate := map[string]int{}
	var delays []float64
	for _, k := range order {
		l := lives[k]
		have := false
		getTurn := -1
		for i, r := range l.rows {
			prev := 0
			if i > 0 {
				prev = l.rows[i-1].armor
			}
			if r.evArmorSav > 0 {
				if have {
					fate["consumed"]++
					delays = append(delays, float64(r.turn-getTurn))
				}
				have = false
				if r.armor == 1 {
					have, getTurn = true, r.turn
				}
				continue
			}
			if !have && r.armor == 1 && (prev == 0 || i == 0) {
				have, getTurn = true, r.turn
			}
		}
		if have {
			fate["end_"+l.rows[len(l.rows)-1].endCause]++
		}
	}
	fmt.Fprintln(f, "\narmor acquisitions fate:")
	tot := 0
	for _, k := range sortedKeys(fate) {
		fmt.Fprintf(f, "  %s\t%d\n", k, fate[k])
		tot += fate[k]
	}
	med, q25, q75, mean := quantiles(delays)
	fmt.Fprintf(f, "  total %d P(consumed)=%.3f; delay median %.0f q25 %.0f q75 %.0f mean %.1f\n", tot, float64(fate["consumed"])/float64(tot), med, q25, q75, mean)
	// hit deaths: band and age distribution, armor at death
	hd := map[string]int{}
	for _, k := range order {
		l := lives[k]
		last := l.rows[len(l.rows)-1]
		if last.endCause == "hit" {
			hd[last.band+"\t"+ageB(last.age)+"\tarmor="+strconv.Itoa(last.armor)]++
		}
	}
	fmt.Fprintln(f, "\nhit deaths by band, age bucket, armor at last frame:")
	for _, k := range sortedKeys(hd) {
		fmt.Fprintf(f, "  %s\t%d\n", k, hd[k])
	}
}

func safeDiv(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

// ---------- Q4 boots: progress per 10 turns, pooled and matched

func q4Boots(rows []*row, lives map[string]*life, byTT map[string][]*row) {
	f := w("q4_boots.tsv")
	defer f.Flush()
	// progress over next 10 turns, excluding windows with a teleport
	prog := func(l *life, i int) (float64, bool) {
		r := l.rows[i]
		j, ok := l.idx[r.turn+10]
		if !ok {
			return 0, false
		}
		for k := i + 1; k <= j; k++ {
			if l.rows[k].evTp > 0 {
				return 0, false
			}
		}
		return r.dist - l.rows[j].dist, true
	}
	progOf := map[*row]float64{}
	for _, l := range lives {
		for i := range l.rows {
			if p, ok := prog(l, i); ok {
				progOf[l.rows[i]] = p
			}
		}
	}
	// pooled by speed x band
	type a struct {
		n   int
		sum float64
		lv  map[string]bool
	}
	pooled := map[string]*a{}
	for r, p := range progOf {
		if r.turn%5 != 0 || r.band == "C" {
			continue
		}
		k := fmt.Sprintf("speed=%d\tband=%s", r.speed, r.band)
		x := pooled[k]
		if x == nil {
			x = &a{lv: map[string]bool{}}
			pooled[k] = x
		}
		x.n++
		x.sum += p
		x.lv[r.round+"/"+strconv.Itoa(r.trip)+"/"+r.mouse] = true
	}
	fmt.Fprintln(f, "POOLED progress (dist decrease) over next 10 turns, by speed and band (rows sampled every 5 turns, teleport windows excluded)")
	fmt.Fprintln(f, "speed\tband\trows\tlives\tmeanProg10")
	for _, k := range sortedKeys(pooled) {
		x := pooled[k]
		fmt.Fprintf(f, "%s\t%d\t%d\t%.2f\n", k, x.n, len(x.lv), x.sum/float64(x.n))
	}
	// matched: same round/trip/turn, same band, boots vs no boots
	type m struct {
		st, pairs                                int
		trips                                    map[string]bool
		pb, pn, s100b, s100n, rib, rin, evb, evn float64
	}
	res := map[string]*m{}
	get := func(k string) *m {
		x := res[k]
		if x == nil {
			x = &m{trips: map[string]bool{}}
			res[k] = x
		}
		return x
	}
	for tk, rs := range byTT {
		parts := strings.Split(tk, "/")
		turn, _ := strconv.Atoi(parts[2])
		if turn%5 != 0 {
			continue
		}
		groups := map[string][]*row{}
		for _, r := range rs {
			if r.band == "C" {
				continue
			}
			groups[r.band] = append(groups[r.band], r)
		}
		for band, g := range groups {
			var b, n []*row
			for _, r := range g {
				if r.boots == 1 {
					b = append(b, r)
				} else {
					n = append(n, r)
				}
			}
			if len(b) == 0 || len(n) == 0 {
				continue
			}
			// progress means only over rows with a valid window
			meanP := func(xs []*row) (float64, bool) {
				s, c := 0.0, 0
				for _, x := range xs {
					if p, ok := progOf[x]; ok {
						s += p
						c++
					}
				}
				if c == 0 {
					return 0, false
				}
				return s / float64(c), true
			}
			mean := func(xs []*row, fn func(*row) int) float64 {
				s := 0.0
				for _, x := range xs {
					s += float64(fn(x))
				}
				return s / float64(len(xs))
			}
			pb, okb := meanP(b)
			pn, okn := meanP(n)
			for _, key := range []string{"band=" + band, "band=ALL", "band=ALL\thp=" + hpBucket(0) + "ignored"} {
				if strings.Contains(key, "ignored") {
					continue
				}
				x := get(key)
				x.st++
				x.pairs += len(b) * len(n)
				x.trips[parts[0]+"/"+parts[1]] = true
				x.s100b += mean(b, func(r *row) int { return r.surv100 })
				x.s100n += mean(n, func(r *row) int { return r.surv100 })
				x.rib += mean(b, func(r *row) int { return r.reachIring })
				x.rin += mean(n, func(r *row) int { return r.reachIring })
				x.evb += mean(b, func(r *row) int { return r.evac })
				x.evn += mean(n, func(r *row) int { return r.evac })
				if okb && okn {
					x.pb += pb
					x.pn += pn
				}
			}
			// progress-only accumulator with its own count
			if okb && okn {
				for _, key := range []string{"PROG band=" + band, "PROG band=ALL"} {
					x := get(key)
					x.st++
					x.pairs += len(b) * len(n)
					x.trips[parts[0]+"/"+parts[1]] = true
					x.pb += pb
					x.pn += pn
				}
			}
		}
	}
	fmt.Fprintln(f, "\nMATCHED same squad-turn & band, boots vs no boots (rows sampled every 5 turns). PROG rows: progress over next 10 turns; other rows: outcomes")
	fmt.Fprintln(f, "stratum\tsquadTurns\tpairs\ttrips\tprog10_boots\tprog10_noboots\tdiff_prog10\tsurv100_boots\tsurv100_noboots\treachIring_boots\treachIring_noboots\tevac_boots\tevac_noboots")
	for _, k := range sortedKeys(res) {
		x := res[k]
		n := float64(x.st)
		fmt.Fprintf(f, "%s\t%d\t%d\t%d\t%.2f\t%.2f\t%+.2f\t%.3f\t%.3f\t%.3f\t%.3f\t%.4f\t%.4f\n", k, x.st, x.pairs, len(x.trips), x.pb/n, x.pn/n, (x.pb-x.pn)/n, x.s100b/n, x.s100n/n, x.rib/n, x.rin/n, x.evb/n, x.evn/n)
	}
	// life-level: lives that ever had boots vs never, P(reachIring), P(evac), with age of boots acquisition
	type lc struct {
		n, ri, ev int
	}
	lcs := map[string]*lc{}
	for _, l := range lives {
		got := -1
		for _, r := range l.rows {
			if r.boots == 1 {
				got = r.age
				break
			}
		}
		k := "never"
		if got >= 0 {
			switch {
			case got <= 30:
				k = "boots_by_age30"
			case got <= 100:
				k = "boots_age31-100"
			default:
				k = "boots_after100"
			}
		}
		x := lcs[k]
		if x == nil {
			x = &lc{}
			lcs[k] = x
		}
		x.n++
		last := l.rows[len(l.rows)-1]
		if last.endCause == "evac" {
			x.ev++
		}
		for _, r := range l.rows {
			if r.zone == "iring" || r.zone == "inner" || r.zone == "exit" {
				x.ri++
				break
			}
		}
	}
	fmt.Fprintln(f, "\nLIFE-LEVEL (confounded: survivors loot more): boots acquisition age vs outcomes")
	fmt.Fprintln(f, "group\tlives\tP_reachIring\tP_evac")
	for _, k := range sortedKeys(lcs) {
		x := lcs[k]
		fmt.Fprintf(f, "%s\t%d\t%.3f\t%.3f\n", k, x.n, float64(x.ri)/float64(x.n), float64(x.ev)/float64(x.n))
	}
}

// ---------- Q5 belt

func q5Belt(lives map[string]*life, order []string) {
	f := w("q5_belt.txt")
	defer f.Flush()
	beltLives, coins6, cheese3, cheese3eat := 0, 0, 0, 0
	beltTurns, coins6Turns := 0, 0
	evacBelt := map[string][]int{}
	maxCoinsBelt := map[int]int{}
	maxCoinsNoBelt := map[int]int{}
	ateWithBeltSlot := 0
	for _, k := range order {
		l := lives[k]
		hadBelt := false
		mc, mch := 0, 0
		for i, r := range l.rows {
			if r.belt == 1 {
				hadBelt = true
				beltTurns++
				if r.coins >= 6 {
					coins6Turns++
				}
				if r.coins > mc {
					mc = r.coins
				}
				if r.cheese > mch {
					mch = r.cheese
				}
				// eating while holding >=3 before eating => slot 3/4 cheese actually used (approx: prev cheese >=3)
				if r.evAte > 0 && i > 0 && l.rows[i-1].cheese >= 3 {
					ateWithBeltSlot++
				}
			}
		}
		last := l.rows[len(l.rows)-1]
		if hadBelt {
			beltLives++
			if mc >= 6 {
				coins6++
			}
			if mch >= 3 {
				cheese3++
			}
			maxCoinsBelt[mc]++
		} else {
			m := 0
			for _, r := range l.rows {
				if r.coins > m {
					m = r.coins
				}
			}
			maxCoinsNoBelt[m]++
		}
		if last.endCause == "evac" {
			key := "nobelt"
			if last.belt == 1 {
				key = "belt"
			}
			evacBelt[key] = append(evacBelt[key], last.coinsDeliv)
		}
	}
	_ = cheese3eat
	fmt.Fprintf(f, "lives ever wearing belt: %d; of which max coins>=6: %d; max cheese>=3: %d\n", beltLives, coins6, cheese3)
	fmt.Fprintf(f, "belt mouse-turns: %d; with coins>=6: %d (%.3f)\n", beltTurns, coins6Turns, float64(coins6Turns)/float64(beltTurns))
	fmt.Fprintf(f, "eats while holding >=3 cheese (3rd/4th slot actually consumed... i.e. the slot mattered only if the mouse would otherwise have declined a pickup): %d\n", ateWithBeltSlot)
	fmt.Fprintln(f, "max coins per belt life:")
	for _, k := range sortedInts(maxCoinsBelt) {
		fmt.Fprintf(f, "  %d\t%d\n", k, maxCoinsBelt[k])
	}
	fmt.Fprintln(f, "max coins per no-belt life:")
	for _, k := range sortedInts(maxCoinsNoBelt) {
		fmt.Fprintf(f, "  %d\t%d\n", k, maxCoinsNoBelt[k])
	}
	for _, k := range sortedKeys(evacBelt) {
		fmt.Fprintf(f, "evacuees %s: coinsDeliv=%v\n", k, evacBelt[k])
	}
}

// ---------- Q7 detour: progress around pickups vs squadmates without pickups in the window

func q7Detour(lives map[string]*life, order []string, byTT map[string][]*row) {
	f := w("q7_detour.tsv")
	defer f.Flush()
	fmt.Fprintln(f, "kind\tn_events\tn_with_control\tprogBefore10_self\tprogAfter10_self\tprogBefore10_ctrl\tprogAfter10_ctrl\tdiff_before\tdiff_after\tdiff_total20\tlifeMeanProg10_self")
	type acc struct {
		n, nc              int
		sb, sa, cb, ca, lm float64
	}
	res := map[string]*acc{}
	lifeOf := map[*row]*life{}
	for _, l := range lives {
		for _, r := range l.rows {
			lifeOf[r] = l
		}
	}
	// progress from turn a to turn b in a life; fail if frames missing or teleport in between
	progAB := func(l *life, a, b int) (float64, bool) {
		i, ok1 := l.idx[a]
		j, ok2 := l.idx[b]
		if !ok1 || !ok2 {
			return 0, false
		}
		for k := i + 1; k <= j; k++ {
			if l.rows[k].evTp > 0 {
				return 0, false
			}
		}
		return l.rows[i].dist - l.rows[j].dist, true
	}
	hasPick := func(l *life, a, b int) bool {
		for t := a; t <= b; t++ {
			if i, ok := l.idx[t]; ok {
				r := l.rows[i]
				if r.evPickCheese+r.evPickCoin+r.evPickGear+r.evPickBag > 0 {
					return true
				}
			}
		}
		return false
	}
	lifeMean := func(l *life) float64 {
		s, c := 0.0, 0
		for i := 0; i+10 < len(l.rows); i += 10 {
			if p, ok := progAB(l, l.rows[i].turn, l.rows[i].turn+10); ok {
				s += p
				c++
			}
		}
		if c == 0 {
			return 0
		}
		return s / float64(c)
	}
	for _, k := range order {
		l := lives[k]
		lm := lifeMean(l)
		for _, r := range l.rows {
			kinds := []string{}
			if r.evPickCheese > 0 {
				kinds = append(kinds, "cheese")
			}
			if r.evPickCoin > 0 {
				kinds = append(kinds, "coin")
			}
			if r.evPickGear > 0 {
				kinds = append(kinds, "gear")
			}
			if r.evPickBag > 0 {
				kinds = append(kinds, "bag")
			}
			if len(kinds) == 0 {
				continue
			}
			pb, ok1 := progAB(l, r.turn-10, r.turn)
			pa, ok2 := progAB(l, r.turn, r.turn+10)
			if !ok1 || !ok2 {
				continue
			}
			// controls: squadmates at same round/trip/turn without pickups in [t-10,t+10]
			cb, ca, cn := 0.0, 0.0, 0
			for _, o := range byTT[r.round+"/"+strconv.Itoa(r.trip)+"/"+strconv.Itoa(r.turn)] {
				if o.mouse == r.mouse {
					continue
				}
				ol := lifeOf[o]
				if hasPick(ol, r.turn-10, r.turn+10) {
					continue
				}
				ob, ok3 := progAB(ol, r.turn-10, r.turn)
				oa, ok4 := progAB(ol, r.turn, r.turn+10)
				if !ok3 || !ok4 {
					continue
				}
				cb += ob
				ca += oa
				cn++
			}
			for _, kk := range append(kinds, "ANY") {
				a := res[kk]
				if a == nil {
					a = &acc{}
					res[kk] = a
				}
				a.n++
				a.sb += pb
				a.sa += pa
				a.lm += lm
				if cn > 0 {
					a.nc++
					a.cb += cb / float64(cn)
					a.ca += ca / float64(cn)
				}
			}
			// store per-event for control-matched means separately
			for _, kk := range append(kinds, "ANY") {
				if cn > 0 {
					a := res[kk+"_ctrlmatched"]
					if a == nil {
						a = &acc{}
						res[kk+"_ctrlmatched"] = a
					}
					a.n++
					a.nc++
					a.sb += pb
					a.sa += pa
					a.lm += lm
					a.cb += cb / float64(cn)
					a.ca += ca / float64(cn)
				}
			}
		}
	}
	for _, k := range sortedKeys(res) {
		a := res[k]
		n := float64(a.n)
		nc := float64(a.nc)
		if nc == 0 {
			nc = 1
		}
		fmt.Fprintf(f, "%s\t%d\t%d\t%.2f\t%.2f\t%.2f\t%.2f\t%+.2f\t%+.2f\t%+.2f\t%.2f\n", k, a.n, a.nc, a.sb/n, a.sa/n, a.cb/nc, a.ca/nc, a.sb/n-a.cb/nc, a.sa/n-a.ca/nc, (a.sb+a.sa)/n-(a.cb+a.ca)/nc, a.lm/n)
	}
}

// ---------- extras: cap-save kind from events.tsv, low-HP time before death, hazard rates by band/speed

type evRow struct {
	round, mouse, kind, detail string
	trip, turn, hpBefore       int
}

func readEvents(path string) []evRow {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	sc.Scan()
	var out []evRow
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if len(p) < 22 {
			continue
		}
		trip, _ := strconv.Atoi(p[1])
		turn, _ := strconv.Atoi(p[3])
		hp, _ := strconv.Atoi(p[7])
		out = append(out, evRow{round: p[0], trip: trip, mouse: p[2], turn: turn, kind: p[5], detail: p[6], hpBefore: hp})
	}
	return out
}

func q8Extras(panel string, lives map[string]*life, order []string, rows []*row) {
	f := w("q8_extras.txt")
	defer f.Flush()
	evs := readEvents(filepath.Join(panel, "events.tsv"))
	// cap saves with correct kind, by band and turn bucket
	type c struct{ n, prevented, hpSaved int }
	cs := map[string]*c{}
	get := func(k string) *c {
		x := cs[k]
		if x == nil {
			x = &c{}
			cs[k] = x
		}
		return x
	}
	for _, e := range evs {
		if e.kind != "capsave" {
			continue
		}
		kind := strings.TrimPrefix(e.detail, "capsave:")
		dmg := dmgOf(kind)
		l := lives[e.round+"/"+strconv.Itoa(e.trip)+"/"+e.mouse]
		band := "?"
		if l != nil {
			if i, ok := l.idx[e.turn]; ok {
				band = l.rows[i].band
			}
		}
		saved := dmg
		if e.hpBefore < dmg {
			saved = e.hpBefore
		}
		for _, k := range []string{kind + "\tALL\tALL", kind + "\t" + band + "\tALL", kind + "\tALL\t" + turnBucket(e.turn), "ALL\t" + band + "\tALL", "ALL\tALL\tALL", "ALL\tALL\t" + turnBucket(e.turn)} {
			x := get(k)
			x.n++
			x.hpSaved += saved
			if e.hpBefore <= dmg {
				x.prevented++
			}
		}
	}
	fmt.Fprintln(f, "CAP SAVES (kind from events.tsv): kind\tband\tturnB\tsaves\tdeathPrevented\tmeanHPsaved(min(dmg,hp))")
	for _, k := range sortedKeys(cs) {
		x := cs[k]
		fmt.Fprintf(f, "%s\t%d\t%d\t%.1f\n", k, x.n, x.prevented, float64(x.hpSaved)/float64(x.n))
	}
	// low-HP time before cheese-less deaths: turns since HP last exceeded the killing damage; cheese visible within 10 cells during that window
	fmt.Fprintln(f, "\nLOW-HP WINDOW before deaths with cheese=0 (turns since HP was last > dmg of the killing blow): cause\tn\tmedianTurns\tq25\tq75\tmean\tn_window>=5\tn_window>=20\tn_cheeseVisible<=10cells_inWindow\tn_cheeseVisible<=25")
	type lw struct {
		xs           []float64
		ge5, ge20    int
		vis10, vis25 int
	}
	lws := map[string]*lw{}
	for _, k := range order {
		l := lives[k]
		last := l.rows[len(l.rows)-1]
		cause := last.endCause
		if cause != "hatch" && cause != "ball" && cause != "hit" || last.cheese != 0 {
			continue
		}
		dmg := dmgOf(cause)
		if cause == "hit" {
			dmg = 50
		}
		// walk back
		j := len(l.rows) - 1
		for j > 0 && l.rows[j-1].hp <= dmg {
			j--
		}
		win := last.turn - l.rows[j].turn
		x := lws[cause]
		if x == nil {
			x = &lw{}
			lws[cause] = x
		}
		x.xs = append(x.xs, float64(win))
		if win >= 5 {
			x.ge5++
		}
		if win >= 20 {
			x.ge20++
		}
		v10, v25 := false, false
		for i := j; i < len(l.rows); i++ {
			if l.rows[i].nearCheese <= 10 {
				v10 = true
			}
			if l.rows[i].nearCheese <= 25 {
				v25 = true
			}
		}
		if v10 {
			x.vis10++
		}
		if v25 {
			x.vis25++
		}
	}
	for _, k := range sortedKeys(lws) {
		x := lws[k]
		med, q25, q75, mean := quantiles(x.xs)
		fmt.Fprintf(f, "%s\t%d\t%.0f\t%.0f\t%.0f\t%.1f\t%d\t%d\t%d\t%d\n", k, len(x.xs), med, q25, q75, mean, x.ge5, x.ge20, x.vis10, x.vis25)
	}
	// hazard rates per 100 mouse-turns by band (hatch incl. cap saves, ball, hit incl. armor saves)
	fmt.Fprintln(f, "\nHAZARD per 100 mouse-turns by band: band\tmouseTurns\thatch(+capsave)\tball(+capsave)\thit(+armorsave)\tcheesePick\tcoinPick")
	type hz struct{ n, hatch, ball, hit, cheese, coin int }
	hzs := map[string]*hz{}
	capKind := map[string]string{}
	for _, e := range evs {
		if e.kind == "capsave" {
			capKind[e.round+"/"+strconv.Itoa(e.trip)+"/"+e.mouse+"/"+strconv.Itoa(e.turn)] = strings.TrimPrefix(e.detail, "capsave:")
		}
	}
	for _, r := range rows {
		for _, k := range []string{r.band, "ALL"} {
			x := hzs[k]
			if x == nil {
				x = &hz{}
				hzs[k] = x
			}
			x.n++
			x.hatch += r.evHatch
			x.ball += r.evBall
			x.hit += r.evHit + r.evArmorSav
			x.cheese += r.evPickCheese
			x.coin += r.evPickCoin
			if r.evCapSave > 0 {
				if capKind[r.round+"/"+strconv.Itoa(r.trip)+"/"+r.mouse+"/"+strconv.Itoa(r.turn)] == "ball" {
					x.ball++
				} else {
					x.hatch++
				}
			}
		}
	}
	for _, k := range sortedKeys(hzs) {
		x := hzs[k]
		n := float64(x.n) / 100
		fmt.Fprintf(f, "%s\t%d\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\n", k, x.n, float64(x.hatch)/n, float64(x.ball)/n, float64(x.hit)/n, float64(x.cheese)/n, float64(x.coin)/n)
	}
	// hatch exposure by boots, matched within squad-turn-band (events over next 10 turns per mouse)
	fmt.Fprintln(f, "\nHATCH+BALL events in next 10 turns per mouse, matched squad-turn & band, boots vs none: band\tsquadTurns\ttrips\thatch10_boots\thatch10_noboots\tball10_boots\tball10_noboots")
	type hb struct {
		st             int
		trips          map[string]bool
		hb, hn, bb, bn float64
	}
	hbs := map[string]*hb{}
	byTT := map[string][]*row{}
	for _, r := range rows {
		k := r.round + "/" + strconv.Itoa(r.trip) + "/" + strconv.Itoa(r.turn)
		byTT[k] = append(byTT[k], r)
	}
	next10 := func(l *life, turn int) (float64, float64, bool) {
		i, ok := l.idx[turn]
		if !ok {
			return 0, 0, false
		}
		h, b := 0.0, 0.0
		for j := i + 1; j < len(l.rows) && l.rows[j].turn <= turn+10; j++ {
			r := l.rows[j]
			h += float64(r.evHatch)
			b += float64(r.evBall)
			if r.evCapSave > 0 {
				if capKind[r.round+"/"+strconv.Itoa(r.trip)+"/"+r.mouse+"/"+strconv.Itoa(r.turn)] == "ball" {
					b++
				} else {
					h++
				}
			}
		}
		return h, b, true
	}
	for tk, rs := range byTT {
		parts := strings.Split(tk, "/")
		turn, _ := strconv.Atoi(parts[2])
		if turn%5 != 0 {
			continue
		}
		groups := map[string][]*row{}
		for _, r := range rs {
			if r.band != "C" {
				groups[r.band] = append(groups[r.band], r)
			}
		}
		for band, g := range groups {
			var hbS, hnS, bbS, bnS float64
			var nb, nn int
			for _, r := range g {
				l := lives[r.round+"/"+strconv.Itoa(r.trip)+"/"+r.mouse]
				h, b, ok := next10(l, r.turn)
				if !ok {
					continue
				}
				if r.boots == 1 {
					hbS += h
					bbS += b
					nb++
				} else {
					hnS += h
					bnS += b
					nn++
				}
			}
			if nb == 0 || nn == 0 {
				continue
			}
			for _, k := range []string{band, "ALL"} {
				x := hbs[k]
				if x == nil {
					x = &hb{trips: map[string]bool{}}
					hbs[k] = x
				}
				x.st++
				x.trips[parts[0]+"/"+parts[1]] = true
				x.hb += hbS / float64(nb)
				x.hn += hnS / float64(nn)
				x.bb += bbS / float64(nb)
				x.bn += bnS / float64(nn)
			}
		}
	}
	for _, k := range sortedKeys(hbs) {
		x := hbs[k]
		n := float64(x.st)
		fmt.Fprintf(f, "%s\t%d\t%d\t%.3f\t%.3f\t%.3f\t%.3f\n", k, x.st, len(x.trips), x.hb/n, x.hn/n, x.bb/n, x.bn/n)
	}
	// eats: HP before by cheese held (does the bot eat earlier when it has spare cheese?) and eat turn relative to damage: eaten same turn as damage? (evAte with evHatch/evBall in same row)
	same := 0
	ate := 0
	for _, r := range rows {
		if r.evAte > 0 {
			ate++
			if r.evHatch+r.evBall+r.evHit > 0 {
				same++
			}
		}
	}
	fmt.Fprintf(f, "\nEATS: %d; eaten in a frame that also records damage (eat-then-hit same turn): %d\n", ate, same)
}

// ---------- q9: did each eat prevent a death? cheese pickup fate by HP at pickup

func q9EatValue(lives map[string]*life, order []string) {
	f := w("q9_eat_value.txt")
	defer f.Flush()
	// for each eat at frame i (hpB = hp at i-1): next damage event before next eat; prevented if hpB <= dmg
	type c struct{ eats, nextDmgFound, prevented, noDmgBeforeEnd int }
	byHP := map[int]*c{}
	byBand := map[string]*c{}
	tot := &c{}
	get := func(m map[string]*c, k string) *c {
		x := m[k]
		if x == nil {
			x = &c{}
			m[k] = x
		}
		return x
	}
	for _, k := range order {
		l := lives[k]
		for i := 1; i < len(l.rows); i++ {
			r := l.rows[i]
			if r.evAte == 0 {
				continue
			}
			hpB := l.rows[i-1].hp
			cb := "heldBefore=1"
			if l.rows[i-1].cheese >= 2 {
				cb = "heldBefore=2+"
			}
			bc := get(byBand, cb)
			x := byHP[hpB]
			if x == nil {
				x = &c{}
				byHP[hpB] = x
			}
			b := get(byBand, r.band)
			for _, y := range []*c{x, b, bc, tot} {
				y.eats++
			}
			// walk forward
			found := false
			for j := i; j < len(l.rows); j++ {
				rj := l.rows[j]
				if j > i && rj.evAte > 0 {
					break
				}
				dmg := 0
				if rj.evHatch > 0 {
					dmg = 50
				}
				if rj.evBall > 0 {
					dmg = 75
				}
				if rj.evHit > 0 && j > 0 {
					d := l.rows[j-1].hp - rj.hp
					if j == i {
						d = 0
					}
					if d > dmg {
						dmg = d
					}
					if dmg == 0 {
						dmg = 30
					}
				}
				if dmg == 0 && j == len(l.rows)-1 && (rj.endCause == "hatch" || rj.endCause == "ball" || rj.endCause == "hit") {
					dmg = dmgOf(rj.endCause)
					if dmg == 0 {
						dmg = 50
					}
				}
				if dmg > 0 && j > i {
					found = true
					for _, y := range []*c{x, b, bc, tot} {
						y.nextDmgFound++
						if hpB <= dmg {
							y.prevented++
						}
					}
					break
				}
			}
			if !found {
				for _, y := range []*c{x, b, bc, tot} {
					y.noDmgBeforeEnd++
				}
			}
		}
	}
	fmt.Fprintln(f, "EAT -> next damage event before the next eat; 'prevented' = hpBeforeEat <= that damage (death avoided, assuming same path)")
	fmt.Fprintln(f, "hpBeforeEat\teats\tnextDmgFound\tprevented\tnoDamageBeforeLifeEnd\tP(prevented|eat)")
	for _, hp := range sortedInts(mapKeysInt(byHP)) {
		x := byHP[hp]
		fmt.Fprintf(f, "%d\t%d\t%d\t%d\t%d\t%.3f\n", hp, x.eats, x.nextDmgFound, x.prevented, x.noDmgBeforeEnd, float64(x.prevented)/float64(x.eats))
	}
	for _, b := range sortedKeys(byBand) {
		x := byBand[b]
		fmt.Fprintf(f, "band=%s\t%d\t%d\t%d\t%d\t%.3f\n", b, x.eats, x.nextDmgFound, x.prevented, x.noDmgBeforeEnd, float64(x.prevented)/float64(x.eats))
	}
	fmt.Fprintf(f, "ALL\t%d\t%d\t%d\t%d\t%.3f\n", tot.eats, tot.nextDmgFound, tot.prevented, tot.noDmgBeforeEnd, float64(tot.prevented)/float64(tot.eats))

	// cheese pickup fate by HP at pickup and by cheese already held (FIFO as in q1c)
	fmt.Fprintln(f, "\nCHEESE PICKUP by HP-at-pickup bucket x held-before: picks\teaten\teatenWithin5\tP(eaten)\tmedianDelay")
	type pk struct {
		picks, eaten, within5 int
		delays                []float64
	}
	pks := map[string]*pk{}
	for _, k := range order {
		l := lives[k]
		type unit struct {
			turn int
			key  string
		}
		var held []unit
		for i, r := range l.rows {
			prevCheese, prevHP := 0, r.hp
			if i > 0 {
				prevCheese = l.rows[i-1].cheese
				prevHP = l.rows[i-1].hp
			}
			if r.evAte > 0 {
				for j := 0; j < r.evAte && len(held) > 0; j++ {
					u := held[0]
					held = held[1:]
					x := pks[u.key]
					x.eaten++
					d := r.turn - u.turn
					x.delays = append(x.delays, float64(d))
					if d <= 5 {
						x.within5++
					}
				}
			}
			gained := r.cheese - (prevCheese - r.evAte)
			if i == 0 {
				gained = r.cheese
			}
			for j := 0; j < gained; j++ {
				heldBefore := prevCheese - r.evAte + j
				if heldBefore < 0 {
					heldBefore = 0
				}
				hb := "held0"
				if heldBefore == 1 {
					hb = "held1"
				} else if heldBefore >= 2 {
					hb = "held2+"
				}
				key := hpBucket(prevHP) + "\t" + hb
				x := pks[key]
				if x == nil {
					x = &pk{}
					pks[key] = x
				}
				x.picks++
				held = append(held, unit{r.turn, key})
			}
		}
	}
	for _, k := range sortedKeys(pks) {
		x := pks[k]
		med, _, _, _ := quantiles(x.delays)
		fmt.Fprintf(f, "%s\t%d\t%d\t%d\t%.3f\t%.0f\n", k, x.picks, x.eaten, x.within5, float64(x.eaten)/float64(x.picks), med)
	}
}

func mapKeysInt[T any](m map[int]T) map[int]int {
	o := map[int]int{}
	for k := range m {
		o[k] = 1
	}
	return o
}
