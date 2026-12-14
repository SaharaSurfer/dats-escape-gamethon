// tpvalue: value of taking a teleport vs walking, from the mouse-turn panel.
// go run . <mt.tsv> <throws.tsv> <outdir>
package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type row struct {
	turn, hp, dist, squad, tp, reachI, evac int
	gap                                     bool // carried forward (no frame)
}

type life struct {
	round, mouse string
	trip         int
	first, last  int
	endCause     string
	rows         []row // dense, index = turn-first
	coinsDeliv   int
}

func (l *life) at(t int) *row { return &l.rows[t-l.first] }
func (l *life) death() bool {
	switch l.endCause {
	case "hatch", "ball", "hit", "stay":
		return true
	}
	return false
}

var hor = []int{30, 60, 100}

// per pre-throw state (decision row)
type obs struct {
	L          *life
	t          int
	ri         int // round index
	band, turB int
	hpB, stB   int
	sqB        int
	stall      int
	treated    bool    // thrown during this turn (tp flag on frame t+1)
	entry      bool    // treated and no throw in previous 30 turns
	ctrl       [3]bool // no throw in (t, t+N]
	complete   [3]bool // dist known at t+N (alive or evac)
	rec        [3]float64
	net        [3]float64
	dead       [3]int // -1 unknown
	prog60     float64
	prog60ok   bool
	hpBefore   float64 // hp loss per turn over 30 turns before
	hpAfter    float64 // over 30 turns after (complete windows only)
	hpOK       bool
	reachI     int
	evac       int
	runMin     int
	distLand   int
}

func band(d int) int {
	switch {
	case d > 300:
		return 0
	case d > 205:
		return 1
	case d > 100:
		return 2
	case d > 30:
		return 3
	}
	return 4
}

var bandN = []string{">300", "205-300", "100-205", "30-100", "<=30"}
var walkRate = []float64{0.512, 0.388, 0.237, 0.360, 0.140} // prog.out

func turB(t int) int {
	switch {
	case t <= 150:
		return 0
	case t <= 300:
		return 1
	case t <= 450:
		return 2
	case t <= 600:
		return 3
	}
	return 4
}

var turN = []string{"1-150", "151-300", "301-450", "451-600", "601-900"}

func hpB(h int) int {
	switch {
	case h >= 100:
		return 0
	case h > 50:
		return 1
	}
	return 2
}

var hpN = []string{"100", "51-99", "<=50"}

func stB(s int) int {
	switch {
	case s < 10:
		return 0
	case s < 40:
		return 1
	case s < 100:
		return 2
	}
	return 3
}

var stN = []string{"0-9", "10-39", "40-99", "100+"}

func sqB(s int) int {
	switch {
	case s <= 2:
		return 0
	case s <= 4:
		return 1
	}
	return 2
}

