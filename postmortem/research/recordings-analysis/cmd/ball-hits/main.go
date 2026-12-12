// ball-hits: classify every logged ball hit on our mice and estimate what
// counter-measures would have avoided.
// usage: ball-hits <recordings dir> <out dir> [round turn ...]  (extra args: print those frames)
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"ra/bl"
	"ra/rec"
)

type Cell = rec.Cell

type hit struct {
	round      string
	turn       int // result frame N
	mouse      string
	kind       string // hp, death, cap
	cell       Cell
	hasCell    bool
	start      Cell
	exec       []Cell // start + executed steps
	path       []Cell
	steps      int
	hasCmd     bool
	hasResult  bool
	reason     string
	lane       *bl.Lane
	laneHow    string
	tags       map[string]bool
	gapSeen    int // turns between last sighting <= N-1 and N-1 (-1 none)
	nSightPrev int
	group      int
}

func main() {
	dir, out := os.Args[1], os.Args[2]
	os.MkdirAll(out, 0o755)
	rounds, err := rec.LoadAll(dir, nil)
	if err != nil {
		panic(err)
	}
	var hits []*hit
	missingFrames := 0
	noLogsRounds := []string{}
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			noLogsRounds = append(noLogsRounds, r.ID)
			continue
		}
		ix := bl.NewIndex(r)
		lanes := ix.Lanes()
		var roundHits []*hit
		for _, fr := range r.Frames {
			for _, l := range fr.Logs {
				var k string
				switch {
				case l.Has("hit by rolling ball"):
					k = "hp"
				case l.Has("crushed by a rolling ball"):
					k = "death"
				case l.Has("absorbing rolling ball"):
					k = "cap"
				default:
					continue
				}
				h := &hit{round: r.ID, turn: fr.TurnNo, mouse: l.MouseID(), kind: k, tags: map[string]bool{}, gapSeen: -1}
				if cs := l.Cells(); len(cs) > 0 {
					h.cell, h.hasCell = cs[0], true
				}
				prev := ix.ByTurn[fr.TurnNo-1]
				if prev == nil {
					missingFrames++
					h.tags["no frame N-1"] = true
					hits = append(hits, h)
					continue
				}
				found := false
				for _, m := range prev.State.Mice {
					if m.ID == h.mouse {
						h.start, found = m.Position, true
					}
				}
				if !found {
					h.tags["mouse not in frame N-1"] = true
				}
				for _, c := range prev.Command.Mice {
					if c.ID == h.mouse {
						h.path, h.hasCmd = c.Path, true
					}
				}
				for _, m := range fr.State.Moves {
					if m.MouseID == h.mouse {
						h.hasResult, h.steps, h.reason = true, m.Steps, m.Reason
					}
				}
				h.exec = []Cell{h.start}
				for i := 0; i < h.steps && i < len(h.path); i++ {
					h.exec = append(h.exec, h.path[i])
				}
				for _, ol := range fr.Logs {
					if ol.Has("teleported") && ol.MouseID() == h.mouse {
						if cs := ol.Cells(); len(cs) == 2 {
							h.exec = append(h.exec, cs[1])
							h.tags["t teleported this turn"] = true
						}
					}
				}
				if !h.hasCell {
					// fall back to the result/current position
					for _, m := range fr.State.Moves {
						if m.MouseID == h.mouse {
							h.cell = m.Position
						}
					}
					if h.cell == (Cell{}) {
						h.cell = h.exec[len(h.exec)-1]
					}
				}
				roundHits = append(roundHits, h)
			}
		}
		for _, h := range roundHits {
			classify(ix, lanes, h)
		}
		// multi-mouse groups: same turn, same lane (or same line within 12)
		g := 0
		for i, h := range roundHits {
			if h.group != 0 {
				continue
			}
			g++
			h.group = g
			for _, o := range roundHits[i+1:] {
				if o.turn == h.turn && o.group == 0 && sameBall(h, o) {
					o.group = g
				}
			}
		}
		cnt := map[int]int{}
		for _, h := range roundHits {
			cnt[h.group]++
		}
		for _, h := range roundHits {
			h.group = h.group*1000 + 0
			if cnt[h.group/1000] > 1 {
				h.tags["f multi-mouse hit"] = true
			}
		}
		// mark the extra mice of each group (all but one)
		firstOf := map[int]bool{}
		for _, h := range roundHits {
			if h.tags["f multi-mouse hit"] {
				if firstOf[h.group] {
					h.tags["f extra mouse in multi hit"] = true
				}
				firstOf[h.group] = true
			}
		}
		hits = append(hits, roundHits...)
	}
	report(hits, out, missingFrames, noLogsRounds)
	// optional spot checks
	for i := 3; i+1 < len(os.Args); i += 2 {
		t, _ := strconv.Atoi(os.Args[i+1])
		spot(rounds[os.Args[i]], t, hits)
	}
}

