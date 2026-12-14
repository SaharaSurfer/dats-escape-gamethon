package planner

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// hitTurn is one state of a round and the paths the planner sent on the
// turn before it, where a test sets them (nil keeps the planner's own).
type hitTurn struct {
	state string
	sent  map[string][]cell
}

// playHits plans each turn of a round in order and returns the last plan.
func playHits(t *testing.T, turns ...hitTurn) (game.Moves, Debug) {
	t.Helper()
	w := model.NewWorld()
	var moves game.Moves
	var d Debug
	for _, tn := range turns {
		if tn.sent != nil {
			spawns.sent = tn.sent
		}
		if err := w.Update(json.RawMessage(tn.state)); err != nil {
			t.Fatal(err)
		}
		moves, d = Plan(w, Preset{}, 100*time.Millisecond)
	}
	return moves, d
}

// rect lists, as JSON cells, x0..x1 by y0..y1.
func rect(x0, x1, y0, y1 int) []string {
	var out []string
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			out = append(out, fmt.Sprintf("[%d,%d]", x, y))
		}
	}
	return out
}

// terrain is the "cells" and "walls" fields of a state.
func terrain(cells, walls []string) string {
	return fmt.Sprintf(`"cells":[%s],"walls":[%s]`, strings.Join(cells, ","),
		strings.Join(walls, ","))
}

// passage is a passage two cells wide down columns 440 and 441 from y 410
// to 449, onto a hall on rows 450 and 451 that runs east to the exit on
// [450,450].
func passage() string {
	cells := append(rect(440, 441, 410, 449), rect(440, 452, 450, 451)...)
	walls := append(rect(439, 439, 409, 452), rect(442, 442, 409, 449)...)
	walls = append(walls, rect(440, 441, 409, 409)...)
	walls = append(walls, rect(440, 452, 452, 452)...)
	return terrain(cells, walls)
}

// column411 is round 18687-2fe176 in miniature: on turn 2 mouse a,
// standing on [441,428], has lost 75 HP. The ball rolls on out of sight,
// on column 441: row 428 is two cells between walls.
func column411(t *testing.T, later ...hitTurn) (game.Moves, Debug) {
	t.Helper()
	turns := []hitTurn{
		{state: fmt.Sprintf(`{"roundId":%q,"turnNo":1,%s,"mice":[
			{"id":"a","position":[441,428],"hp":100,"speed":8}]}`,
			t.Name(), passage())},
		{sent: map[string][]cell{}, state: fmt.Sprintf(
			`{"roundId":%q,"turnNo":2,%s,"mice":[
			{"id":"a","position":[441,428],"hp":25,"speed":8}]}`,
			t.Name(), passage())},
	}
	return playHits(t, append(turns, later...)...)
}

// pathOf is the path of mouse id, failing the test when it has none.
func pathOf(t *testing.T, moves game.Moves, d Debug, id string) [][]int {
	t.Helper()
	for _, m := range moves.Mice {
		if m.Id == id && len(m.Path) > 0 {
			return m.Path
		}
	}
	t.Fatalf("%s: no move in %+v; note %q", id, moves.Mice, d.Note)
	return nil
}

// along reports the cells of path on column 441 above the hall.
func onColumn441(path [][]int) [][]int {
	var on [][]int
	for _, c := range path {
		if c[0] == 441 && c[1] < 450 {
			on = append(on, c)
		}
	}
	return on
}

func TestHitMouseLeavesTheColumnItWasHitOn(t *testing.T) {
	// In round 18687-2fe176 mouse 82e2a254 was hit on [411,418] on turn
	// 237, sent back along column 411 and crushed on turn 238. Here the
	// way to the exit runs on down the passage: the mouse takes column
	// 440 beside the lane, not the lane.
	moves, d := column411(t)
	if p := pathOf(t, moves, d, "a"); len(onColumn441(p)) > 0 {
		t.Errorf("a: path %v, want one down column 440", p)
	}
}

func TestMateKeepsOffAHitLaneTurnsLater(t *testing.T) {
	// Same round, turn 355: mate c4624d00 was routed onto column 411 and
	// crushed. Three turns after the hit, mate b on the lane steps off it
	// and walks down column 440.
	moves, d := column411(t, hitTurn{state: fmt.Sprintf(`{"roundId":%q,
		"turnNo":5,%s,"mice":[{"id":"b","position":[441,412],"hp":100,
		"speed":8}]}`, t.Name(), passage())})
	if p := pathOf(t, moves, d, "b"); len(p) < 2 || len(onColumn441(p)) > 0 {
		t.Errorf("b: path %v, want one down column 440", p)
	}
	if len(d.HitLanes) != 1 || !d.HitLanes[0].Vertical ||
		d.HitLanes[0].Lo != [2]int{441, 410} {
		t.Errorf("hit lanes %+v, want column 441 from y 410", d.HitLanes)
	}
}

