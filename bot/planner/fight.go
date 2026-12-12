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
// mice, where our own mice stand this turn, and the damage our mice have
// planned on each enemy this turn.
var foes struct {
	round   string
	turn    int
	at      map[string]cell
	still   map[string]int
	hostile map[string]bool
	ours    map[cell]bool
	struck  map[string]int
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
// reach of our mice, so is attacking them, one standing still since last
// turn, a free kill, any enemy within deep cells of the exit and, with
// first set, any enemy past the spawn band (D32). Every other enemy is
// left alone.
func targets(w *model.World, deep int, first bool) []game.DtoEnemyMouse {
	s := &w.State
	if foes.round != s.RoundId {
		foes.round, foes.at, foes.hostile =
			s.RoundId, map[string]cell{}, map[string]bool{}
	}
	var fair []game.DtoEnemyMouse
	at, still := map[string]cell{}, map[string]int{}
	foes.ours, foes.struck = map[cell]bool{}, map[string]int{}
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
		if foes.hostile[e.Id] || still[e.Id] > 0 || inDeep(c, deep) ||
			first && pastSpawn(c) {
			fair = append(fair, e)
		}
	}
	foes.turn, foes.at, foes.still = s.TurnNo, at, still
	return fair
}

// deep is how far from the exit, as a share of the map's radius in
// percent, our mice hunt (our human, 2026-12-12: deep in the maze we badly
// need gear, and every enemy there races us to the exit).
func deepCells(p Preset) int { return int(p["deep"]) * exit[0] / 100 }

func inDeep(c cell, deep int) bool {
	dx, dy := c[0]-exit[0], c[1]-exit[1]
	return deep > 0 && dx*dx+dy*dy <= deep*deep
}

// prize ranks what killing e would drop for mo: 3 for cheese or a cap, 2
// for other gear mo lacks, else 0. Armour does not count: our hit breaks it.
func prize(mo game.DtoMouse, e game.DtoEnemyMouse) int {
	have, got := mo.Equipment, e.Equipment
	switch {
	case e.Pocket.Cheese > 0 || got.Cap > have.Cap:
		return 3
	case got.Boots > have.Boots || got.Belt > have.Belt:
		return 2
	}
	return 0
}

// dash is the best dash attack mo can make this turn, or nil. The head
// keeps its facing through a dash, so mo strikes from the cell just short
// of the target along its own facing. D9: outside the deep zone, only to
// defend, or for a kill. Deep in the maze any mouse over half HP hunts an
// enemy with a prize, and a fighter (D6) any enemy. D10: a kill first,
// then the better prize, the bigger hit and the most coins.
//
// D32: with first set, a fighter past the spawn band strikes any enemy
// there first, from its side or back, and its mates join on the same
// enemy from any side: the hits of one turn land together. A mouse still
// immune from the spawn keeps its immunity unless the hit kills.
//
// D28: no dash ends on a cell of next, where a ball rolls next turn. In
// round 18552-0487ab, turn 266, a mouse dashed up column 764 to
// [764,407], the ball on [764,406] rolled over it on turns 267 and 268,
// and it died.
func dash(g grid, mo game.DtoMouse, from cell, enemies []game.DtoEnemyMouse,
	ends, next map[cell]bool, deep int, first bool) *game.CommandMouse {
	var best *game.CommandMouse
	bestScore, bestHit := 0, 0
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
		joined := foes.struck[e.Id] > 0
		kill := dmg+foes.struck[e.Id] >= e.Hp
		gain := prize(mo, e)
		strikeFirst := first && fighter(mo) && e.Equipment.Armor == 0 &&
			pastSpawn(from) && pastSpawn(cell(e.Position)) &&
			(mo.ImmunityTurns == 0 || kill) && (dmg > frontHit || joined)
		hunt := inDeep(cell(e.Position), deep) && e.Equipment.Armor == 0 &&
			(gain > 0 || fighter(mo))
		// An attacker is struck back from any side but the front; an idle
		// enemy only by an empty mouse whose hit kills it (D6).
		if !blocker && !hunt && !strikeFirst && (e.Equipment.Armor > 0 ||
			foes.hostile[e.Id] && dmg == frontHit && !kill ||
			!foes.hostile[e.Id] && (!kill || !fighter(mo))) {
			continue
		}
		cmd := strikeCommand(g, mo, from, e, ends, next)
		if cmd == nil {
			continue
		}
		score := gain*10000 + dmg*100 + e.Pocket.Coins
		if kill {
			score += 100000
		}
		if joined && strikeFirst {
			score += 50000
		}
		if score <= bestScore {
			continue
		}
		bestScore, bestHit = score, dmg
		best = cmd
	}
	if best != nil {
		foes.struck[best.Target] += bestHit
	}
	return best
}

// pastSpawn reports that c lies inside the spawn band, toward the exit.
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
