package contracts

// Belief is the predicted map's change this turn, the `belief` field of
// the bot's debug output: each unseen cell within 2 of a seen one whose
// level of p (the probability it is floor) changed. The viewer keeps
// every cell's levels by turn to show the belief as of any turn.
type Belief struct {
	// Q is the top level: level q stands for p = q/Q.
	Q int `json:"q"`
	// D is x, y, level, repeated.
	D []int `json:"d"`
	// Full is set on the first turn the bot sends, after a restart too:
	// D then holds every such cell, changed or not.
	Full bool `json:"full,omitempty"`
}
