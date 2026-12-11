package planner

import (
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// Dash rules, from contracts/rules-source.md :164-183.
const (
	dashRange  = 8
	boostRange = 11
	frontHit   = 20
	sideHit    = 30
	backHit    = 50
	// flankDepth is how many cells behind an enemy a flanker may stop.
	flankDepth = 3
)

// dirs maps a facing to its unit step. Recordings of round 18510 confirm
// that a step to smaller Y faces up (OQ3).
var dirs = map[string]cell{
	"right": {1, 0}, "left": {-1, 0}, "up": {0, -1}, "down": {0, 1},
}

func add(c, d cell, k int) cell { return cell{c[0] + k*d[0], c[1] + k*d[1]} }

// hit is the damage a strike along attack deals to a mouse facing target.
// D8: a strike in the target's own facing lands on its back.
func hit(attack, target string) int {
	a, t := dirs[attack], dirs[target]
	switch {
	case a == t:
		return backHit
	case a == add(cell{}, t, -1):
		return frontHit
	}
	return sideHit
}

// fighter reports whether a mouse hunts: D6, fighters carry nothing, and
// D16, a mouse that one hatch would kill does not pick fights.
func fighter(mo game.DtoMouse) bool {
	return mo.Pocket.Coins == 0 && mo.Hp > maxHP-cheeseHeal
}

// foes remembers, for one round, where each enemy stood last turn and
// which enemies have attacked near our mice.
var foes struct {
	round   string
	turn    int
	at      map[string]cell
	hostile map[string]bool
}

// targets are the enemies our mice may fight: one standing still since last
// turn, a free kill, or one that has dashed within reach of our mice, so
// is attacking them. Every other enemy is left alone.
func targets(w *model.World) []game.DtoEnemyMouse {
	s := &w.State
	if foes.round != s.RoundId {
		foes.round, foes.at, foes.hostile =
			s.RoundId, map[string]cell{}, map[string]bool{}
	}
	var fair []game.DtoEnemyMouse
	at := map[string]cell{}
	for _, e := range s.Enemy {
		if len(e.Position) != 2 {
			continue
		}
		c := cell(e.Position)
		at[e.Id] = c
		for _, mo := range s.Mice {
			if e.DashCooldown > 0 && mo.Hp > 0 && len(mo.Position) == 2 &&
				manhattan(c, cell(mo.Position)) <= boostRange+1 {
				foes.hostile[e.Id] = true
			}
		}
		last, seen := foes.at[e.Id]
		if foes.hostile[e.Id] || seen && last == c && foes.turn == s.TurnNo-1 {
			fair = append(fair, e)
		}
	}
	foes.turn, foes.at = s.TurnNo, at
	return fair
}

// dash is the best dash attack mo can make this turn, or nil. The head
// keeps its facing through a dash, so mo strikes from the cell just short
// of the target along its own facing. D9: only a hit in the back or a kill,
// or a side hit on an attacker; otherwise flank first.
// D10: of equal hits, take the target that carries most coins.
func dash(g grid, mo game.DtoMouse, from cell, enemies []game.DtoEnemyMouse,
	ends map[cell]bool) *game.CommandMouse {
	ahead, ok := dirs[mo.Facing]
	if !ok || mo.DashCooldown > 0 {
		return nil
	}
	reach := dashRange
	if mo.Pocket.Cheese > 0 {
		reach = boostRange
	}
	var best *game.CommandMouse
	bestScore := 0
	for _, e := range enemies {
		if len(e.Position) != 2 || e.Hp <= 0 || e.ImmunityTurns > 0 ||
			e.Equipment.Armor > 0 || !slices.Contains(e.SeenBy, mo.Id) {
			continue
		}
		dmg := hit(mo.Facing, e.Facing)
		kill := dmg >= e.Hp
		// An attacker is struck back from any side but the front.
		if dmg == frontHit && !kill ||
			dmg == sideHit && !kill && !foes.hostile[e.Id] {
			continue
		}
		target := cell(e.Position)
		strike := add(target, ahead, -1)
		var path []cell
		if strike != from {
			if ends[strike] || !open(g, strike) {
				continue
			}
			path = nearest(g, from, map[cell]bool{strike: true}, lootSearchNodes)
			if path == nil || len(path) > reach {
				continue
			}
		}
		score := dmg*100 + e.Pocket.Coins
		if kill {
			score += 10000
		}
		if score <= bestScore {
			continue
		}
		bestScore = score
		cmd := game.CommandMouse{Id: mo.Id, Target: e.Id,
			Boost: len(path) > dashRange}
		for _, c := range append(path, target) {
			cmd.Path = append(cmd.Path, []int{c[0], c[1]})
		}
		best = &cmd
	}
	return best
}

// flank is the path toward a cell just behind the nearest visible enemy,
// arriving with its facing, so the next turn's dash hits its back (D8).
// The route avoids every cell the enemy sees within its dash range: its
// forward half, sides included.
func flank(g grid, from cell, enemies []game.DtoEnemyMouse) []cell {
	seen := g
	seen.hazard = map[cell]bool{}
	for c := range g.hazard {
		seen.hazard[c] = true
	}
	approach := map[cell]cell{} // cell before the last step -> the last
	for _, e := range enemies {
		d, ok := dirs[e.Facing]
		if len(e.Position) != 2 || e.Hp <= 0 || !ok {
			continue
		}
		t := cell(e.Position)
		for dx := -dashRange - 1; dx <= dashRange+1; dx++ {
			for dy := -dashRange - 1; dy <= dashRange+1; dy++ {
				if abs(dx)+abs(dy) <= dashRange+1 && dx*d[0]+dy*d[1] >= 0 {
					seen.hazard[cell{t[0] + dx, t[1] + dy}] = true
				}
			}
		}
		for k := 1; k <= flankDepth; k++ {
			approach[add(t, d, -k-1)] = add(t, d, -k)
		}
	}
	goals := map[cell]bool{}
	for c, last := range approach {
		if open(seen, c) && open(seen, last) {
			goals[c] = true
		}
	}
	if goals[from] {
		return []cell{approach[from]}
	}
	path := nearest(seen, from, goals, lootSearchNodes)
	if path == nil {
		return nil
	}
	return append(path, approach[path[len(path)-1]])
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
