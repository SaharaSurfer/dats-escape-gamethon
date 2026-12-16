package planner

import (
	"math"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
	"github.com/saharasurfer/dats-escape-gamethon/model/belief"
)

// unit is how many units of price make one step: the hatch risk of a
// cell is worth a fraction of a step to a mouse the hatch does not kill,
// and the searches add up whole units.
const unit = 4

// mark is the set of reasons a cell costs more than a plain step.
type mark uint8

const (
	markTrail   mark = 1 << iota // in g.trail
	markPinched                  // in g.pinched
	markFoe                      // in g.foes
	markNoRest                   // in g.noRest
	markWalked                   // in g.walked, or a mate's step before
	markHitLane                  // in g.hitLanes
)

// price is the price, in units, of standing on a cell with marks m, with
// unseen the price of the cell's guess while it is unseen and hatch the
// price of its hatch risk.
func price(m mark, unseen, hatch int32) int32 {
	p := int32(1)
	if m&markTrail != 0 {
		p += retread
	}
	if m&markPinched != 0 {
		p += never
	}
	if m&markFoe != 0 {
		p += wary
	}
	if m&markHitLane != 0 {
		// Of two ways as short, the one beside the lane of a ball that hit
		// a mouse of ours (hitLanes): a passage is two cells wide.
		p++
	}
	p = p*unit + unseen
	if m&markWalked == 0 {
		p += hatch
	}
	return p
}

// hatchRisk is the chance that a cell of World.SafeCells class class
// hides a hatch that has not fired (postmortem/DECISIONS.md, Hatches and
// safe cells, from research/trap-spacing): none on walked floor, within
// 2 of a fired hatch or teleport, or by a ball lane with an end we saw;
// 0.2% under a coin or cheese; 2.0% at exactly 3 from a known trap; 1.5%
// on other floor. A bag that turned up on a cell seen before without one
// (a mouse died there, D21) hides a hatch 9% of the time: over rounds
// 18782-18832, 5 of 57 first walks onto such a cell set one off, against
// 46 of 2,844 (1.6%, as other floor) onto a bag seen from the first sight
// of its cell, which takes its floor's class.
func hatchRisk(class int) float64 {
	switch class {
	case contracts.ClassWalked, contracts.ClassNearTrap,
		contracts.ClassNearLane:
		return 0
	case contracts.ClassLoot:
		return 0.002
	case contracts.ClassTrapRing:
		return 0.02
	case contracts.ClassSuspectBag:
		return 0.09
	}
	return 0.015
}

// hatchPrice is the price, in units, of the hatch risk of class to a
// mouse a hatch costs hit steps: its expected loss.
func hatchPrice(hit, class int) int32 {
	return int32(math.Round(float64(hit*unit) * hatchRisk(class)))
}

// hatchPrices are hatchPrice of every class.
func hatchPrices(hit int) []int32 {
	out := make([]int32, contracts.ClassTrapRing+1)
	for class := range out {
		out[class] = hatchPrice(hit, class)
	}
	return out
}

// marks are the marks of c in g, read from its board inside the map, for
// a mouse that gets there at step k of this turn's move: a mate that gets
// there at an earlier step sets off any hatch first.
func (g grid) marks(c cell, k int) mark {
	var m mark
	if i := g.board.at(c); i >= 0 {
		m = g.board.marks[i]
	} else {
		m = g.staticMarks(c)
	}
	if g.trail[c] {
		m |= markTrail
	}
	if g.noRest[c] {
		m |= markNoRest
	}
	if at, ok := g.mates[c]; g.walked[c] || ok && at < k {
		m |= markWalked
	}
	return m
}

// staticMarks are the marks of c that a board holds.
func (g grid) staticMarks(c cell) mark {
	var m mark
	if g.pinched[c] {
		m |= markPinched
	}
	if g.foes[c] {
		m |= markFoe
	}
	if g.hitLanes[c] {
		m |= markHitLane
	}
	return m
}

// zone is the SafeCells class of c.
func (g grid) zone(c cell) int {
	if i := g.board.at(c); i >= 0 {
		return int(g.board.zone[i])
	}
	return g.safe[c]
}

// shunned reports that the mouse g plans for never steps on c: a bag that
// turned up where a mouse died, to a mouse the hatch it hides would kill.
func (g grid) shunned(c cell) bool {
	return g.frail && g.zone(c) == contracts.ClassSuspectBag
}

