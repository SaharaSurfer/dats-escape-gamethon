// panel: per mouse-turn state + outcomes, per mouse-life, per death, per event.
// go run . <recordings> <outdir>
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"ph/seg"
	"ra/rec"
)

type life struct {
	round, mouse       string
	trip               int
	tripStart          int
	first, last        int // frame turns
	lastIdx            int
	endCause           string // hatch ball hit stay evac recall roundend gone
	coinsDeliv         int
	minDist            float64
	minDistTurn        int
	firstIring         int
	reachExit          bool
	roundLast          int
	dists              map[int]float64 // turn -> dist (for future-min)
}

var pickRe = regexp.MustCompile(`picked up (\d+ )?(cheese|coin|cap|armor|boots|belt|from a bag: .*?) \(cheese`)

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	out := os.Args[2]
	os.MkdirAll(out, 0o755)
	mt := w(filepath.Join(out, "mt.tsv"))
	lv := w(filepath.Join(out, "lives.tsv"))
	dt := w(filepath.Join(out, "deaths.tsv"))
	ev := w(filepath.Join(out, "events.tsv"))
	defer mt.Flush()
	defer lv.Flush()
	defer dt.Flush()
	defer ev.Flush()
	fmt.Fprintln(mt, "round\ttrip\ttripStart\tmouse\tturn\tage\thp\tcheese\tcoins\tboots\tbelt\tarmor\tcap\tspeed\tdist\tzone\tsquad\tsquadN0\tendTurn\tendCause\tsurv50\tsurv100\tsurv200\tfutMin\treachIring\tevac\tcoinsDeliv\tevHatch\tevBall\tevHit\tevTp\tevPickCheese\tevPickCoin\tevPickGear\tevPickBag\tevAte\tevCapSave\tevArmorSave\tevLeft\tdistNearCheese\tdistNearCoin\tdistNearBag\tenemyNear")
	fmt.Fprintln(lv, "round\ttrip\ttripStart\tmouse\tfirst\tlast\tendCause\tcoinsDeliv\tminDist\tminDistTurn\tfirstIring\tsquadN0\tstartDist")
	fmt.Fprintln(dt, "round\ttrip\tmouse\tturn\tage\tcause\thpBefore\tcheeseBefore\tcoinsBefore\tcap\tarmor\tboots\tbelt\tdist\tzone\tsquad\tdmg")
	fmt.Fprintln(ev, "round\ttrip\tmouse\tturn\tage\tkind\tdetail\thpBefore\tcheeseBefore\tcoinsBefore\tcapB\tarmorB\tbootsB\tbeltB\tdistBefore\tdistAfter\tzoneBefore\tsquad\tendTurn\tendCause\tevac\tcoinsDeliv")
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		trips := seg.Trips(r)
		// carry trip number across empty frames
		tripAt := make([]int, len(r.Frames))
		cur := 0
		for i := range r.Frames {
			if trips[i] != 0 {
				cur = trips[i]
			}
			tripAt[i] = cur
		}
		tripStart := map[int]int{}
		tripN0 := map[int]int{}
		for i, fr := range r.Frames {
			if trips[i] != 0 {
				if _, ok := tripStart[trips[i]]; !ok {
					tripStart[trips[i]] = fr.TurnNo
					tripN0[trips[i]] = len(fr.State.Mice)
				}
			}
		}
		roundLast := r.Frames[len(r.Frames)-1].TurnNo
		// lives
		lives := map[string]*life{} // key trip/mouse
		key := func(t int, id string) string { return strconv.Itoa(t) + "/" + id }
		type prev struct {
			m   rec.Mouse
			idx int
		}
		for i, fr := range r.Frames {
			t := trips[i]
			if t == 0 {
				continue
			}
			for _, m := range fr.State.Mice {
				k := key(t, m.ID)
				l := lives[k]
				if l == nil {
					l = &life{round: r.ID, mouse: m.ID, trip: t, tripStart: tripStart[t], first: fr.TurnNo, minDist: 1e9, firstIring: -1, roundLast: roundLast, dists: map[int]float64{}}
					lives[k] = l
				}
				l.last = fr.TurnNo
				l.lastIdx = i
				d := r.Dist(m.Position)
				l.dists[fr.TurnNo] = d
				if d < l.minDist {
					l.minDist, l.minDistTurn = d, fr.TurnNo
				}
				if l.firstIring < 0 && d <= r.InnerRadius()+3 {
					l.firstIring = fr.TurnNo
				}
			}
		}
		// end causes from logs: a log in frame i refers to processing of frame i-1's turn; mouse last seen at frame i-1 (or earlier if gap)
		for i, fr := range r.Frames {
			t := tripAt[i]
			for _, l := range fr.Logs {
				id := l.MouseID()
				if id == "" {
					continue
				}
				lf := lives[key(t, id)]
				if lf == nil && t > 1 {
					lf = lives[key(t-1, id)]
				}
				if lf == nil {
					continue
				}
				switch {
				case l.Has("evacuated from centre"):
					lf.endCause = "evac"
					lf.coinsDeliv = l.Ints()[0]
					lf.reachExit = true
				case l.Has("was killed by a hit"):
					lf.endCause = "hit"
				case l.Has("fell into a hatch") && l.Has("died"):
					lf.endCause = "hatch"
				case l.Has("crushed by a rolling ball"):
					lf.endCause = "ball"
				case l.Has("died from overstaying"):
					lf.endCause = "stay"
				}
			}
			// recalls: move results with reason recalled on frame i refer to mice present at i-1
			for _, mv := range fr.State.Moves {
				if mv.Reason == "recalled" {
					if lf := lives[key(t, mv.MouseID)]; lf != nil && lf.endCause == "" {
						lf.endCause = "recall"
					}
				}
			}
		}
		for _, lf := range lives {
			if lf.endCause == "" {
				if lf.last >= roundLast-1 {
					lf.endCause = "roundend"
				} else {
					lf.endCause = "gone"
				}
			}
			fmt.Fprintf(lv, "%s\t%d\t%d\t%s\t%d\t%d\t%s\t%d\t%.0f\t%d\t%d\t%d\t%.0f\n", r.ID, lf.trip, lf.tripStart, lf.mouse, lf.first, lf.last, lf.endCause, lf.coinsDeliv, lf.minDist, lf.minDistTurn, lf.firstIring, tripN0[lf.trip], lf.dists[lf.first])
		}
		alive := func(lf *life, turn int) int {
			if lf.last >= turn || lf.endCause == "evac" || lf.endCause == "roundend" || lf.endCause == "recall" {
				return 1
			}
			return 0
		}
		// mouse-turn rows
		prevState := map[string]prev{} // mouse -> previous frame's mouse (same trip)
		prevTrip := 0
		for i, fr := range r.Frames {
			t := trips[i]
			if t != prevTrip {
				prevState = map[string]prev{}
				prevTrip = t
			}
			if t == 0 {
				continue
			}
			// events this frame per mouse
			type evs struct {
				hatch, ball, hit, tp, pkCheese, pkCoin, pkGear, pkBag, ate, capSave, armorSave, left int
				details                                                                            []string
			}
			E := map[string]*evs{}
			get := func(id string) *evs {
				e := E[id]
				if e == nil {
					e = &evs{}
					E[id] = e
				}
				return e
			}
			for _, l := range fr.Logs {
				id := l.MouseID()
				if id == "" {
					continue
				}
				e := get(id)
				switch {
				case l.Has("fell into a hatch"):
					e.hatch++
				case l.Has("cap shattered absorbing hatch"):
					e.capSave++
					e.details = append(e.details, "capsave:hatch")
				case l.Has("cap shattered absorbing rolling"):
					e.capSave++
					e.details = append(e.details, "capsave:ball")
				case l.Has("armor shattered"):
					e.armorSave++
					e.details = append(e.details, "armorsave")
				case l.Has("hit by rolling ball"), l.Has("crushed by a rolling ball"):
					e.ball++
				case l.Has("was hit in the"):
					e.hit++
				case l.Has("teleported"):
					e.tp++
					e.details = append(e.details, "tp")
				case l.Has("picked up from a bag"):
					e.pkBag++
					e.details = append(e.details, "bag:"+strings.TrimSpace(between(l.Message, "from a bag: ", " (cheese")))
				case l.Has("picked up"):
					m := pickRe.FindStringSubmatch(l.Message)
					if m != nil {
						n := 1
						if m[1] != "" {
							n, _ = strconv.Atoi(strings.TrimSpace(m[1]))
						}
						switch m[2] {
						case "cheese":
							e.pkCheese += n
							e.details = append(e.details, "cheese:"+strconv.Itoa(n))
						case "coin":
							e.pkCoin += n
							e.details = append(e.details, "coin:"+strconv.Itoa(n))
						default:
							e.pkGear++
							e.details = append(e.details, "gear:"+m[2])
						}
					}
				case l.Has("ate ") && l.Has("cheese"):
					e.ate += l.Ints()[0]
					e.details = append(e.details, "ate:"+strconv.Itoa(l.Ints()[0]))
				case l.Has("left on the ground"):
					e.left++
					e.details = append(e.details, "left:"+between(l.Message, "left on the ground ", " ("))
				}
			}
			squad := len(fr.State.Mice)
			for _, m := range fr.State.Mice {
				lf := lives[key(t, m.ID)]
				d := r.Dist(m.Position)
				fut := 1e9
				for tt, dd := range lf.dists {
					if tt >= fr.TurnNo && dd < fut {
						fut = dd
					}
				}
				e := get(m.ID)
				reachI := 0
				if lf.firstIring >= 0 && lf.firstIring >= fr.TurnNo || lf.endCause == "evac" {
					reachI = 1
				}
				evac := 0
				if lf.endCause == "evac" {
					evac = 1
				}
				nc, nco, nb := nearest(fr.State.Cheese, m.Position), nearest(fr.State.Coins, m.Position), 9999
				for _, b := range fr.State.Bags {
					if c := cheb(b.Position, m.Position); c < nb {
						nb = c
					}
				}
				en := 0
				for _, x := range fr.State.Enemy {
					if cheb(x.Position, m.Position) <= 25 {
						en++
					}
				}
				fmt.Fprintf(mt, "%s\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%.0f\t%s\t%d\t%d\t%d\t%s\t%d\t%d\t%d\t%.0f\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n",
					r.ID, t, tripStart[t], m.ID, fr.TurnNo, fr.TurnNo-tripStart[t], m.HP, m.Pocket.Cheese, m.Pocket.Coins, m.Equipment.Boots, m.Equipment.Belt, m.Equipment.Armor, m.Equipment.Cap, m.Speed, d, r.Zone(m.Position), squad, tripN0[t], lf.last, lf.endCause,
					alive(lf, fr.TurnNo+50), alive(lf, fr.TurnNo+100), alive(lf, fr.TurnNo+200), fut, reachI, evac, lf.coinsDeliv,
					e.hatch, e.ball, e.hit, e.tp, e.pkCheese, e.pkCoin, e.pkGear, e.pkBag, e.ate, e.capSave, e.armorSave, e.left, nc, nco, nb, en)
				// events with before-state
				if p, ok := prevState[m.ID]; ok && len(e.details) > 0 {
					for _, dts := range e.details {
						kind := dts
						if k := strings.IndexByte(dts, ':'); k >= 0 {
							kind = dts[:k]
						}
						fmt.Fprintf(ev, "%s\t%d\t%s\t%d\t%d\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%.0f\t%.0f\t%s\t%d\t%d\t%s\t%d\t%d\n",
							r.ID, t, m.ID, fr.TurnNo, fr.TurnNo-tripStart[t], kind, dts, p.m.HP, p.m.Pocket.Cheese, p.m.Pocket.Coins, p.m.Equipment.Cap, p.m.Equipment.Armor, p.m.Equipment.Boots, p.m.Equipment.Belt, r.Dist(p.m.Position), d, r.Zone(p.m.Position), squad, lf.last, lf.endCause, evac, lf.coinsDeliv)
					}
				}
			}
			// deaths: mice present in previous frame of this trip but not now, with a death cause
			now := map[string]bool{}
			for _, m := range fr.State.Mice {
				now[m.ID] = true
			}
			for id, p := range prevState {
				if now[id] {
					continue
				}
				lf := lives[key(t, id)]
				if lf == nil {
					continue
				}
				if lf.endCause == "hatch" || lf.endCause == "ball" || lf.endCause == "hit" || lf.endCause == "stay" {
					dmg := 0
					for _, l := range fr.Logs {
						if l.MouseID() == id && (l.Has("damage") || l.Has("hit in the")) {
							for _, n := range l.Ints() {
								if n > dmg && n <= 100 {
									dmg = n
									break
								}
							}
						}
					}
					fmt.Fprintf(dt, "%s\t%d\t%s\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%.0f\t%s\t%d\t%d\n",
						r.ID, t, id, fr.TurnNo-1, fr.TurnNo-1-tripStart[t], lf.endCause, p.m.HP, p.m.Pocket.Cheese, p.m.Pocket.Coins, p.m.Equipment.Cap, p.m.Equipment.Armor, p.m.Equipment.Boots, p.m.Equipment.Belt, r.Dist(p.m.Position), r.Zone(p.m.Position), len(r.Frames[p.idx].State.Mice), dmg)
				}
				delete(prevState, id)
			}
			for _, m := range fr.State.Mice {
				prevState[m.ID] = prev{m, i}
			}
		}
	}
}

func between(s, a, b string) string {
	i := strings.Index(s, a)
	if i < 0 {
		return ""
	}
	s = s[i+len(a):]
	j := strings.Index(s, b)
	if j < 0 {
		return s
	}
	return s[:j]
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

func nearest(cs []rec.Cell, p rec.Cell) int {
	best := 9999
	for _, c := range cs {
		if d := cheb(c, p); d < best {
			best = d
		}
	}
	return best
}

func w(path string) *bufio.Writer {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	return bufio.NewWriterSize(f, 1<<20)
}
