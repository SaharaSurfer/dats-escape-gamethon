package bl

// Lane is a wall segment (whole-round walls) holding ball sightings, with
// turnaround ends learned from reflections between consecutive frames.
type Lane struct {
	Line         Line
	SegLo, SegHi int
	Sights       []Sight
	// Ends[0] = lo end, Ends[1] = hi end; -1 unknown. EndTurn = turn of the
	// later frame of the first reflection that showed it.
	Ends    [2]int
	EndTurn [2]int
	Multi   bool // two balls seen at once in this segment
}

func (l *Lane) Contains(c Cell) bool {
	a := l.Line.Axis
	return c[1-a] == l.Line.Fixed && c[a] >= l.SegLo && c[a] <= l.SegHi
}

// Lanes builds all lanes of a round.
func (ix *Index) Lanes() []*Lane {
	type key struct {
		l  Line
		lo int
	}
	m := map[key]*Lane{}
	var out []*Lane
	for _, fr := range ix.R.Frames {
		cnt := map[*Lane]int{}
		for _, s := range ix.SightsTurn[fr.TurnNo] {
			lo, hi, _, _ := ix.Segment(s.Pos, s.Axis, -1, 2000)
			k := key{LineOf(s.Pos, s.Axis), lo}
			l := m[k]
			if l == nil {
				l = &Lane{Line: k.l, SegLo: lo, SegHi: hi, Ends: [2]int{-1, -1}}
				m[k] = l
				out = append(out, l)
			}
			l.Sights = append(l.Sights, s)
			cnt[l]++
			if cnt[l] > 1 {
				l.Multi = true
			}
		}
	}
	for _, l := range out {
		a := l.Line.Axis
		for i := 0; i+1 < len(l.Sights); i++ {
			s, q := l.Sights[i], l.Sights[i+1]
			if q.Turn != s.Turn+1 || q.Sign == s.Sign {
				continue
			}
			d := s.Sign * (q.Pos[a] - s.Pos[a])
			if d < -6 || d > 4 || (d+6)%2 != 0 {
				continue
			}
			e := s.Pos[a] + s.Sign*(d+6)/2
			side := 0
			if s.Sign > 0 {
				side = 1
			}
			if l.Ends[side] < 0 {
				l.Ends[side], l.EndTurn[side] = e, q.Turn
			}
		}
	}
	return out
}

// PosAt returns the ball's coordinate and sign at turn t propagated from
// sighting s within [lo,hi] (works backwards too).
func PosAt(s Sight, lo, hi, t int) (int, int) {
	if t >= s.Turn {
		p, g, _ := Step(s.Pos[s.Axis], s.Sign, lo, hi, Speed*(t-s.Turn))
		return p, g
	}
	p, g, _ := Step(s.Pos[s.Axis], -s.Sign, lo, hi, Speed*(s.Turn-t))
	return p, -g
}

// Sweep returns the coordinates the ball occupies during turn t -> t+1,
// including its start position.
func Sweep(p, g, lo, hi int) []int {
	_, _, seen := Step(p, g, lo, hi, Speed)
	return append([]int{p}, seen...)
}

// Oracle returns lane ends for prediction: reflection-observed ends, else the
// whole-round wall-bounded segment end; ok only if every sighting of the
// lane agrees with deterministic motion from the first one.
func (l *Lane) Oracle() (lo, hi int, ok bool) {
	lo, hi = l.Ends[0], l.Ends[1]
	if lo < 0 {
		lo = l.SegLo
	}
	if hi < 0 {
		hi = l.SegHi
	}
	if l.Multi || hi-lo < 1 || hi-lo > 80 {
		return lo, hi, false
	}
	if l.SegLo == 0 && l.Ends[0] < 0 || l.SegHi >= 800 && l.Ends[1] < 0 {
		return lo, hi, false // open to the map edge: no wall evidence
	}
	s0 := l.Sights[0]
	for _, s := range l.Sights[1:] {
		p, g := PosAt(s0, lo, hi, s.Turn)
		if p != s.Pos[s.Axis] || g != s.Sign {
			return lo, hi, false
		}
	}
	return lo, hi, true
}

// Observed reports which ends were seen in a reflection.
func (l *Lane) Observed() int {
	n := 0
	for _, e := range l.Ends {
		if e >= 0 {
			n++
		}
	}
	return n
}
