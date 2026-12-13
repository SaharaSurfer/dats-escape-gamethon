package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
)

// census is the statistics of generated maps that the research measured.
type census struct {
	cells, floors [3]int // room, passage, pillar cells in the interior
	pillarOpen    [2]int // pillars with both passage neighbours floor: floor, all
	degrees       [5]int // interior rooms by open passages
	zoneFloor     [zones]int
	cheese, coins [zones]int
	hatches       [zones]int
	teleports     [zones]int
	lanes         []int
	balls, target int
	trapGap       int // closest pair of stationary traps, Chebyshev
	laneGap       int // closest pair of lanes, Chebyshev
	nearLane      int // stationary traps within 2 of a lane
	hatchOnLoot   int // hatches under a coin or cheese
}

// interior is the research's interior: 12 ≤ d < outer−9 and |d−inner| > 10
// (research/recordings-analysis/q3-maze.md:18–19).
func (m maze) interior(x, y float64) bool {
	outer, inner := rings(m.Stride)
	c := float64(m.Stride / 2)
	d := math.Hypot(x-c, y-c)
	return d >= 12 && d < float64(outer)-9 && math.Abs(d-inner) > 10
}

// open reports whether either line of the passage from the room anchored at
// p towards d is floor in both cells (research PassageState).
func (m maze) open(p, d cell) bool {
	side := cell{-abs(d[1]), -abs(d[0])}
	for _, s := range [...]cell{{}, side} {
		a := add(add(p, s), d)
		if m.tile(a) != wall && m.tile(add(a, d)) != wall {
			return true
		}
	}
	return false
}

func (c *census) add(a *arena) {
	m := a.maze
	w := m.Stride
	for y := 1; y < w-1; y++ {
		for x := 1; x < w-1; x++ {
			if !m.interior(float64(x), float64(y)) {
				continue
			}
			pillarX, pillarY := x%4 == 1 || x%4 == 2, y%4 == 1 || y%4 == 2
			class := 1
			switch {
			case !pillarX && !pillarY:
				class = 0
			case pillarX && pillarY:
				class = 2
			}
			c.cells[class]++
			v := m.tile(cell{x, y})
			if v != wall {
				c.floors[class]++
			}
			if class == 2 {
				hx, vy := 1, 1
				if x%4 == 1 {
					hx = -1
				}
				if y%4 == 1 {
					vy = -1
				}
				if m.tile(cell{x + hx, y}) != wall && m.tile(cell{x, y + vy}) != wall {
					c.pillarOpen[1]++
					if v != wall {
						c.pillarOpen[0]++
					}
				}
			}
			// A room anchored at (4i,4j) covers 4i−1 and 4i.
			if x%4 == 0 && y%4 == 0 && m.interior(float64(x)-0.5, float64(y)-0.5) {
				n := 0
				for _, d := range axes {
					// The room's edge cell on the passage's lane.
					if m.open(cell{x + min(d[0], 0), y + min(d[1], 0)}, d) {
						n++
					}
				}
				c.degrees[n]++
			}
		}
	}
	for i, v := range m.Pix {
		if v == floor || v == ringFloor {
			c.zoneFloor[m.zone(cell{i % w, i / w})]++
		}
	}
	for p, f := range a.food {
		switch f {
		case "cheese":
			c.cheese[m.zone(p)]++
		case "coin":
			c.coins[m.zone(p)]++
		}
	}
	owner := make([]int, len(m.Pix))
	lanes := make([][]cell, len(a.balls))
	for i, b := range a.balls {
		s := m.segment(b)
		c.lanes = append(c.lanes, s.length)
		lanes[i] = s.cells()
		for _, p := range lanes[i] {
			owner[p[1]*w+p[0]] = i + 1
		}
	}
	c.balls += len(a.balls)
	c.target += a.wantBalls
	// nearest is the Chebyshev distance from p to the closest cell, up to
	// 6, for which other is true.
	nearest := func(p cell, other func(i int) bool) int {
		for r := 0; r <= 6; r++ {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					x, y := p[0]+dx, p[1]+dy
					if max(abs(dx), abs(dy)) == r && x >= 0 && y >= 0 && x < w &&
						y < w && other(y*w+x) {
						return r
					}
				}
			}
		}
		return 7
	}
	for p, kind := range a.sites {
		if kind == "hatch" {
			c.hatches[m.zone(p)]++
			if f := a.food[p]; f == "coin" || f == "cheese" {
				c.hatchOnLoot++
			}
		} else {
			c.teleports[m.zone(p)]++
		}
		self := p[1]*w + p[0]
		c.trapGap = min(c.trapGap, nearest(p, func(i int) bool {
			_, ok := a.sites[cell{i % w, i / w}]
			return ok && i != self
		}))
		if nearest(p, func(i int) bool { return owner[i] != 0 }) <= trapGap {
			c.nearLane++
		}
	}
	for i, lane := range lanes {
		for _, p := range lane {
			c.laneGap = min(c.laneGap, nearest(p, func(j int) bool {
				return owner[j] != 0 && owner[j] != i+1
			}))
		}
	}
}

func perThousand(n, of int) string {
	return fmt.Sprintf("%.2f", 1000*float64(n)/float64(max(of, 1)))
}