// cost is the price, in units, of standing on c on the way to a goal,
// reached at step k of this turn's move.
func (g grid) cost(c cell, k int) int {
	var unseen int32
	if g.terrain[c] == model.Unknown {
		unseen = g.guess.cost(c)
	}
	m := g.marks(c, k)
	return int(price(m, unseen, hatchPrice(g.hit, g.zone(c))) +
		g.rimPrice(c) + g.lanePrice(m))
}

// lanePrice is the price, in units, of the lane tax on a cell with marks
// m (D28): a way along a short lane is cut every turn, so the leader takes
// a way beside it a few steps longer, and crosses one in a single cell.
// In round 18549-111de0, turns 551-618, the leader's way from [83,603] ran
// down the lane on x 84 beside the free x 83; in round 18831-b2e570,
// turns 232-899, the way from [103,197] ran down [97..103,196] rather
// than the unwalked row 195 two steps longer, and the squad stood.
// Only short lanes (g.noRest) pay: a long one is walked between sweeps.
// D43: a hit lane's cell pays g.hitTax, to a mouse a ball kills.
func (g grid) lanePrice(m mark) int32 {
	var p int32
	if m&markNoRest != 0 {
		p += int32(g.laneTax * unit)
	}
	if m&markHitLane != 0 {
		p += int32(g.hitTax * unit)
	}
	return p
}

// rimPrice is the price, in units, of the rim tax on c (D37).
func (g grid) rimPrice(c cell) int32 {
	if g.rimTax == 0 || within(c, exit[0]-outerRing-g.rimWidth) {
		return 0
	}
	return int32(g.rimTax * unit)
}

// likelyWall reports that c is unseen and probably a wall.
func (g grid) likelyWall(c cell) bool {
	return g.terrain[c] == model.Unknown && g.guess.wall(c)
}

// firstUnseen is the first cell of path whose terrain g does not know,
// nil if it knows them all.
func firstUnseen(g grid, path []cell) *cell {
	for i, c := range path {
		if g.terrain[c] == model.Unknown {
			return &path[i]
		}
	}
	return nil
}

// guess is the predicted map (World.Belief) as prices, over a map of side
// size: for each cell the chance that it is floor, and the price, in
// units, of a step onto it while unseen. A way through unseen cells is
// open with the product of their chances, so pricing each at
// -wallBet*ln p prices a way at -wallBet*ln of the chance it is open:
// a way e times less likely to be open is worth wallBet more steps round.
// The prototype that measured 61.5 turns against 67.3 for the D18 rules
// over 160 cells priced 8 steps (postmortem/README.md, section 4).
//
// cut is the chance of floor below which an unseen cell counts as a
// probable wall (preset knob probableWall): the mouse looks at it before
// stepping in, and takes it for no frontier unless the way leads through
// it (D29).
type guess struct {
	size  int
	cut   float64
	p     []float32
	price []int32
}

// minFloor bounds the chance of floor the price reads, so that the price
// of the least likely cell stays near the 40 steps of the rules it
// replaced at a bet of 8.
const minFloor = 0.01

func (q *guess) at(c cell) int {
	if q == nil {
		return -1
	}
	return index(q.size, c)
}

// floor is the chance that c is floor, 1 without a guess there.
func (q *guess) floor(c cell) float64 {
	if i := q.at(c); i >= 0 {
		return float64(q.p[i])
	}
	return 1
}

// wall reports that c is a probable wall, never without a guess.
func (q *guess) wall(c cell) bool {
	return q != nil && q.floor(c) < q.cut
}

// cost is the price of c while unseen, 0 without a guess there.
func (q *guess) cost(c cell) int32 {
	if i := q.at(c); i >= 0 {
		return q.price[i]
	}
	return 0
}

func (q *guess) set(i int, p, bet float64) {
	q.p[i] = float32(p)
	q.price[i] = int32(math.Round(-unit * bet * math.Log(max(p, minFloor))))
}

// guessed keeps the round's guess from turn to turn: a cell's chance
// changes only when a cell within 2 of it is first seen, so a turn
// re-reads the cells within 2 of those in sight.
var guessed struct {
	round  string
	turn   int
	bet    float64
	belief *belief.Belief
	q      *guess
}

