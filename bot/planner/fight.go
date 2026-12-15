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

// about is the facing a mouse looking round takes after each.
var about = map[string]string{
	"up": "down", "down": "up", "left": "right", "right": "left",
}

// lookRound turns a standing mouse about. Sight is the forward half,
// both sides included (RULES, Movement), so in two turns it has seen all
// round (DECISIONS, Navigation: looking around; our human, 2026-12-14).
func lookRound(mo game.DtoMouse) game.CommandMouse {
	to, ok := about[mo.Facing]
	if !ok {
		to = "up"
	}
	return game.CommandMouse{Id: mo.Id, Facing: to}
}

// outOfSight reports that c lies in the half mo's sight leaves out, so that
// lookRound shows it unless something stands in the way.
func outOfSight(mo game.DtoMouse, c cell) bool {
	d, ok := dirs[mo.Facing]
	return ok && len(mo.Position) == 2 &&
		(c[0]-mo.Position[0])*d[0]+(c[1]-mo.Position[1])*d[1] < 0
}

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

// An enemy that has stood on one cell for blockerTurns turns within
// blockerRange cells of a mouse of ours blocks the squad: in round
// 18522-7a4240, turns 357-481, one stood in a corridor two cells wide, in
// armour, and four mice of ours stood in file before it for 125 turns.
const (
	blockerTurns = 3
	blockerRange = 2
)