// crossroads is the hall along row 450 from x 430 to the exit on
// [450,450], crossed at x 445 by a corridor down from y 440 to 460. On
// turn 2 mouse m, which stood in that corridor on [445,455], is dead on a
// trap stop there: a ball rolls on column 445 (row 455 is one cell between
// walls). Mouse a stands on the hall at x with hp.
func crossroads(t *testing.T, x, hp int) (game.Moves, Debug) {
	t.Helper()
	cells := append(rect(430, 452, 450, 450), rect(445, 445, 440, 460)...)
	walls := append(rect(430, 452, 449, 449), rect(430, 452, 451, 451)...)
	walls = slices.DeleteFunc(walls, func(c string) bool {
		return c == "[445,449]" || c == "[445,451]"
	})
	walls = append(walls, rect(444, 444, 440, 448)...)
	walls = append(walls, rect(446, 446, 440, 448)...)
	walls = append(walls, rect(444, 444, 452, 460)...)
	walls = append(walls, rect(446, 446, 452, 460)...)
	walls = append(walls, "[445,439]", "[445,461]", "[429,450]")
	ground := terrain(cells, walls)
	round := fmt.Sprintf("%s-%d-%d", t.Name(), x, hp)
	return playHits(t,
		hitTurn{state: fmt.Sprintf(`{"roundId":%q,"turnNo":1,%s,"mice":[
			{"id":"a","position":[%d,450],"hp":%d,"speed":8},
			{"id":"m","position":[445,455],"hp":25,"speed":8}]}`,
			round, ground, x, hp)},
		hitTurn{sent: map[string][]cell{}, state: fmt.Sprintf(
			`{"roundId":%q,"turnNo":2,%s,"mice":[
			{"id":"a","position":[%d,450],"hp":%d,"speed":8}],
			"moves":[{"mouseId":"m","action":"move","requested":0,
				"position":[445,455],"reason":"trap"}]}`, round, ground, x, hp)})
}

func TestMoveEndsShortOfAHitLane(t *testing.T) {
	// A ball kills a mouse at 75 HP. Replayed on rounds 18657-18667, of
	// the moves that ended on a remembered hit lane 8 of 43 were hit at 75
	// HP or less, 2 of 145 above. Mouse a's 8 steps east from [437,450]
	// would end on [445,450] on the lane: at 75 HP it stops on [444,450],
	// at 100 it walks on.
	for hp, want := range map[int]int{75: 444, 100: 445} {
		moves, d := crossroads(t, 437, hp)
		if p := pathOf(t, moves, d, "a"); p[len(p)-1][0] != want {
			t.Errorf("at %d HP: path %v, want it to end on [%d,450]", hp, p,
				want)
		}
	}
}

func TestMoveCrossesAHitLaneItHasNoWayRound(t *testing.T) {
	// The lane is no wall: beside it the only way on is across it, so
	// mouse a on [444,450] crosses. 18 of 914 moves straight across a
	// hit's lane were hit, and none of 658 that stepped off one.
	moves, d := crossroads(t, 444, 75)
	if p := pathOf(t, moves, d, "a"); p[len(p)-1][0] <= 445 {
		t.Errorf("a: path %v, want it across column 445", p)
	}
}

func TestWalksOnAlongAHitLaneItHasNoWayOff(t *testing.T) {
	// D14: no rule seals a mouse in. In a corridor one cell wide that is
	// the lane itself, where a ball hit mouse a on [432,450], no move can
	// end off the lane: a walks on its 8 steps to the exit.
	walls := append(rect(430, 452, 449, 449), rect(430, 452, 451, 451)...)
	ground := terrain(rect(430, 452, 450, 450),
		append(walls, "[429,450]", "[453,450]"))
	state := func(turn, hp int) string {
		return fmt.Sprintf(`{"roundId":%q,"turnNo":%d,%s,"mice":[
			{"id":"a","position":[432,450],"hp":%d,"speed":8}]}`,
			t.Name(), turn, ground, hp)
	}
	moves, d := playHits(t, hitTurn{state: state(1, 100)},
		hitTurn{sent: map[string][]cell{}, state: state(2, 25)})
	if len(d.HitLanes) != 1 {
		t.Fatalf("hit lanes %+v, want row 450", d.HitLanes)
	}
	if p := pathOf(t, moves, d, "a"); len(p) != 8 {
		t.Errorf("a: path %v, want 8 steps along the row", p)
	}
}

func TestNeverEatsOnAHitLaneLater(t *testing.T) {
	// The lane outlives the turn of the hit: two turns later the mouse,
	// still on it at 25 HP, steps off before it eats.
	if cmd := struckWorld(t, 441, cell{440, 450}, 100, 25, 25); cmd.Heal > 0 {
		t.Errorf("command %+v, want a step off the row before eating", cmd)
	}
}

