package planner

import (
	"math"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// D49: fill up, then leave by a deadline. In rounds 18978-19041, 119 of
// 272 evacuees left with room, 458 slots short, 166 of them on 42 that
// left after turn 510. Later squads spawned on turns 500-599 delivered 29
// coins over 7 squads, from 600 on 7 over 13: past the preset's fillFrom a
// respawn no longer pays, and a mouse with room on floor joined to the
// exit forages until its deadline instead of leaving at once (D44).

// roundTurns is how many turns a round lasts. OQ8: assumes a round is 900
// turns; the game state carries no round length.
const roundTurns = 900

// fillPace is the share of its speed a mouse makes on a known way out:
// rounds 18891-18916, 6.8 cells a turn at speed 8 over ways of 300+ steps
// (45 mice).
const fillPace = 0.85

// fillSlack is how much longer than its pace the walk out may take, and
// fillLast the turns spare after it: a mouse foraging leaves once the round
// has at most fillSlack times its walk and fillLast turns left (our
// human's design, 2026-12-18).
const (
	fillSlack = 1.25
	fillLast  = 10
)

// fillSpare is how many turns a mouse's walk out may end before fillFrom
// and it still leaves at once: its leaving may buy a respawn worth having
// (our human's design, 2026-12-18).
const fillSpare = 5

// fillReach is how many steps over floor we know a mouse that fills its
// pockets walks for a coin or a bag: a guess, 9 turns at speed 8, against
// a pick-up rate of 0.085 coins a turn while exploring (rounds
// 18978-19041).
const fillReach = 60

// fill remembers, for one round, the mice that began to leave: as a mouse
// walks 8 cells a turn its deadline comes 1.5 turns nearer, so the test
// would turn it back. A mouse spawned under the same id starts afresh.
var fill struct {
	round string
	out   map[string]bool
}

// fillOrLeave sorts the live mice on floor joined to the exit, by their
// way out (wayOut, nil off that floor), into those that leave now and
// those that fill their pockets first, each by the last turn it fills.
// With fillFrom 0, or under an order, every such mouse leaves (D44).
func fillOrLeave(
	s *game.State,
	live []game.DtoMouse,
	marching bool,
	fillFrom int,
	wayOut func(cell) []cell,
) (leaving map[string]bool, fillers map[string]int, ways map[string][]cell) {
	leaving, fillers = map[string]bool{}, map[string]int{}
	ways = map[string][]cell{}
	if fillFrom <= 0 || marching {
		return leaving, fillers, ways
	}
	if fill.round != s.RoundId {
		fill.round, fill.out = s.RoundId, map[string]bool{}
	}
	out := map[string]bool{}
	for _, mo := range live {
		out[mo.Id] = fill.out[mo.Id] && mo.ImmunityTurns == 0
		way := wayOut(cell(mo.Position))
		if way == nil {
			continue
		}
		ways[mo.Id] = way
		pace := fillPace * float64(speedOf(mo))
		walk := int(math.Ceil(float64(len(way)) / pace))
		last := roundTurns - fillLast -
			int(math.Ceil(fillSlack*float64(len(way))/pace))
		if out[mo.Id] ||
			mo.Pocket.Coins >= coinCapacity+beltBonus*mo.Equipment.Belt ||
			hardy(mo) == 0 || // foraging risks it
			s.TurnNo+walk+fillSpare <= fillFrom || s.TurnNo >= last {
			leaving[mo.Id], out[mo.Id] = true, true
		} else {
			fillers[mo.Id] = last
		}
	}
	fill.out = out
	return leaving, fillers, ways
}

// speedOf is how many steps the mouse makes a turn.
func speedOf(mo game.DtoMouse) int {
	if mo.Speed == 0 {
		return baseSpeed
	}
	return mo.Speed
}
