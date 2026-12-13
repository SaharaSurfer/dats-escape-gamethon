package planner

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func planPortal(w *model.World, p Preset) (game.Moves, Debug) {
	locateExit(&w.State)
	s := &w.State
	moves := game.Moves{RoundId: s.RoundId, TurnNo: s.TurnNo}
	g := grid{terrain: w.Terrain, hazard: hazards(w), walked: w.Walked}
	occupied := map[cell]int{}
	var live []game.DtoMouse
	for _, m := range s.Mice {
		if m.Hp > 0 && len(m.Position) == 2 {
			if m.Speed <= 0 {
				m.Speed = baseSpeed
			}
			live = append(live, m)
			occupied[cell(m.Position)]++
		}
	}
	var note strings.Builder
	var departing []cell
	var squad []game.DtoMouse
	for _, m := range live {
		cmd, end := portalEntry(g, m, s.Enemy, occupied)
		if cmd == nil {
			squad = append(squad, m)
			continue
		}
		departing = append(departing, cell(m.Position))
		occupied[end]++
		moves.Mice = append(moves.Mice, *cmd)
		fmt.Fprintf(&note, "%s: exit %s target=%s\n", m.Id, str(end), cmd.Target)
	}
	for _, c := range departing {
		occupied[c]--
	}
	if len(squad) > 0 {
		slices.SortFunc(squad, func(a, b game.DtoMouse) int {
			healthy := func(m game.DtoMouse) int {
				if m.Hp > maxHP-cheeseHeal {
					return 0
				}
				return 1
			}
			return cmp.Or(cmp.Compare(healthy(a), healthy(b)),
				cmp.Compare(a.Pocket.Coins, b.Pocket.Coins),
				cmp.Compare(exitGap(cell(a.Position)), exitGap(cell(b.Position))),
				strings.Compare(a.Id, b.Id))
		})
		lead := squad[0]
		scoutGrid := g
		if lead.Pocket.Coins > 0 {
			scoutGrid.untested = int(p["untested"])
		}
		f := newField(scoutGrid, exit, game.ExitRadius)
		trail := []cell{cell(lead.Position)}
		trail = append(trail, f.scoutPath(scoutGrid, s, squad)...)
		joins := joinTrail(g, trail, squad)
		last := len(trail) - 1
		spread := len(squad) - 1
		for i, m := range squad {
			j := joins[i]
			if j.index < 0 {
				continue
			}
			speed := m.Speed
			if needsHeal(m) {
				speed = 0
			}
			last = min(last, max(0, j.index+speed+spread-len(j.path)))
		}
		for i, m := range squad {
			from := cell(m.Position)
			cmd := game.CommandMouse{Id: m.Id}
			j := joins[i]
			switch {
			case needsHeal(m):
				cmd.Heal = pieces(m, p["eatAhead"])
			default:
				path := j.path
				if j.index < 0 {
					// Rejoin near the exit if a local route is still unknown.
					path = f.descend(g, from, m.Speed)
					j.index = last
				}
				for k := j.index; k != last; {
					if k < last {
						k++
					} else {
						k--
					}
					if !open(g, trail[k]) {
						break
					}
					path = append(path, trail[k])
				}
				// Stop on loot only if this mouse can keep up with the tail.
				loot := portalLoot(s, m)
				n := min(len(path), m.Speed)
				for k := n; k >= max(1, len(path)-spread); k-- {
					if loot[path[k-1]] && occupied[path[k-1]] == 0 {
						n = k
						break
					}
				}
				for n > 0 && occupied[path[n-1]] > 0 {
					n--
				}
				if n > 0 {
					occupied[from]--
					occupied[path[n-1]]++
					cmd.Path = wirePath(path[:n])
				}
			}
			if len(cmd.Path) > 0 || cmd.Heal > 0 {
				moves.Mice = append(moves.Mice, cmd)
			}
			fmt.Fprintf(&note, "%s: squad toward %s\n", m.Id, str(trail[last]))
		}
	}
	rememberPaths(moves)
	return moves, Debug{Note: note.String()}
}

func needsHeal(m game.DtoMouse) bool {
	return m.Hp <= maxHP-cheeseHeal && m.Pocket.Cheese > 0
}

func wirePath(path []cell) [][]int {
	out := make([][]int, 0, len(path))
	for _, c := range path {
		out = append(out, []int{c[0], c[1]})
	}
	return out
}

// Prefer loot on a shortest forward route. The squad can finish on separate
// pickups along that route. On equally long routes prefer scouted ground.
func (f field) scoutPath(g grid, s *game.State, squad []game.DtoMouse) []cell {
	m := squad[0]
	from := cell(m.Position)
	loot := map[cell]bool{}
	for _, mate := range squad {
		for c := range portalLoot(s, mate) {
			if f.distance(c) >= 0 && f.distance(c) < f.distance(from) {
				loot[c] = true
			}
		}
	}
	queue := []cell{from}
	prev := map[cell]cell{from: from}
	for head := 0; head < len(queue) && len(loot) > 0 &&
		len(prev) < lootSearchNodes; head++ {
		c := queue[head]
		for _, n := range neighbours(c) {
			d := f.distance(n)
			if _, seen := prev[n]; seen || d < 0 || d >= f.distance(c) {
				continue
			}
			prev[n] = c
			if loot[n] {
				path := unwind(prev, from, n)
				if len(squad) > 1 && len(path) < m.Speed {
					path = append(path, f.descend(g, n, m.Speed-len(path))...)
				}
				return path[:min(len(path), m.Speed)]
			}
			queue = append(queue, n)
		}
	}
	return f.descend(g, from, m.Speed)
}