func sameBall(a, b *hit) bool {
	if a.lane != nil && a.lane == b.lane {
		return true
	}
	if a.lane != nil || b.lane != nil {
		// one identified, the other not: same line within 12 cells
	}
	if a.cell[0] == b.cell[0] && bl.Abs(a.cell[1]-b.cell[1]) <= 12 {
		return true
	}
	if a.cell[1] == b.cell[1] && bl.Abs(a.cell[0]-b.cell[0]) <= 12 {
		return true
	}
	return false
}

func onLine(l *bl.Lane, c Cell) bool { return l.Contains(c) }

func classify(ix *bl.Index, lanes []*bl.Lane, h *hit) {
	n := h.turn
	t := h.tags
	if h.tags["mouse not in frame N-1"] {
		return
	}
	// identify the lane: a lane containing the hit cell whose oracle sweep
	// during N-1 -> N covers the hit cell (or any executed cell).
	var cands []*bl.Lane
	for _, l := range lanes {
		if l.Contains(h.cell) {
			cands = append(cands, l)
		}
	}
	for _, l := range cands {
		if lo, hi, ok := l.Oracle(); ok {
			p, g := bl.PosAt(l.Sights[0], lo, hi, n-1)
			sw := bl.Sweep(p, g, lo, hi)
			for _, v := range sw {
				if v == h.cell[l.Line.Axis] {
					h.lane, h.laneHow = l, "oracle sweep covers hit cell"
				}
			}
		}
	}
	if h.lane == nil && len(cands) == 1 {
		h.lane, h.laneHow = cands[0], "only lane through hit cell (ends unknown or sweep miss)"
		if _, _, ok := cands[0].Oracle(); ok {
			h.laneHow = "only lane, oracle sweep MISSES hit cell"
		}
	}
	if h.lane == nil && len(cands) > 1 {
		h.laneHow = "ambiguous: lanes on both axes"
	}
	if h.lane == nil && len(cands) == 0 {
		h.laneHow = "no ball ever seen on either line through hit cell"
	}
	// (a) seen floor at decision time
	if f, ok := ix.CellFirst[h.cell]; ok && f <= n-1 {
		t["a hit cell seen floor by N-1"] = true
	} else {
		t["a hit cell unseen at N-1"] = true
	}
	// own mice stood on the hit cell before?
	stood := false
	for _, fr := range ix.R.Frames {
		if fr.TurnNo >= n {
			break
		}
		for _, m := range fr.State.Mice {
			if m.Position == h.cell {
				stood = true
			}
		}
	}
	if !stood {
		t["a first time any own mouse on hit cell"] = true
	}
	// (d) stationary
	if !h.hasCmd || len(h.path) == 0 {
		t["d stationary: no path sent"] = true
	} else if !h.hasResult {
		t["d stationary: path sent, no move result (dropped/late?)"] = true
	} else if h.steps == 0 {
		t["d stationary: path sent, 0 steps"] = true
	} else {
		t["d moved"] = true
	}
	// hit cell location in executed path
	idx := -1
	for i, c := range h.exec {
		if c == h.cell {
			idx = i
		}
	}
	switch {
	case idx == 0:
		t["g hit cell = start cell"] = true
	case idx > 0 && idx == len(h.exec)-1:
		t["g hit cell = end cell of move"] = true
	case idx > 0:
		t["g hit cell = intermediate cell"] = true
	default:
		t["g hit cell not on executed path"] = true
	}
	l := h.lane
	if l == nil {
		// any sighting on either line through hit cell (any segment)?
		for _, ax := range []int{0, 1} {
			for _, s := range ix.Sights[bl.LineOf(h.cell, ax)] {
				if s.Turn <= n-1 {
					t["b (unidentified) some ball seen on row/col of hit cell before"] = true
				}
			}
		}
		t["b lane unidentified"] = true
		return
	}
	a := l.Line.Axis
	// (b) sightings before
	last := -1
	for _, s := range l.Sights {
		if s.Turn <= n-1 {
			last = s.Turn
			h.nSightPrev++
		}
	}
	if last < 0 {
		t["b lane: no sighting before N-1"] = true
	} else {
		h.gapSeen = n - 1 - last
		if h.gapSeen == 0 {
			t["c ball visible in frame N-1"] = true
		}
		t["b lane: seen before"] = true
	}
	// (c) also visible in N (after)?
	for _, s := range l.Sights {
		if s.Turn == n {
			t["c ball visible in frame N (result)"] = true
		}
	}
	// (e) started on lane
	if l.Contains(h.start) {
		t["e started the turn on the lane"] = true
	}
	// knowledge at decision time: ends learned by N-1 (reflection seen) or
	// wall-bounded with wall known by N-1 and matching the true end.
	endKnownBy := func(side, by int) bool {
		if l.Ends[side] >= 0 && l.EndTurn[side] <= by {
			return true
		}
		return false
	}
	wallKnownBy := func(side, by int) bool {
		e := l.SegLo
		d := -1
		if side == 1 {
			e, d = l.SegHi, 1
		}
		c := l.Sights[0].Pos
		c[a] = e + d
		return ix.Blocked(c, by)
	}
	endKnown := func(side int) bool { return endKnownBy(side, n-1) }
	wallKnown := func(side int) bool { return wallKnownBy(side, n-1) }
	olo, ohi, ook := l.Oracle()
	if !ook {
		t["h oracle lane unavailable (multi-ball or inconsistent)"] = true
		if last >= 0 {
			t["h lane seen, no oracle"] = true
		}
		return
	}
	if last >= 0 {
		k0, k1 := endKnown(0), endKnown(1)
		w0, w1 := wallKnown(0) && olo == l.SegLo, wallKnown(1) && ohi == l.SegHi
		switch {
		case k0 && k1:
			t["h seen; exact prediction possible at N-1 (both ends seen reflecting)"] = true
		case (k0 || w0) && (k1 || w1):
			t["h seen; exact prediction possible at N-1 (an end only from a known wall)"] = true
		default:
			t["h seen; an end unknown at N-1"] = true
			if h.nSightPrev >= 2 {
				t["h seen; an end unknown at N-1; >=2 sightings"] = true
			}
		}
	}
	p, g := bl.PosAt(l.Sights[0], olo, ohi, n-1)
	sw := bl.Sweep(p, g, olo, ohi)
	in := map[int]bool{}
	for _, v := range sw {
		in[v] = true
	}
	if l.Contains(h.start) && in[h.start[a]] {
		t["e start cell on this turn's sweep"] = true
		seenBy := false
		for _, s := range l.Sights {
			if s.Turn <= n-2 {
				seenBy = true
			}
		}
		ok0 := endKnownBy(0, n-2) || wallKnownBy(0, n-2) && olo == l.SegLo
		ok1 := endKnownBy(1, n-2) || wallKnownBy(1, n-2) && ohi == l.SegHi
		if seenBy && ok0 && ok1 {
			t["e start on sweep; exactly predictable at N-2 (D28 rule)"] = true
		}
	}
	// first executed cell on the lane (entry) and whether it is swept
	for i, c := range h.exec {
		if l.Contains(c) {
			if i > 0 {
				if in[c[a]] {
					t["i entered lane this turn; entry cell itself swept"] = true
				} else {
					t["i entered lane this turn; entry cell NOT swept"] = true
				}
			}
			break
		}
	}
	// ball at N-1 on a visible cell (then it was listed)
	c := l.Sights[0].Pos
	c[a] = p
	for _, v := range ix.ByTurn[n-1].State.Cells {
		if v == c {
			t["c oracle ball cell visible in N-1"] = true
		}
	}
	// executed path intersects sweep?
	hitOK := false
	entered := h.exec
	if len(entered) > 1 {
		entered = entered[1:]
	}
	for _, e := range entered {
		if l.Contains(e) && in[e[a]] {
			hitOK = true
		}
	}
	if hitOK {
		t["z oracle sweep intersects entered cells (hit rule)"] = true
	} else {
		t["z oracle sweep misses entered cells"] = true
	}
}