var sqN = []string{"1-2", "3-4", "5+"}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	sc.Scan()
	hdr := strings.Split(sc.Text(), "\t")
	col := map[string]int{}
	for i, h := range hdr {
		col[h] = i
	}
	type raw struct{ c []string }
	lives := map[string]*life{}
	type tr struct {
		turn int
		r    row
	}
	byLife := map[string][]tr{}
	for sc.Scan() {
		c := strings.Split(sc.Text(), "\t")
		k := c[col["round"]] + "|" + c[col["trip"]] + "|" + c[col["mouse"]]
		if lives[k] == nil {
			lives[k] = &life{round: c[col["round"]], mouse: c[col["mouse"]], trip: atoi(c[col["trip"]]), endCause: c[col["endCause"]], coinsDeliv: atoi(c[col["coinsDeliv"]])}
		}
		r := row{turn: atoi(c[col["turn"]]), hp: atoi(c[col["hp"]]), dist: atoi(c[col["dist"]]), squad: atoi(c[col["squad"]]), tp: atoi(c[col["evTp"]]), reachI: atoi(c[col["reachIring"]]), evac: atoi(c[col["evac"]])}
		byLife[k] = append(byLife[k], tr{r.turn, r})
	}
	rounds := []string{}
	rIdx := map[string]int{}
	var all []*life
	for k, rs := range byLife {
		sort.Slice(rs, func(i, j int) bool { return rs[i].turn < rs[j].turn })
		l := lives[k]
		l.first, l.last = rs[0].turn, rs[len(rs)-1].turn
		l.rows = make([]row, l.last-l.first+1)
		j := 0
		for t := l.first; t <= l.last; t++ {
			if j < len(rs) && rs[j].turn == t {
				l.rows[t-l.first] = rs[j].r
				j++
			} else {
				p := l.rows[t-l.first-1]
				p.turn, p.tp, p.gap = t, 0, true
				l.rows[t-l.first] = p
			}
		}
		if _, ok := rIdx[l.round]; !ok {
			rIdx[l.round] = len(rounds)
			rounds = append(rounds, l.round)
		}
		all = append(all, l)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].round != all[j].round {
			return all[i].round < all[j].round
		}
		if all[i].trip != all[j].trip {
			return all[i].trip < all[j].trip
		}
		return all[i].mouse < all[j].mouse
	})

	// build observations
	var obsAll []*obs
	stallAt := map[string]int{} // round|mouse8|turn -> stall, for throws.tsv join
	recAt := map[string][3]float64{}
	escN := map[int]int{}
	escTurns := map[int][]int{}
	escNever := map[string]int{}
	for _, l := range all {
		n := len(l.rows)
		anchor, anchorT := l.rows[0].dist, l.first
		cnt, firstT := 0, 0
		runMin := l.rows[0].dist
		lastTp := -1000
		for i := 0; i < n; i++ {
			r := &l.rows[i]
			t := r.turn
			if r.tp == 1 {
				lastTp = t
			}
			if r.dist <= anchor-5 {
				anchor, anchorT = r.dist, t
				if cnt > 0 {
					c := cnt
					if c > 8 {
						c = 8
					}
					escN[c]++
					escTurns[c] = append(escTurns[c], t-firstT)
					cnt = 0
				}
			}
			if r.dist < runMin {
				runMin = r.dist
			}
			if r.gap {
				continue
			}
			o := &obs{L: l, t: t, ri: rIdx[l.round], band: band(r.dist), turB: turB(t), hpB: hpB(r.hp), stall: t - anchorT, sqB: sqB(r.squad), reachI: r.reachI, evac: r.evac, runMin: runMin}
			o.stB = stB(o.stall)
			o.treated = i+1 < n && l.rows[i+1].tp == 1
			if o.treated && (cnt > 0 || o.stall >= 40) {
				if cnt == 0 {
					firstT = t
				}
				cnt++
			}
			if o.treated {
				o.entry = t-lastTp > 30
				o.distLand = l.rows[i+1].dist
			}
			for h, N := range hor {
				o.ctrl[h] = true
				for k := i + 1; k <= i+N && k < n; k++ {
					if l.rows[k].tp == 1 {
						o.ctrl[h] = false
						break
					}
				}
				end := t + N
				var dEnd int
				mn := 1 << 30
				switch {
				case l.last >= end:
					dEnd = l.at(end).dist
					for k := i + 1; k <= i+N; k++ {
						if l.rows[k].dist < mn {
							mn = l.rows[k].dist
						}
					}
					o.complete[h] = true
				case l.endCause == "evac":
					dEnd = 0
					mn = 0
					o.complete[h] = true
				}
				if o.complete[h] {
					o.net[h] = float64(r.dist - dEnd)
					o.rec[h] = math.Max(0, float64(runMin-mn))
				}
				switch {
				case l.last >= end:
					o.dead[h] = 0
				case l.death():
					o.dead[h] = 1
				case l.endCause == "gone":
					o.dead[h] = -1
				default:
					o.dead[h] = 0
				}
			}
			// progress from position at t+1 within the following 60 turns
			if i+1 < n && (l.last >= t+61 || l.endCause == "evac") {
				base := l.rows[i+1].dist
				mn := 1 << 30
				for k := i + 2; k <= i+61 && k < n; k++ {
					if l.rows[k].dist < mn {
						mn = l.rows[k].dist
					}
				}
				if l.endCause == "evac" && l.last < t+61 {
					mn = 0
				}
				o.prog60ok = true
				if mn <= base-5 {
					o.prog60 = 1
				}
			}
			// hp loss per turn 30 before / 30 after
			if i >= 30 && l.last >= t+31 {
				var b, a float64
				for k := i - 29; k <= i; k++ {
					if d := l.rows[k-1].hp - l.rows[k].hp; d > 0 {
						b += float64(d)
					}
				}
				for k := i + 2; k <= i+31; k++ { // after landing frame
					if d := l.rows[k-1].hp - l.rows[k].hp; d > 0 {
						a += float64(d)
					}
				}
				o.hpBefore, o.hpAfter, o.hpOK = b/30, a/30, true
			}
			obsAll = append(obsAll, o)
			if o.treated {
				key := fmt.Sprintf("%s|%s|%d", l.round, l.mouse[:8], t)
				stallAt[key] = o.stall
				rv := o.rec
				for h := range rv {
					if !o.complete[h] {
						rv[h] = math.NaN()
					}
				}
				recAt[key] = rv
			}
		}
		if cnt > 0 {
			escNever[l.endCause]++
		}
	}
	out := os.Args[3]
	os.MkdirAll(out, 0o755)
	w, _ := os.Create(filepath.Join(out, "tpvalue.out"))
	defer w.Close()
	p := func(format string, a ...any) { fmt.Fprintf(w, format, a...) }
	nT := 0
	tw, _ := os.Create(filepath.Join(out, "throwstate.tsv"))
	fmt.Fprintln(tw, "round\tmouse\tturn\tdistBefore\tdistLand\tstall\thp\tsquad\tentry\trec30\trec60\trec100\tnet60\tdead30\tdead60\tprog60\tendCause\tlast\tevac")
	for _, o := range obsAll {
		if o.treated {
			nT++
			r := o.L.at(o.t)
			f := func(h int) string {
				if !o.complete[h] {
					return "NA"
				}
				return fmt.Sprintf("%.0f", o.rec[h])
			}
			n60 := "NA"
			if o.complete[1] {
				n60 = fmt.Sprintf("%.0f", o.net[1])
			}
			fmt.Fprintf(tw, "%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%v\t%s\t%s\t%s\t%s\t%d\t%d\t%.0f\t%s\t%d\t%d\n", o.L.round, o.L.mouse[:8], o.t, r.dist, o.distLand, o.stall, r.hp, r.squad, o.entry, f(0), f(1), f(2), n60, o.dead[0], o.dead[1], o.prog60, o.L.endCause, o.L.last, o.evac)
		}
	}
	tw.Close()
	p("# observations %d (non-gap mouse-turns), throws (pre-throw rows) %d, lives %d, rounds %d\n", len(obsAll), nT, len(all), len(rounds))
	p("# stall = turns since dist last dropped >=5 below the previous anchor; rec_N = new depth record within N turns (runMin(t) - min dist(t+1..t+N), >=0); net_N = dist(t) - dist(t+N)\n")
	p("# treated = thrown during turn t; control = no throw in (t,t+N]; ATT = sum over strata of nT*(meanT-meanC)/sum nT (strata with both); CI = 95%% round-cluster bootstrap (400 reps)\n\n")

	rng := rand.New(rand.NewSource(1))
	B := 400
	boot := make([][]int, B)
	for b := range boot {
		boot[b] = make([]int, len(rounds))
		for range rounds {
			boot[b][rng.Intn(len(rounds))]++
		}
	}
	type acc struct{ nT, sT, nC, sC float64 }
	// att computes matched ATT. val returns (value, ok). isT/isC select arms.
	att := func(sel func(*obs) bool, isT, isC func(*obs) bool, val func(*obs) (float64, bool), key func(*obs) string) (est, lo, hi, mT, mC float64, nTr, nCo int, cov float64) {
		per := map[string][]acc{}
		for _, o := range obsAll {
			if !sel(o) {
				continue
			}
			v, ok := val(o)
			if !ok {
				continue
			}
			t, c := isT(o), isC(o)
			if !t && !c {
				continue
			}
			k := key(o)
			if per[k] == nil {
				per[k] = make([]acc, len(rounds))
			}
			a := &per[k][o.ri]
			if t {
				a.nT++
				a.sT += v
				nTr++
			} else {
				a.nC++
				a.sC += v
				nCo++
			}
		}
		calc := func(wt []int) (float64, float64, float64, float64) {
			var num, den, tot, sT, sC float64
			for _, rs := range per {
				var s acc
				for ri, a := range rs {
					x := 1.0
					if wt != nil {
						x = float64(wt[ri])
					}
					s.nT += x * a.nT
					s.sT += x * a.sT
					s.nC += x * a.nC
					s.sC += x * a.sC
				}
				tot += s.nT
				if s.nT > 0 && s.nC > 0 {
					mt, mc := s.sT/s.nT, s.sC/s.nC
					num += s.nT * (mt - mc)
					den += s.nT
					sT += s.nT * mt
					sC += s.nT * mc
				}
			}
			if den == 0 {
				return math.NaN(), 0, math.NaN(), math.NaN()
			}
			return num / den, den / tot, sT / den, sC / den
		}
		est, cov, mT, mC = calc(nil)
		var bs []float64
		for b := 0; b < B; b++ {
			e, _, _, _ := calc(boot[b])
			if !math.IsNaN(e) {
				bs = append(bs, e)
			}
		}
		sort.Float64s(bs)
		if len(bs) > 0 {
			lo, hi = bs[len(bs)*25/1000], bs[len(bs)*975/1000]
		}
		return
	}
	keyM1 := func(o *obs) string { return fmt.Sprint(o.band, o.turB, o.hpB) }
	keyM2 := func(o *obs) string { return fmt.Sprint(o.band, o.turB, o.hpB, o.stB) }
	keyM2s := func(o *obs) string { return fmt.Sprint(o.band, o.turB, o.hpB, o.stB, o.sqB) }
	isT := func(o *obs) bool { return o.treated }
	isTe := func(o *obs) bool { return o.treated && o.entry }
	ctrlH := func(h int) func(*obs) bool { return func(o *obs) bool { return !o.treated && o.ctrl[h] } }
	recV := func(h int) func(*obs) (float64, bool) {
		return func(o *obs) (float64, bool) { return o.rec[h], o.complete[h] }
	}
	netV := func(h int) func(*obs) (float64, bool) {
		return func(o *obs) (float64, bool) { return o.net[h], o.complete[h] }
	}
	deadV := func(h int) func(*obs) (float64, bool) {
		return func(o *obs) (float64, bool) { return float64(o.dead[h]), o.dead[h] >= 0 }
	}
	fmtR := func(est, lo, hi, mT, mC float64, nT, nC int, cov float64) string {
		return fmt.Sprintf("%7.2f [%6.2f,%6.2f]  T=%6.2f C=%6.2f  nT=%5d nC=%6d cov=%.2f", est, lo, hi, mT, mC, nT, nC, cov)
	}
	type factor struct {
		name string
		lv   []string
		get  func(*obs) int
		key  func(*obs) string
	}
	factors := []factor{
		{"all", []string{"all"}, func(*obs) int { return 0 }, keyM2},
		{"band", bandN, func(o *obs) int { return o.band }, keyM2},
		{"stall", stN, func(o *obs) int { return o.stB }, keyM2},
		{"hp", hpN, func(o *obs) int { return o.hpB }, keyM2},
		{"squad", sqN, func(o *obs) int { return o.sqB }, keyM2s},
		{"turn", turN, func(o *obs) int { return o.turB }, keyM2},
	}
	// Q1
	p("## Q1 depth gain after a throw vs matched walkers (match band x turnBucket x hpBucket x stallBucket; squad rows also x squad)\n")
	p("# immediate gain (dist before - dist on landing), all throws: ")
	{
		var s, n float64
		pos := 0
		for _, o := range obsAll {
			if o.treated {
				g := float64(o.L.at(o.t).dist - o.distLand)
				s += g
				n++
				if g > 0 {
					pos++
				}
			}
		}
		p("mean %.2f cells, inward share %.2f, n=%.0f\n", s/n, float64(pos)/n, n)
	}
	for _, sp := range []struct {
		name string
		h    int
		v    func(int) func(*obs) (float64, bool)
	}{{"rec30", 0, recV}, {"rec60", 1, recV}, {"rec100", 2, recV}, {"net30", 0, netV}, {"net60", 1, netV}, {"net100", 2, netV}} {
		p("\n### %s  ATT (cells)\n", sp.name)
		for _, f := range factors {
			for li, ln := range f.lv {
				li := li
				sel := func(o *obs) bool { return f.get(o) == li }
				e, lo, hi, mT, mC, nT, nC, cov := att(sel, isT, ctrlH(sp.h), sp.v(sp.h), f.key)
				p("%-6s %-8s all-throws  %s\n", f.name, ln, fmtR(e, lo, hi, mT, mC, nT, nC, cov))
				if sp.name == "rec60" || sp.name == "net60" {
					e, lo, hi, mT, mC, nT, nC, cov = att(sel, isTe, ctrlH(sp.h), sp.v(sp.h), f.key)
					p("%-6s %-8s entry-only  %s\n", f.name, ln, fmtR(e, lo, hi, mT, mC, nT, nC, cov))
				}
			}
		}
		if sp.name == "rec60" {
			e, lo, hi, mT, mC, nT, nC, cov := att(func(*obs) bool { return true }, isT, ctrlH(1), recV(1), keyM1)
			p("M1 (no stall match) all  %s\n", fmtR(e, lo, hi, mT, mC, nT, nC, cov))
		}
	}
	// Q2
	p("\n## Q2 risk\n")
	for h, N := range hor[:2] {
		p("\n### P(death within %d) ATT\n", N)
		for _, f := range factors {
			for li, ln := range f.lv {
				li := li
				e, lo, hi, mT, mC, nT, nC, cov := att(func(o *obs) bool { return f.get(o) == li }, isT, ctrlH(h), deadV(h), f.key)
				p("%-6s %-8s %s\n", f.name, ln, fmtR(e, lo, hi, mT, mC, nT, nC, cov))
			}
		}
	}
	p("\n### HP loss per turn: 30 turns after landing minus 30 turns before (diff-in-diff ATT), and raw\n")
	for _, f := range factors[:3] {
		for li, ln := range f.lv {
			li := li
			sel := func(o *obs) bool { return f.get(o) == li && o.hpOK }
			e, lo, hi, mT, mC, nT, nC, cov := att(sel, isT, ctrlH(0), func(o *obs) (float64, bool) { return o.hpAfter - o.hpBefore, true }, f.key)
			p("%-6s %-8s after-before %s\n", f.name, ln, fmtR(e, lo, hi, mT, mC, nT, nC, cov))
			e, lo, hi, mT, mC, nT, nC, cov = att(sel, isT, ctrlH(0), func(o *obs) (float64, bool) { return o.hpAfter, true }, f.key)
			p("%-6s %-8s after        %s\n", f.name, ln, fmtR(e, lo, hi, mT, mC, nT, nC, cov))
		}
	}
	p("\n### pocket: P(progress >=5 cells from the t+1 position within 60 turns) ATT\n")
	for _, f := range factors[:3] {
		for li, ln := range f.lv {
			li := li
			e, lo, hi, mT, mC, nT, nC, cov := att(func(o *obs) bool { return f.get(o) == li }, isT, ctrlH(1), func(o *obs) (float64, bool) { return o.prog60, o.prog60ok }, f.key)
			p("%-6s %-8s %s\n", f.name, ln, fmtR(e, lo, hi, mT, mC, nT, nC, cov))
		}
	}
	// Q3
	p("\n## Q3 outcomes: P(reachIring) (rows with dist>205) and P(evac); control = no throw in next 30 turns; match band x turn x hp x stall\n")
	for _, f := range factors {
		for li, ln := range f.lv {
			li := li
			e, lo, hi, mT, mC, nT, nC, cov := att(func(o *obs) bool { return f.get(o) == li && o.band <= 1 }, isT, ctrlH(0), func(o *obs) (float64, bool) { return float64(o.reachI), true }, f.key)
			p("reachI %-6s %-8s %s\n", f.name, ln, fmtR(e, lo, hi, mT, mC, nT, nC, cov))
		}
	}
	for _, f := range factors {
		for li, ln := range f.lv {
			li := li
			e, lo, hi, mT, mC, nT, nC, cov := att(func(o *obs) bool { return f.get(o) == li }, isT, ctrlH(0), func(o *obs) (float64, bool) { return float64(o.evac), true }, f.key)
			p("evac   %-6s %-8s %s\n", f.name, ln, fmtR(e, lo, hi, mT, mC, nT, nC, cov))
		}
	}
	// within-trip
	p("\n### within-trip: trips with >=1 thrower and >=1 non-thrower (thrower = >=1 throw in life)\n")
	{
		type tripAgg struct{ thr, non []*life }
		trips := map[string]*tripAgg{}
		nthrows := map[*life]int{}
		for _, l := range all {
			k := fmt.Sprint(l.round, l.trip)
			if trips[k] == nil {
				trips[k] = &tripAgg{}
			}
			for _, r := range l.rows {
				nthrows[l] += r.tp
			}
			if nthrows[l] > 0 {
				trips[k].thr = append(trips[k].thr, l)
			} else {
				trips[k].non = append(trips[k].non, l)
			}
		}
		stats := func(ls []*life) (reach, ev, minD, len_, dead float64) {
			for _, l := range ls {
				m := 1 << 30
				ri := 0
				for _, r := range l.rows {
					if r.dist < m {
						m = r.dist
					}
					if r.dist <= 200 {
						ri = 1
					}
				}
				reach += float64(ri)
				if l.endCause == "evac" {
					ev++
				}
				if l.death() {
					dead++
				}
				minD += float64(m)
				len_ += float64(l.last - l.first)
			}
			n := float64(len(ls))
			return reach / n, ev / n, minD / n, len_ / n, dead / n
		}
		var mixed int
		var sT, sN [5]float64
		var cT, cN int
		var evT, evN int
		for _, ta := range trips {
			if len(ta.thr) == 0 || len(ta.non) == 0 {
				continue
			}
			mixed++
			a, b, c, d, e := stats(ta.thr)
			x := [5]float64{a, b, c, d, e}
			a, b, c, d, e = stats(ta.non)
			y := [5]float64{a, b, c, d, e}
			for i := range sT {
				sT[i] += x[i]
				sN[i] += y[i]
			}
			cT += len(ta.thr)
			cN += len(ta.non)
			for _, l := range ta.thr {
				if l.endCause == "evac" {
					evT++
				}
			}
			for _, l := range ta.non {
				if l.endCause == "evac" {
					evN++
				}
			}
		}
		m := float64(mixed)
		p("mixed trips %d (throwers %d lives, non-throwers %d lives); trip-averaged means:\n", mixed, cT, cN)
		p("            reachIring(dist<=200)  evac   minDist  lifeLen  died\n")
		p("throwers    %.3f  %.3f  %.1f  %.1f  %.3f   (evac lives %d)\n", sT[0]/m, sT[1]/m, sT[2]/m, sT[3]/m, sT[4]/m, evT)
		p("non-thr     %.3f  %.3f  %.1f  %.1f  %.3f   (evac lives %d)\n", sN[0]/m, sN[1]/m, sN[2]/m, sN[3]/m, sN[4]/m, evN)
	}

	// Q5 decision table
	p("\n## Q5 decision table: ATT of throwing now (all throws) vs walking, match band x turn x hp x stall (fine buckets) inside each cell\n")
	p("# cell = band x stall(<20,20-59,60+) x hp(100,<100) x turn(<=450,>450); rec60 ATT cells, walk-turn equiv = ATT/walkRate(band); dDeath60; dEvac; tag E if nT>=30 && nC>=30 else G\n")
	stC := func(s int) int {
		switch {
		case s < 20:
			return 0
		case s < 60:
			return 1
		}
		return 2
	}
	stCN := []string{"<20", "20-59", "60+"}
	hpC := func(h int) int {
		if h == 0 {
			return 0
		}
		return 1
	}
	hpCN := []string{"100", "<100"}
	tC := func(t int) int {
		if t <= 450 {
			return 0
		}
		return 1
	}
	tCN := []string{"<=450", ">450"}
	p("band\tstall\thp\tturn\tnT\tnC\trec60T\trec60C\tATTrec60\tCI\twalkTurns\tATTnet60\tdDeath60\tdProg60\tdEvac\ttag\n")
	for b := 0; b < 5; b++ {
		for s := 0; s < 3; s++ {
			for h := 0; h < 2; h++ {
				for tt := 0; tt < 2; tt++ {
					b, s, h, tt := b, s, h, tt
					sel := func(o *obs) bool {
						return o.band == b && stC(o.stall) == s && hpC(o.hpB) == h && tC(o.t) == tt
					}
					key := func(o *obs) string { return fmt.Sprint(o.turB, o.hpB, o.stB) }
					e, lo, hi, mT, mC, nT, nC, _ := att(sel, isT, ctrlH(1), recV(1), key)
					en, _, _, _, _, _, _, _ := att(sel, isT, ctrlH(1), netV(1), key)
					ed, _, _, _, _, _, _, _ := att(sel, isT, ctrlH(1), deadV(1), key)
					ep, _, _, _, _, _, _, _ := att(sel, isT, ctrlH(1), func(o *obs) (float64, bool) { return o.prog60, o.prog60ok }, key)
					ee, _, _, _, _, _, _, _ := att(sel, isT, ctrlH(0), func(o *obs) (float64, bool) { return float64(o.evac), true }, key)
					tag := "G"
					if nT >= 30 && nC >= 30 {
						tag = "E"
					}
					p("%s\t%s\t%s\t%s\t%d\t%d\t%.1f\t%.1f\t%.1f\t[%.1f,%.1f]\t%.0f\t%.1f\t%+.3f\t%+.3f\t%+.4f\t%s\n", bandN[b], stCN[s], hpCN[h], tCN[tt], nT, nC, mT, mC, e, lo, hi, e/walkRate[b], en, ed, ep, ee, tag)
				}
			}
		}
	}

	// Q4 chains from throws.tsv
	// coarse rule tables
	p("\n## Q5b coarse: band x stall(<20,20-59,60+), matched inside on turn x hp x stall(fine). rec60/net60 cells, dDeath60, dEvac (control: no throw in 30), distinct treated lives / evac lives / rounds\n")
	p("band\tstall\tnT\tATTrec60 [CI]\twalkTurns\tATTnet60 [CI]\tdDeath60 [CI]\tdEvac [CI]\tthrowLives\tevacLives\trounds\ttag\n")
	coarse := func(sel func(*obs) bool, key func(*obs) string) string {
		e, lo, hi, _, _, nT, nC, _ := att(sel, isT, ctrlH(1), recV(1), key)
		en, nlo, nhi, _, _, _, _, _ := att(sel, isT, ctrlH(1), netV(1), key)
		ed, dlo, dhi, _, _, _, _, _ := att(sel, isT, ctrlH(1), deadV(1), key)
		ee, elo, ehi, _, _, _, _, _ := att(sel, isT, ctrlH(0), func(o *obs) (float64, bool) { return float64(o.evac), true }, key)
		lv, ev, rd := map[*life]bool{}, map[*life]bool{}, map[int]bool{}
		for _, o := range obsAll {
			if o.treated && sel(o) {
				lv[o.L] = true
				rd[o.ri] = true
				if o.evac == 1 {
					ev[o.L] = true
				}
			}
		}
		tag := "G"
		if nT >= 30 && nC >= 30 {
			tag = "E"
		}
		return fmt.Sprintf("%d\t%.1f [%.1f,%.1f]\t%%s\t%.1f [%.1f,%.1f]\t%+.3f [%+.2f,%+.2f]\t%+.3f [%+.2f,%+.2f]\t%d\t%d\t%d\t%s|%f", nT, e, lo, hi, en, nlo, nhi, ed, dlo, dhi, ee, elo, ehi, len(lv), len(ev), len(rd), tag, e)
	}
	emit := func(prefix string, s string, rate float64) {
		parts := strings.SplitN(s, "|", 2)
		e, _ := strconv.ParseFloat(parts[1], 64)
		p("%s\t%s\n", prefix, fmt.Sprintf(parts[0], fmt.Sprintf("%.0f", e/rate)))
	}
	keyF := func(o *obs) string { return fmt.Sprint(o.turB, o.hpB, o.stB) }
	for b := 0; b < 5; b++ {
		for s := 0; s < 3; s++ {
			b, s := b, s
			emit(bandN[b]+"\t"+stCN[s], coarse(func(o *obs) bool { return o.band == b && stC(o.stall) == s }, keyF), walkRate[b])
		}
		b := b
		emit(bandN[b]+"\tall", coarse(func(o *obs) bool { return o.band == b }, keyF), walkRate[b])
	}
	p("\n## Q5c modifiers: stall(<20,20-59,60+) x hp(100,51-99,<=50) and x turn(<=450,>450), bands >30 only, matched on band x turn x hp x stall(fine)\n")
	keyB := func(o *obs) string { return fmt.Sprint(o.band, o.turB, o.hpB, o.stB) }
	for s := 0; s < 3; s++ {
		for h := 0; h < 3; h++ {
			s, h := s, h
			emit("stall "+stCN[s]+"\thp "+hpN[h], coarse(func(o *obs) bool { return o.band <= 3 && stC(o.stall) == s && o.hpB == h }, keyB), 0.4)
		}
		for tt := 0; tt < 2; tt++ {
			s, tt := s, tt
			emit("stall "+stCN[s]+"\tturn "+tCN[tt], coarse(func(o *obs) bool { return o.band <= 3 && stC(o.stall) == s && tC(o.t) == tt }, keyB), 0.4)
		}
	}
	p("# walkTurns column in Q5c uses 0.4 cells/turn (bands mixed)\n")

	// landmark within-trip comparison
	p("\n## Q3b landmark within trip: at turn T = first throw of a trip, mice alive at T; thrower = thrown in [T, T+30]; outcomes over the rest of life\n")
	{
		type key2 struct {
			round string
			trip  int
		}
		firstThrow := map[key2]int{}
		for _, l := range all {
			for _, r := range l.rows {
				if r.tp == 1 {
					k := key2{l.round, l.trip}
					if v, ok := firstThrow[k]; !ok || r.turn < v {
						firstThrow[k] = r.turn
					}
					break
				}
			}
		}
		var n, reach, ev, dead, d60 [2]float64
		trips := 0
		byTrip := map[key2][2]int{}
		for _, l := range all {
			T, ok := firstThrow[key2{l.round, l.trip}]
			if !ok || l.first > T || l.last < T {
				continue
			}
			g := 0
			for t := T; t <= T+30 && t <= l.last; t++ {
				if l.at(t).tp == 1 {
					g = 1
					break
				}
			}
			c := byTrip[key2{l.round, l.trip}]
			c[g]++
			byTrip[key2{l.round, l.trip}] = c
			n[g]++
			if l.at(T).reachI == 1 || l.at(T).dist <= 205 {
				reach[g]++
			}
			if l.endCause == "evac" {
				ev[g]++
			}
			if l.death() {
				dead[g]++
				if l.last < T+60 {
					d60[g]++
				}
			}
		}
		for _, c := range byTrip {
			if c[0] > 0 && c[1] > 0 {
				trips++
			}
		}
		p("trips with a throw %d, of which mixed at landmark %d\n", len(byTrip), trips)
		for g, nm := range []string{"no throw in 30", "thrown in 30"} {
			p("%-15s n=%4.0f  reachIring %.3f  evac %.3f (%0.f)  diedEver %.3f  died<T+60 %.3f\n", nm, n[g], reach[g]/n[g], ev[g]/n[g], ev[g], dead[g]/n[g], d60[g]/n[g])
		}
	}

	p("\n## Q4b stalls >=40 turns broken by throwing: throws from first throw in the stall until dist drops >=5 below the anchor\n")
	p("throws\tescapes\tmedianTurns\n")
	for c := 1; c <= 8; c++ {
		ts := escTurns[c]
		sort.Ints(ts)
		med := -1
		if len(ts) > 0 {
			med = ts[len(ts)/2]
		}
		lbl := strconv.Itoa(c)
		if c == 8 {
			lbl = "8+"
		}
		p("%s\t%d\t%d\n", lbl, escN[c], med)
	}
	p("never escaped before life end, by endCause: %v\n", escNever)
	chains(os.Args[2], stallAt, recAt, p)
	_ = raw{}
}

