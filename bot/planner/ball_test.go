package planner

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// laneCorridor is row 50, floor from x 40 to 70 between walls, and
// column 59, floor from y 40 to 60.
func laneCorridor() (cells, walls string) {
	var c []string
	for x := 40; x <= 70; x++ {
		c = append(c, fmt.Sprintf("[%d,50]", x))
	}
	for y := 40; y <= 60; y++ {
		if y != 50 {
			c = append(c, fmt.Sprintf("[59,%d]", y))
		}
	}
	return strings.Join(c, ","), "[39,50],[71,50]"
}

func TestNoMoveEndsWhereABallRollsNext(t *testing.T) {
	// D28, after round 18523-410818, turn 682. The ball on [50,50] rolls
	// right over [50..56,50] this turn and [56..62,50] the next. The
	// mouse walks south down column 59 toward the exit; its move would
	// end on [59,50], so it stops a step short.
	cells, walls := laneCorridor()
	got := plan(t, fmt.Sprintf(`{"roundId":"r92","turnNo":1,
		"mice":[{"id":"a","position":[59,45],"hp":100,"speed":5}],
		"cells":[%s],"walls":[%s],
		"traps":[{"type":"ball","position":[50,50],"facing":"right"}]}`,
		cells, walls))
	a := got["a"]
	if len(a) != 4 || a[3][0] != 59 || a[3][1] != 49 {
		t.Fatalf("path %v, want four steps south to [59,49]", a)
	}
}

func TestExactBallPredictionOutlivesStaleBall(t *testing.T) {
	// D28: a ball seen once in a corridor whose ends we know is still
	// banned 20 turns on, its sweep predicted to the cell.
	cells, walls := laneCorridor()
	w := model.NewWorld()
	for _, state := range []string{
		fmt.Sprintf(`{"roundId":"r93","turnNo":1,
			"mice":[{"id":"a","position":[59,55],"hp":100,"speed":5}],
			"cells":[%s],"walls":[%s],
			"traps":[{"type":"ball","position":[50,50],"facing":"right"}]}`,
			cells, walls),
		`{"roundId":"r93","turnNo":21,
			"mice":[{"id":"a","position":[59,55],"hp":100,"speed":5}]}`,
	} {
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(sweeps(w)); n == 0 || n > exactSweep {
		t.Fatalf("%d cells banned, want the ball's sweep", n)
	}
	moves, _ := Plan(w, nil, 100*time.Millisecond)
	if len(moves.Mice) != 1 {
		t.Fatalf("moves %+v", moves)
	}
}

func TestSkipsLootWhereABallRollsNext(t *testing.T) {
	// D28: the coin on [60,50] lies where the ball rolls next turn, so no
	// move may end on it: the mouse does not go for it. In round
	// 18536-35ca1a, turns 403-420, two mice walked up to bags on a ball's
	// lane and back, a cell short each time.
	cells, walls := laneCorridor()
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"r94","turnNo":1,
		"mice":[{"id":"a","position":[59,45],"hp":100,"speed":5,
			"pocket":{"cheese":2}}],
		"cells":[%s],"walls":[%s],"coins":[[60,50,1]],
		"traps":[{"type":"ball","position":[50,50],"facing":"right"}]}`,
		cells, walls))); err != nil {
		t.Fatal(err)
	}
	_, d := Plan(w, nil, 100*time.Millisecond)
	if strings.HasPrefix(d.Note, "a: coin") {
		t.Fatalf("note %q, want the coin left", d.Note)
	}
}

func TestSkipsLootABallSweepsNow(t *testing.T) {
	// D28: the coin on [54,50] lies where the ball rolls this turn. In
	// round 18561-68a7eb, turns 249-899, a ball turning within its own
	// sweep was on the cheese on [419,275] on every turn, now or next,
	// and a mouse with 4 coins stood a step from it to the round's end.
	cells, walls := laneCorridor()
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"r97","turnNo":1,
		"mice":[{"id":"a","position":[59,45],"hp":100,"speed":5,
			"pocket":{"cheese":2}}],
		"cells":[%s],"walls":[%s],"coins":[[54,50,1]],
		"traps":[{"type":"ball","position":[50,50],"facing":"right"}]}`,
		cells, walls))); err != nil {
		t.Fatal(err)
	}
	_, d := Plan(w, nil, 100*time.Millisecond)
	if strings.HasPrefix(d.Note, "a: coin") {
		t.Fatalf("note %q, want the coin left", d.Note)
	}
}

