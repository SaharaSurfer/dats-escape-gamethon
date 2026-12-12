// ball-damage: damage and death accounting by cause from the team logs.
// usage: ball-damage <recordings dir>
package main

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"

	"ra/rec"
)

var (
	reDamageN  = regexp.MustCompile(`damage (\d+)`)
	reForN     = regexp.MustCompile(` for (\d+) from`)
	reSpawnN   = regexp.MustCompile(`took (\d+) spawn damage`)
	reHatchDie = regexp.MustCompile(`and died \(HP (\d+) of`)
)

func atoi(s string) int { v, _ := strconv.Atoi(s); return v }

type acc struct{ events, hpLost, deaths, absorbed int }

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	tot := map[string]*acc{}
	per := map[string]map[string]*acc{}
	diedAt := 0
	var order []string
	get := func(m map[string]*acc, k string) *acc {
		if m[k] == nil {
			m[k] = &acc{}
		}
		return m[k]
	}
	unmatched := map[string]int{}
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		order = append(order, r.ID)
		per[r.ID] = map[string]*acc{}
		// hp before each turn: from frames; we use the attached frame's previous frame
		prevHP := func(fr *rec.Frame, id string) int {
			for i, f := range r.Frames {
				if f == fr && i > 0 {
					for _, m := range r.Frames[i-1].State.Mice {
						if m.ID == id {
							return m.HP
						}
					}
				}
			}
			return -1
		}
		frameOf := map[*rec.LogLine]*rec.Frame{}
		for _, fr := range r.Frames {
			for i := range fr.Logs {
				frameOf[&fr.Logs[i]] = fr
			}
		}
		// walk the attached logs (orphans are counted with unknown hp)
		var lines []struct {
			l  rec.LogLine
			fr *rec.Frame
		}
		for _, fr := range r.Frames {
			for _, l := range fr.Logs {
				lines = append(lines, struct {
					l  rec.LogLine
					fr *rec.Frame
				}{l, fr})
			}
		}
		for _, l := range r.Orphans {
			lines = append(lines, struct {
				l  rec.LogLine
				fr *rec.Frame
			}{l, nil})
		}
		for _, x := range lines {
			l := x.l
			add := func(cause string, lost int, death, absorbed bool) {
				for _, m := range []map[string]*acc{tot, per[r.ID]} {
					a := get(m, cause)
					a.events++
					a.hpLost += lost
					if death {
						a.deaths++
					}
					if absorbed {
						a.absorbed++
					}
				}
			}
			before := func() int {
				if x.fr == nil {
					return 75
				}
				h := prevHP(x.fr, l.MouseID())
				if h < 0 {
					return 75
				}
				return h
			}
			switch {
			case l.Has("died at"):
				diedAt++
			case l.Has("hit by rolling ball"):
				add("ball", atoi(reDamageN.FindStringSubmatch(l.Message)[1]), false, false)
			case l.Has("crushed by a rolling ball"):
				add("ball", min(75, before()), true, false)
			case l.Has("absorbing rolling ball"):
				add("ball", 0, false, true)
			case l.Has("fell into a hatch") && l.Has("took damage"):
				add("hatch", atoi(reDamageN.FindStringSubmatch(l.Message)[1]), false, false)
			case l.Has("fell into a hatch") && l.Has("and died"):
				add("hatch", atoi(reHatchDie.FindStringSubmatch(l.Message)[1]), true, false)
			case l.Has("absorbing hatch"):
				add("hatch", 0, false, true)
			case l.Has("was hit in the") && l.Has("blocked"):
				add("enemy hit", 0, false, true)
			case l.Has("was hit in the"):
				n := atoi(reForN.FindStringSubmatch(l.Message)[1])
				add("enemy hit", n, false, false)
			case l.Has("was killed by a hit"):
				get(tot, "enemy hit").deaths++
				get(per[r.ID], "enemy hit").deaths++
			case l.Has("armor shattered absorbing a hit"):
				// accompanies a blocked hit line; not counted separately
			case l.Has("spawn damage"):
				add("spawn overstay", atoi(reSpawnN.FindStringSubmatch(l.Message)[1]), false, false)
			case l.Has("died from overstaying"):
				get(tot, "spawn overstay").deaths++
				get(per[r.ID], "spawn overstay").deaths++
			case l.Has("damage") || l.Has("died") || l.Has("killed by"):
				unmatched[l.Message[:min(60, len(l.Message))]]++
			}
		}
	}
	causes := []string{"ball", "hatch", "enemy hit", "spawn overstay"}
	sumLost, sumDeaths := 0, 0
	for _, c := range causes {
		if a := tot[c]; a != nil {
			sumLost += a.hpLost
			sumDeaths += a.deaths
		}
	}
	fmt.Printf("rounds with team logs: %d (%s .. %s)\n", len(order), order[0], order[len(order)-1])
	fmt.Println("| cause | damage events | absorbed/blocked (0 HP) | HP lost | share of HP lost | deaths | share of deaths |")
	fmt.Println("|---|---|---|---|---|---|---|")
	for _, c := range causes {
		a := tot[c]
		fmt.Printf("| %s | %d | %d | %d | %.1f%% | %d | %.1f%% |\n", c, a.events, a.absorbed, a.hpLost, 100*float64(a.hpLost)/float64(sumLost), a.deaths, 100*float64(a.deaths)/float64(sumDeaths))
	}
	fmt.Printf("| total | | | %d | | %d | |\n", sumLost, sumDeaths)
	fmt.Printf("'died at' log lines (all causes): %d\n", diedAt)
	if len(unmatched) > 0 {
		fmt.Println("unmatched damage-like lines:", unmatched)
	}
	fmt.Println("\nper round: round | ball events/deaths/HP | hatch events/deaths/HP | enemy events/deaths/HP | spawn events/deaths/HP")
	for _, r := range order {
		fmt.Print(r)
		for _, c := range causes {
			a := per[r][c]
			if a == nil {
				a = &acc{}
			}
			fmt.Printf("\t%d/%d/%d", a.events, a.deaths, a.hpLost)
		}
		fmt.Println()
	}
	_ = sort.Strings
}
