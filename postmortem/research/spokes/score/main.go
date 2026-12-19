package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const rec = "/home/sahara_surfer/Projects/dats-escape-gamethon/recordings/"

type mouse struct {
	ID       string              `json:"id"`
	Position [2]int              `json:"position"`
	Pocket   struct{ Coins int } `json:"pocket"`
	Equip    struct{ Belt int }  `json:"equipment"`
}
type line struct {
	Turn *struct {
		Received string `json:"received"`
		State    struct {
			TurnNo int     `json:"turnNo"`
			Mice   []mouse `json:"mice"`
		} `json:"state"`
	} `json:"turn"`
}

func rad(p [2]int) float64 { return math.Hypot(float64(p[0]-411), float64(p[1]-411)) }

type squad struct {
	ids                   map[string]bool
	start, last           int
	r300, r201, r195, x30 int
	firstEv, lastEv       int
	ev, coins, deaths     int
	dh, db, de            int
	dropped               int
}
type ev struct {
	t    float64
	n    int
	kind string
	used bool
}

type lastSeen struct {
	pos   [2]int
	coins int
	belt  bool
	turn  int
}

var reCoin = regexp.MustCompile(`^mouse (\S+) at \[.*\] picked up (\d+) coin \(cheese \d+/\d+, coins (\d+)/(\d+)\)`)
var reBagPick = regexp.MustCompile(`^mouse (\S+) at \[.*\] picked up from a bag: (\d+) coins`)
var reEv = regexp.MustCompile(`^mouse (\S+) evacuated from centre with (\d+) coin`)
var reDrop = regexp.MustCompile(`^mouse (\S+) died at .*dropped a bag: (?:\d+ cheese, )?(\d+) coins`)
var reHatch = regexp.MustCompile(`^mouse (\S+) fell into a hatch at .* and died`)
var reCrush = regexp.MustCompile(`^mouse (\S+) was crushed by a rolling ball`)
var reHit = regexp.MustCompile(`^mouse (\S+) (was killed by a hit|died from overstaying)`)

func nz(a int) string {
	if a == 0 {
		return "NA"
	}
	return strconv.Itoa(a)
}