func percent(n, of int) string {
	return fmt.Sprintf("%.1f%%", 100*float64(n)/float64(max(of, 1)))
}

// byZone joins per-1,000 rates for the inner, inner ring, middle and outer
// zones.
func (c *census) byZone(counts [zones]int) string {
	var s []string
	for z := zoneInner; z <= zoneOuter; z++ {
		s = append(s, perThousand(counts[z], c.zoneFloor[z]))
	}
	return strings.Join(s, " / ")
}

// printSurvey prints statistics of n maps from seed on beside the measured
// ones and where each measurement comes from.
func printSurvey(size int, seed int64, n int, fitted bool) {
	c := census{trapGap: 7, laneGap: 7}
	for s := seed; s < seed+int64(n); s++ {
		c.add(populate(generate(size, s, fitted), s, true))
	}
	slices.Sort(c.lanes)
	lanes := "none"
	mod4 := 0
	for _, l := range c.lanes {
		if l%4 == 1 {
			mod4++
		}
	}
	if len(c.lanes) > 0 {
		lanes = fmt.Sprintf("%d / %d / %d", c.lanes[0], c.lanes[len(c.lanes)/2],
			c.lanes[len(c.lanes)-1])
	}
	rooms := 0
	for _, n := range c.degrees {
		rooms += n
	}
	share := func(n int) float64 { return float64(n) / float64(max(rooms, 1)) }
	var deg []string
	mean := 0.0
	for k := 1; k <= 4; k++ {
		deg = append(deg, fmt.Sprintf("%.3f", share(c.degrees[k])))
		mean += float64(k) * share(c.degrees[k])
	}
	gap := func(d int) string {
		if d > 6 {
			return "> 6"
		}
		return fmt.Sprint(d)
	}
	name := "regions (old)"
	if fitted {
		name = "fitted"
	}
	const ra = "research/recordings-analysis/"
	rows := [][4]string{
		{"room cells floor (interior)", percent(c.floors[0], c.cells[0]),
			"99.9%", ra + "q3-maze.md:104"},
		{"passage cells floor", percent(c.floors[1], c.cells[1]),
			"66.8%", ra + "q3-maze.md:106"},
		{"pillar cells floor", percent(c.floors[2], c.cells[2]),
			"14.2%", ra + "q3-maze.md:105"},
		{"pillar floor, both passages open",
			percent(c.pillarOpen[0], c.pillarOpen[1]), "33.8%",
			ra + "q3-maze.md:113"},
		{"room degree 1/2/3/4", strings.Join(deg, " / "),
			"0.102 / 0.462 / 0.338 / 0.098", "research/mapmodel/out/gen.txt:3"},
		{"mean room degree", fmt.Sprintf("%.2f", mean), "2.43",
			"research/mapmodel/out/gen.txt:3"},
		{"balls placed / wanted", fmt.Sprintf("%d / %d", c.balls, c.target),
			"—", "no count measured; 0.34% of eligible floor is the old figure"},
		{"lane L min / median / max", lanes, "7 / 13 / 72", ra + "q5-balls.md:54"},
		{"lanes with L ≡ 1 mod 4", percent(mod4, len(c.lanes)), "73.3% (442 of 603)",
			ra + "q5-balls.md:53"},
		{"closest lanes (Chebyshev)", gap(c.laneGap), "5",
			"research/trap-spacing/REPORT.md:63"},
		{"closest hatch/teleport pair", gap(c.trapGap), "3",
			"research/trap-spacing/REPORT.md:21–27"},
		{"hatches/teleports within 2 of a lane", fmt.Sprint(c.nearLane), "0",
			"research/trap-spacing/REPORT.md:60"},
		{"hatches under a coin or cheese", fmt.Sprint(c.hatchOnLoot),
			"5 of 2,441 first entries", "research/trap-spacing/REPORT.md:73"},
		{"zones", "inner / inner ring / middle / outer", "", ra + "REPORT.md:12"},
		{"cheese per 1,000 floor", c.byZone(c.cheese), "9.34 / 6.52 / 7.2 / 6.15",
			ra + "REPORT.md:127,134"},
		{"coins per 1,000 floor", c.byZone(c.coins), "4.94 / 2.88 / 4.9 / 3.74",
			ra + "REPORT.md:128,134"},
		{"hatches per 1,000 floor", c.byZone(c.hatches), "13.3 / 8.3 / 11.8 / 0",
			"research/trap-spacing/REPORT.md:52 (per first entry); " +
				ra + "REPORT.md:65"},
		{"teleports per 1,000 floor", c.byZone(c.teleports), "— / — / — / 0",
			"not measured (only throws: " + ra + "REPORT.md:130)"},
	}
	fmt.Printf("survey of %d maps, size %d, seeds %d–%d, maze %s\n",
		n, size, seed, seed+int64(n)-1, name)
	t := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(t, "statistic\tgenerated\tmeasured\tsource")
	for _, r := range rows {
		_, _ = fmt.Fprintf(t, "%s\t%s\t%s\t%s\n", r[0], r[1], r[2], r[3])
	}
	_ = t.Flush()
}
