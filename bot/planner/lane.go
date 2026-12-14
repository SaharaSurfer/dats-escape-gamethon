package planner

import (
	"maps"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// laneHorizon is how many turns ahead blockedLanes follows each ball:
// longer than a ball takes to roll there and back in a lane short enough
// to have a cell it sweeps every turn.
const laneHorizon = 8

// blockedLanes are the cells an exactly predicted ball (D28) sweeps on
// every turn from this one to laneHorizon turns on. No mouse ever crosses
// such a cell, so it is a wall while the ball rolls there, not a sweep
// to wait out (D14, D17). In round 18535-fe9445, turns 404-500, a ball
// rolled over [771..780,332], swept [774,332] every turn, and the squad
// waited on both sides of it for 95 turns.
func blockedLanes(w *model.World) map[cell]bool { return lanes(w, false) }

// noRest are the cells no turn can end on while an exactly predicted ball
// rolls there: on every turn the ball sweeps them either that turn or the
// next (D28). In round 18548-2b9508, turns 536-741, a ball rolled over
// [204,727..736] and back every 3 turns; the leader kept the frontier
// [204,727] on its lane, each turn either its first step was swept or
// every cell of its path was swept the turn after, and the squad stood
// for 200 turns until enemies killed it.
func noRest(w *model.World) map[cell]bool { return lanes(w, true) }

// lanes are the cells each exactly predicted ball sweeps on every turn to
// laneHorizon turns on; with pairs set, on every turn or the one after.
func lanes(w *model.World, pairs bool) map[cell]bool {
	out := map[cell]bool{}
	for _, d := range dangers(w) {
		if len(d) < 2 || len(d) > exactSweep {
			continue
		}
		var always map[cell]bool
		last := map[cell]bool{}
		for _, c := range d {
			last[c] = true
		}
		if !pairs {
			always = maps.Clone(last)
		}
		for range laneHorizon {
			n := len(d)
			var facing string
			for name, dir := range dirs {
				if add(d[n-2], dir, 1) == d[n-1] {
					facing = name
				}
			}
			d = w.BallPath(game.DtoVisibleTrap{Type: "ball", Active: true,
				Position: d[n-1][:], Facing: facing})
			swept := map[cell]bool{}
			for _, c := range d {
				swept[c] = true
			}
			if always == nil {
				always = maps.Clone(last)
				maps.Copy(always, swept)
			}
			for c := range always {
				if !swept[c] && (!pairs || !last[c]) {
					delete(always, c)
				}
			}
			last = swept
			if len(always) == 0 || len(d) < 2 {
				break
			}
		}
		for c := range always {
			out[c] = true
		}
	}
	return out
}

// ballLines are the cells of every ball line we know: the floor we have
// seen along each ball's axis from where we last saw it, up to a wall or
// the unseen, for the whole round, and every cell a ball's sweep may cross
// this turn. A ball takes 75 HP wherever on its line it meets a mouse.
// OQ5: a ball can turn before visible floor ends, so a line may run past
// its lane.
func ballLines(w *model.World) map[cell]bool {
	out := sweeps(w)
	for _, b := range w.Balls {
		d, ok := dirs[b.LastSeen.Facing]
		if !ok {
			continue
		}
		along(w, cell(b.LastSeen.Position), d, out)
	}
	return out
}

// along marks from and the floor we have seen on both sides of it along d,
// up to a wall or the unseen. It returns how many cells it marked and
// whether a seen wall closes both ends.
func along(w *model.World, from, d cell,
	out map[cell]bool) (n int, closed bool) {
	out[from] = true
	n, closed = 1, true
	for _, k := range []int{1, -1} {
		c := add(from, d, k)
		for ; w.Terrain[c] == model.Floor; c = add(c, d, k) {
			out[c] = true
			n++
		}
		closed = closed && w.Terrain[c] == model.Wall
	}
	return n, closed
}

// ballDamage is what a ball takes from a mouse: three quarters of max HP.
// No other damage ends in 5: in the team logs of every recorded round a
// hatch takes 50, an enemy's hit 0, 20, 30 or 50 and overstaying a spawn
// 10 (rounds 18657-18680: of 500 drops of 75 HP or more between two
// turns, 492 were logged ball hits, 3 were enemy hits of 80 in all and 5
// had no logged cause).
const ballDamage = 75

// shortestLane is the fewest cells a ball's lane has: 8 of the lanes with
// both ends seen in every recorded round, against 6 cells a ball rolls
// in a turn.
const shortestLane = 8

// struck remembers, for one round, each mouse's HP on the last turn
// planned.
var struck struct {
	round string
	turn  int
	hp    map[string]int
}

// struckLines are the lines a ball may roll on through each mouse a ball
// hit since the last turn: its row and its column, unless seen walls close
// that line shorter than any lane. The server reports no ball hit
// (docs/RULES.md: later rounds carry no trapEvents) and the ball is out of
// sight, but it rolls on and back along its lane. In rounds 18657-18680,
// 28 of 262 mice that ate the turn after a ball hit were hit again while
// eating, 6 of them crushed, none on a line we knew, each on the lane
// through the hit cell (team logs): round 18658-79abd7, turn 457, mouse
// 9d7035cc was hit on [675,431], ate on [675,433] and the ball rolled back
// over it. Of 392 hits whose lane the round later showed, the walls never
// closed the lane's own line through a mouse on it, and closed one of the
// two lines for 242; both for 8, all off the lane.
func struckLines(w *model.World) map[cell]bool {
	s := &w.State
	out := map[cell]bool{}
	last := struck.round == s.RoundId && struck.turn+1 == s.TurnNo
	hp := make(map[string]int, len(s.Mice))
	for _, m := range s.Mice {
		hp[m.Id] = m.Hp
		was, ok := struck.hp[m.Id]
		lost := was - m.Hp
		if !last || !ok || m.Hp <= 0 || lost < ballDamage ||
			lost%10 != ballDamage%10 || len(m.Position) != 2 {
			continue
		}
		for _, d := range []cell{{1, 0}, {0, 1}} {
			line := map[cell]bool{}
			n, closed := along(w, cell(m.Position), d, line)
			if !closed || n >= shortestLane {
				maps.Copy(out, line)
			}
		}
	}
	struck.round, struck.turn, struck.hp = s.RoundId, s.TurnNo, hp
	return out
}
