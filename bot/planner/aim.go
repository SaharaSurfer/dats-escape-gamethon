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
}

func startAims(round string) {
	if aims.round != round {
		aims.round, aims.of = round, map[string]aim{}
	}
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
