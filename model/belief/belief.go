package belief

import (
	"math"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

// Levels is how finely the viewer's stream quantises p: level q stands
// for p = q/Levels.
const Levels = 15

// Belief is the predicted map of one round, kept up to date turn by turn.
// Unknown cells within 2 of a known one keep their p; farther cells are
// scored when asked, from their phase, band and the votes alone.
type Belief struct {
	t     *Tables
	g     geom
	votes []uint8
	k     []uint8
	p     []float32
	near  []uint16 // known cells within 2 (Chebyshev)
	// Cells re-scored since the last Delta, and the level each cell last
	// went out at (-1 never).
	dirty  []int32
	queued []bool
	sent   []int8
	full   bool // the full band went out
	gen    []uint32
	turn   uint32
}

// New starts the belief of a map of size side, scored with t.
func New(size int, t *Tables) *Belief {
	n := size * size
	b := &Belief{t: t, g: newGeom(size), votes: t.Votes[size],
		k: make([]uint8, n), p: make([]float32, n), near: make([]uint16, n),
		queued: make([]bool, n), sent: make([]int8, n), gen: make([]uint32, n)}
	if b.votes == nil {
		b.votes = make([]uint8, n)
	}
	for i := range b.sent {
		b.sent[i] = -1
	}
	return b
}

// Observe writes the floor and wall cells seen this turn and re-scores
// the unknown cells within 2 of each one new.
func (b *Belief) Observe(floors, walls [][]int) {
	S := b.g.size
	b.turn++
	var fresh []int
	for _, layer := range []struct {
		lab uint8
		pts [][]int
	}{{floor, floors}, {wall, walls}} {
		for _, p := range layer.pts {
			if len(p) != 2 || p[0] < 0 || p[1] < 0 || p[0] >= S || p[1] >= S {
				continue
			}
			i := p[1]*S + p[0]
			if b.k[i] == layer.lab {
				continue
			}
			if b.k[i] == unknown {
				b.around(i, func(j int) { b.near[j]++ })
			}
			b.k[i] = layer.lab
			fresh = append(fresh, i)
		}
	}
	for _, i := range fresh {
		b.around(i, func(j int) {
			if b.k[j] != unknown || b.gen[j] == b.turn {
				return
			}
			b.gen[j] = b.turn
			b.p[j] = float32(b.score(j))
			if !b.queued[j] {
				b.queued[j] = true
				b.dirty = append(b.dirty, int32(j))
			}
		})
	}
}

func (b *Belief) around(i int, fn func(j int)) {
	S := b.g.size
	x, y := i%S, i/S
	for ny := max(y-2, 0); ny <= min(y+2, S-1); ny++ {
		for nx := max(x-2, 0); nx <= min(x+2, S-1); nx++ {
			fn(ny*S + nx)
		}
	}
}

func (b *Belief) score(i int) float64 {
	S := b.g.size
	return b.t.P(keys(b.k, b.g, i%S, i/S, b.votes[i]))
}

// P is the probability that cell (x,y) is floor: 1 or 0 once seen.
func (b *Belief) P(x, y int) float64 {
	S := b.g.size
	if x < 0 || y < 0 || x >= S || y >= S {
		return 0
	}
	i := y*S + x
	switch {
	case b.k[i] == floor:
		return 1
	case b.k[i] == wall:
		return 0
	case b.near[i] > 0:
		return float64(b.p[i])
	}
	return b.score(i)
}

// Delta is the viewer's stream since the last call: the unknown cells
// within 2 of a known one whose level changed, all of them the first
// time. A nil Belief has none.
func (b *Belief) Delta() *contracts.Belief {
	if b == nil {
		return nil
	}
	out := &contracts.Belief{Q: Levels, D: []int{}, Full: !b.full}
	S := b.g.size
	emit := func(i int) {
		if b.k[i] != unknown || b.near[i] == 0 {
			return
		}
		q := int8(math.Round(float64(b.p[i]) * Levels))
		if q != b.sent[i] || out.Full {
			b.sent[i] = q
			out.D = append(out.D, i%S, i/S, int(q))
		}
	}
	if out.Full {
		for i := range b.k {
			emit(i)
		}
	} else {
		for _, i := range b.dirty {
			emit(int(i))
		}
	}
	for _, i := range b.dirty {
		b.queued[i] = false
	}
	b.dirty = b.dirty[:0]
	b.full = true
	return out
}