// predicted is the guess of w's predicted map at bet steps a factor e of
// the chance of floor, with probable walls below cut, nil while w has
// none.
func predicted(w *model.World, bet, cut float64) *guess {
	b, s := w.Belief, &w.State
	if b == nil || len(s.Size) != 2 {
		return nil
	}
	k := &guessed
	if k.q != nil && k.round == s.RoundId && k.belief == b && k.bet == bet &&
		k.turn == s.TurnNo {
		k.q.cut = cut
		return k.q
	}
	n := s.Size[0]
	if k.q == nil || k.round != s.RoundId || k.belief != b || k.bet != bet ||
		k.turn+1 != s.TurnNo || k.q.size != n {
		q := &guess{size: n, p: make([]float32, n*n),
			price: make([]int32, n*n)}
		for i := range q.p {
			q.set(i, b.P(i%n, i/n), bet)
		}
		k.q = q
	} else {
		for _, layer := range [2][][]int{s.Cells, s.Walls} {
			for _, at := range layer {
				if len(at) != 2 {
					continue
				}
				for y := at[1] - 2; y <= at[1]+2; y++ {
					for x := at[0] - 2; x <= at[0]+2; x++ {
						if i := index(n, cell{x, y}); i >= 0 {
							k.q.set(i, b.P(x, y), bet)
						}
					}
				}
			}
		}
	}
	// D42: the predicted map does not know the exit's frame.
	exitFrame(k.q, w.Terrain, func(c cell) float64 { return b.P(c[0], c[1]) },
		bet)
	k.round, k.turn, k.bet, k.belief = s.RoundId, s.TurnNo, bet, b
	k.q.cut = cut
	return k.q
}

// board is the turn's terrain and the marks and zones that stay put
// through the turn, as dense arrays over the square [0, 2R] that holds the
// map around its centre (R, R). The grids of a turn copied from one share
// its terrain, pinched, foes, hitLanes and safe, so one board serves them
// all: a grid with other sets of those needs a board of its own.
type board struct {
	size    int
	terrain []model.Terrain
	marks   []mark  // markPinched, markFoe and markHitLane
	zone    []uint8 // the SafeCells class
}

// at is the index of c on b, -1 off it or without a board.
func (b *board) at(c cell) int {
	if b == nil {
		return -1
	}
	return index(b.size, c)
}

func newBoard(g grid) *board {
	n := 2*exit[0] + 1
	b := &board{size: n, terrain: make([]model.Terrain, n*n),
		marks: make([]mark, n*n), zone: make([]uint8, n*n)}
	for c, t := range g.terrain {
		if i := b.at(c); i >= 0 {
			b.terrain[i] = t
		}
	}
	stamp(b, b.marks, g.pinched, markPinched)
	stamp(b, b.marks, g.foes, markFoe)
	stamp(b, b.marks, g.hitLanes, markHitLane)
	for c, class := range g.safe {
		if i := b.at(c); i >= 0 {
			b.zone[i] = uint8(class)
		}
	}
	return b
}

// stamp adds k to the marks of each cell of set on b.
func stamp(b *board, marks []mark, set map[cell]bool, k mark) {
	for c, in := range set {
		if i := b.at(c); i >= 0 && in {
			marks[i] |= k
		}
	}
}

// field is the price, in units, of the way to one goal from each cell of
// the board, taking unseen cells as open at the price of their guess.
type field struct {
	size int
	dist []int32 // -1 where the goal is out of reach
}

func (f field) at(c cell) int { return index(f.size, c) }

// index is the index of c in a square of side n stored row by row, -1
// off it.
func index(n int, c cell) int {
	if c[0] < 0 || c[1] < 0 || c[0] >= n || c[1] >= n {
		return -1
	}
	return c[1]*n + c[0]
}

// built keeps the last fields searched with the prices they were searched
// over: a field whose goal and prices have not changed since, as while
// the squad stands and sees nothing new, is not searched again.
var built []builtField

type builtField struct {
	goal         cell
	reach        int
	prices, dist []int32
}

const keptFields = 4