func TestMemberWalksUpToASweepPastTheGap(t *testing.T) {
	// The ball on [55,50] sweeps [55..61,50] this turn, across column 59
	// between member b on [59,45] and its leader a on [59,58]. b walks up
	// to the sweep: the gap it keeps behind its mate does not shorten a
	// path cut at a sweep, where no mate stands. In round 18535-fe9445,
	// turns 404-500, the last member's path up to a sweep lost all but
	// one cell to the gap, and it never crossed the lane.
	cells, walls := laneCorridor()
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"r95","turnNo":1,
		"mice":[{"id":"a","position":[59,58],"hp":100,"speed":5},
			{"id":"b","position":[59,45],"hp":100,"speed":5}],
		"cells":[%s],"walls":[%s],
		"traps":[{"type":"ball","position":[55,50],"facing":"right"}]}`,
		cells, walls))); err != nil {
		t.Fatal(err)
	}
	moves, d := Plan(w, Preset{"gap": 2}, 100*time.Millisecond)
	for _, m := range moves.Mice {
		if m.Id == "b" {
			if end := m.Path[len(m.Path)-1]; end[0] != 59 || end[1] != 49 {
				t.Fatalf("b ends on %v, want [59,49]; note %q", end, d.Note)
			}
			return
		}
	}
	t.Fatalf("b does not move; note %q", d.Note)
}

func TestLeaderKeepsTheLead(t *testing.T) {
	// b, the fitter, leads a. When a drifts farther than regroupSpread
	// from b, b keeps the lead: in round 18535-fe9445, turns 404-500, the
	// lead passed to and fro between a frail mouse and its mates as it
	// drifted 18 cells off them, and each leader waited for the other.
	w := model.NewWorld()
	for i, pos := range []string{"[25,10]", "[40,10]"} {
		if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"r96",
			"turnNo":%d,"mice":[{"id":"b","position":[10,10],"hp":100,"speed":5},
				{"id":"a","position":%s,"hp":50,"speed":5}]}`,
			i+1, pos))); err != nil {
			t.Fatal(err)
		}
		_, d := Plan(w, nil, 100*time.Millisecond)
		if !strings.HasPrefix(d.Note, "b:") {
			t.Fatalf("turn %d: note %q, want b to lead", i+1, d.Note)
		}
	}
}

func TestBallSweepingACellEveryTurnWallsItOff(t *testing.T) {
	// Row 50 is floor from x 41 to 50, a lane of 10 cells. The ball on
	// [44,50] facing right sweeps [44..50,50], then [50..44,50], then
	// [44..41..44,50]: [44,50] every turn, as [774,332] in round
	// 18535-fe9445, turns 404-500.
	var c []string
	for x := 41; x <= 50; x++ {
		c = append(c, fmt.Sprintf("[%d,50]", x))
	}
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"r97","turnNo":1,
		"mice":[{"id":"a","position":[45,45],"hp":100,"speed":5}],
		"cells":[%s],"walls":[[40,50],[51,50]],
		"traps":[{"type":"ball","position":[44,50],"facing":"right"}]}`,
		strings.Join(c, ",")))); err != nil {
		t.Fatal(err)
	}
	got := blockedLanes(w)
	if len(got) != 1 || !got[cell{44, 50}] {
		t.Fatalf("blocked %v, want [44,50]", got)
	}
}

func TestWaitingMouseStepsOffATrapBeforeItIsArmedAgain(t *testing.T) {
	// D13, after round 18540-3271a9, turns 79-83: the leader a waits for
	// its mate b, 19 cells behind, on the hatch [59,50] that fired on turn
	// 1. The hatch is armed again on turn 6, so on turn 5 a steps off it.
	cells, walls := laneCorridor()
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"r98","turnNo":5,
		"mice":[{"id":"a","position":[59,50],"hp":50,"speed":5},
			{"id":"b","position":[40,50],"hp":40,"speed":5}],
		"cells":[%s],"walls":[%s]}`, cells, walls))); err != nil {
		t.Fatal(err)
	}
	w.Traps = map[model.Cell]model.StationaryTrap{
		{59, 50}: {Type: "hatch", FiredTurn: 1}}
	moves, d := Plan(w, Preset{"gap": 2}, 100*time.Millisecond)
	for _, m := range moves.Mice {
		if m.Id == "a" && len(m.Path) > 0 {
			return
		}
	}
	t.Fatalf("a stays on the hatch; note %q", d.Note)
}

