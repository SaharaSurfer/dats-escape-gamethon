package planner

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// Seven maps of 911 cells: all 6,547 observed cells at radius [436,438)
// from (455,455) were floor. The map of 823 cells has the ring at radius
// 393 from (411,411): 18 cells inside the rim both times.
func patrolAhead(from cell) cell {
	centre := exit[0]
	radius := float64(centre - 18)
	x, y := float64(from[0]-centre), float64(from[1]-centre)
	angle := math.Atan2(y, x) + 20.0/radius
	return cell{centre + int(math.Round(radius*math.Cos(angle))),
		centre + int(math.Round(radius*math.Sin(angle)))}
}

// Explore known corridors up to the first unseen cell. A waypoint behind
// a wall still leads to the closest reachable approach or frontier.
func raidApproach(g grid, from, goal cell, speed int) []cell {
	q := []cell{from}
	prev := map[cell]cell{from: from}
	best, frontier := from, from
	score := func(c cell) int {
		x, y := c[0]-goal[0], c[1]-goal[1]
		return x*x + y*y
	}
	for i := 0; i < len(q) && i < lootSearchNodes; i++ {
		c := q[i]
		if c != from && g.terrain[c] == model.Unknown &&
			(frontier == from || score(c) < score(frontier)) {
			frontier = c
		}
		if score(c) < score(best) {
			best = c
		}
		if c == goal {
			break
		}
		if c != from && (g.terrain[c] != model.Floor || manhattan(from, c) >= 32) {
			continue
		}
		for _, n := range neighbours(c) {
			if _, ok := prev[n]; ok || !open(g, n) {
				continue
			}
			prev[n] = c
			q = append(q, n)
		}
	}
	if best == from && goal != from && frontier != from {
		best = frontier
	}
	path := unwind(prev, from, best)
	return path[:min(speed, len(path))]
}

func raidDash(g grid, m game.DtoMouse,
	enemies []game.DtoEnemyMouse) (game.CommandMouse, int) {
	best := game.CommandMouse{Id: m.Id}
	index, bestScore := -1, 0
	from := cell(m.Position)
	for i, e := range enemies {
		if len(e.Position) != 2 || e.Hp <= 0 || e.ImmunityTurns > 0 {
			continue
		}
		cmd := strikeCommand(g, m, from, e, nil)
		if cmd == nil {
			continue
		}
		damage := hit(m.Facing, e.Facing)
		score := 1000 - e.Hp + damage + e.Pocket.Coins - len(cmd.Path)
		if e.Equipment.Armor > 0 {
			score -= 100
		} else if damage >= e.Hp {
			score += 1000
		}
		if score > bestScore {
			bestScore, index = score, i
			best = *cmd
		}
	}
	return best, index
}

// Move to a visible enemy's flank while the dash recharges.
func raidPrey(from cell, foes []game.DtoEnemyMouse) (game.DtoEnemyMouse, bool) {
	var best game.DtoEnemyMouse
	rank := math.MaxInt
	for _, e := range foes {
		if len(e.Position) != 2 || e.Hp <= 0 {
			continue
		}
		d := manhattan(from, cell(e.Position)) + e.ImmunityTurns*baseSpeed
		if d < rank || d == rank && e.Hp < best.Hp {
			best, rank = e, d
		}
	}
	return best, rank != math.MaxInt
}

func planRaider(w *model.World, p Preset) (game.Moves, Debug) {
	s := &w.State
	var live []game.DtoMouse
	for _, m := range s.Mice {
		if len(m.Position) == 2 && m.Hp > 0 {
			live = append(live, m)
		}
	}
	if len(live) < 3 {
		return planPortal(w, p)
	}
	moves := game.Moves{RoundId: s.RoundId, TurnNo: s.TurnNo}
	g := grid{terrain: w.Terrain, hazard: hazards(w)}
	for _, m := range live {
		g.hazard[cell(m.Position)] = true
	}
	enemies := slices.Clone(s.Enemy)
	for _, e := range enemies {
		if len(e.Position) == 2 {
			g.hazard[cell(e.Position)] = true
		}
	}
	var note strings.Builder
	slices.SortFunc(live, func(a, b game.DtoMouse) int {
		return strings.Compare(a.Id, b.Id)
	})
	leader := cell(live[0].Position)
	for i, m := range live {
		from := cell(m.Position)
		cmd := game.CommandMouse{Id: m.Id}
		goal := patrolAhead(leader)
		mode := "patrol"
		switch {
		case needsHeal(m):
			cmd.Heal, mode = 1, "heal"
		default:
			strike, idx := raidDash(g, m, enemies)
			if idx >= 0 {
				cmd, mode = strike, "dash"
				e := &enemies[idx]
				if e.Equipment.Armor > 0 {
					e.Equipment.Armor--
				} else {
					e.Hp -= hit(m.Facing, e.Facing)
				}
			} else {
				if e, seen := raidPrey(from, enemies); seen {
					goal = add(cell(e.Position), dirs[e.Facing], -1)
					if !open(g, goal) && goal != from {
						goal = cell(e.Position)
					}
					mode = "pursue"
					if manhattan(from, cell(e.Position)) == 1 {
						for name, d := range dirs {
							if add(from, d, 1) == cell(e.Position) {
								cmd.Facing = name
								break
							}
						}
					}
				} else if i > 0 && manhattan(from, leader) > formationSpread {
					goal, mode = leader, "regroup"
				}
				if cmd.Facing == "" {
					speed := m.Speed
					if speed <= 0 {
						speed = baseSpeed
					}
					cmd.Path = wirePath(raidApproach(g, from, goal, speed))
				}
			}
		}
		end := from
		n := len(cmd.Path)
		if cmd.Target != "" {
			n--
		}
		if n > 0 {
			end = cell(cmd.Path[n-1])
			g.hazard[cell(cmd.Path[0])] = true
			g.hazard[end] = true
		}
		if i == 0 {
			leader = end
		}
		if len(cmd.Path) > 0 || cmd.Facing != "" || cmd.Heal > 0 {
			moves.Mice = append(moves.Mice, cmd)
		}
		fmt.Fprintf(&note, "%s: %s via %s\n", m.Id, mode, str(end))
	}
	rememberPaths(moves)
	return moves, Debug{Note: note.String()}
}