func report(hits []*hit, out string, missing int, noLogs []string) {
	f, _ := os.Create(filepath.Join(out, "hits.tsv"))
	defer f.Close()
	fmt.Fprintln(f, "round\tturnN\tmouse\tkind\tcell\tstart\tpath\tsteps\treason\tlane\tlaneHow\tgapSeen\tnSightPrev\tgroup\ttags")
	byRound := map[string]map[string]int{}
	tagCnt := map[string]int{}
	kinds := map[string]int{}
	how := map[string]int{}
	gaps := map[string]int{}
	for _, h := range hits {
		kinds[h.kind]++
		how[h.laneHow]++
		if byRound[h.round] == nil {
			byRound[h.round] = map[string]int{}
		}
		byRound[h.round][h.kind]++
		var tg []string
		for k := range h.tags {
			tg = append(tg, k)
			tagCnt[k]++
		}
		sort.Strings(tg)
		ln := "-"
		if h.lane != nil {
			ln = fmt.Sprintf("%v[%d..%d ends %d,%d]", h.lane.Line, h.lane.SegLo, h.lane.SegHi, h.lane.Ends[0], h.lane.Ends[1])
		}
		switch {
		case h.gapSeen < 0:
			gaps["never before"]++
		case h.gapSeen == 0:
			gaps["0 (visible N-1)"]++
		case h.gapSeen <= 3:
			gaps["1-3"]++
		case h.gapSeen <= 10:
			gaps["4-10"]++
		case h.gapSeen <= 50:
			gaps["11-50"]++
		default:
			gaps[">50"]++
		}
		fmt.Fprintf(f, "%s\t%d\t%s\t%s\t%v\t%v\t%v\t%d\t%s\t%s\t%s\t%d\t%d\t%d\t%s\n", h.round, h.turn, h.mouse[:8], h.kind, h.cell, h.start, h.path, h.steps, h.reason, ln, h.laneHow, h.gapSeen, h.nSightPrev, h.group, category(h)+" | "+strings.Join(tg, "; "))
	}
	fmt.Printf("rounds without team logs (excluded): %v\n", noLogs)
	fmt.Printf("ball hit log lines: %d  %v; without frame N-1: %d\n", len(hits), kinds, missing)
	fmt.Println("lane identification:")
	pm(how)
	fmt.Println("turns since the lane's last sighting (at N-1):")
	pm(gaps)
	fmt.Println("tags:")
	pm(tagCnt)
	crossTab(hits)
}