// newField prices the way to every cell within reach of goal, searching
// out from that zone over the board, with a bucket queue: every price is
// a small whole number. A mate's steps this turn count as unwalked: the
// field does not know at which step the mouse gets there.
func newField(g grid, goal cell, reach int) field {
	b := g.board
	if b == nil {
		b = newBoard(g)
	}
	n := b.size
	marks := slices.Clone(b.marks)
	stamp(b, marks, g.trail, markTrail)
	stamp(b, marks, g.noRest, markNoRest)
	stamp(b, marks, g.walked, markWalked)
	prices := make([]int32, n*n) // 0 where a cell is blocked
	hatch := hatchPrices(g.hit)
	top := int32(1)
	for y := range n {
		for x := range n {
			i := y*n + x
			if b.terrain[i] == model.Wall || g.fenced(cell{x, y}) {
				continue
			}
			m := marks[i]
			if (roomLine(x) || roomLine(y)) && m&^(markFoe|markWalked) == 0 {
				// The price table this replaced gave a cell on a room line
				// in no other set the plain price, foe or not.
				m &^= markFoe
			}
			var unseen int32
			if b.terrain[i] == model.Unknown {
				unseen = g.guess.cost(cell{x, y})
			}
			if g.frail && b.zone[i] == contracts.ClassSuspectBag {
				continue
			}
			prices[i] = price(m, unseen, hatch[b.zone[i]]) +
				g.rimPrice(cell{x, y}) + g.lanePrice(m)
			top = max(top, prices[i])
		}
	}
	for c := range g.hazard {
		if i := b.at(c); i >= 0 {
			prices[i] = 0
		}
	}
	for _, f := range built {
		if f.goal == goal && f.reach == reach && slices.Equal(f.prices, prices) {
			return field{size: n, dist: f.dist}
		}
	}
	f := field{size: n, dist: make([]int32, n*n)}
	for i := range f.dist {
		f.dist[i] = -1
	}
	// Dial's bucket queue: a step costs at most top, so the cells queued
	// at any time lie within top of each other, and a ring of more than top
	// buckets holds them; a power of two indexes it by a mask.
	wrap := int32(1)
	for wrap <= top {
		wrap *= 2
	}
	buckets := make([][]int32, wrap)
	queued := 0
	for dy := -reach; dy <= reach; dy++ {
		for dx := -reach; dx <= reach; dx++ {
			if i := f.at(cell{goal[0] + dx, goal[1] + dy}); i >= 0 && prices[i] > 0 {
				f.dist[i] = 0
				buckets[0] = append(buckets[0], int32(i))
				queued++
			}
		}
	}
	for d := int32(0); queued > 0; d++ {
		k := d & (wrap - 1)
		for _, i := range buckets[k] {
			queued--
			if f.dist[i] != d {
				continue // reached more cheaply since
			}
			x, y := int(i)%n, int(i)/n
			relax := func(j int32) {
				if p := prices[j]; p > 0 && (f.dist[j] < 0 || f.dist[j] > d+p) {
					f.dist[j] = d + p
					q := (d + p) & (wrap - 1)
					buckets[q] = append(buckets[q], j)
					queued++
				}
			}
			if x+1 < n {
				relax(i + 1)
			}
			if x > 0 {
				relax(i - 1)
			}
			if y+1 < n {
				relax(i + int32(n))
			}
			if y > 0 {
				relax(i - int32(n))
			}
		}
		buckets[k] = buckets[k][:0]
	}
	built = append(built, builtField{goal, reach, prices, f.dist})
	if len(built) > keptFields {
		built = built[1:]
	}
	return f
}

// descend is the path downhill from `from` toward the goal, up to steps
// long, or nil when the goal is out of reach. Of equally short steps it
// takes seen floor: an unseen side cell is often a wall, and a mouse
// stopped by it stops the mice behind it too. It never steps on a hazard
// of g, even one the field ignores.
func (f field) descend(g grid, from cell, steps int) []cell {
	i := f.at(from)
	if i < 0 {
		return nil
	}
	d := f.dist[i]
	if d < 0 {
		d = math.MaxInt32 // on a hazard: any reachable neighbour is downhill
	}
	var path []cell
	for c := from; len(path) < steps && d > 0; {
		next, nd := c, d
		for _, n := range neighbours(c) {
			j := f.at(n)
			if j < 0 || f.dist[j] < 0 || f.dist[j] >= d || g.hazard[n] {
				continue // D14: a sweep the field ignores still bans the step
			}
			if f.dist[j] < nd || next != c && f.dist[j] == nd &&
				g.terrain[n] == model.Floor && g.terrain[next] != model.Floor {
				next, nd = n, f.dist[j]
			}
		}
		if next == c {
			break
		}
		path = append(path, next)
		c, d = next, nd
	}
	return path
}