type trailJoin struct {
	index int
	path  []cell
}

// Join the leader's actual trail before following it down the corridor.
func joinTrail(g grid, trail []cell, squad []game.DtoMouse) []trailJoin {
	goals := map[cell]bool{}
	for _, c := range trail {
		if open(g, c) {
			goals[c] = true
		}
	}
	joins := make([]trailJoin, len(squad))
	for i, m := range squad {
		c := cell(m.Position)
		j := trailJoin{index: slices.Index(trail, c)}
		if j.index < 0 {
			j.path = nearest(g, c, goals, lootSearchNodes)
			if len(j.path) > 0 {
				j.index = slices.Index(trail, j.path[len(j.path)-1])
			}
		}
		joins[i] = j
	}
	return joins
}

func portalLoot(s *game.State, m game.DtoMouse) map[cell]bool {
	loot := map[cell]bool{}
	add := func(points [][]int) {
		for _, p := range points {
			if len(p) >= 2 {
				loot[cell{p[0], p[1]}] = true
			}
		}
	}
	e := m.Equipment
	wantCoins := m.Pocket.Coins < coinCapacity+beltBonus*e.Belt
	wantCheese := m.Pocket.Cheese < cheeseCapacity+beltBonus*e.Belt
	for _, bag := range s.Bags {
		if len(bag.Position) == 2 && (wantCoins && bag.Coins > 0 ||
			wantCheese && bag.Cheese > 0 || e.Armor == 0 && bag.Armor > 0 ||
			e.Boots == 0 && bag.Boots > 0 || e.Belt == 0 && bag.Belt > 0 ||
			e.Cap == 0 && bag.Cap > 0) {
			loot[cell(bag.Position)] = true
		}
	}
	if e.Armor == 0 {
		add(s.Armors)
	}
	if e.Cap == 0 {
		add(s.Caps)
	}
	if e.Boots == 0 {
		add(s.Boots)
	}
	if e.Belt == 0 {
		add(s.Belts)
	}
	if wantCheese {
		add(s.Cheese)
	}
	if wantCoins {
		add(s.Coins)
	}
	return loot
}

func (f *field) distance(c cell) int {
	if i := f.at(c); i >= 0 {
		return int(f.dist[i])
	}
	return -1
}

// An enemy's cell terminates the wire path; the preceding cell must put the
// mouse in the exit, or closer than walking and one turn from evacuation.
func portalEntry(g grid, m game.DtoMouse, enemies []game.DtoEnemyMouse,
	occupied map[cell]int) (*game.CommandMouse, cell) {
	from := cell(m.Position)

	if exitGap(from) > boostRange+m.Speed {
		return nil, cell{}
	}
	exits := map[cell]bool{}
	for x := -game.ExitRadius; x <= game.ExitRadius; x++ {
		for y := -game.ExitRadius; y <= game.ExitRadius; y++ {
			c := cell{exit[0] + x, exit[1] + y}
			if occupied[c] == 0 && open(g, c) {
				exits[c] = true
			}
		}
	}
	var best *game.CommandMouse
	var end cell
	bestGap := exitGap(from) - m.Speed
	if exitGap(from) <= m.Speed {
		path := nearest(g, from, exits, lootSearchNodes)
		if len(path) > 0 && len(path) <= m.Speed {
			best = &game.CommandMouse{Id: m.Id, Path: wirePath(path)}
			end, bestGap = path[len(path)-1], 0
		}
	}
	ahead, ok := dirs[m.Facing]
	if !ok || m.DashCooldown > 0 {
		return best, end
	}
	for _, e := range enemies {
		if len(e.Position) != 2 || e.Hp <= 0 || !slices.Contains(e.SeenBy, m.Id) {
			continue
		}
		target := cell(e.Position)
		strike := add(target, ahead, -1)
		d := exitGap(strike)
		if occupied[strike] > 0 || !open(g, strike) || d > m.Speed ||
			d > 0 && (d > bestGap || d == bestGap && best == nil) {
			continue
		}
		path := nearest(g, from, map[cell]bool{strike: true}, lootSearchNodes)
		if len(path) == 0 || len(path) > boostRange ||
			len(path) > dashRange && m.Pocket.Cheese == 0 {
			continue
		}
		if best != nil && best.Target != "" && d == bestGap &&
			len(path)+1 >= len(best.Path) {
			continue
		}
		if d > 0 {
			walk := nearest(g, strike, exits, lootSearchNodes)
			if len(walk) == 0 || len(walk) > m.Speed {
				continue
			}
		}
		best = &game.CommandMouse{Id: m.Id, Target: e.Id,
			Path: wirePath(append(path, target)), Boost: len(path) > dashRange}
		end, bestGap = strike, d
	}
	return best, end
}

func exitGap(c cell) int {
	r := game.ExitRadius
	return max(0, abs(c[0]-exit[0])-r) + max(0, abs(c[1]-exit[1])-r)
}

// pieces is how many pieces of cheese a mouse that eats eats in one turn:
// the fewest that lift it above ahead HP, out of reach of any one trap
// (D16), and at least one. It eats no piece that would restore nothing.
// OQ7: assumes the server honours more than one piece in one heal.
func pieces(m game.DtoMouse, ahead float64) int {
	n := 1
	for n < m.Pocket.Cheese && m.Hp+n*cheeseHeal < maxHP &&
		float64(m.Hp+n*cheeseHeal) <= ahead {
		n++
	}
	return n
}