func pm(m map[string]int) {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Printf("  %-70s %d\n", k, m[k])
	}
}

func spot(r *rec.Round, n int, hits []*hit) {
	fmt.Printf("\n--- spot check %s result frame %d ---\n", r.ID, n)
	ix := bl.NewIndex(r)
	for _, t := range []int{n - 2, n - 1, n} {
		fr := ix.ByTurn[t]
		if fr == nil {
			continue
		}
		fmt.Printf("frame %d balls:", t)
		for _, s := range ix.SightsTurn[t] {
			fmt.Printf(" %v%+d(axis%d)", s.Pos, s.Sign, s.Axis)
		}
		fmt.Println()
		for _, m := range fr.State.Mice {
			fmt.Printf("  mouse %s at %v hp %d", m.ID[:8], m.Position, m.HP)
			for _, c := range fr.Command.Mice {
				if c.ID == m.ID {
					fmt.Printf(" cmd path %v", c.Path)
				}
			}
			for _, mv := range fr.State.Moves {
				if mv.MouseID == m.ID {
					fmt.Printf(" | result steps %d/%d reason %v", mv.Steps, mv.Requested, mv.Reason)
				}
			}
			fmt.Println()
		}
		for _, l := range fr.Logs {
			if strings.Contains(l.Message, "ball") {
				fmt.Println("  log:", l.Message)
			}
		}
	}
	for _, h := range hits {
		if h.round == r.ID && h.turn == n {
			var tg []string
			for k := range h.tags {
				tg = append(tg, k)
			}
			sort.Strings(tg)
			fmt.Printf("  CLASS %s %s cell %v lane %s gap %d: %s\n", h.mouse[:8], h.kind, h.cell, h.laneHow, h.gapSeen, strings.Join(tg, "; "))
		}
	}
}

func stationary(h *hit) bool {
	return !h.tags["d moved"]
}

