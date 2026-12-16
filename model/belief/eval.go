package belief

import (
	"encoding/json"
	"math"
	"slices"
	"time"
)

// Folds is how many groups of maps Evaluate holds out in turn.
const Folds = 8

// Score is accuracy at threshold 0.5 and mean log-loss over n cells, and
// per 0.1 bin of p the cells, their summed p and the floor among them.
type Score struct {
	N, OK, LogLoss float64
	bins           [10]struct{ n, p, f float64 }
}

func (s *Score) add(p float64, isFloor bool) {
	b := &s.bins[min(int(p*10), 9)]
	b.n++
	b.p += p
	p = min(max(p, 1e-3), 1-1e-3)
	s.N++
	if (p >= 0.5) == isFloor {
		s.OK++
	}
	if isFloor {
		b.f++
		s.LogLoss -= math.Log(p)
	} else {
		s.LogLoss -= math.Log(1 - p)
	}
}

// Calibration is the largest gap, observed floor share less mean p, over
// the bins of at least 200 cells.
func (s *Score) Calibration() float64 {
	gap := 0.0
	for _, b := range s.bins {
		if d := (b.f - b.p) / b.n; b.n >= 200 && math.Abs(d) > math.Abs(gap) {
			gap = d
		}
	}
	return gap
}

// Report is what Evaluate measured.
type Report struct {
	Maps int
	// Near, Deep, Frontier, Interior, Ring and Inside score the held-out
	// cells: near a known cell; of those, not and beside known floor; and
	// of those beside, in the interior, on the rings and inside ring 2.
	Near, Deep, Frontier, Interior, Ring, Inside Score
	// Cost is each turn's Observe; Sent and Bytes are each turn's Delta
	// after the first, in cells and JSON bytes; Full is the first's bytes.
	Cost        []time.Duration
	Sent, Bytes []int
	Full        []int
}

// Evaluate holds out maps by fold: each fold is scored by tables trained
// on the other maps' rounds, on cells unknown at every Step-th turn and
// seen later, and then replayed turn by turn through a Belief.
func Evaluate(rounds []*Round) *Report {
	maps := Maps(rounds)
	votes := NewVotes(maps)
	var tables [Folds]*Tables
	for f := range tables {
		tables[f] = NewTables()
	}
	for mi, m := range maps {
		v := votes.Of(m.Size, m.Lab)
		for _, r := range m.Rounds {
			Replay(r, v, func(_ *Snapshot, c Target) {
				for f, t := range tables {
					if f != mi%Folds {
						t.Add(c.Keys, c.Floor)
					}
				}
			})
		}
	}
	rep := &Report{Maps: len(maps)}
	for mi, m := range maps {
		t := tables[mi%Folds]
		t.Finish()
		v := votes.Of(m.Size, m.Lab)
		for _, r := range m.Rounds {
			Replay(r, v, func(s *Snapshot, c Target) {
				if !c.Near {
					return
				}
				p := t.P(c.Keys)
				rep.Near.add(p, c.Floor)
				if !c.Frontier {
					rep.Deep.add(p, c.Floor)
					return
				}
				rep.Frontier.add(p, c.Floor)
				if s.Interior(c) {
					rep.Interior.add(p, c.Floor)
				}
				if s.Ring(c) {
					rep.Ring.add(p, c.Floor)
				}
				if s.Inside(c) {
					rep.Inside.add(p, c.Floor)
				}
			})
			rep.online(r, t, v)
		}
	}
	for _, v := range [][]int{rep.Sent, rep.Bytes, rep.Full} {
		slices.Sort(v)
	}
	slices.Sort(rep.Cost)
	return rep
}

// online replays r through a Belief whose votes leave this map out, as
// in play.
func (rep *Report) online(r *Round, t *Tables, votes []uint8) {
	held := *t
	held.Votes = map[int][]uint8{r.Size: votes}
	b := New(r.Size, &held)
	seen := r.Seen
	for turn := 0; len(seen) > 0; turn++ {
		var fl, wl [][]int
		for ; len(seen) > 0 && int(seen[0].Turn) <= turn; seen = seen[1:] {
			c := []int{int(seen[0].I) % r.Size, int(seen[0].I) / r.Size}
			if seen[0].Lab == floor {
				fl = append(fl, c)
			} else {
				wl = append(wl, c)
			}
		}
		if fl == nil && wl == nil {
			continue
		}
		start := time.Now()
		b.Observe(fl, wl)
		rep.Cost = append(rep.Cost, time.Since(start))
		d := b.Delta()
		js, _ := json.Marshal(d)
		if d.Full {
			rep.Full = append(rep.Full, len(js))
			continue
		}
		rep.Sent = append(rep.Sent, len(d.D)/3)
		rep.Bytes = append(rep.Bytes, len(js))
	}
}
