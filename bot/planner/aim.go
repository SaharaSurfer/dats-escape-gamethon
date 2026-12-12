package planner

// D26: a mouse keeps the target it chose until it gets there. Planning
// from scratch each turn judged loot "on the way" from wherever the mouse
// stood: in round 18531-a8b623, turns 373-432, the leader stepped toward
// a coin, found it off the way from there, stepped back toward the exit,
// and found it on the way again, for 60 turns while its mates waited.
type aim struct {
	goal string // "cheese", "bag", "coin" or "frontier"
	at   cell
	// until is the last turn the mouse may still be on its way: twice
	// the turns the walk should take, and one more.
	until int
	// length is the way's length when chosen: a way grown longer, round
	// a wall found since, drops the target.
	length int
}

// aims holds each mouse's target for one round.
var aims struct {
	round string
	of    map[string]aim
	// dropped holds, per mouse, the targets it dropped because the way
	// grew longer, each with the last turn it stays dropped.
	dropped map[string]map[cell]int
}

// A target dropped because the way to it grew longer stays dropped for
// giveUpTurns, or the mouse turns back for it once it lies on the way
// again from somewhere else: in round 18536-35ca1a the leader found a
// wall on its way to the coin on [75,572] on turn 17 and took the coin up
// again on turn 19.
const giveUpTurns = 30

func startAims(round string) {
	if aims.round != round {
		aims.round, aims.of = round, map[string]aim{}
		aims.dropped = map[string]map[cell]int{}
	}
}

// giveUp drops the mouse's target at for giveUpTurns.
func giveUp(id string, at cell, turn int) {
	if aims.dropped[id] == nil {
		aims.dropped[id] = map[cell]int{}
	}
	aims.dropped[id][at] = turn + giveUpTurns
}

// givenUp reports that the mouse dropped the target at and it stays
// dropped on turn.
func givenUp(id string, at cell, turn int) bool {
	until, ok := aims.dropped[id][at]
	return ok && turn <= until
}

// keeping is the mouse's target for goal, if it still has one on turn.
func keeping(id, goal string, turn int) (aim, bool) {
	a, ok := aims.of[id]
	return a, ok && a.goal == goal && turn <= a.until
}

// commit gives the mouse its target, unless it is still on its way to
// that one: its turns run from when it first chose it.
func commit(id, goal string, at cell, turn, length, speed int) {
	if a, ok := keeping(id, goal, turn); ok && a.at == at {
		return
	}
	aims.of[id] = aim{goal: goal, at: at, length: length,
		until: turn + 2*((length+speed-1)/speed)}
}