func TestHurtMouseStepsOffATrapBeforeItEats(t *testing.T) {
	// D13, after round 18538-1751b2, turns 420-425: a mouse fell back onto
	// the hatch [423,140] that had fired on turn 420, ate on it on turns
	// 423 and 424, and the hatch fired under it again on turn 425. On
	// turn 4 here the hatch [59,50] that fired on turn 0 is armed again
	// next turn, so the hurt mouse a leaves it before it eats.
	cells, walls := laneCorridor()
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"r99","turnNo":4,
		"mice":[{"id":"a","position":[59,50],"hp":25,"speed":5,
			"pocket":{"cheese":2}}],
		"cells":[%s],"walls":[%s]}`, cells, walls))); err != nil {
		t.Fatal(err)
	}
	w.Traps = map[model.Cell]model.StationaryTrap{
		{59, 50}: {Type: "hatch", FiredTurn: 0}}
	moves, d := Plan(w, nil, 100*time.Millisecond)
	if len(moves.Mice) != 1 || moves.Mice[0].Heal > 0 ||
		len(moves.Mice[0].Path) == 0 {
		t.Fatalf("moves %+v, want a to step off the hatch; note %q",
			moves.Mice, d.Note)
	}
}

func TestNoTurnEndsOnAShortLaneABallRollsEveryOtherTurn(t *testing.T) {
	// D28, after round 18548-2b9508, turns 536-741. Row 50 is floor from x
	// 41 to 50, and a ball rolls it there and back from [47,50]. It sweeps
	// only [47,50] every turn, but [41..47,50] on every turn or the one
	// after: a move that ends there is hit, so none is a frontier.
	var c []string
	for x := 41; x <= 50; x++ {
		c = append(c, fmt.Sprintf("[%d,50]", x))
	}
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"r100",
		"turnNo":1,"mice":[{"id":"a","position":[45,45],"hp":100,"speed":5}],
		"cells":[%s],"walls":[[40,50],[51,50]],
		"traps":[{"type":"ball","position":[47,50],"facing":"right"}]}`,
		strings.Join(c, ",")))); err != nil {
		t.Fatal(err)
	}
	got := noRest(w)
	if len(got) != 7 || !got[cell{41, 50}] || !got[cell{47, 50}] {
		t.Fatalf("no rest on %v, want [41..47,50]", got)
	}
}

func TestNoDashEndsWhereABallRollsNext(t *testing.T) {
	// D28, after round 18552-0487ab, turn 266. The enemy x stands 5 cells
	// ahead of a, its back turned, and a would strike from [14,10]. The
	// ball on [14,22] rolls up column 14 over [14,16..22] this turn and
	// [14,10..16] the next, so a does not dash.
	var c []string
	for y := 5; y <= 25; y++ {
		c = append(c, fmt.Sprintf("[14,%d]", y))
	}
	got := planMoves(t, fmt.Sprintf(`{"roundId":"r101","turnNo":1,
		"mice":[{"id":"a","position":[10,10],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[15,10],"hp":100,"facing":"right",
			"dashCooldown":2,"seenBy":["a"]}],
		"cells":[%s],"walls":[[14,4],[14,26]],
		"traps":[{"type":"ball","position":[14,22],"facing":"up"}]}`,
		strings.Join(c, ",")))
	if a := got["a"]; a.Target != "" {
		t.Fatalf("command %+v, want no dash onto the ball's lane", a)
	}
}