func chains(path string, stallAt map[string]int, recAt map[string][3]float64, p func(string, ...any)) {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	sc := bufio.NewScanner(f)
	sc.Scan()
	hdr := strings.Split(sc.Text(), "\t")
	col := map[string]int{}
	for i, h := range hdr {
		col[h] = i
	}
	type th struct {
		round, mouse string
		turn         int
		ent          string
		gain         float64
		rE           float64
	}
	byM := map[string][]th{}
	for sc.Scan() {
		c := strings.Split(sc.Text(), "\t")
		g, _ := strconv.ParseFloat(c[col["gain"]], 64)
		rE, _ := strconv.ParseFloat(c[col["rE"]], 64)
		t := th{c[col["round"]], c[col["mouse"]], atoi(c[col["turn"]]), c[col["ex"]] + "," + c[col["ey"]], g, rE}
		byM[t.round+"|"+t.mouse] = append(byM[t.round+"|"+t.mouse], t)
	}
	p("\n## Q4 repeated throws from the same entrance by the same mouse (run = consecutive throws from one entrance, <=15 turns apart)\n")
	type agg struct {
		n, g, gpos, r30, r30n, r60, r60n, esc float64
	}
	byK := map[int]*agg{}
	runLen := map[int]int{}
	runEsc := map[int][2]int{}
	joined, missing := 0, 0
	kb := func(k int) int {
		if k >= 6 {
			return 6
		}
		if k >= 4 {
			return 4
		}
		return k
	}
	for _, ts := range byM {
		sort.Slice(ts, func(i, j int) bool { return ts[i].turn < ts[j].turn })
		var run []th
		flush := func() {
			if len(run) == 0 {
				return
			}
			L := len(run)
			if L > 6 {
				L = 6
			}
			runLen[L]++
			last := run[len(run)-1]
			r, ok := recAt[last.round+"|"+last.mouse+"|"+strconv.Itoa(last.turn)]
			e := runEsc[L]
			if ok && !math.IsNaN(r[0]) {
				if r[0] >= 5 {
					e[0]++
				}
				e[1]++
			}
			runEsc[L] = e
			run = nil
		}
		for i, t := range ts {
			if i > 0 && (t.ent != ts[i-1].ent || t.turn-ts[i-1].turn > 15) {
				flush()
			}
			run = append(run, t)
			k := kb(len(run))
			if byK[k] == nil {
				byK[k] = &agg{}
			}
			a := byK[k]
			a.n++
			a.g += t.gain
			if t.gain > 0 {
				a.gpos++
			}
			key := t.round + "|" + t.mouse + "|" + strconv.Itoa(t.turn)
			if r, ok := recAt[key]; ok {
				joined++
				if !math.IsNaN(r[0]) {
					a.r30 += r[0]
					a.r30n++
					if r[0] >= 5 {
						a.esc++
					}
				}
				if !math.IsNaN(r[1]) {
					a.r60 += r[1]
					a.r60n++
				}
			} else {
				missing++
			}
		}
		flush()
	}
	p("# joined to panel %d, missing %d (rec averaged over complete windows only: alive at t+N or evacuated)\n", joined, missing)
	p("k(th throw in run)\tn\tmeanImmGain\tP(inward)\tmeanRec30\tmeanRec60\tP(rec30>=5)\n")
	for _, k := range []int{1, 2, 3, 4, 6} {
		a := byK[k]
		if a == nil {
			continue
		}
		lbl := strconv.Itoa(k)
		if k == 4 {
			lbl = "4-5"
		} else if k == 6 {
			lbl = "6+"
		}
		p("%s\t%.0f\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\n", lbl, a.n, a.g/a.n, a.gpos/a.n, a.r30/a.r30n, a.r60/a.r60n, a.esc/a.r30n)
	}
	p("\nrun length\truns\tP(rec30>=5 after last throw of run)\n")
	for L := 1; L <= 6; L++ {
		e := runEsc[L]
		lbl := strconv.Itoa(L)
		if L == 6 {
			lbl = "6+"
		}
		p("%s\t%d\t%.2f (%d/%d)\n", lbl, runLen[L], float64(e[0])/math.Max(1, float64(e[1])), e[0], e[1])
	}
}
