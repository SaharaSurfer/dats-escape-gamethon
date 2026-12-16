package planner

import (
	"math"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// D42: a squad that has come near the exit finishes the job. The time
// from ring 2 to the exit was 300-390 turns at the median over rounds
// 18808-18832, and the last 30 cells the slowest of all: 0.085 cells of
// radial progress a turn. Squads came within 4-13 cells of the exit and
// walked back out: in round 18812-7a447e, turns 336-420, the leader stood
// at radius 5 and the frontiers it chose lay farther out each time, to
// radius 104; in 18819-821e6e, turns 284-300, one at radius 13 took loot
// and then a frontier 70 steps off.

// closest remembers, for one round, the least radius each mouse of ours
// has stood at.
var closest struct {
	round string
	r     map[string]float64
}

// exitFence is the radius the leader's frontiers keep within (D42): its
// squad's least radius so far plus slack, once a live mouse of the squad
// has stood within near of the exit. 0 for none.
func exitFence(
	s *game.State, live []game.DtoMouse, near, slack float64,
) float64 {
	if closest.round != s.RoundId {
		closest.round, closest.r = s.RoundId, map[string]float64{}
	}
	best := math.Inf(1)
	for _, mo := range live {
		r := radius(cell(mo.Position))
		if old, ok := closest.r[mo.Id]; ok {
			r = min(r, old)
		}
		closest.r[mo.Id] = r
		best = min(best, r)
	}
	if near <= 0 || best > near {
		return 0
	}
	return best + slack
}

// fenceOut is the next fence when no frontier lies within limit: slack
// farther out, and none once that reaches ring 2, which fences the squad
// in anyway.
func fenceOut(limit, slack float64) float64 {
	if limit += slack; slack <= 0 || limit >= ring2Edge() {
		return 0
	}
	return limit
}

// inside reports that c lies within the fence limit, 0 for none.
func inside(c cell, limit float64) bool {
	return limit <= 0 || radius(c) <= limit
}

// The exit's frame, measured on the terrain known at the end of rounds
// 18782-18834 (53 distinct maps, 40 with a mouth seen): the
// exit's 5×5 square is walled all round at Chebyshev distance 3 but for a
// mouth 2 cells wide on each side, on the lanes 0 and +1 across from the
// centre (rows or columns 411 and 412 of the 823 map). 321 of the ring's
// other cells were seen, all walls. 101 of 112 mouths seen were open, and
// from an open mouth an arm runs straight out along the lanes: the 64 arms
// seen to their end were 6 to 43 cells long, never shorter.
const (
	MouthOpen = 0.9 // 101 of 112 mouths
	armMin    = 6   // no arm seen to its end was shorter (n = 64)
)

// ArmLanes are the offsets across of an arm's two lanes.
var ArmLanes = [2]int{0, 1}

// exitFrame lays the frame's prior over the guess q, for each unseen cell
// of it: the ring round the exit square a wall, and the first armMin cells
// of each arm floor as likely as its mouth is open (certainly once the
// mouth is seen open), up to a wall seen on its lanes. p reads the
// predicted map's own chance, which the prior only raises on an arm.
func exitFrame(q *guess, terrain map[cell]model.Terrain, p func(cell) float64,
	bet float64) {
	ring := game.ExitRadius + 1
	for _, d := range dirs {
		across := cell{d[1], d[0]}
		if across[0] < 0 || across[1] < 0 {
			across = cell{-across[0], -across[1]}
		}
		at := func(k, off int) cell {
			return cell{exit[0] + d[0]*k + across[0]*off,
				exit[1] + d[1]*k + across[1]*off}
		}
		for off := -ring; off <= ring; off++ {
			if c := at(ring, off); off != ArmLanes[0] && off != ArmLanes[1] &&
				terrain[c] == model.Unknown {
				if i := q.at(c); i >= 0 {
					q.set(i, 0, bet)
				}
			}
		}
		chance := MouthOpen
		if terrain[at(ring, ArmLanes[0])] == model.Floor &&
			terrain[at(ring, ArmLanes[1])] == model.Floor {
			chance = 1
		}
		walled := false
		for k := ring; k < ring+armMin; k++ {
			for _, off := range ArmLanes {
				walled = walled || terrain[at(k, off)] == model.Wall
			}
			for _, off := range ArmLanes {
				c := at(k, off)
				if i := q.at(c); i >= 0 && terrain[c] == model.Unknown {
					if walled {
						q.set(i, p(c), bet)
					} else {
						q.set(i, max(p(c), chance), bet)
					}
				}
			}
		}
	}
}