func TestLeavesLootOnALaneNoTurnCanEndOn(t *testing.T) {
	// D28, after round 18552-0487ab, turns 274-322 and 696-898, where the
	// bags of crushed mates lay on a ball's lane. The lane of the test
	// above, with cheese on [44,50]: the ball sweeps it or rolls there
	// next on every turn. The mouse beside it on [44,49] has no cheese,
	// and walks on each turn rather than wait for the piece.
	var c []string
	for x := 41; x <= 50; x++ {
		c = append(c, fmt.Sprintf("[%d,50]", x), fmt.Sprintf("[%d,49]", x))
	}
	balls := []string{`[47,50],"facing":"right"`,
		`[47,50],"facing":"left"`, `[41,50],"facing":"left"`}
	w := model.NewWorld()
	for turn := 1; turn <= 6; turn++ {
		if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"r102",
			"turnNo":%d,"mice":[{"id":"a","position":[44,49],"hp":100,
				"speed":5}],
			"cheese":[[44,50]],"cells":[%s],"walls":[[40,50],[51,50]],
			"traps":[{"type":"ball","position":%s}]}`, turn,
			strings.Join(c, ","), balls[(turn-1)%3]))); err != nil {
			t.Fatal(err)
		}
		moves, d := Plan(w, nil, 100*time.Millisecond)
		if len(moves.Mice) != 1 || len(moves.Mice[0].Path) == 0 {
			t.Fatalf("turn %d: moves %+v, want the mouse to walk on; note %q",
				turn, moves.Mice, d.Note)
		}
		for _, s := range moves.Mice[0].Path {
			if s[1] == 50 {
				t.Fatalf("turn %d: path %v, want none onto the lane", turn,
					moves.Mice[0].Path)
			}
		}
	}
}

func TestStaleBallKeepsItsLikeliestSweep(t *testing.T) {
	// D14: a ball seen once on row 50 at turn 1, its lane closed by seen
	// walls but [66..70,50] never seen, so after staleBall turns its zone
	// covers the whole lane. Rolling on to the walls, on turn 12 it sweeps
	// [56..62,50], across column 59, the mouse's way south. In rounds
	// 18657-18687, 28 ball hits fell on that one sweep of a ball the
	// planner had dropped; a mouse entered such a sweep on 68 of 126,395
	// mouse-turns, so it costs the squad little.
	var c []string
	for x := 40; x <= 65; x++ {
		c = append(c, fmt.Sprintf("[%d,50]", x))
	}
	for y := 40; y <= 60; y++ {
		if y != 50 {
			c = append(c, fmt.Sprintf("[59,%d]", y))
		}
	}
	w := model.NewWorld()
	for _, state := range []string{
		fmt.Sprintf(`{"roundId":"r103","turnNo":1,
			"mice":[{"id":"a","position":[59,45],"hp":100,"speed":5}],
			"cells":[%s],"walls":[[39,50],[71,50]],
			"traps":[{"type":"ball","position":[50,50],"facing":"right"}]}`,
			strings.Join(c, ",")),
		`{"roundId":"r103","turnNo":12,
			"mice":[{"id":"a","position":[59,45],"hp":100,"speed":5}]}`,
	} {
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
	}
	moves, d := Plan(w, nil, 100*time.Millisecond)
	for _, m := range moves.Mice {
		for _, s := range m.Path {
			if s[1] == 50 && s[0] >= 56 && s[0] <= 62 {
				t.Fatalf("path %v enters the sweep [56..62,50]; note %q",
					m.Path, d.Note)
			}
		}
	}
}

// beside is round 18831-b2e570, turn 300, in miniature, on the rim (D37):
// from [49,51] the way to the frontier [41,51] runs down row 50, whose
// cells [42..48,50] a ball rolls on every turn or the next, or beside it
// on row 49, two steps longer.
func beside(laneTax int) (grid, field) {
	exit = cell{450, 450}
	g := grid{terrain: map[cell]model.Terrain{}, rimTax: 3, rimWidth: 60,
		noRest: map[cell]bool{}, laneTax: laneTax}
	for x := 40; x <= 50; x++ {
		g.terrain[cell{x, 48}] = model.Wall
		for y := 49; y <= 51; y++ {
			t := model.Floor
			if x == 40 || x == 50 || y == 51 && x != 41 && x != 49 {
				t = model.Wall
			}
			g.terrain[cell{x, y}] = t
		}
		if x > 41 && x < 49 {
			g.noRest[cell{x, 50}] = true
		}
	}
	g.terrain[cell{49, 52}] = model.Wall
	return g, newField(g, exit, game.ExitRadius)
}

func TestWayRunsBesideAShortLane(t *testing.T) {
	// D28: in round 18831-b2e570, turns 232-899, the leader's way ran down
	// the lane [97..103,196] at a step's price more a cell, was cut every
	// turn, and the squad stood. At laneTax 5 it runs beside the lane.
	for tax, want := range map[int]bool{1: true, 5: false} {
		g, f := beside(tax)
		p, _, _ := frontierPath(g, f, cell{49, 51}, 20, 20, cell{}, false, 1,
			nil)
		end := slices.Index(p, cell{41, 51})
		on := slices.ContainsFunc(p[:max(0, end)],
			func(c cell) bool { return g.noRest[c] })
		if end < 0 || on != want {
			t.Errorf("laneTax %d: path %v, want it to [41,51] on the lane %v",
				tax, p, want)
		}
	}
}

func TestWayCrossesAShortLaneItHasNoWayRound(t *testing.T) {
	// The lane is no wall: from [45,49], with row 49 walled off west and
	// east, the way to the frontier [45,51] crosses it at [45,50].
	g, f := beside(5)
	g.terrain[cell{44, 49}], g.terrain[cell{46, 49}] = model.Wall, model.Wall
	g.terrain[cell{45, 51}] = model.Floor
	p, _, _ := frontierPath(g, f, cell{45, 49}, 20, 20, cell{}, false, 1, nil)
	if len(p) < 2 || p[0] != (cell{45, 50}) || p[1] != (cell{45, 51}) {
		t.Errorf("path %v, want it across [45,50] to [45,51]", p)
	}
}