func category(h *hit) string {
	t := h.tags
	switch {
	case t["t teleported this turn"]:
		return "T  teleport landed mouse on the sweep"
	case h.gapSeen == 0:
		switch {
		case stationary(h):
			return "V1 ball visible at N-1; mouse stationary"
		case t["e started the turn on the lane"]:
			return "V2 ball visible at N-1; mouse moved along/off the lane into the sweep"
		default:
			return "V3 ball visible at N-1; mouse stepped onto the lane into the sweep"
		}
	case h.gapSeen > 0:
		switch {
		case t["h seen; exact prediction possible at N-1 (both ends seen reflecting)"] || t["h seen; exact prediction possible at N-1 (an end only from a known wall)"]:
			return "S1 seen earlier; exactly predictable at N-1"
		case t["h seen; an end unknown at N-1; >=2 sightings"]:
			return "S2 seen earlier; an end unknown; >=2 sightings"
		default:
			return "S3 seen earlier; an end unknown, 1 sighting / no oracle"
		}
	case h.lane != nil:
		return "U1 never seen before; lane seen later"
	default:
		return "U2 never seen on either line through hit cell"
	}
}

func crossTab(hits []*hit) {
	type row struct{ n, hp, cap, death, stat, extra, entryFree, entrySwept, unseenCell, startSweep, d28 int }
	rows := map[string]*row{}
	per := map[string]map[string]int{}
	for _, h := range hits {
		c := category(h)
		r := rows[c]
		if r == nil {
			r = &row{}
			rows[c] = r
		}
		r.n++
		switch h.kind {
		case "hp":
			r.hp++
		case "cap":
			r.cap++
		case "death":
			r.death++
		}
		if stationary(h) {
			r.stat++
		}
		if h.tags["f extra mouse in multi hit"] {
			r.extra++
		}
		if h.tags["i entered lane this turn; entry cell NOT swept"] {
			r.entryFree++
		}
		if h.tags["i entered lane this turn; entry cell itself swept"] {
			r.entrySwept++
		}
		if h.tags["a hit cell unseen at N-1"] {
			r.unseenCell++
		}
		if h.tags["e start cell on this turn's sweep"] {
			r.startSweep++
		}
		if h.tags["e start on sweep; exactly predictable at N-2 (D28 rule)"] {
			r.d28++
		}
		if per[h.round] == nil {
			per[h.round] = map[string]int{}
		}
		per[h.round][c[:2]]++
		per[h.round]["all"]++
		if h.kind == "death" {
			per[h.round]["death"]++
		}
	}
	var ks []string
	for k := range rows {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	fmt.Println("\n== category cross-tab ==")
	fmt.Println("| category | hits | hp | cap | death | stationary | extra mouse in multi-hit | entered lane, entry cell not swept | entered lane, entry swept | hit cell unseen at N-1 | start on sweep | start on sweep & predictable at N-2 |")
	fmt.Println("|---|---|---|---|---|---|---|---|---|---|---|---|")
	tot := row{}
	for _, k := range ks {
		r := rows[k]
		fmt.Printf("| %s | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d |\n", k, r.n, r.hp, r.cap, r.death, r.stat, r.extra, r.entryFree, r.entrySwept, r.unseenCell, r.startSweep, r.d28)
		tot.n += r.n
		tot.hp += r.hp
		tot.cap += r.cap
		tot.death += r.death
		tot.stat += r.stat
		tot.extra += r.extra
		tot.entryFree += r.entryFree
		tot.entrySwept += r.entrySwept
		tot.unseenCell += r.unseenCell
		tot.startSweep += r.startSweep
		tot.d28 += r.d28
	}
	fmt.Printf("| total | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d |\n", tot.n, tot.hp, tot.cap, tot.death, tot.stat, tot.extra, tot.entryFree, tot.entrySwept, tot.unseenCell, tot.startSweep, tot.d28)
	var rs []string
	for r := range per {
		rs = append(rs, r)
	}
	sort.Strings(rs)
	fmt.Println("\n== per round: all deaths T V1 V2 V3 S1 S2 S3 U1 U2 ==")
	for _, r := range rs {
		p := per[r]
		fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", r, p["all"], p["death"], p["T "], p["V1"], p["V2"], p["V3"], p["S1"], p["S2"], p["S3"], p["U1"], p["U2"])
	}
}
