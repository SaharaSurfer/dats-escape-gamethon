package planner

import (
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// Dash rules, from contracts/rules-source.md :164-183.
const (
	dashRange  = 11 // 8 until the balance change of 2026-12-12 (round 18558)
	boostRange = 11 // OQ6: assumes cheese adds nothing we can count on
	frontHit   = 20
	sideHit    = 30
	backHit    = 50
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

// An enemy that has stood on one cell for blockerTurns turns within
// blockerRange cells of a mouse of ours blocks the squad: in round
// 18522-7a4240, turns 357-481, one stood in a corridor two cells wide, in
// armour, and four mice of ours stood in file before it for 125 turns.
const (
	blockerTurns = 3
	blockerRange = 2
)

// foes remembers, for one round, where each enemy stood last turn, for
// how many turns it has stood there, which enemies have attacked near our
// mice, and where our own mice stand this turn.
var foes struct {
	round   string
	turn    int
	at      map[string]cell
	still   map[string]int
	hostile map[string]bool
	ours    map[cell]bool
}

// idle are the cells of the enemies that have not moved since last turn.
// A path through one may be cut short on it and lose every step, so the
// searches walk round them.
func idle(s *game.State) []cell {
	var cells []cell
	for _, e := range s.Enemy {
		if len(e.Position) == 2 && foes.still[e.Id] > 0 {
			cells = append(cells, cell(e.Position))
		}
	}
	return cells
}

// targets are the enemies our mice may fight: one that has dashed within
// reach of our mice, so is attacking them, or one standing still since last
// turn, a free kill. Every other enemy is left alone.
func targets(w *model.World) []game.DtoEnemyMouse {
	s := &w.State
	if foes.round != s.RoundId {
		foes.round, foes.at, foes.hostile =
			s.RoundId, map[string]cell{}, map[string]bool{}
	}
	var fair []game.DtoEnemyMouse
	at, still := map[string]cell{}, map[string]int{}
	foes.ours = map[cell]bool{}
	for _, mo := range s.Mice {
		if mo.Hp > 0 && len(mo.Position) == 2 {
			foes.ours[cell(mo.Position)] = true
		}
	}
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
		if seen && last == c && foes.turn == s.TurnNo-1 {
			still[e.Id] = foes.still[e.Id] + 1
		}
		if foes.hostile[e.Id] || still[e.Id] > 0 {
			fair = append(fair, e)
		}
	}
	foes.turn, foes.at, foes.still = s.TurnNo, at, still
	return fair
}

// dash is the best dash attack mo can make this turn, or nil. The head
// keeps its facing through a dash, so mo strikes from the cell just short
// of the target along its own facing. D9: only to defend, or for a kill.
// D10: a kill first, then the bigger hit and the most coins.
//
// D28: no dash ends on a cell of next, where a ball rolls next turn. In
// round 18552-0487ab, turn 266, a mouse dashed up column 764 to
// [764,407], the ball on [764,406] rolled over it on turns 267 and 268,
// and it died.
//
// D9: a mouse in the spawn band does not dash (our human, 2026-12-12: the
// squad spent too long fighting there).
func dash(g grid, mo game.DtoMouse, from cell, enemies []game.DtoEnemyMouse,
	ends, next map[cell]bool) *game.CommandMouse {
	if !pastSpawn(from) {
		return nil
	}
	var best *game.CommandMouse
	bestScore := 0
	for _, e := range enemies {
		if len(e.Position) != 2 || e.Hp <= 0 || e.ImmunityTurns > 0 {
			continue
		}
		// D9: a blocker is struck by every mouse that can, in armour or
		// not, until it dies; but not from a cell a mate stands on.
		strike := add(cell(e.Position), dirs[mo.Facing], -1)
		blocker := foes.still[e.Id] >= blockerTurns &&
			manhattan(from, cell(e.Position)) <= blockerRange &&
			(strike == from || !foes.ours[strike])
		dmg := hit(mo.Facing, e.Facing)
		kill := dmg >= e.Hp
		// An attacker is struck back from any side but the front; an idle
		// enemy only by an empty mouse whose hit kills it (D6).
		if !blocker && (e.Equipment.Armor > 0 ||
			foes.hostile[e.Id] && dmg == frontHit && !kill ||
			!foes.hostile[e.Id] && (!kill || !fighter(mo))) {
			continue
		}
		cmd := strikeCommand(g, mo, from, e, ends, next)
		if cmd == nil {
			continue
		}
		score := dmg*100 + e.Pocket.Coins
		if kill {
			score += 10000
		}
		if score <= bestScore {
			continue
		}
		bestScore = score
		best = cmd
	}
	return best
}

// wary is the extra price of a cell within a dash of an enemy.
const wary = 3

// nearFoes are the cells within dashRange of an enemy we see. D9: the
// squad keeps away from enemy mice (our human, 2026-12-12): of two ways
// it takes the one out of their reach, and pays up to wary steps a cell
// to walk round them.
func nearFoes(s *game.State) map[cell]bool {
	near := map[cell]bool{}
	for _, e := range s.Enemy {
		if len(e.Position) != 2 || e.Hp <= 0 {
			continue
		}
		for dx := -dashRange; dx <= dashRange; dx++ {
			for dy := abs(dx) - dashRange; dy <= dashRange-abs(dx); dy++ {
				near[cell{e.Position[0] + dx, e.Position[1] + dy}] = true
			}
		}
	}
	return near
}

// pastSpawn reports that c lies inside the ring of the spawn band.
func pastSpawn(c cell) bool {
	dx, dy, r := c[0]-exit[0], c[1]-exit[1], exit[0]-spawnBand
	return dx*dx+dy*dy <= r*r
}

// Strike from the cell just behind the target along the attacker's facing.
// The last wire cell identifies the target and does not count toward range.
func strikeCommand(g grid, mo game.DtoMouse, from cell, e game.DtoEnemyMouse,
	ends, next map[cell]bool) *game.CommandMouse {
	ahead, ok := dirs[mo.Facing]
	if !ok || mo.DashCooldown > 0 || !slices.Contains(e.SeenBy, mo.Id) {
		return nil
	}
	reach := dashRange
	if mo.Pocket.Cheese > 0 {
		reach = boostRange
	}
	target := cell(e.Position)
	strike := add(target, ahead, -1)
	if next[strike] {
		return nil
	}
	var path []cell
	if strike != from {
		if manhattan(from, strike) > reach || ends[strike] || !open(g, strike) {
			return nil
		}
		path = nearest(g, from, map[cell]bool{strike: true}, lootSearchNodes)
		if len(path) == 0 || len(path) > reach {
			return nil
		}
	}
	return &game.CommandMouse{Id: mo.Id, Target: e.Id,
		Boost: len(path) > dashRange, Path: wirePath(append(path, target))}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
