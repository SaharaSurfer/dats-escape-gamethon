package contracts

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Line is one line of a recording and one message of the live stream.
// Exactly one field is set: a recording starts with a Header, then has one
// Turn per game state.
type Line struct {
	Header *Header `json:"header,omitempty"`
	Turn   *Turn   `json:"turn,omitempty"`
}

// Header describes the round a recording belongs to.
type Header struct {
	// Revision is the commit the bot was built from, "+dirty" when the
	// working copy had changes.
	Revision string `json:"revision"`
	// Server is "test" or "final", or "sim" for a simulated round.
	Server  string    `json:"server"`
	Round   string    `json:"round"`
	Started time.Time `json:"started"`
}

// Mismatch records a deterministic rule contradicted by a mouse's move result.
type Mismatch struct {
	Rule    string `json:"rule"`
	MouseID string `json:"mouseId"`
}

// Turn is one game state and what the bot did with it.
type Turn struct {
	Mismatches []Mismatch `json:"mismatches,omitempty"`
	Received   time.Time  `json:"received"`
	// State is the game state exactly as the server sent it.
	State json.RawMessage `json:"state"`
	// Moves is what the bot sent, Reply what the server answered.
	Moves json.RawMessage `json:"moves"`
	Reply json.RawMessage `json:"reply"`
	// Debug is the planner's debug output.
	Debug json.RawMessage `json:"debug"`
	// Safe is the safe-cell layer's change this turn, from the model.
	Safe *SafeCells `json:"safe,omitempty"`
	// Lanes is the ball-lane layer this turn, from the model.
	Lanes    *BallLanes `json:"lanes,omitempty"`
	Preset   string     `json:"preset"`
	PresetBy string     `json:"presetBy"`
	// FetchMs is the round trip that fetched State, PlanMs the planning
	// time and SendMs the round trip that sent Moves.
	FetchMs float64 `json:"fetchMs"`
	PlanMs  float64 `json:"planMs"`
	SendMs  float64 `json:"sendMs"`
	// Hidden is the traps a simulated round hides from the mice, on its
	// first turn only: they never move. A live round carries none.
	Hidden *HiddenTraps `json:"hidden,omitempty"`
}

// SafeCells is the safe-cell layer as one turn changes it: the cells
// classed by hatch risk (postmortem/DECISIONS.md, Hatches and safe cells).
// Each cell is [x, y, class]. With Full set, Cells is the whole layer: the
// bot sends it on its first turn after it starts or a round begins, and
// now and then for a viewer that skipped a turn. Otherwise Cells holds
// the cells whose class changed, ClassNone for a cell that left the layer,
// and a turn that changed nothing carries no Safe.
type SafeCells struct {
	Full  bool     `json:"full,omitempty"`
	Cells [][3]int `json:"cells"`
}

// HiddenTraps is every trap of a simulated round, seen or not: hatches
// and teleports as [x, y], ball lanes as [x1, y1, x2, y2], the end cells
// a ball rolls between.
type HiddenTraps struct {
	Hatches   [][2]int `json:"hatches"`
	Teleports [][2]int `json:"teleports"`
	Lanes     [][4]int `json:"lanes"`
}

// A cell takes the first class that applies, in this order. The first
// three mark it safe from hatches, the last one the riskiest.
const (
	ClassNone = 0
	// ClassWalked: one of our mice or an enemy stood or walked there.
	ClassWalked = 1
	// ClassNearTrap: within 2 of a fired hatch or teleport (rule S1).
	ClassNearTrap = 2
	// ClassNearLane: on or within 2 of a ball lane with an end we saw,
	// a turnaround or a wall (rule S2).
	ClassNearLane = 3
	// ClassSuspectBag: a bag off every ball line we know that turned up on
	// a cell seen before without one.
	ClassSuspectBag = 4
	// ClassLoot: a coin or cheese lies there (rule S3).
	ClassLoot = 5
	// ClassTrapRing: exactly 3 from a known trap or lane.
	ClassTrapRing = 6
)

// BallLanes is the ball-lane layer: the ball lines the model saw, and the
// ball hazards the planner avoids this turn (postmortem/DECISIONS.md,
// Balls; bot/planner BallHazards).
//
// Lanes and Paths stand until a turn sends them again: with Full set, a
// turn carries both whole lists. The bot sends them when either changed,
// on its first turn and now and then for a viewer that skipped a turn.
// Lanes is every span a ball was seen to roll this round, the confirmed
// part of its lane. Paths is each tracked ball's predicted lane, as
// LaneRuns; a recording made before Paths has none.
//
// Now, Next and At belong to their own turn. Now and Next are runs of
// cells, [x1, y1, x2, y2] with x1 <= x2 and y1 <= y2, each on one row
// or column: Now the cells any tracked ball may sweep this turn, which
// no path of ours crosses, the stale ball's likeliest sweep included;
// Next the cells the balls with an exact sweep cross next turn, where
// no move of ours ends. At is where each of those balls stands. Before
// Now, a recording's Next and At covered only the balls with a known
// schedule. A turn with no Full list and no Now or Next carries no Lanes.
type BallLanes struct {
	Full  bool       `json:"full,omitempty"`
	Lanes []BallLane `json:"lanes,omitempty"`
	Paths []LaneRun  `json:"paths,omitempty"`
	Now   [][4]int   `json:"now,omitempty"`
	Next  [][4]int   `json:"next,omitempty"`
	At    [][2]int   `json:"at,omitempty"`
}

