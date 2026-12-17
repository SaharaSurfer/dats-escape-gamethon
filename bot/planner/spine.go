package planner

import (
	"fmt"
	"math"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// D46: inside ring 2 the leader looks for the spine. From each open mouth
// of the exit's frame one sealed corridor, a spine, winds out to ring 2
// and opens onto it; all the other floor inside the ring lies in sealed
// pockets, each joined to the ring's corridor and to nothing else. A
// pocket reaches up to the exit's frame and is walled off from it, so every
// turn in one is lost. Two things tell a spine from a pocket: where it
// opens onto the ring (near an axis) and how it branches (a spine's rooms
// are 15% junctions, a pocket's 45-50%).
//
// The frontiers inside ring 2 are priced by the chance that their unseen
// side lies on a spine: spineBet steps for each factor e against it. The
// floor we know inside the ring falls into components, 4-joined; each
// starts at a prior by where it opens onto the ring and gains evidence
// room by room.
const (
	// spineIn is the prior log-odds of a component that opens onto the
	// ring within bandLat cells of an axis: 4 spines among 18 openings in
	// that band on the merged map of rounds 18648-18768.
	spineIn = -1.3
	// bandLat is the band's half width, in cells off the nearer axis: 17 of
	// 19 spine openings known lay within 36.
	bandLat = 40
	// latPerOdds is how many cells farther off the band take a unit of
	// log-odds off the prior, down to spineFloor: 2 spines among about 19
	// maps × 44 openings outside the band.
	latPerOdds = 15
	spineFloor = -6
	// ringLat is the price, in steps, of each cell off the band of an
	// unseen cell of ring 2's corridor: enough to turn the squad toward the
	// nearer band, and little enough that a squad whose band holds no spine
	// (a mouth is closed 1 time in 10) walks the ring on to the next axis
	// instead of trying the pockets between. At 1.2 the simulator's squad
	// on seed 1, come to the ring at the closed south mouth, tried pockets
	// from turn 300 to 900 and got 100 cells along the ring.
	ringLat = 0.2
	// corridorRoom and junctionRoom are the log-odds a settled room adds:
	// ln(0.85/0.55) for one with at most 2 open sides, ln(0.15/0.45) for
	// one with 3 or 4.
	corridorRoom = 0.435
	junctionRoom = -1.10
	// spineWay is the way from ring 2 to the exit along a spine, in steps:
	// 275-330 on the 14 fresh maps with one seen.
	spineWay = 290
)

// spines is the turn's spine test: the components of the floor we know
// inside ring 2, found lazily, each once.
type spines struct {
	bet   float64
	board *board
	label []int32 // by board cell: 1 + its component's index, 0 not found
	comps []spineComp
	// priced holds the last price given to each unseen cell, for the note.
	priced map[cell]int
}

// spineComp is one component of the floor we know inside ring 2.
type spineComp struct {
	rooms, junctions, corridors int
	odds                        float64
	// certain is a component that holds an exit cell: a spine for sure.
	certain bool
	price   int // in steps
}

// newSpines is the spine test over g's known terrain, nil with bet 0.
func newSpines(g grid, bet float64) *spines {
	if bet <= 0 {
		return nil
	}
	b := g.board
	if b == nil {
		b = newBoard(g)
	}
	return &spines{bet: bet, board: b,
		label: make([]int32, len(b.terrain))}
}

// lat is how many cells c lies off the nearer axis through the exit.
func lat(c cell) int {
	return min(abs(c[0]-exit[0]), abs(c[1]-exit[1]))
}

// spinePrior is the prior log-odds of a component whose farthest cell
// from the exit lies lat cells off the nearer axis.
func spinePrior(lat int) float64 {
	return max(spineFloor, spineIn-float64(max(0, lat-bandLat))/latPerOdds)
}

// priceOf is the price, in steps, of log-odds odds that a frontier lies
// on a spine: bet ln(1 + e^-odds).
func (s *spines) priceOf(odds float64) int {
	return int(math.Round(s.bet * math.Log1p(math.Exp(-odds))))
}

// floor reports that c is known floor inside ring 2.
func (s *spines) floor(c cell) (int, bool) {
	i := s.board.at(c)
	return i, i >= 0 && s.board.terrain[i] == model.Floor &&
		radius(c) < ring2Inner()
}

// at is the component of c, false where c is no known floor inside ring 2.
func (s *spines) at(c cell) (spineComp, bool) {
	i, ok := s.floor(c)
	if !ok {
		return spineComp{}, false
	}
	if s.label[i] == 0 {
		s.find(c, i)
	}
	return s.comps[s.label[i]-1], true
}

// find floods the component of c and weighs it.
func (s *spines) find(c cell, i int) {
	id := int32(len(s.comps) + 1)
	s.label[i] = id
	queue := []cell{c}
	far, farR := c, radius(c)
	var k spineComp
	for q := 0; q < len(queue); q++ {
		c := queue[q]
		if r := radius(c); r > farR {
			far, farR = c, r
		}
		if abs(c[0]-exit[0]) <= game.ExitRadius &&
			abs(c[1]-exit[1]) <= game.ExitRadius {
			k.certain = true
		}
		for _, n := range neighbours(c) {
			if j, ok := s.floor(n); ok && s.label[j] == 0 {
				s.label[j] = id
				queue = append(queue, n)
			}
		}
	}
	evidence := 0.0
	for _, c := range queue {
		if c[0]%4 != 3 || c[1]%4 != 3 || !s.room(c, id) {
			continue
		}
		k.rooms++
		openSides, closedSides := 0, 0
		for _, d := range dirs {
			switch s.side(c, d) {
			case model.Floor:
				openSides++
			case model.Wall:
				closedSides++
			}
		}
		switch {
		case openSides >= 3:
			k.junctions++
			evidence += junctionRoom
		case closedSides >= 2:
			k.corridors++
			evidence += corridorRoom
		}
	}
	k.odds = spinePrior(lat(far)) + evidence
	if !k.certain {
		k.price = s.priceOf(k.odds)
	}
	s.comps = append(s.comps, k)
}

// room reports that the lattice room whose north-west cell is c lies
// wholly in the component id.
func (s *spines) room(c cell, id int32) bool {
	for _, d := range []cell{{1, 0}, {0, 1}, {1, 1}} {
		j, ok := s.floor(cell{c[0] + d[0], c[1] + d[1]})
		if !ok || s.label[j] != id {
			return false
		}
	}
	return true
}

// side is what we know of the passage from the room whose north-west cell
// is c toward d: Floor when both its cells on one of its two lanes are
// floor, Wall when on both lanes one is a wall, else Unknown.
func (s *spines) side(c cell, d cell) model.Terrain {
	step := 1 // the passage's first cell, counted from c
	if d[0] > 0 || d[1] > 0 {
		step = 2
	}
	across := cell{abs(d[1]), abs(d[0])}
	closed := 0
	for lane := range 2 {
		walled, open := false, true
		for k := step; k <= step+1; k++ {
			p := cell{c[0] + d[0]*k + across[0]*lane,
				c[1] + d[1]*k + across[1]*lane}
			t := model.Unknown
			if i := s.board.at(p); i >= 0 {
				t = s.board.terrain[i]
			}
			walled = walled || t == model.Wall
			open = open && t == model.Floor
		}
		if open {
			return model.Floor
		}
		if walled {
			closed++
		}
	}
	if closed == 2 {
		return model.Wall
	}
	return model.Unknown
}

// unseen is the price, in steps, of the unseen cell n as the way on from
// a frontier: 0 outside ring 2; on its corridor a fresh opening in a band,
// and ringLat a cell more off it; inside, the least price of the
// components of its known floor neighbours the mouse reaches, or with
// none (just inside a fresh opening) the prior where it lies. Floor seen
// from afar along a line of sight lies in specks a cell wide, each a
// component of its own at the prior: in round 18790-a79eaa, turn 264,
// one beside the unseen cell [427,565] priced the leader's pocket's
// frontier there at 46 steps where the pocket's own price was 720.
// reached nil counts every neighbour. The price is kept for the note.
func (s *spines) unseen(n cell, reached func(cell) bool) int {
	price := s.priceOf(spinePrior(lat(n)))
	switch r := radius(n); {
	case r >= ring2Edge():
		price = 0
	case r >= ring2Inner():
		price = int(math.Round(float64(s.priceOf(spineIn)) +
			ringLat*float64(max(0, lat(n)-bandLat))))
	default:
		best := -1
		for _, m := range neighbours(n) {
			if reached != nil && !reached(m) {
				continue
			}
			if k, ok := s.at(m); ok && (best < 0 || k.price < best) {
				best = k.price
			}
		}
		if best >= 0 {
			price = best
		}
	}
	if s.priced == nil {
		s.priced = map[cell]int{}
	}
	s.priced[n] = price
	return price
}

// wayOn is the price, in units, of the way on to the exit through the
// unseen cell n, where the field prices it h: the price of n more, and
// with the chance that n lies on no spine the way counts as spineWay
// steps at least. The field takes unseen cells as open, so deep in a
// pocket it reads a few steps to the exit, which a pocket never gives: in
// the simulator's seed 5 the leader worked a pocket of 164 rooms from turn
// 320 to 620, 10 cells from the exit, at a price of 900 steps, because
// the ring's unseen corridor, a spineWay from the exit, cost more.
func (s *spines) wayOn(h int, n cell, reached func(cell) bool) int {
	price := float64(s.unseen(n, reached))
	off := 1 - math.Exp(-price/s.bet) // the chance n lies on no spine
	return h + int(math.Round(price*unit+
		off*float64(max(0, spineWay*unit-h))))
}

// note is the rule's line for the planner's note: where the leader at
// stands, and the unseen cell aim it heads for (-1,-1 for none).
func (s *spines) note(at, aim cell) string {
	where := "on ring 2"
	if k, ok := s.at(at); ok {
		where = fmt.Sprintf("component %d rooms, %d junctions, odds %.1f, "+
			"price %d", k.rooms, k.junctions, k.odds, k.price)
		if k.certain {
			where = fmt.Sprintf("component %d rooms joins the exit", k.rooms)
		}
	}
	line := fmt.Sprintf("spine: %s %s", str(at), where)
	if aim != (cell{-1, -1}) {
		price, ok := s.priced[aim]
		if !ok {
			price = s.unseen(aim, nil)
		}
		line += fmt.Sprintf("; heads for %s price %d", str(aim), price)
	}
	return line + "\n"
}
