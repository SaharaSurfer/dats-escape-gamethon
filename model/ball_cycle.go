package model

import (
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// The unfolded motion on a reflecting lane repeats after 2*(hi-lo) steps.
type ballCycle struct{ lo, hi int }

type ballSighting struct{ pos, sign, turn int }

func (c ballCycle) at(s ballSighting, turn int) (pos, sign int) {
	return c.after(s, ballSpeed*(turn-s.turn))
}

func (c ballCycle) after(s ballSighting, steps int) (pos, sign int) {
	width := c.hi - c.lo
	period := 2 * width
	phase := (s.sign*(s.pos-c.lo) + steps) % period
	if phase <= 0 {
		phase += period
	}
	if phase <= width {
		return c.lo + phase, 1
	}
	return c.lo + period - phase, -1
}

// Different endpoints can fit the same observations. Keep only the cells
// swept this turn by a surviving cycle. Keep one complete path at the end
// so its last two cells still describe a possible outgoing heading.
func (t BallTrack) cycleDanger(turn int) []Cell {
	s := sighting(t.LastSeen, t.SeenTurn)
	axis := laneAxis(t.LastSeen.Facing)
	point := Cell(t.LastSeen.Position)
	start := ballSpeed * (turn - s.turn)
	path := make([]Cell, 0, ballSpeed+1)
	var extra []Cell
	for i, cycle := range t.cycle.options {
		for step := start; step <= start+ballSpeed; step++ {
			point[axis], _ = cycle.after(s, step)
			if i == 0 {
				path = append(path, point)
			} else if !slices.Contains(path, point) && !slices.Contains(extra, point) {
				extra = append(extra, point)
			}
		}
	}
	return append(extra, path...)
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

type cycleEvidence struct {
	first    [2]ballSighting // first observation in each direction
	multiple int             // a multiple of the period in single steps
	span     ballCycle       // extent of actual sightings and their last steps
	options  []ballCycle     // immutable, nil before the period is bounded
}

func sighting(ball game.DtoVisibleTrap, turn int) ballSighting {
	return ballSighting{ball.Position[laneAxis(ball.Facing)],
		forward(ball.Facing), turn}
}

func (e *cycleEvidence) observe(s ballSighting, span ballLane) {
	if e.first == [2]ballSighting{} {
		e.span = ballCycle{span.lo, span.hi}
	}
	e.span.lo = min(e.span.lo, span.lo)
	e.span.hi = max(e.span.hi, span.hi)
	dir := (s.sign + 1) / 2
	first := e.first[dir]
	if first.sign == 0 {
		e.first[dir] = s
		return
	}
	// With the same facing, the distance beyond the signed displacement
	// consists entirely of full periods, even if sightings were missed.
	extra := ballSpeed*(s.turn-first.turn) - s.sign*(s.pos-first.pos)
	if extra > 0 {
		e.multiple = gcd(e.multiple, extra)
	}
}

// Only widths dividing the observed excess travel can fit. Visible floor
// may continue past either end (OQ5). Only actual walls limit motion.
func (w *World) cycleOptions(e cycleEvidence,
	b game.DtoVisibleTrap) []ballCycle {
	if e.multiple == 0 {
		return nil
	}
	axis := laneAxis(b.Facing)
	point := Cell(b.Position)
	maxWidth := e.multiple / 2
	if size := w.State.Size; len(size) == 2 {
		maxWidth = min(maxWidth, size[axis]-1)
	}
	origin := point[axis]
	lo, hi := origin, origin
	for lo > e.span.hi-maxWidth {
		point[axis] = lo - 1
		if w.ballTerrain(point, axis) == Wall {
			break
		}
		lo--
	}
	for hi < e.span.lo+maxWidth {
		point[axis] = hi + 1
		if w.ballTerrain(point, axis) == Wall {
			break
		}
		hi++
	}
	options := []ballCycle{}
	for d := max(1, e.span.hi-e.span.lo); d <= min(maxWidth, hi-lo); d++ {
		if e.multiple%(2*d) != 0 {
			continue
		}
		for left := max(lo, e.span.hi-d); left <= min(e.span.lo, hi-d); left++ {
			c := ballCycle{left, left + d}
			a, z := e.first[0], e.first[1]
			if a.sign != 0 && z.sign != 0 {
				pos, sign := c.at(a, z.turn)
				if pos != z.pos || sign != z.sign {
					continue
				}
			}
			options = append(options, c)
		}
	}
	return options
}

// Keep evidence private to a track. World snapshots share existing slices.
func (w *World) filterCycles(t BallTrack, now *game.DtoVisibleTrap,
	visible map[Cell]bool, walls []Cell) []ballCycle {
	s := sighting(t.LastSeen, t.SeenTurn)
	axis := laneAxis(t.LastSeen.Facing)
	p := Cell(t.LastSeen.Position)
	rejected := func(c ballCycle) bool {
		pos, sign := c.at(s, w.State.TurnNo)
		p[axis] = pos
		if now == nil && visible[p] || now != nil &&
			(pos != now.Position[axis] || sign != forward(now.Facing)) {
			return true
		}
		for _, wall := range walls {
			if wall[1-axis] == p[1-axis] &&
				wall[axis] >= c.lo && wall[axis] <= c.hi {
				return true
			}
		}
		return false
	}
	options := t.cycle.options
	if !slices.ContainsFunc(options, rejected) {
		return options
	}
	return slices.DeleteFunc(slices.Clone(options), rejected)
}

func (t *BallTrack) setCycle(e cycleEvidence) {
	t.cycle = e
	if len(e.options) == 1 {
		c := e.options[0]
		t.lane = &ballLane{lo: c.lo, hi: c.hi, closedLo: true, closedHi: true}
		t.disputed = false
	}
}

func (w *World) matchCycles(t *BallTrack, old BallTrack, walls []Cell) {
	e := old.cycle
	if e.options == nil {
		if e.first == [2]ballSighting{} {
			e.observe(sighting(old.LastSeen, old.SeenTurn), w.sightLane(old.LastSeen))
		}
		e.observe(sighting(t.Current, t.SeenTurn), w.sightLane(t.Current))
		e.options = w.cycleOptions(e, t.Current)
	} else {
		e.options = w.filterCycles(old, &t.Current, nil, walls)
	}
	if e.options != nil && len(e.options) == 0 {
		l := w.sightLane(t.Current)
		t.lane, t.disputed = &l, true
		return
	}
	t.setCycle(e)
}
