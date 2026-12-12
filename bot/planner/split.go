package planner

import (
	"slices"
	"strings"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// D33: with the preset's "split" set, the squad walks as two teams, the
// first of that many mice, each a column behind its own leader. The
// leaders choose frontiers over splitApart cells apart where there are
// such, so the teams part at the first fork: one way holds loot for few
// mice, and a ball's lane or a dead end then holds one team, not both
// (our human, 2026-12-12). In rounds 18552-18554 the best expedition
// carried 13 coins for 35 slots, and the one column stood before a ball's
// lane for 38, 30 and 19 % of its turns
// (model/analysis/lanes-and-split-18555.md).
const splitApart = 30

// teams remembers, for one round, each mouse's team and the unseen cell
// each team's leader headed for when it last chose a frontier.
var teams struct {
	round string
	of    map[string]int
	aim   [2]cell
	turn  [2]int
}

// split is each live mouse's team, 0 or 1, or nil when the squad walks as
// one: no split is set, or one team has no mouse left. A new squad is
// split by ID: the first mice make team 0.
func split(round string, live []game.DtoMouse, first int) map[string]int {
	if teams.round != round {
		teams.round, teams.of = round, map[string]int{}
		teams.turn = [2]int{}
	}
	if first <= 0 {
		return nil
	}
	var fresh []string
	size := [2]int{}
	for _, mo := range live {
		if t, ok := teams.of[mo.Id]; ok {
			size[t]++
		} else {
			fresh = append(fresh, mo.Id)
		}
	}
	slices.SortFunc(fresh, strings.Compare)
	for _, id := range fresh {
		t := 1
		if size[0] < first {
			t = 0
		}
		teams.of[id] = t
		size[t]++
	}
	if size[0] == 0 || size[1] == 0 {
		return nil
	}
	return teams.of
}

// heading records the unseen cell team's leader heads for on turn.
func heading(team int, at cell, turn int) {
	teams.aim[team], teams.turn[team] = at, turn
}

// headed is the unseen cell team's leader headed for this turn or the
// last, if it chose one.
func headed(team, turn int) (cell, bool) {
	return teams.aim[team], teams.turn[team] > 0 &&
		turn-teams.turn[team] <= 1
}
