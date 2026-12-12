// fights: every combat log line (our hits, hits taken, kills, hit deaths),
// with our mouse's zone and squad state and the enemy state at the start of
// the turn; clustered into engagements. Also per-enemy-team behaviour.
//
// go run ./cmd/fights <recordings dir>  -> events.tsv, engagements.tsv, teams.tsv (in cwd)
package main

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"ph/seg"
	"ra/rec"
)

type ev struct {
	turn       int
	kind       string // dealt, taken, kill, death, dealtBlocked, takenBlocked
	side       string
	dmg        int
	our        string
	enemy      string
	team       string
	pos        rec.Cell
	zone       string
	ourN       int
	ourHP      float64
	ourArmor   int
	ourImmune  int
	enemyN     int
	enemyTeams int
	enemyArmor int
	enemyHP    float64
	tgtHP      int
	tgtArmor   int
	tgtCoins   int
	tgtImmune  int
	tgtStill   bool
	trip       int
	postEvac   bool
}

var hexRe = regexp.MustCompile(`enemy ([0-9a-f]{32})`)
var forRe = regexp.MustCompile(`for (\d+)`)
var sideRe = regexp.MustCompile(`in the (back|side|front)`)

func zone(r *rec.Round, c rec.Cell) string {
	d := r.Dist(c)
	o, in := r.OuterRadius(), r.InnerRadius()
	switch {
	case d > o+3:
		return "1spawn"
	case d >= o-3:
		return "2ring1"
	case d >= o-33:
		return "3belowRing1"
	case d >= in+3:
		return "4mid"
	case d >= in-3:
		return "5ring2"
	default:
		return "6inner"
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

type teamStat struct {
	frames, still, rounds     int
	roundSet                  map[string]bool
	zone                      map[string]int
	gear, hp, coins           float64
	hitsOnUs, dmgOnUs, killUs int
	killedByUs                int
	maxSeenTogether           int
}

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	evf, _ := os.Create("events.tsv")
	enf, _ := os.Create("engagements.tsv")
	tf, _ := os.Create("teams.tsv")
	defer evf.Close()
	defer enf.Close()
	defer tf.Close()
	fmt.Fprintln(evf, "round\tturn\tkind\tside\tdmg\tzone\tourN\tourHP\tourArmor\tenemyN\tenemyTeams\tenemyArmor\ttgtHP\ttgtArmor\ttgtCoins\ttgtImmune\ttgtStill\ttrip\tpostEvac\tteam")
	fmt.Fprintln(enf, "round\ttrip\tpostEvac\tstart\tend\tzone\tourN\tourHP\tourArmor\tenemyN\tenemyTeams\tenemyArmor\tenemyHP\tfirst\tdealt\ttaken\tkills\tdeaths\tteams")
	teams := map[string]*teamStat{}
	ts := func(id string) *teamStat {
		t := teams[id]
		if t == nil {
			t = &teamStat{roundSet: map[string]bool{}, zone: map[string]int{}}
			teams[id] = t
		}
		return t
	}
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		by := map[int]*rec.Frame{}
		for _, fr := range r.Frames {
			by[fr.TurnNo] = fr
		}
		// squads
		trips := seg.Trips(r)
		curTrip := 0
		evacSeen := false
		enemyTeam := map[string]string{}
		lastPos := map[string]rec.Cell{}
		var evs []*ev
		for fi, fr := range r.Frames {
			prevTrip := curTrip
			if trips[fi] > 0 {
				curTrip = trips[fi]
			}
			// enemy team stats
			perTeam := map[string]int{}
			for _, e := range fr.State.Enemy {
				enemyTeam[e.ID] = e.TeamID
				t := ts(e.TeamID)
				t.frames++
				t.roundSet[r.ID] = true
				t.zone[zone(r, e.Position)]++
				t.gear += float64(e.Equipment.Armor + e.Equipment.Boots + e.Equipment.Belt + e.Equipment.Cap)
				t.hp += float64(e.HP)
				t.coins += float64(e.Pocket.Coins)
				if p, ok := lastPos[e.ID]; ok && p == e.Position {
					t.still++
				}
				lastPos[e.ID] = e.Position
				perTeam[e.TeamID]++
			}
			for id, n := range perTeam {
				if n > ts(id).maxSeenTogether {
					ts(id).maxSeenTogether = n
				}
			}
			prev := by[fr.TurnNo-1]
			if prev == nil {
				prev = fr
			}
			for _, l := range fr.Logs {
				var e *ev
				switch {
				case l.Has("hit enemy"):
					e = &ev{kind: "dealt"}
					if l.Has("blocked") {
						e.kind = "dealtBlocked"
					}
				case l.Has("was hit in the"):
					e = &ev{kind: "taken"}
					if l.Has("blocked") {
						e.kind = "takenBlocked"
					}
				case l.Has("killed enemy"):
					e = &ev{kind: "kill"}
				case l.Has("was killed by a hit"):
					e = &ev{kind: "death"}
				case l.Has("evacuated"):
					evacSeen = true
				}
				if e == nil {
					continue
				}
				e.turn = fr.TurnNo - 1
				e.our = l.MouseID()
				e.trip = prevTrip
				e.postEvac = evacSeen
				if m := hexRe.FindStringSubmatch(l.Message); m != nil {
					e.enemy = m[1]
				}
				if m := sideRe.FindStringSubmatch(l.Message); m != nil {
					e.side = m[1]
				}
				if e.kind == "dealt" || e.kind == "taken" {
					if m := forRe.FindStringSubmatch(l.Message); m != nil {
						fmt.Sscan(m[1], &e.dmg)
					}
				}
				// our mouse at start of turn
				found := false
				for _, m := range prev.State.Mice {
					if m.ID == e.our {
						e.pos = m.Position
						e.ourImmune = m.ImmunityTurns
						found = true
					}
				}
				if !found {
					for _, m := range fr.State.Mice {
						if m.ID == e.our {
							e.pos = m.Position
							found = true
						}
					}
				}
				if !found {
					continue
				}
				e.zone = zone(r, e.pos)
				tr := e.trip
				var hp float64
				for _, m := range prev.State.Mice {
					if tr == tr {
						e.ourN++
						hp += float64(m.HP)
						e.ourArmor += m.Equipment.Armor
					}
				}
				if e.ourN > 0 {
					e.ourHP = hp / float64(e.ourN)
				}
				tm := map[string]bool{}
				var ehp float64
				for _, en := range prev.State.Enemy {
					if cheb(en.Position, e.pos) <= 12 {
						e.enemyN++
						tm[en.TeamID] = true
						e.enemyArmor += en.Equipment.Armor
						ehp += float64(en.HP)
					}
					if en.ID == e.enemy {
						e.tgtHP, e.tgtArmor, e.tgtCoins, e.tgtImmune = en.HP, en.Equipment.Armor, en.Pocket.Coins, en.ImmunityTurns
						if pp := by[prev.TurnNo-1]; pp != nil {
							for _, en2 := range pp.State.Enemy {
								if en2.ID == en.ID && en2.Position == en.Position {
									e.tgtStill = true
								}
							}
						}
					}
				}
				if e.enemyN > 0 {
					e.enemyHP = ehp / float64(e.enemyN)
				}
				e.enemyTeams = len(tm)
				if e.enemy != "" {
					e.team = enemyTeam[e.enemy]
				}
				if e.kind == "taken" || e.kind == "death" {
					// attacker: enemy nearest to the "from" cell in the result frame or prev
					cs := l.Cells()
					var from rec.Cell
					if len(cs) > 0 {
						from = cs[0]
					} else {
						from = e.pos
					}
					best := 99
					for _, f := range []*rec.Frame{fr, prev} {
						for _, en := range f.State.Enemy {
							if d := cheb(en.Position, from); d < best && d <= 2 {
								best, e.team = d, en.TeamID
							}
						}
					}
				}
				evs = append(evs, e)
			}
		}
		// kill -> team stats
		for _, e := range evs {
			if e.team == "" {
				continue
			}
			t := ts(e.team)
			switch e.kind {
			case "taken":
				t.hitsOnUs++
				t.dmgOnUs += e.dmg
			case "death":
				t.killUs++
			case "kill":
				t.killedByUs++
			}
		}
		for _, e := range evs {
			fmt.Fprintf(evf, "%s\t%d\t%s\t%s\t%d\t%s\t%d\t%.0f\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%v\t%d\t%v\t%s\n", r.ID, e.turn, e.kind, e.side, e.dmg, e.zone, e.ourN, e.ourHP, e.ourArmor, e.enemyN, e.enemyTeams, e.enemyArmor, e.tgtHP, e.tgtArmor, e.tgtCoins, e.tgtImmune, e.tgtStill, e.trip, e.postEvac, short(e.team))
		}
		// engagements: same trip, gap <= 6 turns, within 30 cells
		sort.SliceStable(evs, func(i, j int) bool { return evs[i].turn < evs[j].turn })
		type eng struct {
			evs  []*ev
			last int
			pos  rec.Cell
		}
		var open []*eng
		var done []*eng
		for _, e := range evs {
			var hit *eng
			for _, g := range open {
				if g.evs[0].trip == e.trip && e.turn-g.last <= 6 && cheb(g.pos, e.pos) <= 30 {
					hit = g
				}
			}
			if hit == nil {
				hit = &eng{}
				open = append(open, hit)
			}
			hit.evs = append(hit.evs, e)
			hit.last, hit.pos = e.turn, e.pos
			// close stale
			var keep []*eng
			for _, g := range open {
				if e.turn-g.last > 6 {
					done = append(done, g)
				} else {
					keep = append(keep, g)
				}
			}
			open = keep
		}
		done = append(done, open...)
		for _, g := range done {
			f := g.evs[0]
			var dealt, taken, kills, deaths, eN, eT, eA int
			var eHP float64
			first := ""
			tm := map[string]bool{}
			for _, e := range g.evs {
				switch e.kind {
				case "dealt":
					dealt += e.dmg
				case "taken":
					taken += e.dmg
				case "kill":
					kills++
				case "death":
					deaths++
				}
				if first == "" && e.turn == f.turn {
					if e.kind == "dealt" || e.kind == "dealtBlocked" {
						first = "us"
					}
					if e.kind == "taken" || e.kind == "takenBlocked" {
						first = "them"
					}
				} else if first == "us" && e.turn == f.turn && strings.HasPrefix(e.kind, "taken") {
					first = "both"
				} else if first == "them" && e.turn == f.turn && strings.HasPrefix(e.kind, "dealt") {
					first = "both"
				}
				if e.enemyN > eN {
					eN, eT, eA, eHP = e.enemyN, e.enemyTeams, e.enemyArmor, e.enemyHP
				}
				if e.team != "" {
					tm[short(e.team)] = true
				}
			}
			var tl []string
			for k := range tm {
				tl = append(tl, k)
			}
			sort.Strings(tl)
			fmt.Fprintf(enf, "%s\t%d\t%v\t%d\t%d\t%s\t%d\t%.0f\t%d\t%d\t%d\t%d\t%.0f\t%s\t%d\t%d\t%d\t%d\t%s\n", r.ID, f.trip, f.postEvac, f.turn, g.last, f.zone, f.ourN, f.ourHP, f.ourArmor, eN, eT, eA, eHP, first, dealt, taken, kills, deaths, strings.Join(tl, ","))
		}
	}
	fmt.Fprintln(tf, "team\trounds\tframes\tstill%\tmaxTogether\tgear\thp\tcoins\thitsOnUs\tdmgOnUs\tkilledUs\tkilledByUs\tzones")
	var ids []string
	for id := range teams {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return teams[ids[i]].dmgOnUs > teams[ids[j]].dmgOnUs })
	for _, id := range ids {
		t := teams[id]
		if t.frames == 0 {
			continue
		}
		var zs []string
		for _, z := range []string{"1spawn", "2ring1", "3belowRing1", "4mid", "5ring2", "6inner"} {
			zs = append(zs, fmt.Sprintf("%s=%d", z[1:], t.zone[z]))
		}
		f := float64(t.frames)
		fmt.Fprintf(tf, "%s\t%d\t%d\t%.0f\t%d\t%.2f\t%.0f\t%.2f\t%d\t%d\t%d\t%d\t%s\n", short(id), len(t.roundSet), t.frames, 100*float64(t.still)/f, t.maxSeenTogether, t.gear/f, t.hp/f, t.coins/f, t.hitsOnUs, t.dmgOnUs, t.killUs, t.killedByUs, strings.Join(zs, " "))
	}
}

func short(s string) string {
	if len(s) > 8 {
		return s[:8]
	}
	return s
}
