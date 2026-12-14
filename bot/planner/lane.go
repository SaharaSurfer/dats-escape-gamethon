package planner

import (
	"cmp"
	"maps"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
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

// laneReach is how far a hit lane runs through unseen cells past the cells
// the ball may have met the mouse on: of the lanes of the ball hits in
// rounds 18657-18687 that a ball was seen on, 675 of 715 were 30 cells or
// shorter from wall to wall.
const laneReach = 30

// hitLane is a line a ball may roll on, learnt from a ball hit on a mouse
// of ours: the ball met the mouse on one of cells, all on the line. The
// lanes of one hit are its alternatives.
type hitLane struct {
	axis  int // 0 along a row, 1 along a column
	cells []cell
	hit   int
}

// hits remembers, for one round, the hit lanes and the mice alive on the
// last turn planned.
var hits struct {
	round string
	turn  int
	mice  []game.DtoMouse
	lanes []hitLane
	n     int // hits learnt
}

// hitLanes are the cells of the lanes balls hit our mice on this round,
// and those lanes for the viewer. The server reports no ball hit
// (docs/RULES.md: later rounds carry no trapEvents), and in rounds
// 18657-18687 no ball had been seen on the lane of 674 of 831 hits: it
// rolls out of sight, on and back along its lane. 151 hits came within 30
// turns of another on the same row or column within 15 cells, on the same
// mouse 106 times: in round 18687-2fe176 mouse 82e2a254 was hit on
// [411,418] on turn 237, walked back down column 411 and was crushed on
// turn 238. On a hit's lane (one a ball was seen on), within 30 turns of
// the hit, a move that ended on it was hit 26 times in 185, one along it
// 58 in 768, a mouse eating on it 6 in 61, a move straight across it 18 in
// 914, and a mouse stepping off it never in 658; any mouse-turn 833 times
// in 126,395.
func hitLanes(w *model.World) (map[cell]bool, []contracts.BallLane) {
	s := &w.State
	if hits.round != s.RoundId {
		hits.round, hits.mice, hits.lanes = s.RoundId, nil, nil
	}
	if hits.turn+1 == s.TurnNo {
		learnHits(w)
	}
	hits.turn, hits.mice = s.TurnNo, nil
	for _, mo := range s.Mice {
		if mo.Hp > 0 && len(mo.Position) == 2 {
			hits.mice = append(hits.mice, mo)
		}
	}
	confirmHits(w)
	out := map[cell]bool{}
	var drawn []contracts.BallLane
	for axis, d := range axes {
		on := map[cell]bool{}
		for _, l := range hits.lanes {
			if l.axis == axis {
				cells := l.span(w)
				for _, c := range cells {
					on[c], out[c] = true, true
				}
			}
		}
		// One lane for each run of cells along a line, from its low end.
		for _, c := range slices.SortedFunc(maps.Keys(on), func(a, b cell) int {
			return cmp.Or(a[1-axis]-b[1-axis], a[axis]-b[axis])
		}) {
			if on[add(c, d, -1)] {
				continue
			}
			hi := c
			for on[add(hi, d, 1)] {
				hi = add(hi, d, 1)
			}
			drawn = append(drawn, contracts.BallLane{Lo: c, Hi: hi,
				Vertical: axis == 1,
				LoSeen:   w.Terrain[add(c, d, -1)] == model.Wall,
				HiSeen:   w.Terrain[add(hi, d, 1)] == model.Wall})
		}
	}
	return out, drawn
}

// learnHits learns the lanes of the balls that hit our mice since the
// last turn. A ball takes 75 HP, or a cap, which a hatch takes only from
// a mouse it stops (rounds 18657-18687: 114 of 114 caps a ball took came
// with no "trap" stop, 380 of 381 others with one). A ball stops only the
// mouse it kills, on the cell it met it (81 of 81 crushes), so a mouse
// that died on a trap gives that cell's row and column; it may be a hatch
// that killed it (44 such deaths there against 72 crushes). A ball hits
// any mouse its sweep crosses and the survivor walks on (552 of 699 hits
// on a moving mouse fell before its last cell), so a mouse that walked
// gives the lines it walked along: the ball's lane was one of them on 364
// of the 687 hits whose lane a ball was seen on, and 132 of the 151
// repeated hits fell on one, against 106 on the row or column of the
// mouse's last cell. A mouse that stood or was thrown gives the row and
// column of its cell. Seen walls rule out a line shorter than any lane.
func learnHits(w *model.World) {
	s := &w.State
	results := map[string]game.DtoMoveResult{}
	for _, r := range s.Moves {
		results[r.MouseId] = r
	}
	now := map[string]game.DtoMouse{}
	for _, mo := range s.Mice {
		now[mo.Id] = mo
	}
	for _, was := range hits.mice {
		r := results[was.Id]
		mo, ok := now[was.Id]
		lost := was.Hp - mo.Hp
		var lines []hitLane
		switch {
		case !ok || mo.Hp <= 0 || len(mo.Position) != 2:
			if r.Reason == "trap" && len(r.Position) == 2 {
				lines = crossing(cell(r.Position))
			}
		case lost >= ballDamage && lost%10 == ballDamage%10 ||
			mo.Equipment.Cap < was.Equipment.Cap && r.Reason != "trap":
			lines = walkedLines(cell(was.Position), cell(mo.Position), r)
		}
		hits.n++
		for _, l := range lines {
			n, closed := along(w, l.cells[0], axes[l.axis], map[cell]bool{})
			if !closed || n >= shortestLane {
				l.hit = hits.n
				hits.lanes = append(hits.lanes, l)
			}
		}
	}
}

// axes are the steps along a row and along a column.
var axes = [2]cell{{1, 0}, {0, 1}}

// crossing are the row and the column through c.
func crossing(c cell) []hitLane {
	return []hitLane{{axis: 0, cells: []cell{c}}, {axis: 1, cells: []cell{c}}}
}

// walkedLines are the lines a surviving mouse walked along from `from` to
// `to` in its move r: the straight runs of the path it was sent, without
// the cell it set out from. A mouse that stood or was thrown, or whose
// path does not end where it stopped (another planner sent it), gives the
// row and the column of its cell.
func walkedLines(from, to cell, r game.DtoMoveResult) []hitLane {
	sent := spawns.sent[r.MouseId]
	if r.Steps == 0 || r.Reason == "teleport" || r.Steps > len(sent) ||
		sent[r.Steps-1] != to {
		return crossing(to)
	}
	path := append([]cell{from}, sent[:r.Steps]...)
	var out []hitLane
	for i := 1; i < len(path); i++ {
		axis := 1
		if path[i][0] != path[i-1][0] {
			axis = 0
		}
		if n := len(out); n > 0 && out[n-1].axis == axis {
			out[n-1].cells = append(out[n-1].cells, path[i])
			continue
		}
		out = append(out, hitLane{axis: axis, cells: []cell{path[i]}})
	}
	return out
}

// confirmHits keeps, of the alternatives of each hit, those a ball we saw
// rolls on: the hit is explained there. Another hit on one of them is no
// such sign, as our mice walk the same lines: of the hits whose lines held
// their lane (one a ball was seen on) and shared one with another hit of
// the round, 35 shared only lines off the lane, 60 only the lane and 126
// both (rounds 18657-18687).
func confirmHits(w *model.World) {
	confirmed := make([]bool, len(hits.lanes))
	for i, l := range hits.lanes {
		cells := l.span(w)
		lo, hi := cells[0][l.axis], cells[len(cells)-1][l.axis]
		for _, b := range w.Balls {
			d, ok := dirs[b.LastSeen.Facing]
			at := cell(b.LastSeen.Position)
			if ok && d[l.axis] != 0 && at[1-l.axis] == l.cells[0][1-l.axis] &&
				at[l.axis] >= lo && at[l.axis] <= hi {
				confirmed[i] = true
			}
		}
	}
	explained := map[int]bool{}
	for i, l := range hits.lanes {
		explained[l.hit] = explained[l.hit] || confirmed[i]
	}
	kept := hits.lanes[:0]
	for i, l := range hits.lanes {
		if confirmed[i] || !explained[l.hit] {
			kept = append(kept, l)
		}
	}
	hits.lanes = kept
}

// span is the lane's cells from its lowest to its highest: the cells the
// ball may have met the mouse on, and beyond them up to a seen wall,
// through unseen cells too but at most laneReach past them.
func (l hitLane) span(w *model.World) []cell {
	d := axes[l.axis]
	first, last := l.cells[0], l.cells[0]
	for _, c := range l.cells {
		if c[l.axis] < first[l.axis] {
			first = c
		}
		if c[l.axis] > last[l.axis] {
			last = c
		}
	}
	end := func(c cell, k int) cell {
		for range laneReach {
			n := add(c, d, k)
			if n[0] < 0 || n[1] < 0 || w.Terrain[n] == model.Wall {
				break
			}
			c = n
		}
		return c
	}
	var cells []cell
	hi := end(last, 1)
	for c := end(first, -1); c[l.axis] <= hi[l.axis]; c = add(c, d, 1) {
		cells = append(cells, c)
	}
	return cells
}