// LaneRun is a run of a predicted lane, [x1, y1, x2, y2] as in
// BallLanes.Now, and what we know of it: LaneSeen, LaneProbable or
// LaneHit.
type LaneRun struct {
	Run  [4]int `json:"run"`
	Kind string `json:"kind"`
}

// The kinds of LaneRun.
const (
	// LaneSeen is floor we have seen on a ball's line, from its last
	// sighting on to a wall or the unseen: the line the planner keeps a
	// hungry mouse from eating on.
	LaneSeen = "seen"
	// LaneProbable is unseen cells past seen floor on a ball's line, up
	// to the seen wall that likely ends its lane.
	LaneProbable = "probable"
	// LaneHit is a line a ball likely rolls on, learned from a ball hit
	// on one of our mice where no ball was seen, so its orientation may
	// be unconfirmed: a hit lane may be a row and a column through the
	// same cell.
	LaneHit = "hit"
)

// BallLane is one ball line, from its end cell Lo to its end cell Hi
// along a row, or a column when Vertical. A ball rolled over every cell
// from Lo to Hi, so all are floor. LoSeen and HiSeen: we saw that end, a
// ball turning there or a wall just past it. Period is the turns a ball
// takes there and back, 0 while unknown.
type BallLane struct {
	Lo       [2]int `json:"lo"`
	Hi       [2]int `json:"hi"`
	Vertical bool   `json:"vertical,omitempty"`
	LoSeen   bool   `json:"loSeen,omitempty"`
	HiSeen   bool   `json:"hiSeen,omitempty"`
	Period   int    `json:"period,omitempty"`
}

// Control is a message from a viewer to a live bot. Exactly one field is set.
type Control struct {
	SetPreset *SetPreset `json:"setPreset,omitempty"`
	Recall    *Recall    `json:"recall,omitempty"`
	Waypoint  *Waypoint  `json:"waypoint,omitempty"`
}

// Waypoint sends the squad to a cell in the named round, overriding its preset.
// On a known teleport, each squad steps on the entrance. The order stands
// across respawns until the human gives it again or the round ends.
// On a plain cell the order ends when one mouse stands there with the others
// within 6 cells, 10 turns after the first arrives, when no mice remain,
// or when the bot knows no way there. A new waypoint replaces the old one.
// The bot shows the standing order as `waypoint` in its debug output.
//
// Mice names the mice that obey, by id; with none named the whole squad
// does. The bot walks the squad as two teams at most, each by its own
// order: named mice that are neither a team nor the whole squad become the
// second team, the others the first. A new waypoint replaces the old one
// only for the team it is for; given again to that team it cancels the
// order. The bot shows each standing order with its mice as `orders` in
// its debug output (an empty list when none stands) and the teams as
// `teams`.
type Waypoint struct {
	Round    string   `json:"round"`
	Position [2]int   `json:"position"`
	Mice     []string `json:"mice,omitempty"`
	By       string   `json:"by"`
}

// Recall makes the live bot recall its squad with the next moves it sends.
// The bot drops the request while more mice are on the map than the rules
// let it recall.
type Recall struct {
	By string `json:"by"`
}

// SetPreset makes the live bot play by the named preset.
type SetPreset struct {
	Name string `json:"name"`
	By   string `json:"by"`
}

// ReadRecording reads a recording from a file path or an http(s) URL.
func ReadRecording(src string) (Header, []Turn, error) {
	var r io.ReadCloser
	if strings.HasPrefix(src, "http") {
		resp, err := http.Get(src)
		if err != nil {
			return Header{}, nil, err
		}
		if resp.StatusCode != http.StatusOK {
			_ = resp.Body.Close()
			return Header{}, nil, fmt.Errorf("GET %s", resp.Status)
		}
		r = resp.Body
	} else {
		f, err := os.Open(src)
		if err != nil {
			return Header{}, nil, err
		}
		r = f
	}
	defer func() { _ = r.Close() }()

	var h Header
	var turns []Turn
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		var l Line
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			return h, turns, err
		}
		switch {
		case l.Header != nil:
			h = *l.Header
		case l.Turn != nil:
			turns = append(turns, *l.Turn)
		}
	}
	return h, turns, sc.Err()
}