func main() {
	rounds := os.Args[1:] // "set:round"
	out, _ := os.Create("scorecard.tsv")
	sq, _ := os.Create("squads.tsv")
	defer out.Close()
	defer sq.Close()
	fmt.Fprintln(out, "set\tround\tevac_log\tcoins_log\tpoints\tdeaths\td_hatch\td_ball\td_other\tsquads\tt_r300\tt_r201\tt_r195\tt_x30\tt_ev1\tt_evN\tph_spawn_ring2\tph_ring2_exit\tph_exit_span\tend_live\tend_coins\tend_out\tend_in\tpicked\tdelivered\tdropped\tburned\tev_notfull\tshort\tevac_state\tcoins_state")
	fmt.Fprintln(sq, "round\tsquad\tstart\tlast_seen\tr300\tr201\tr195\tx30\tev1\tevN\tevacs\tcoins\tdeaths\tmice")
	for _, rs := range rounds {
		parts := strings.SplitN(rs, ":", 2)
		set, round := parts[0], parts[1]
		files, _ := filepath.Glob(rec + "test-2026*-" + round + "-*.jsonl")
		var rf []string
		for _, f := range files {
			if !strings.Contains(f, ".logs.") {
				rf = append(rf, f)
			}
		}
		sort.Strings(rf)
		turns := map[int][]mouse{}
		recv := map[int]float64{}
		maxT := 0
		for _, f := range rf {
			fh, _ := os.Open(f)
			sc := bufio.NewReaderSize(fh, 1<<20)
			for {
				b, err := sc.ReadBytes('\n')
				if len(b) > 0 {
					var l line
					if json.Unmarshal(b, &l) == nil && l.Turn != nil {
						t := l.Turn.State.TurnNo
						turns[t] = l.Turn.State.Mice
						tm, _ := time.Parse(time.RFC3339Nano, l.Turn.Received)
						recv[t] = float64(tm.UnixNano()) / 1e9
						if t > maxT {
							maxT = t
						}
					}
				}
				if err != nil {
					break
				}
			}
			fh.Close()
		}
		// logs
		var picked, delivered, dropped, logEv int
		evs := map[string][]*ev{} // evac
		drs := map[string][]*ev{} // drops
		cs := map[string][]*ev{}  // cause
		lf, _ := filepath.Glob(rec + "test-" + round + ".logs.jsonl")
		_ = lf
		lf, _ = filepath.Glob(rec + "test-" + round + "*.logs.jsonl")
		for _, f := range lf {
			fh, _ := os.Open(f)
			s := bufio.NewScanner(fh)
			s.Buffer(make([]byte, 1<<20), 1<<20)
			for s.Scan() {
				var m struct{ Message, Time string }
				json.Unmarshal(s.Bytes(), &m)
				msg := m.Message
				tm, _ := time.Parse(time.RFC3339Nano, m.Time)
				lt := float64(tm.UnixNano()) / 1e9
				if g := reCoin.FindStringSubmatch(msg); g != nil {
					n, _ := strconv.Atoi(g[2])
					picked += n
				} else if g := reBagPick.FindStringSubmatch(msg); g != nil {
					n, _ := strconv.Atoi(g[2])
					picked += n
				} else if g := reEv.FindStringSubmatch(msg); g != nil {
					n, _ := strconv.Atoi(g[2])
					delivered += n
					logEv++
					evs[g[1]] = append(evs[g[1]], &ev{t: lt, n: n})
				} else if g := reDrop.FindStringSubmatch(msg); g != nil {
					n, _ := strconv.Atoi(g[2])
					dropped += n
					drs[g[1]] = append(drs[g[1]], &ev{t: lt, n: n})
				} else if g := reHatch.FindStringSubmatch(msg); g != nil {
					cs[g[1]] = append(cs[g[1]], &ev{t: lt, kind: "h"})
				} else if g := reCrush.FindStringSubmatch(msg); g != nil {
					cs[g[1]] = append(cs[g[1]], &ev{t: lt, kind: "b"})
				} else if g := reHit.FindStringSubmatch(msg); g != nil {
					cs[g[1]] = append(cs[g[1]], &ev{t: lt, kind: "e"})
				}
			}
			fh.Close()
		}
		// walk turns
		var squads []*squad
		var cur *squad
		seen := map[string]lastSeen{}
		prev := map[string]bool{}
		var evState, coinsState, notFull, short, dh, db, de, deaths int
		for t := 1; t <= maxT; t++ {
			ms, ok := turns[t]
			if !ok {
				continue
			}
			now := map[string]bool{}
			for _, m := range ms {
				now[m.ID] = true
			}
			// vanished
			for id := range prev {
				if now[id] {
					continue
				}
				ls := seen[id]
				if cur != nil {
					cur.last = t
				}
				find := func(m map[string][]*ev, w float64) *ev {
					var best *ev
					for _, e := range m[id] {
						if e.used || math.Abs(e.t-recv[t]) > w {
							continue
						}
						if best == nil || math.Abs(e.t-recv[t]) < math.Abs(best.t-recv[t]) {
							best = e
						}
					}
					if best != nil {
						best.used = true
					}
					return best
				}
				evE := find(evs, 4)
				inLog := evE != nil
				cE := find(cs, 6)
				dE := find(drs, 6)
				lateEv := !inLog && rad(ls.pos) <= 40 && cE == nil && dE == nil && t >= maxT-8
				if inLog || lateEv {
					c := ls.coins
					if inLog {
						c = evE.n
					}
					evState++
					coinsState += c
					ls.coins = c
					cap := 5
					if ls.belt {
						cap = 7
					}
					if ls.coins < cap {
						notFull++
						short += cap - ls.coins
					}
					cur.ev++
					cur.coins += ls.coins
					if cur.firstEv == 0 {
						cur.firstEv = t
					}
					cur.lastEv = t
				} else {
					deaths++
					cur.deaths++
					k := ""
					if cE != nil {
						k = cE.kind
					}
					switch k {
					case "h":
						dh++
						cur.dh++
					case "b":
						db++
						cur.db++
					default:
						de++
						cur.de++
					}
				}
			}
			if len(ms) > 0 {
				newSquad := cur == nil
				if !newSquad {
					for id := range now {
						if !cur.ids[id] {
							newSquad = true
						}
					}
				}
				if newSquad {
					cur = &squad{ids: map[string]bool{}, start: t}
					for id := range now {
						cur.ids[id] = true
					}
					squads = append(squads, cur)
				}
				for _, m := range ms {
					r := rad(m.Position)
					if r < 300 && cur.r300 == 0 {
						cur.r300 = t
					}
					if r <= 201 && cur.r201 == 0 {
						cur.r201 = t
					}
					if r < 195 && cur.r195 == 0 {
						cur.r195 = t
					}
					if r <= 30 && cur.x30 == 0 {
						cur.x30 = t
					}
					seen[m.ID] = lastSeen{m.Position, m.Pocket.Coins, m.Equip.Belt > 0, t}
				}
				cur.last = t
			}
			prev = now
		}
		// end
		endMs := turns[maxT]
		var endCoins, eo, ei int
		for _, m := range endMs {
			endCoins += m.Pocket.Coins
			if rad(m.Position) < 195 {
				ei++
			} else {
				eo++
			}
		}
		s1 := squads[0]
		d := func(a, b int) string {
			if a == 0 || b == 0 {
				return "NA"
			}
			return strconv.Itoa(b - a)
		}
		// phase durations from squad start
		ph1 := "NA"
		if s1.r201 > 0 {
			ph1 = strconv.Itoa(s1.r201 - s1.start)
		}
		fmt.Fprintf(out, "%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n",
			set, round, logEv, delivered, delivered*15+logEv, deaths, dh, db, de, len(squads),
			nz(s1.r300), nz(s1.r201), nz(s1.r195), nz(s1.x30), nz(s1.firstEv), nz(s1.lastEv),
			ph1, d(s1.r201, s1.firstEv), d(s1.firstEv, s1.lastEv),
			len(endMs), endCoins, eo, ei, picked, delivered, dropped, endCoins, notFull, short, evState, coinsState)
		for i, s := range squads {
			fmt.Fprintf(sq, "%s\t%d\t%d\t%d\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%d\t%d\t%d\n", round, i+1, s.start, s.last, nz(s.r300), nz(s.r201), nz(s.r195), nz(s.x30), nz(s.firstEv), nz(s.lastEv), s.ev, s.coins, s.deaths, len(s.ids))
		}
	}
}