// foes remembers, for one round, where each enemy stood last turn, for
// how many turns it has stood there, where our own mice stand this turn,
// and where any mouse does.
var foes struct {
	round string
	turn  int
	at    map[string]cell
	still map[string]int
	ours  map[cell]bool
	mice  map[cell]bool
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

// targets are the enemies we see, any of which a mouse may strike under
// the rules of dash. It also notes how long each has stood still.
func targets(w *model.World) []game.DtoEnemyMouse {
	s := &w.State
	if foes.round != s.RoundId {
		foes.round, foes.at = s.RoundId, map[string]cell{}
	}
	var fair []game.DtoEnemyMouse
	at, still := map[string]cell{}, map[string]int{}
	foes.ours, foes.mice = map[cell]bool{}, map[cell]bool{}
	for _, mo := range s.Mice {
		if mo.Hp > 0 && len(mo.Position) == 2 {
			foes.ours[cell(mo.Position)] = true
			foes.mice[cell(mo.Position)] = true
		}
	}
	for _, e := range s.Enemy {
		if len(e.Position) != 2 {
			continue
		}
		c := cell(e.Position)
		at[e.Id] = c
		foes.mice[c] = true
		last, seen := foes.at[e.Id]
		if seen && last == c && foes.turn == s.TurnNo-1 {
			still[e.Id] = foes.still[e.Id] + 1
		}
		fair = append(fair, e)
	}
	foes.turn, foes.at, foes.still = s.TurnNo, at, still
	return fair
}

// dash is mo's dash at an enemy that blocks the squad this turn, or nil.
// D9: a blocker is struck by every mouse that can, in armour or not,
// until it dies; but not from a cell a mate stands on. Kills go through
// strikes (D40).
//
// D28: no dash ends on a cell of next, where a ball rolls next turn. In
// round 18552-0487ab, turn 266, a mouse dashed up column 764 to
// [764,407], the ball on [764,406] rolled over it on turns 267 and 268,
// and it died.
//
// D9: a mouse in the spawn band does not dash (our human, 2026-12-12: the
// squad spent too long fighting there). D37: nor does one still immune
// from the spawn, for any target: a dash ends immunity, even one that
// misses.
func dash(g grid, mo game.DtoMouse, from cell, enemies []game.DtoEnemyMouse,
	ends, next map[cell]bool) *game.CommandMouse {
	if !pastSpawn(from) || mo.ImmunityTurns > 0 {
		return nil
	}
	for _, e := range enemies {
		if len(e.Position) != 2 || e.Hp <= 0 || e.ImmunityTurns > 0 {
			continue
		}
		strike := add(cell(e.Position), dirs[mo.Facing], -1)
		if foes.still[e.Id] < blockerTurns ||
			manhattan(from, cell(e.Position)) > blockerRange ||
			strike != from && foes.ours[strike] {
			continue
		}
		if cmd := strikeCommand(g, mo, from, e, ends, next); cmd != nil {
			return cmd
		}
	}
	return nil
}

// survives reports that e may live through one hit from a mouse facing
// each of attacks, all landing this turn (D40). Turns and meals come
// before hits, so e may eat all its cheese and keep its facing, and, if
// its team sees a striker coming, face any way; its armour takes the
// largest hits, one each.
func survives(e game.DtoEnemyMouse, attacks []string, seen bool) bool {
	dealt := func(facing string) int {
		hits := make([]int, len(attacks))
		for i, a := range attacks {
			hits[i] = hit(a, facing)
		}
		slices.Sort(hits)
		sum := 0
		for _, h := range hits[:max(0, len(hits)-e.Equipment.Armor)] {
			sum += h
		}
		return sum
	}
	if _, known := dirs[e.Facing]; !known {
		seen = true
	}
	for f := range dirs {
		if (seen || f == e.Facing) && dealt(f) < e.Hp {
			return true
		}
	}
	return e.Pocket.Cheese > 0 &&
		dealt(e.Facing) < min(maxHP, e.Hp+cheeseHeal*e.Pocket.Cheese)
}

// strikes are this turn's joint kills, by the ID of each mouse that
// strikes (D40). Of fighters, the mice that can reach an enemy strike
// it together when their hits kill it however it turns or eats; mates
// facing the same way share a strike cell, so one of them, the nearest,
// counts. Of the sets that kill, the fewest mice strike, then the fewest
// steps. Enemies with the most coins come first, and each mouse strikes
// once. It marks the strike cells in ends.
//
// An enemy turns only if its team sees a striker: a striker stands in
// the sight, the forward half with the sides, of an enemy of that team
// we see; walls are not counted. In our recordings of December, of
// enemies that stood still, those whose team saw no mouse of ours turned
// in place in 107 of 888 turns, those that saw one in 1,169 of 3,874.
func strikes(g grid, fighters []game.DtoMouse, enemies []game.DtoEnemyMouse,
	ends, next map[cell]bool) map[string]game.CommandMouse {
	enemies = slices.Clone(enemies)
	slices.SortStableFunc(enemies, func(a, b game.DtoEnemyMouse) int {
		return b.Pocket.Coins - a.Pocket.Coins
	})
	out := map[string]game.CommandMouse{}
	for _, e := range enemies {
		if len(e.Position) != 2 || e.Hp <= 0 || e.ImmunityTurns > 0 {
			continue
		}
		byFacing := map[string]game.CommandMouse{}
		at := map[string]cell{}
		var facings []string
		for _, mo := range fighters {
			from := cell(mo.Position)
			if _, used := out[mo.Id]; used || !pastSpawn(from) ||
				mo.ImmunityTurns > 0 {
				continue
			}
			cmd := strikeCommand(g, mo, from, e, ends, next)
			if cmd == nil {
				continue
			}
			best, ok := byFacing[mo.Facing]
			if !ok {
				facings = append(facings, mo.Facing)
			}
			if !ok || len(cmd.Path) < len(best.Path) {
				byFacing[mo.Facing], at[mo.Facing] = *cmd, from
			}
		}
		var pick []string
		steps := 0
		for set := 1; set < 1<<len(facings); set++ {
			var attacks []string
			n, seen := 0, false
			for i, f := range facings {
				if set&(1<<i) != 0 {
					attacks = append(attacks, f)
					n += len(byFacing[f].Path)
					seen = seen || sighted(at[f], e.TeamId, enemies)
				}
			}
			if survives(e, attacks, seen) {
				continue
			}
			if pick == nil || len(attacks) < len(pick) ||
				len(attacks) == len(pick) && n < steps {
				pick, steps = attacks, n
			}
		}
		for _, f := range pick {
			cmd := byFacing[f]
			out[cmd.Id] = cmd
			ends[add(cell(e.Position), dirs[f], -1)] = true
		}
	}
	return out
}

// sighted reports that c lies in the sight of an enemy of team we see,
// the forward half with the sides; walls are not counted.
func sighted(c cell, team string, enemies []game.DtoEnemyMouse) bool {
	return slices.ContainsFunc(enemies, func(e game.DtoEnemyMouse) bool {
		return e.TeamId == team && inSight(e, c)
	})
}

// inSight reports that c lies in e's forward half, the sides included.
func inSight(e game.DtoEnemyMouse, c cell) bool {
	d, ok := dirs[e.Facing]
	return ok && len(e.Position) == 2 && e.Hp > 0 &&
		(c[0]-e.Position[0])*d[0]+(c[1]-e.Position[1])*d[1] >= 0
}

// enemyReach is the reach D9 keeps from an enemy mouse: a dash that spends
// a cheese (DECISIONS, Fighting), 14 if cheese adds three steps (OQ6).
const enemyReach = 14

// wary is the extra price of a cell within a dash of an enemy.
const wary = 3

// nearFoes are the cells within enemyReach of an enemy we see. D9: the
// squad keeps away from enemy mice (our human, 2026-12-12): of two ways
// it takes the one out of their reach, and pays up to wary steps a cell
// to walk round them.
func nearFoes(s *game.State) map[cell]bool {
	near := map[cell]bool{}
	for _, e := range s.Enemy {
		if len(e.Position) != 2 || e.Hp <= 0 {
			continue
		}
		for dx := -enemyReach; dx <= enemyReach; dx++ {
			for dy := abs(dx) - enemyReach; dy <= enemyReach-abs(dx); dy++ {
				near[cell{e.Position[0] + dx, e.Position[1] + dy}] = true
			}
		}
	}
	return near
}

// pastSpawn reports that c lies inside the ring of the spawn band.
func pastSpawn(c cell) bool {
	return within(c, exit[0]-spawnBand)
}

// within reports that c lies at most r from the centre of the map.
func within(c cell, r int) bool {
	dx, dy := c[0]-exit[0], c[1]-exit[1]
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
		// D40: the server cuts a dash on a cell another mouse stands on,
		// and the dash is spent (DECISIONS, Fighting).
		if len(path) == 0 || len(path) > reach ||
			slices.ContainsFunc(path, func(c cell) bool { return foes.mice[c] }) {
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

// exposed reports that a mouse on c could be struck next turn by an enemy
// we see whose dash is ready: c lies in the enemy's sight, the forward
// half with the sides, within enemyReach and one of it (D40). Walls are
// not counted.
func exposed(c cell, enemies []game.DtoEnemyMouse) bool {
	return slices.ContainsFunc(enemies, func(e game.DtoEnemyMouse) bool {
		return e.DashCooldown == 0 && inSight(e, c) &&
			manhattan(cell(e.Position), c) <= enemyReach+1
	})
}

// lone reports that no other mouse of ours stands within a dash of mo, to
// strike back at what strikes it (D40).
func lone(mo game.DtoMouse, live []game.DtoMouse) bool {
	return !slices.ContainsFunc(live, func(m game.DtoMouse) bool {
		return m.Id != mo.Id && len(m.Position) == 2 &&
			manhattan(cell(m.Position), cell(mo.Position)) <= dashRange
	})
}