// lshape sends mouse a east along row 450 from [430,450] to [434,450] and
// down column 434 to [434,453] on turn 1, in a field of unseen cells, and
// it has lost 75 HP on turn 2: the ball rolls on row 450 or on column 434.
func lshape(t *testing.T, later ...hitTurn) Debug {
	t.Helper()
	sent := []cell{{431, 450}, {432, 450}, {433, 450}, {434, 450},
		{434, 451}, {434, 452}, {434, 453}}
	turns := append([]hitTurn{
		{state: fmt.Sprintf(`{"roundId":%q,"turnNo":1,"mice":[
			{"id":"a","position":[430,450],"hp":100,"speed":8},
			{"id":"b","position":[420,420],"hp":100,"speed":8}]}`, t.Name())},
		{sent: map[string][]cell{"a": sent}, state: fmt.Sprintf(
			`{"roundId":%q,"turnNo":2,"mice":[
			{"id":"a","position":[434,453],"hp":25,"speed":8},
			{"id":"b","position":[420,420],"hp":100,"speed":8}],
			"moves":[{"mouseId":"a","action":"move","requested":7,"steps":7,
				"position":[434,453],"completed":true,"alive":true}]}`,
			t.Name())},
	}, later...)
	_, d := playHits(t, turns...)
	return d
}

// lines lists the hit lanes as "row y" or "column x".
func lines(lanes []contracts.BallLane) []string {
	var out []string
	for _, l := range lanes {
		if l.Vertical {
			out = append(out, fmt.Sprintf("column %d", l.Lo[0]))
		} else {
			out = append(out, fmt.Sprintf("row %d", l.Lo[1]))
		}
	}
	slices.Sort(out)
	return out
}

func TestWalkedLinesAreTheHitsLanes(t *testing.T) {
	// A ball does not stop a mouse it does not kill (552 of 699 hits on a
	// moving mouse fell before its last cell), so the lanes are the lines
	// it walked along, not the row and column of where it stopped.
	if got := lines(lshape(t).HitLanes); !slices.Equal(got,
		[]string{"column 434", "row 450"}) {
		t.Errorf("hit lanes %v, want column 434 and row 450", got)
	}
}

func TestSecondHitRetiresNoLane(t *testing.T) {
	// Mouse b, standing on [440,450], is hit on turn 3. Row 450 could
	// explain both hits, but our mice walk the same lines: of 221 hits that
	// shared a line with another, 35 shared only lines off their own lane
	// (rounds 18657-18687). Every lane stays.
	d := lshape(t, hitTurn{sent: map[string][]cell{}, state: fmt.Sprintf(
		`{"roundId":%q,"turnNo":3,"mice":[
		{"id":"a","position":[434,453],"hp":25,"speed":8},
		{"id":"b","position":[440,450],"hp":100,"speed":8}]}`, t.Name())},
		hitTurn{sent: map[string][]cell{}, state: fmt.Sprintf(
			`{"roundId":%q,"turnNo":4,"mice":[
		{"id":"a","position":[434,453],"hp":25,"speed":8},
		{"id":"b","position":[440,450],"hp":25,"speed":8}]}`, t.Name())})
	if got, want := lines(d.HitLanes), []string{"column 434", "column 440",
		"row 450"}; !slices.Equal(got, want) {
		t.Errorf("hit lanes %v, want %v", got, want)
	}
}

func TestSeenBallConfirmsALane(t *testing.T) {
	// A ball seen rolling down column 434 explains the hit: row 450 is
	// retired.
	d := lshape(t, hitTurn{sent: map[string][]cell{}, state: fmt.Sprintf(
		`{"roundId":%q,"turnNo":3,"mice":[
		{"id":"a","position":[434,453],"hp":25,"speed":8}],
		"traps":[{"type":"ball","position":[434,440],"facing":"down"}]}`,
		t.Name())})
	if got := lines(d.HitLanes); !slices.Equal(got, []string{"column 434"}) {
		t.Errorf("hit lanes %v, want column 434 alone", got)
	}
}

func TestCapsAndCrushesAreBallHits(t *testing.T) {
	// A ball that takes a cap does not stop the mouse; a hatch stops it
	// (rounds 18657-18687: 114 of 114 and 380 of 381). A mouse that dies
	// on a trap stop was stopped where the ball met it.
	for _, tc := range []struct {
		name, mouse, moves string
		want               []string
	}{
		{"cap", `"hp":100,"equipment":{"cap":0}`, `"steps":0`,
			[]string{"column 434", "row 450"}},
		{"cap on a hatch", `"hp":100,"equipment":{"cap":0}`,
			`"steps":0,"reason":"trap"`, nil},
		{"crush", `"hp":0`, `"steps":0,"reason":"trap"`,
			[]string{"column 434", "row 450"}},
	} {
		round := t.Name() + tc.name
		_, d := playHits(t,
			hitTurn{state: fmt.Sprintf(`{"roundId":%q,"turnNo":1,"mice":[
				{"id":"a","position":[434,450],"hp":100,"speed":8,
				"equipment":{"cap":1}}]}`, round)},
			hitTurn{sent: map[string][]cell{}, state: fmt.Sprintf(
				`{"roundId":%q,"turnNo":2,"mice":[{"id":"a",
				"position":[434,450],"speed":8,%s}],"moves":[{"mouseId":"a",
				"action":"move","requested":0,"position":[434,450],%s}]}`,
				round, tc.mouse, tc.moves)})
		if got := lines(d.HitLanes); !slices.Equal(got, tc.want) {
			t.Errorf("%s: hit lanes %v, want %v", tc.name, got, tc.want)
		}
	}
}
