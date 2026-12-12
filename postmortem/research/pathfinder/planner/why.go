package planner

// Trace is per-mouse instrumentation added for the pathfinder analysis.
type Trace struct {
	Goal               string
	Leader             bool
	Speed              int
	Planned            int // len(path) after speed cap
	AfterRegroup       int
	Regroup            string // wait, slow
	AfterTaken         int
	TakenBy            map[string]int
	Cover              bool
	Final              int
	FrontierSweepCut   bool
	Frontier string
}

var Traces map[string]*Trace

func whyTaken(tr *Trace, c cell, ends, next, sweep map[cell]bool, kept map[cell]string, id string, armed func(cell) bool, s interface{}) {
	k, ok := kept[c]
	switch {
	case ends[c]:
		tr.TakenBy["end"]++
	case next[c]:
		tr.TakenBy["next"]++
	case sweep[c]:
		tr.TakenBy["sweep"]++
	case ok && k != id:
		tr.TakenBy["kept"]++
	case armed(c):
		tr.TakenBy["armed"]++
	}
}
var FrontierWhy string
