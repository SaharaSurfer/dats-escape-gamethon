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
// standing on [440,428], has lost 75 HP. The ball rolls on out of sight,
// on column 440: row 428 is two cells between walls.
func column411(t *testing.T, later ...hitTurn) (game.Moves, Debug) {
	t.Helper()
	turns := []hitTurn{
		{state: fmt.Sprintf(`{"roundId":%q,"turnNo":1,%s,"mice":[
			{"id":"a","position":[440,428],"hp":100,"speed":8}]}`,
			t.Name(), passage())},
		{sent: map[string][]cell{}, state: fmt.Sprintf(
			`{"roundId":%q,"turnNo":2,%s,"mice":[
			{"id":"a","position":[440,428],"hp":25,"speed":8}]}`,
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

// onColumn440 reports the cells of path on column 440 above the hall.
func onColumn440(path [][]int) [][]int {
	var on [][]int
	for _, c := range path {
		if c[0] == 440 && c[1] < 450 {
			on = append(on, c)
		}
	}
	return on
}

func TestHitMouseLeavesTheColumnItWasHitOn(t *testing.T) {
	// In round 18687-2fe176 mouse 82e2a254 was hit on [411,418] on turn
	// 237, sent back along column 411 and crushed on turn 238. Here the
	// way to the exit runs on down the passage: the mouse takes column
	// 441 beside the lane, not the lane.
	moves, d := column411(t)
	if p := pathOf(t, moves, d, "a"); len(onColumn440(p)) > 0 {
		t.Errorf("a: path %v, want one down column 441", p)
	}
}

func TestMateKeepsOffAHitLaneTurnsLater(t *testing.T) {
	// Same round, turn 355: mate c4624d00 was routed onto column 411 and
	// crushed. Three turns after the hit, mate b on the lane steps off it
	// and walks down column 441.
	moves, d := column411(t, hitTurn{state: fmt.Sprintf(`{"roundId":%q,
		"turnNo":5,%s,"mice":[{"id":"b","position":[440,412],"hp":100,
		"speed":8}]}`, t.Name(), passage())})
	if p := pathOf(t, moves, d, "b"); len(p) < 2 || len(onColumn440(p)) > 0 {
		t.Errorf("b: path %v, want one down column 441", p)
	}
	if len(d.HitLanes) != 1 || !d.HitLanes[0].Vertical ||
		d.HitLanes[0].Lo != [2]int{440, 410} {
		t.Errorf("hit lanes %+v, want column 440 from y 410", d.HitLanes)
	}
}

// crossroads is the hall along row 450 from x 430 to the exit on
// [450,450], crossed at x 444 by a corridor down from y 440 to 460. On
// turn 2 mouse m, which stood in that corridor on [444,455], is dead on a
// trap stop there: a ball rolls on column 444 (row 455 is one cell between
// walls). Mouse a stands on the hall at x with hp.
func crossroads(t *testing.T, x, hp int) (game.Moves, Debug) {
	t.Helper()
	return crushed(t, x, hp, cell{444, 455}, "")
}

// crushed is crossroads with mouse m crushed on dead, a cell of column
// 444, and loot the loot fields of turn 2.
func crushed(t *testing.T, x, hp int, dead cell, loot string) (game.Moves,
	Debug) {
	t.Helper()
	cells := append(rect(430, 452, 450, 450), rect(444, 444, 440, 460)...)
	walls := append(rect(430, 452, 449, 449), rect(430, 452, 451, 451)...)
	walls = slices.DeleteFunc(walls, func(c string) bool {
		return c == "[444,449]" || c == "[444,451]"
	})
	walls = append(walls, rect(443, 443, 440, 448)...)
	walls = append(walls, rect(445, 445, 440, 448)...)
	walls = append(walls, rect(443, 443, 452, 460)...)
	walls = append(walls, rect(445, 445, 452, 460)...)
	walls = append(walls, "[444,439]", "[444,461]", "[429,450]")
	ground := terrain(cells, walls)
	round := fmt.Sprintf("%s-%d-%d", t.Name(), x, hp)
	return playHits(t,
		hitTurn{state: fmt.Sprintf(`{"roundId":%q,"turnNo":1,%s,"mice":[
			{"id":"a","position":[%d,450],"hp":%d,"speed":8},
			{"id":"m","position":[%d,%d],"hp":25,"speed":8}]}`,
			round, ground, x, hp, dead[0], dead[1])},
		hitTurn{sent: map[string][]cell{}, state: fmt.Sprintf(
			`{"roundId":%q,"turnNo":2,%s,"mice":[
			{"id":"a","position":[%d,450],"hp":%d,"speed":8}],
			"moves":[{"mouseId":"m","action":"move","requested":0,
				"position":[%d,%d],"reason":"trap"}]%s}`, round, ground, x, hp,
			dead[0], dead[1], loot)})
}

func TestMoveEndsShortOfAHitLane(t *testing.T) {
	// A ball kills a mouse at 75 HP. Replayed on rounds 18657-18667, of
	// the moves that ended on a remembered hit lane 8 of 43 were hit at 75
	// HP or less, 2 of 145 above. Mouse a's 8 steps east from [436,450]
	// would end on [444,450] on the lane: at 75 HP it stops on [443,450],
	// at 100 it walks on.
	for hp, want := range map[int]int{75: 443, 100: 444} {
		moves, d := crossroads(t, 436, hp)
		if p := pathOf(t, moves, d, "a"); p[len(p)-1][0] != want {
			t.Errorf("at %d HP: path %v, want it to end on [%d,450]", hp, p,
				want)
		}
	}
}

func TestMoveCrossesAHitLaneItHasNoWayRound(t *testing.T) {
	// The lane is no wall: beside it the only way on is across it, so
	// mouse a on [443,450] crosses. 18 of 914 moves straight across a
	// hit's lane were hit, and none of 658 that stepped off one.
	moves, d := crossroads(t, 443, 75)
	if p := pathOf(t, moves, d, "a"); p[len(p)-1][0] <= 444 {
		t.Errorf("a: path %v, want it across column 444", p)
	}
}

func TestWalksOnAlongAHitLaneItHasNoWayOff(t *testing.T) {
	// D14: no rule seals a mouse in. In a corridor one cell wide that is
	// the lane itself, where a ball hit mouse a on [432,451], no move can
	// end off the lane: a walks on its 8 steps towards the exit on
	// [450,450], just off the corridor's far end.
	walls := append(rect(430, 452, 450, 450), rect(430, 452, 452, 452)...)
	walls = slices.DeleteFunc(walls, func(c string) bool {
		return c == "[450,450]"
	})
	ground := terrain(append(rect(430, 452, 451, 451), "[450,450]"),
		append(walls, "[429,451]", "[453,451]", "[450,449]"))
	state := func(turn, hp int) string {
		return fmt.Sprintf(`{"roundId":%q,"turnNo":%d,%s,"mice":[
			{"id":"a","position":[432,451],"hp":%d,"speed":8}]}`,
			t.Name(), turn, ground, hp)
	}
	moves, d := playHits(t, hitTurn{state: state(1, 100)},
		hitTurn{sent: map[string][]cell{}, state: state(2, 25)})
	if len(d.HitLanes) != 1 {
		t.Fatalf("hit lanes %+v, want row 451", d.HitLanes)
	}
	if p := pathOf(t, moves, d, "a"); len(p) != 8 {
		t.Errorf("a: path %v, want 8 steps along the row", p)
	}
}

func TestNeverEatsOnAHitLaneLater(t *testing.T) {
	// The lane outlives the turn of the hit: two turns later the mouse,
	// still on it at 25 HP, steps off before it eats.
	if cmd := struckWorld(t, 441, cell{440, 451}, 100, 25, 25); cmd.Heal > 0 {
		t.Errorf("command %+v, want a step off the row before eating", cmd)
	}
}

// lshape sends mouse a east along row 451 from [431,451] to [435,451] and
// down column 435 to [435,454] on turn 1, in a field of unseen cells, and
// it has lost 75 HP on turn 2: the ball rolls on a room line it walked
// along, row 451 or column 435, or one it crossed, column 432 or row 452
// (columns 433 and 434 and rows 453 and 454 lie off the room lines).
func lshape(t *testing.T, later ...hitTurn) Debug {
	t.Helper()
	sent := []cell{{432, 451}, {433, 451}, {434, 451}, {435, 451},
		{435, 452}, {435, 453}, {435, 454}}
	turns := append([]hitTurn{
		{state: fmt.Sprintf(`{"roundId":%q,"turnNo":1,"mice":[
			{"id":"a","position":[431,451],"hp":100,"speed":8},
			{"id":"b","position":[420,420],"hp":100,"speed":8}]}`, t.Name())},
		{sent: map[string][]cell{"a": sent}, state: fmt.Sprintf(
			`{"roundId":%q,"turnNo":2,"mice":[
			{"id":"a","position":[435,454],"hp":25,"speed":8},
			{"id":"b","position":[420,420],"hp":100,"speed":8}],
			"moves":[{"mouseId":"a","action":"move","requested":7,"steps":7,
				"position":[435,454],"completed":true,"alive":true}]}`,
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

func TestHitLanesAreTheLinesWalkedAndCrossed(t *testing.T) {
	// A ball does not stop a mouse it does not kill (552 of 699 hits on a
	// moving mouse fell before its last cell), so the lanes are the lines
	// it walked along, not the row and column of where it stopped, and
	// those it crossed (D43: 246 of 472 hits on a moving mouse in rounds
	// 18808-18832 fell on a lane it only crossed), on room lines.
	if got, want := lines(lshape(t).HitLanes), []string{"column 432",
		"column 435", "row 451", "row 452"}; !slices.Equal(got, want) {
		t.Errorf("hit lanes %v, want %v", got, want)
	}
}

func TestSecondHitRetiresNoLane(t *testing.T) {
	// Mouse b, standing on [440,451], is hit on turn 3. Row 451 could
	// explain both hits, but our mice walk the same lines: of 221 hits that
	// shared a line with another, 35 shared only lines off their own lane
	// (rounds 18657-18687). Every lane stays.
	d := lshape(t, hitTurn{sent: map[string][]cell{}, state: fmt.Sprintf(
		`{"roundId":%q,"turnNo":3,"mice":[
		{"id":"a","position":[435,454],"hp":25,"speed":8},
		{"id":"b","position":[440,451],"hp":100,"speed":8}]}`, t.Name())},
		hitTurn{sent: map[string][]cell{}, state: fmt.Sprintf(
			`{"roundId":%q,"turnNo":4,"mice":[
		{"id":"a","position":[435,454],"hp":25,"speed":8},
		{"id":"b","position":[440,451],"hp":25,"speed":8}]}`, t.Name())})
	if got, want := lines(d.HitLanes), []string{"column 432", "column 435",
		"column 440", "row 451", "row 452"}; !slices.Equal(got, want) {
		t.Errorf("hit lanes %v, want %v", got, want)
	}
}

func TestSeenBallConfirmsALane(t *testing.T) {
	// A ball seen rolling down column 435 explains the hit: row 451 is
	// retired.
	d := lshape(t, hitTurn{sent: map[string][]cell{}, state: fmt.Sprintf(
		`{"roundId":%q,"turnNo":3,"mice":[
		{"id":"a","position":[435,454],"hp":25,"speed":8}],
		"traps":[{"type":"ball","position":[435,440],"facing":"down"}]}`,
		t.Name())})
	if got := lines(d.HitLanes); !slices.Equal(got, []string{"column 435"}) {
		t.Errorf("hit lanes %v, want column 435 alone", got)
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
			[]string{"column 435", "row 451"}},
		{"cap on a hatch", `"hp":100,"equipment":{"cap":0}`,
			`"steps":0,"reason":"trap"`, nil},
		{"crush", `"hp":0`, `"steps":0,"reason":"trap"`,
			[]string{"column 435", "row 451"}},
	} {
		round := t.Name() + tc.name
		_, d := playHits(t,
			hitTurn{state: fmt.Sprintf(`{"roundId":%q,"turnNo":1,"mice":[
				{"id":"a","position":[435,451],"hp":100,"speed":8,
				"equipment":{"cap":1}}]}`, round)},
			hitTurn{sent: map[string][]cell{}, state: fmt.Sprintf(
				`{"roundId":%q,"turnNo":2,"mice":[{"id":"a",
				"position":[435,451],"speed":8,%s}],"moves":[{"mouseId":"a",
				"action":"move","requested":0,"position":[435,451],%s}]}`,
				round, tc.mouse, tc.moves)})
		if got := lines(d.HitLanes); !slices.Equal(got, tc.want) {
			t.Errorf("%s: hit lanes %v, want %v", tc.name, got, tc.want)
		}
	}
}

// eastHit sends mouse a east along row 449 from [436,449] to [444,449]
// on turn 1, in a field of unseen cells, and it has lost 75 HP on turn 2;
// traps are the balls seen on turn 2.
func eastHit(t *testing.T, traps string) Debug {
	t.Helper()
	var sent []cell
	for x := 437; x <= 444; x++ {
		sent = append(sent, cell{x, 449})
	}
	_, d := playHits(t,
		hitTurn{state: fmt.Sprintf(`{"roundId":%q,"turnNo":1,"mice":[
			{"id":"a","position":[436,449],"hp":100,"speed":8}]}`, t.Name())},
		hitTurn{sent: map[string][]cell{"a": sent}, state: fmt.Sprintf(
			`{"roundId":%q,"turnNo":2,"mice":[
			{"id":"a","position":[444,449],"hp":25,"speed":8}],
			"moves":[{"mouseId":"a","action":"move","requested":8,"steps":8,
				"position":[444,449],"completed":true,"alive":true}],
			"traps":[%s]}`, t.Name(), traps)})
	return d
}

func TestCrossedLinesOnRoomLinesAreHitLanes(t *testing.T) {
	// D43: a ball meets a mouse on any cell it enters, on the lane the
	// mouse walks along or on one it crosses. Lanes lie on room lines
	// (3,187 of 3,307), so row 449, the one walked, is no lane, and of
	// the columns crossed 437, 438, 441 and 442 are none.
	got, want := lines(eastHit(t, "").HitLanes), []string{"column 439",
		"column 440", "column 443", "column 444"}
	if !slices.Equal(got, want) {
		t.Errorf("hit lanes %v, want %v", got, want)
	}
}

func TestNoHitLaneComesNearAKnownLane(t *testing.T) {
	// D43: no two lanes come within 5 cells (Chebyshev) of each other. A
	// ball seen on column 447 rules out columns 443 and 444, all of whose
	// hit cells lie within 4 of it, and one seen on row 458 bounds the
	// other columns 5 rows short of it.
	d := eastHit(t, `{"type":"ball","position":[447,449],"facing":"down"},
		{"type":"ball","position":[436,458],"facing":"right"}`)
	got, want := lines(d.HitLanes), []string{"column 439", "column 440"}
	if !slices.Equal(got, want) {
		t.Fatalf("hit lanes %v, want %v", got, want)
	}
	for _, l := range d.HitLanes {
		if l.Hi[1] != 453 {
			t.Errorf("lane %+v, want it to end on row 453", l)
		}
	}
}

func TestCrushBagIsNoGoalForAMouseABallKills(t *testing.T) {
	// D43: the bag of mate m, crushed where column 444 crosses the hall,
	// lies on the ball's lane. In rounds 18808-18832 17 of 36 ball hits
	// on a mouse fetching a bag fell on the line it lay on. Mouse a at 75
	// HP, which a ball kills and whose move ends on no hit lane, leaves
	// the bag; at 100 HP it fetches it on its way to the exit.
	for hp, want := range map[int]bool{75: false, 100: true} {
		_, d := crushed(t, 440, hp, cell{444, 450},
			`,"bags":[{"position":[444,450]}]`)
		if got := strings.Contains(d.Note, "a: bag [444,450]"); got != want {
			t.Errorf("at %d HP: note %q, want a bag goal %v", hp, d.Note, want)
		}
	}
}

// drawnTerrain is the "cells" and "walls" fields of rows, its row i on
// y 40+i and its column j on x 40+j: '#' a wall, any other a floor cell.
func drawnTerrain(rows ...string) string {
	var cells, walls []string
	for i, row := range rows {
		for j, r := range row {
			c := fmt.Sprintf("[%d,%d]", 40+j, 40+i)
			if r == '#' {
				walls = append(walls, c)
			} else {
				cells = append(cells, c)
			}
		}
	}
	return terrain(cells, walls)
}

// coverFrom plans for mouse a at 25 HP on [44,45], all walked and walled
// in, which has to step off the hatch it stands on before it is armed
// again: rows draws the map, with an 'H' on each such hatch, and columns
// are the hit lanes, along columns. It returns a's path.
func coverFrom(t *testing.T, columns []int, rows ...string) [][]int {
	t.Helper()
	round := fmt.Sprintf("%s-%v", t.Name(), columns)
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":%q,
		"turnNo":5,"mice":[{"id":"a","position":[44,45],"hp":25,"speed":8}],
		%s}`, round, drawnTerrain(rows...)))); err != nil {
		t.Fatal(err)
	}
	w.Walked = map[cell]bool{}
	for c := range w.Terrain {
		w.Walked[c] = true
	}
	w.Traps = map[cell]model.StationaryTrap{}
	for i, row := range rows {
		for j, r := range row {
			if r == 'H' {
				w.Traps[cell{40 + j, 40 + i}] = model.StationaryTrap{
					Type: "hatch", FiredTurn: 1}
			}
		}
	}
	hits.round, hits.turn, hits.lanes = round, 5, nil
	for _, x := range columns {
		hits.lanes = append(hits.lanes,
			hitLane{axis: 1, cells: []cell{{x, 45}}, hit: x})
	}
	moves, d := Plan(w, nil, 100*time.Millisecond)
	return pathOf(t, moves, d, "a")
}

func TestCoverWalksRoundAHitLane(t *testing.T) {
	// D43: a ball hits a mouse on any cell it enters: in rounds
	// 18808-18832 13 of 19 mice a second hit killed died on a cell of a
	// hit lane, as in round 18829-60b15a, turn 488, where the way to cover
	// ran through column 495. The way west to cover on [42,45] is 2 steps
	// across column 43; the way east past the hatches is 4 and crosses no
	// lane: the mouse a ball kills takes it.
	p := coverFrom(t, []int{43},
		"##########",
		"###.######",
		"###.######",
		"###.######",
		"###.######",
		"##..HHHH.#",
		"###.######",
		"###.######",
		"###.######",
		"###.######",
		"##########")
	if want := [][]int{{45, 45}, {46, 45}, {47, 45}, {48, 45}}; !slices.EqualFunc(
		p, want, slices.Equal) {
		t.Errorf("path %v, want %v", p, want)
	}
}

func TestCoverEntersTheFewestHitLaneCells(t *testing.T) {
	// D43: with no way to cover off the hit lanes, the mouse takes the one
	// that enters fewest of their cells, and ends off them: west it is 3
	// steps on column 43 for two of its cells, east 5 steps across column
	// 47 for one.
	p := coverFrom(t, []int{43, 47},
		"###########",
		"###.###.###",
		"###.###.###",
		"###.###.###",
		"##..###.###",
		"###.HHH.H.#",
		"###.###.###",
		"###.###.###",
		"###.###.###",
		"###.###.###",
		"###########")
	if want := [][]int{{45, 45}, {46, 45}, {47, 45}, {48, 45},
		{49, 45}}; !slices.EqualFunc(p, want, slices.Equal) {
		t.Errorf("path %v, want %v", p, want)
	}
}
