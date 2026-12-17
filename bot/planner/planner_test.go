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

func plan(t *testing.T, state string) map[string][][]int {
	t.Helper()
	return planWith(t, nil, state)
}

// predicting is a preset that prices unseen cells by the predicted map.
var predicting = Preset{"wallBet": 8, "probableWall": 0.5}

func planWith(t *testing.T, p Preset, state string) map[string][][]int {
	t.Helper()
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(state)); err != nil {
		t.Fatal(err)
	}
	moves, _ := Plan(w, p, 100*time.Millisecond)
	paths := map[string][][]int{}
	for _, m := range moves.Mice {
		paths[m.Id] = m.Path
	}
	return paths
}

func TestWalksToNearestCoinAroundWall(t *testing.T) {
	// The coin is two cells right, with a wall between.
	got := plan(t, `{"roundId":"r1","turnNo":3,
		"mice":[{"id":"a","position":[12,12],"hp":100,"speed":5}],
		"cells":[[14,12]],"walls":[[13,12]],
		"coins":[[14,12,1]]}`)
	path := got["a"]
	if len(path) != 4 || path[3][0] != 14 || path[3][1] != 12 {
		t.Fatalf("path %v, want 4 steps around the wall to [14,12]", path)
	}
}

func TestFullPocketHeadsForExit(t *testing.T) {
	// Due north of the exit at (450, 450).
	got := plan(t, `{"roundId":"r2","turnNo":1,
		"mice":[{"id":"a","position":[450,0],"hp":100,"speed":5,
			"pocket":{"coins":5}}],
		"coins":[[451,0,1]]}`)
	path := got["a"]
	if len(path) != 5 || path[4][0] != 450 || path[4][1] != 5 {
		t.Fatalf("path %v, want 5 steps toward [450,450]", path)
	}
}

func TestStepsOffBallLane(t *testing.T) {
	// The mouse stands on the lane of a ball rolling right along row 50.
	got := plan(t, `{"roundId":"r5","turnNo":1,
		"mice":[{"id":"a","position":[52,50],"hp":100,"speed":5}],
		"traps":[{"type":"ball","active":true,"position":[50,50],
			"facing":"right"}]}`)
	path := got["a"]
	if len(path) == 0 {
		t.Fatal("mouse waits on the ball's lane")
	}
	for _, c := range path {
		if c[1] == 50 && c[0] >= 50 && c[0] <= 56 {
			t.Fatalf("path %v stays on the lane", path)
		}
	}
}

func TestMiceOnOnePathEndApart(t *testing.T) {
	// Both mice route up the same corridor; equal paths to one end cell
	// would cost both every step.
	got := plan(t, `{"roundId":"r3","turnNo":1,
		"mice":[{"id":"a","position":[100,1],"hp":100,"speed":5},
			{"id":"b","position":[100,1],"hp":100,"speed":5}],
		"walls":[[99,0],[101,0],[99,1],[101,1]]}`)
	a, b := got["a"], got["b"]
	if len(a) == 0 || len(b) == 0 {
		t.Fatalf("paths %v and %v, want both to move", a, b)
	}
	if a[len(a)-1][0] == b[len(b)-1][0] && a[len(a)-1][1] == b[len(b)-1][1] {
		t.Fatalf("paths %v and %v end on one cell", a, b)
	}
}

func TestAvoidsBallSweep(t *testing.T) {
	// A ball at (10,8) rolls right across row 8; the coin lies beyond it.
	// Since round 18520-fa89b5 the server sends balls without `active`:
	// such a ball took 75 HP in round 18521-02c86e, turn 357.
	for i, active := range []string{`"active":true,`, ""} {
		got := plan(t, fmt.Sprintf(`{"roundId":"r4-%d","turnNo":1,
			"mice":[{"id":"a","position":[12,10],"hp":100,"speed":5}],
			"traps":[{"type":"ball",%s"position":[10,8],
				"facing":"right"}],
			"coins":[[12,6,1]]}`, i, active))
		for _, c := range got["a"] {
			if c[1] == 8 && c[0] >= 10 && c[0] <= 14 {
				t.Fatalf("path %v crosses the ball's sweep", got["a"])
			}
		}
		if len(got["a"]) == 0 {
			t.Fatal("mouse waits instead of walking around the sweep")
		}
	}
}

func TestPrefersSeenFloorOnTies(t *testing.T) {
	// South of the exit, left and up are equally short. Up is seen floor;
	// the unseen cell on the left proved a wall in round 18510-1e793d.
	got := plan(t, `{"roundId":"r6","turnNo":1,
		"mice":[{"id":"a","position":[460,500],"hp":100,"speed":5}],
		"cells":[[460,499],[460,498]]}`)
	path := got["a"]
	if len(path) < 2 || path[0][0] != 460 || path[1][0] != 460 {
		t.Fatalf("path %v, want two steps up the seen corridor first", path)
	}
}

func TestStopsOnEnteringExitZone(t *testing.T) {
	// The 5x5 exit zone starts at y=448; any of its cells evacuates.
	got := plan(t, `{"roundId":"r7","turnNo":1,
		"mice":[{"id":"a","position":[450,445],"hp":100,"speed":5,
			"pocket":{"coins":5}}]}`)
	path := got["a"]
	if len(path) != 3 || path[2][1] != 448 {
		t.Fatalf("path %v, want 3 steps to the zone edge [450,448]", path)
	}
}

func TestMouseWithoutCheeseFetchesIt(t *testing.T) {
	// A mouse stocks one piece of cheese before the nearer coin.
	got := plan(t, `{"roundId":"r9","turnNo":1,
		"mice":[{"id":"a","position":[10,10],"hp":100,"speed":5}],
		"coins":[[11,10,1]],
		"cheese":[[10,13]]}`)
	path := got["a"]
	if len(path) != 3 || path[2][0] != 10 || path[2][1] != 13 {
		t.Fatalf("path %v, want 3 steps to the cheese at [10,13]", path)
	}
}

func TestTheLastMouseIsNotRecalled(t *testing.T) {
	// D15: a recall is our human's call, made from the viewer; the planner
	// plays the last mouse on.
	w := model.NewWorld()
	err := w.Update(json.RawMessage(`{"roundId":"r10","turnNo":1,
		"mice":[{"id":"a","position":[10,10],"hp":100,"speed":5}]}`))
	if err != nil {
		t.Fatal(err)
	}
	moves, _ := Plan(w, nil, 100*time.Millisecond)
	if moves.Recall || len(moves.Mice) != 1 {
		t.Fatalf("recall %v, %d moves; want the last mouse to walk on",
			moves.Recall, len(moves.Mice))
	}
}

func TestFollowerTrailsItsLeader(t *testing.T) {
	// D17: one column. Leader a walks to the exit and ends on [305,300];
	// b, just ahead of it, waits for it instead of walking on alone.
	got := plan(t, `{"roundId":"r12","turnNo":1,"mice":[
		{"id":"b","position":[306,300],"hp":100,"speed":5},
		{"id":"a","position":[300,300],"hp":100,"speed":5},
		{"id":"c","position":[300,302],"hp":100,"speed":5},
		{"id":"d","position":[300,304],"hp":100,"speed":5},
		{"id":"e","position":[302,302],"hp":100,"speed":5}]}`)
	a, b := got["a"], got["b"]
	if len(a) == 0 || a[len(a)-1][0] != 305 {
		t.Fatalf("leader path %v, want it to end on [305,300]", a)
	}
	if len(b) != 0 {
		t.Fatalf("follower path %v, want it to wait on [306,300]", b)
	}
}

func TestEmptyMouseLeadsTheCarrier(t *testing.T) {
	// a carries coins, so empty b leads and a follows it.
	got := plan(t, `{"roundId":"r13","turnNo":1,"mice":[
		{"id":"a","position":[296,300],"hp":100,"speed":5,
			"pocket":{"coins":5,"cheese":1}},
		{"id":"b","position":[300,300],"hp":100,"speed":5,
			"pocket":{"cheese":1}}]}`)
	a := got["a"]
	if len(a) != 5 || a[4][0] != 301 || a[4][1] != 300 {
		t.Fatalf("carrier path %v, want it to follow leader b to [301,300]", a)
	}
}

func TestLeaderWaitsForTheColumn(t *testing.T) {
	// e straggles, so leader a slows to let the column close up; once e
	// is far behind, a waits for it.
	for _, tc := range []struct {
		e     string
		steps int
	}{{"[290,300]", 5 / 2}, {"[280,300]", 0}} {
		got := plan(t, `{"roundId":"r14","turnNo":1,"mice":[
			{"id":"a","position":[300,300],"hp":100,"speed":5},
			{"id":"e","position":`+tc.e+`,"hp":100,"speed":5}]}`)
		if a := got["a"]; len(a) != tc.steps {
			t.Fatalf("e at %s: leader path %v, want %d steps", tc.e, a, tc.steps)
		}
	}
}

func TestLeaderLeavesMembersCutOffBehindAWall(t *testing.T) {
	// b and c are walled in 20 cells behind leader a, as after a teleport
	// took a across a wall, so a walks on at full pace.
	got := plan(t, `{"roundId":"r16","turnNo":1,"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5},
		{"id":"b","position":[280,300],"hp":100,"speed":5},
		{"id":"c","position":[281,300],"hp":100,"speed":5}],
		"walls":[[279,299],[280,299],[281,299],[282,299],[279,300],
			[282,300],[279,301],[280,301],[281,301],[282,301]]}`)
	if a := got["a"]; len(a) != 5 {
		t.Fatalf("leader path %v, want 5 steps", a)
	}
}

func TestFollowerTakesOnlyLootBesideTheColumn(t *testing.T) {
	// Full leader a heads for the exit; the coin lies 10 cells behind it,
	// so follower b, with a belt's room, stays in line.
	got := plan(t, `{"roundId":"r15","turnNo":1,"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5,
			"pocket":{"coins":5,"cheese":1}},
		{"id":"b","position":[300,301],"hp":100,"speed":5,
			"equipment":{"belt":1},"pocket":{"coins":5,"cheese":1}}],
		"coins":[[290,301,1]]}`)
	if b := got["b"]; len(b) > 0 && b[len(b)-1][0] < 300 {
		t.Fatalf("follower path %v leaves the column for the coin", b)
	}
}

func TestKeepsToWalkedCells(t *testing.T) {
	// D36: a mouse north of the exit: the column beside its own is walked,
	// its own is not, so with a price on a hatch it steps aside rather
	// than straight on. With none it takes the straight way.
	for _, tc := range []struct {
		hatch float64
		want  []int
	}{{32, []int{449, 400}}, {0, []int{450, 401}}} {
		w := model.NewWorld()
		state := `{"roundId":"w1","turnNo":1,
			"mice":[{"id":"a","position":[450,400],"hp":100,"speed":5}]}`
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		w.Walked = map[model.Cell]bool{}
		for y := 400; y <= 440; y++ { // short of the exit: no known way (D44)
			w.Walked[model.Cell{449, y}] = true
		}
		moves, _ := Plan(w, Preset{"hatch": tc.hatch}, 100*time.Millisecond)
		if p := moves.Mice[0].Path; p[0][0] != tc.want[0] || p[0][1] != tc.want[1] {
			t.Fatalf("hatch %v: path %v, want first step %v", tc.hatch, p,
				tc.want)
		}
	}
}

func TestPicksUpLootOnlyOnTheWay(t *testing.T) {
	// D4: the exit lies south-east. A coin 10 cells behind is left; one
	// ahead on the way is taken.
	got := plan(t, `{"roundId":"r16","turnNo":1,"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5,"pocket":{"cheese":1}}],
		"coins":[[290,300,1]]}`)
	if a := got["a"]; len(a) == 0 || a[0][0] < 300 {
		t.Fatalf("path %v turns back for the coin", a)
	}
	got = plan(t, `{"roundId":"r17","turnNo":1,"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5,"pocket":{"cheese":1}}],
		"coins":[[290,300,1],[302,301,1]]}`)
	if a := got["a"]; len(a) != 3 || a[2][0] != 302 || a[2][1] != 301 {
		t.Fatalf("path %v, want 3 steps to the coin on [302,301]", a)
	}
}

func TestLeaderStopsWaitingForAGapThatDoesNotClose(t *testing.T) {
	// e stays 20 cells behind turn after turn: a waits regroupPatience
	// turns, then walks on.
	w := model.NewWorld()
	for turn := 1; turn <= regroupPatience+1; turn++ {
		state := fmt.Sprintf(`{"roundId":"r17","turnNo":%d,"mice":[
			{"id":"a","position":[300,300],"hp":100,"speed":5},
			{"id":"e","position":[280,300],"hp":100,"speed":5}]}`, turn)
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		moves, _ := Plan(w, nil, 100*time.Millisecond)
		var a [][]int
		for _, m := range moves.Mice {
			if m.Id == "a" {
				a = m.Path
			}
		}
		if waits := turn <= regroupPatience; waits != (len(a) == 0) {
			t.Fatalf("turn %d: leader path %v, want waiting %v", turn, a, waits)
		}
	}
}

func TestLeaderWalksOnSlowlyWhileTheGapCloses(t *testing.T) {
	// e is 30 cells behind, then 25: a stands on the first turn and walks
	// on at half pace once e closes in. In round 18540-3271a9, turns
	// 843-851, a leader 23 steps from the exit stood 9 turns while its
	// mate closed from 69 cells to 19.
	w := model.NewWorld()
	for turn, e := range []int{270, 275, 280} {
		state := fmt.Sprintf(`{"roundId":"r17b","turnNo":%d,"mice":[
			{"id":"a","position":[300,300],"hp":100,"speed":5},
			{"id":"e","position":[%d,300],"hp":100,"speed":5}]}`, turn+1, e)
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		moves, _ := Plan(w, nil, 100*time.Millisecond)
		var a [][]int
		for _, m := range moves.Mice {
			if m.Id == "a" {
				a = m.Path
			}
		}
		if want := min(turn, 1) * (5 / 2); len(a) != want {
			t.Fatalf("turn %d: leader path %v, want %d steps", turn+1, a, want)
		}
	}
}

func TestCarrierNearTheExitWaitsForNoOne(t *testing.T) {
	// Leader a is 20 cells north of the exit, e 30 cells behind it with
	// more coins. With coins a walks on at full pace; empty, it waits. In
	// round 18540-3271a9, turns 843-851, a leader with 7 coins 23 cells
	// from the exit stood 9 turns for its mate, and nobody got out.
	for _, tc := range []struct {
		coins, steps int
	}{{3, 5}, {0, 0}} {
		got := plan(t, fmt.Sprintf(`{"roundId":"r17c-%d","turnNo":1,"mice":[
			{"id":"a","position":[450,430],"hp":100,"speed":5,
				"pocket":{"coins":%d}},
			{"id":"e","position":[450,400],"hp":100,"speed":5,
				"pocket":{"coins":4}}]}`,
			tc.coins, tc.coins))
		if a := got["a"]; len(a) != tc.steps {
			t.Fatalf("%d coins: leader path %v, want %d steps", tc.coins, a, tc.steps)
		}
	}
}

func TestStopsShortOfABallsSweep(t *testing.T) {
	// A ball rolls down column 452 across the mouse's way south: the
	// mouse keeps its way and stops short of the sweep.
	got := plan(t, `{"roundId":"r18","turnNo":1,
		"mice":[{"id":"a","position":[452,400],"hp":100,"speed":5}],
		"traps":[{"type":"ball","active":true,"position":[448,403],
			"facing":"right"}]}`)
	if a := got["a"]; len(a) != 2 || a[1][0] != 452 {
		t.Fatalf("path %v, want 2 steps south to [452,402]", a)
	}
	for _, c := range got["a"] {
		if c[1] == 403 && c[0] >= 448 && c[0] <= 454 {
			t.Fatalf("path %v crosses the sweep", got["a"])
		}
	}
}

func TestWayToTheExitTriesNewGround(t *testing.T) {
	// Two ways lead from a around a wall, equally long; our mice walked
	// the right one lately, so the way takes the left.
	g := grid{terrain: map[cell]model.Terrain{}, trail: map[cell]bool{}}
	for y := 300; y <= 302; y++ {
		g.terrain[cell{450, y}] = model.Wall
	}
	for y := 299; y <= 303; y++ {
		g.trail[cell{451, y}] = true
	}
	f := newField(g, exit, game.ExitRadius)
	if p := f.descend(g, cell{450, 299}, 2); p[1][0] != 449 {
		t.Fatalf("path %v, want it to go left of the wall", p)
	}
}

func TestTakesTheSafeOfTwoEqualSteps(t *testing.T) {
	// From [440,440] east and south lie equally far from the exit; a
	// ball's sweep covers the cell to the east, so the mouse steps south
	// rather than waiting (round 18513-cb8b3a, turn 804).
	g := grid{terrain: map[cell]model.Terrain{},
		hazard: map[cell]bool{{441, 440}: true}}
	f := newField(grid{terrain: g.terrain}, exit, game.ExitRadius)
	if p := f.descend(g, cell{440, 440}, 1); len(p) != 1 || p[0][1] != 441 {
		t.Fatalf("path %v, want the step south, clear of the sweep", p)
	}
}

func TestHealthyMouseLeads(t *testing.T) {
	// a has the lower ID but one hatch would kill it, so b leads toward
	// the exit and a follows.
	got := plan(t, `{"roundId":"r30","turnNo":1,"mice":[
		{"id":"a","position":[300,300],"hp":50,"speed":5,
			"pocket":{"cheese":1}},
		{"id":"b","position":[300,310],"hp":100,"speed":5,
			"pocket":{"cheese":1}}]}`)
	b := got["b"]
	if len(b) == 0 || b[len(b)-1][1] < 310 {
		t.Fatalf("b path %v walks back to a, want it to lead", b)
	}
}

func TestStopsOnABagOnTheWay(t *testing.T) {
	// From afar a bag shows only its position: it may hold a belt or a
	// dead mouse's coins, so even a full carrier ends its move on it.
	bag := `"bags":[{"position":[301,302],"coins":0,"cheese":0,"boots":0,
		"belt":0,"armor":0,"cap":0}]`
	got := plan(t, `{"roundId":"r31","turnNo":1,"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5,
			"pocket":{"coins":5,"cheese":1}}],`+bag+`}`)
	a := got["a"]
	if len(a) != 3 || a[2][0] != 301 || a[2][1] != 302 {
		t.Fatalf("path %v, want 3 steps onto the bag at [301,302]", a)
	}
	// Standing on it, the mouse has taken what it can: it walks on, and
	// does not come back for what is left.
	got = plan(t, `{"roundId":"r31","turnNo":2,"mice":[
		{"id":"a","position":[301,302],"hp":100,"speed":5,
			"pocket":{"coins":5,"cheese":1}}],`+bag+`}`)
	if a := got["a"]; len(a) != 5 {
		t.Fatalf("path %v, want 5 steps on toward the exit", a)
	}
	got = plan(t, `{"roundId":"r31","turnNo":3,"mice":[
		{"id":"a","position":[302,303],"hp":100,"speed":5,
			"pocket":{"coins":5,"cheese":1}}],`+bag+`}`)
	if a := got["a"]; len(a) != 5 {
		t.Fatalf("path %v, want 5 steps on, not back to the bag", a)
	}
}

func TestOneMouseMovesAfterAJam(t *testing.T) {
	// Round 18515-c97240, turns 156-237: the server cut four paths short
	// at a spawn room it had not shown, the mice then tied for one cell
	// and every result read "collision" with no step made. A lone mover
	// cannot tie, so its result names what stopped it.
	got := plan(t, `{"roundId":"r33","turnNo":2,"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5,
			"pocket":{"cheese":1}},
		{"id":"b","position":[300,301],"hp":100,"speed":5,
			"pocket":{"cheese":1}}],
		"moves":[
		{"mouseId":"a","action":"move","requested":5,"steps":0,
			"reason":"collision","alive":true,"position":[300,300]},
		{"mouseId":"b","action":"move","requested":5,"steps":0,
			"reason":"collision","alive":true,"position":[300,301]}]}`)
	if len(got["a"]) == 0 || len(got["b"]) != 0 {
		t.Fatalf("paths %v, want only the leader a to move", got)
	}
}

func TestFrailMouseStillLeadsFarFromTheOthers(t *testing.T) {
	// Round 18515-c97240, turns 312-318: the lead passed between two mice
	// 50 cells apart each time a hatch or a cheese moved one across half
	// HP, and the followers turned round with it. b is 40 cells from a,
	// so a keeps the lead and b walks to it.
	got := plan(t, `{"roundId":"r34","turnNo":1,"mice":[
		{"id":"a","position":[300,300],"hp":50,"speed":5,
			"pocket":{"cheese":0}},
		{"id":"b","position":[300,340],"hp":100,"speed":5,
			"pocket":{"cheese":1}}]}`)
	b := got["b"]
	if len(b) == 0 || b[len(b)-1][1] >= 340 {
		t.Fatalf("b path %v, want it to walk to a", b)
	}
}

func TestLeavesUnseenPillarCellsOnceTheMazeShowsThem(t *testing.T) {
	// The cells between four rooms are mostly walls. The exit lies
	// south-east of a mouse in the passage at [301,300], which is walled
	// to the east. South of it [301,301] is such a cell and unseen: with
	// 8 of them seen as walls nearby, the predicted map gives it 1 in 4,
	// and the mouse goes round through the room to its west.
	walls := "[302,300],[302,299]"
	for i := range 4 {
		walls += fmt.Sprintf(",[%d,309],[%d,310]", 289+4*i, 289+4*i)
	}
	got := planWith(t, predicting, `{"roundId":"r35","turnNo":1,
		"size":[901,901],"mice":[
		{"id":"a","position":[301,300],"hp":100,"speed":5,
			"pocket":{"cheese":1}}],
		"walls":[`+walls+`]}`)
	a := got["a"]
	if len(a) == 0 || a[0][0] != 300 || a[0][1] != 300 {
		t.Fatalf("path %v, want a first step west to [300,300]", a)
	}
}

func TestWalksThroughAnEnemyAndEndsOffIt(t *testing.T) {
	// The exit lies south-east. A wall closes the south, and an enemy
	// stands on the way east. A mouse walks through other mice (round
	// 18510-1e793d, turn 496), so the path crosses the enemy; a move
	// that would end on it stops a step short, as in round 18516-6b9e20,
	// turns 134-144, where three mice stood still behind an idle enemy.
	for at, steps := range map[int]int{301: 5, 305: 4} {
		got := plan(t, fmt.Sprintf(`{"roundId":"r36-%d","turnNo":1,"mice":[
			{"id":"a","position":[300,300],"hp":100,"speed":5,
				"pocket":{"cheese":1}}],
			"enemy":[{"id":"e","position":[%d,300],"hp":100}],
			"walls":[[300,301]]}`, at, at))
		a := got["a"]
		if len(a) != steps || a[len(a)-1][0] != 300+steps {
			t.Fatalf("enemy at %d: path %v, want %d steps east", at, a, steps)
		}
	}
}

func TestForgetsABallNotSeenForLong(t *testing.T) {
	// A ball seen once rolls down column 301, the mouse's only way on
	// (a wall closes the south). Unseen, its danger zone grows over the
	// whole lane; after staleBall turns the mouse crosses.
	w := model.NewWorld()
	for turn := 1; turn <= staleBall+2; turn++ {
		traps := ""
		if turn == 1 {
			traps = `"traps":[{"type":"ball","active":true,
				"position":[301,290],"facing":"down"}],`
		}
		state := fmt.Sprintf(`{"roundId":"r37","turnNo":%d,%s"mice":[
			{"id":"a","position":[300,300],"hp":100,"speed":5,
				"pocket":{"cheese":1}}],
			"walls":[[300,301]]}`, turn, traps)
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		moves, _ := Plan(w, nil, 100*time.Millisecond)
		crosses := false
		for _, m := range moves.Mice {
			for _, c := range m.Path {
				crosses = crosses || c[0] == 301
			}
		}
		if turn == 1 {
			continue // seen this turn, its sweep ends at [301,296]
		}
		if want := turn > staleBall+1; crosses != want {
			t.Fatalf("turn %d: crosses the lane %v, want %v", turn, crosses, want)
		}
	}
}

func TestExitIsTheCentreOfTheMap(t *testing.T) {
	// On a map of 823 cells the exit zone is the 5×5 square round
	// [411,411]: the mouse stops on entering it.
	got := plan(t, `{"roundId":"r38","turnNo":1,"size":[823,823],"mice":[
		{"id":"a","position":[405,411],"hp":100,"speed":5,
			"pocket":{"cheese":1}}]}`)
	a := got["a"]
	if len(a) != 4 || a[3][0] != 409 || a[3][1] != 411 {
		t.Fatalf("path %v, want 4 steps east to [409,411]", a)
	}
}

func TestFollowerStaysOffAWaitingLeader(t *testing.T) {
	// Round 18516-6b9e20, turns 639–735: a ball's lane closed the
	// leader's only way on, so it waited. Its follower sent a path onto
	// the leader's cell each turn, the server answered "collision", and
	// the jam rule then held the three others too.
	// Walls beside b close the way back: a mouse's own cell is known floor
	// (ModelZone: 6f7e56a), and D18 leaves the step west of it.
	got := plan(t, `{"roundId":"r39","turnNo":1,"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5,
			"pocket":{"cheese":1}},
		{"id":"b","position":[299,300],"hp":100,"speed":5,
			"pocket":{"cheese":1}}],
		"traps":[{"type":"ball","active":true,
			"position":[301,297],"facing":"down"}],
		"cells":[[300,300]],"walls":[[300,301],[300,299],
			[299,301],[299,299]]}`)
	if len(got["a"]) != 0 || len(got["b"]) != 0 {
		t.Fatalf("paths %v, want both mice to stand", got)
	}
}

func TestLoneMoverAfterAJamEndsOffItsMates(t *testing.T) {
	// The same round, turns 780–796: after the jam, b alone was sent
	// onto the cell of c, which the jam rule held in place.
	got := plan(t, `{"roundId":"r40","turnNo":2,"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5,
			"pocket":{"cheese":1}},
		{"id":"b","position":[298,300],"hp":100,"speed":5,
			"pocket":{"cheese":1}},
		{"id":"c","position":[299,300],"hp":100,"speed":5,
			"pocket":{"cheese":1}}],
		"traps":[{"type":"ball","active":true,
			"position":[301,297],"facing":"down"}],
		"walls":[[300,301],[300,299],[299,301],[299,299]],
		"moves":[
		{"mouseId":"b","action":"move","requested":1,"steps":0,
			"reason":"collision","alive":true,"position":[298,300]}]}`)
	for id, path := range got {
		for _, c := range path {
			if c[1] == 300 && c[0] >= 298 && c[0] <= 300 {
				t.Fatalf("%s is sent to %v, a mate's cell", id, c)
			}
		}
	}
}

func TestCheeseGoesToTheWoundedMouse(t *testing.T) {
	// Both mice have no cheese, and the healthy leader a is nearer to
	// the only piece. It is kept for b, which cannot heal without it.
	got := plan(t, `{"roundId":"r41","turnNo":1,"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5},
		{"id":"b","position":[298,300],"hp":50,"speed":5}],
		"cheese":[[301,301]]}`)
	end := func(id string) []int {
		if p := got[id]; len(p) > 0 {
			return p[len(p)-1]
		}
		return nil
	}
	if e := end("a"); e != nil && e[0] == 301 && e[1] == 301 {
		t.Fatalf("healthy a ends on the cheese: %v", got["a"])
	}
	if e := end("b"); e == nil || e[0] != 301 || e[1] != 301 {
		t.Fatalf("b's path %v, want it to end on the cheese", got["b"])
	}
}

func TestFrailMouseLeavesTheWayForCheese(t *testing.T) {
	// The exit lies south-east and the cheese 20 cells north-west, far
	// over lootDetour and lootNear, both inside ring 2. A healthy mouse
	// walks on; one at half HP fetches it, since the next hatch would kill
	// it.
	for hp, fetch := range map[int]bool{100: false, 50: true} {
		// A round each: D26 keeps the cheese one chose.
		got := plan(t, fmt.Sprintf(`{"roundId":"r42-%d","turnNo":1,"mice":[
			{"id":"a","position":[350,350],"hp":%d,"speed":5}],
			"cheese":[[340,340]]}`, hp, hp))
		a := got["a"]
		if len(a) == 0 {
			t.Fatalf("hp %d: no path", hp)
		}
		e := a[len(a)-1]
		if toCheese := e[0]+e[1] < 700; toCheese != fetch {
			t.Fatalf("hp %d: path %v, fetch want %v", hp, a, fetch)
		}
	}
}

func TestTakesASecondCheeseBesideTheWay(t *testing.T) {
	// The mouse holds one piece and has room for two; another lies two
	// cells off its way to the exit. A full pocket walks past.
	for held, fetch := range map[int]bool{1: true, 2: false} {
		got := plan(t, fmt.Sprintf(`{"roundId":"r44","turnNo":1,"mice":[
			{"id":"a","position":[300,300],"hp":100,"speed":5,
				"pocket":{"cheese":%d}}],
			"cheese":[[299,301]]}`, held))
		a := got["a"]
		if len(a) == 0 {
			t.Fatalf("holding %d: no path", held)
		}
		e := a[len(a)-1]
		if on := e[0] == 299 && e[1] == 301; on != fetch {
			t.Fatalf("holding %d: path %v, fetch want %v", held, a, fetch)
		}
	}
}

func TestWalksToACoinItNoLongerSees(t *testing.T) {
	// Sight is the forward half only: the coin seen on turn 1 is not in
	// the state of turn 2, and the mouse still ends its move on it.
	w := model.NewWorld()
	var moves game.Moves
	for _, state := range []string{
		`{"roundId":"r50","turnNo":1,"mice":[
			{"id":"a","position":[300,300],"hp":100,"speed":5,
				"pocket":{"cheese":2}}],"coins":[[308,302]]}`,
		`{"roundId":"r50","turnNo":2,"mice":[
			{"id":"a","position":[305,300],"hp":100,"speed":5,
				"pocket":{"cheese":2}}]}`,
	} {
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		moves, _ = Plan(w, nil, 100*time.Millisecond)
	}
	if len(moves.Mice) != 1 {
		t.Fatalf("%d moves, want 1", len(moves.Mice))
	}
	path := moves.Mice[0].Path
	if e := path[len(path)-1]; e[0] != 308 || e[1] != 302 {
		t.Fatalf("path %v, want it to end on the coin at [308,302]", path)
	}
}

func TestForgetsLootGoneFromACellInSight(t *testing.T) {
	// Round 18541-ad903c, turns 239-252: mouse 710d walked 14 turns to
	// cheese at [802,371] seen on turns 2-3 and seen gone on turn 227.
	// Here the loot is seen on turn 1 five cells behind the mouse; on
	// turn 2 its cell is in sight and empty, so the mouse heads on.
	for i, loot := range []string{`,"cheese":[[295,300,1]]`,
		`,"coins":[[295,300,1]]`, `,"bags":[{"position":[295,300]}]`} {
		w := model.NewWorld()
		var moves game.Moves
		for turn, listed := range []string{loot, ""} {
			state := fmt.Sprintf(`{"roundId":"r60-%d","turnNo":%d,"mice":[
				{"id":"a","position":[300,300],"hp":100,"speed":5}],
				"cells":[[295,300],[296,300]]%s}`, i, turn+1, listed)
			if err := w.Update(json.RawMessage(state)); err != nil {
				t.Fatal(err)
			}
			moves, _ = Plan(w, nil, 100*time.Millisecond)
		}
		if len(moves.Mice) != 1 || len(moves.Mice[0].Path) == 0 {
			t.Fatalf("%s: moves %+v, want a to move", loot, moves.Mice)
		}
		path := moves.Mice[0].Path
		if e := path[len(path)-1]; e[0] < 300 {
			t.Errorf("%s: path %v, want it to leave the gone loot behind",
				loot, path)
		}
	}
}

func TestMemberFarBehindTakesLootBesideIt(t *testing.T) {
	// b is 80 cells behind its leader a. The coin and the bag beside b
	// are far from a, and one move from b: it takes the bag first (D2),
	// then the coin.
	for round, tc := range []struct {
		loot string
		want []int
	}{
		{`"coins":[[299,300]],"bags":[{"position":[300,298]}]`, []int{300, 298}},
		{`"coins":[[299,300]]`, []int{299, 300}},
	} {
		loot, want := tc.loot, tc.want
		got := plan(t, fmt.Sprintf(`{"roundId":"r51-%d","turnNo":1,"mice":[
			{"id":"a","position":[340,340],"hp":100,"speed":5,
				"pocket":{"cheese":2}},
			{"id":"b","position":[300,300],"hp":100,"speed":5,
				"pocket":{"cheese":2}}],%s}`, round, loot))
		b := got["b"]
		if len(b) == 0 {
			t.Fatalf("%s: b does not move", loot)
		}
		if e := b[len(b)-1]; e[0] != want[0] || e[1] != want[1] {
			t.Fatalf("%s: b's path %v, want it to end on %v", loot, b, want)
		}
	}
}

func TestComesBackForAMatesBody(t *testing.T) {
	// D21: b dies on a hatch at [299,200] carrying 3 coins, 9 cells
	// behind a, away from the exit. A mouse with room comes back for
	// them while the hatch rests; one with a full pocket walks on, and
	// so does one still 9 cells away with one turn of rest left.
	for i, tc := range []struct {
		coins, turn int
		back        bool
	}{{0, 2, true}, {5, 2, false}, {0, 5, false}} {
		a := fmt.Sprintf(`{"id":"a","position":[308,200],"hp":100,
			"speed":5,"pocket":{"cheese":2,"coins":%d}}`, tc.coins)
		states := []string{
			fmt.Sprintf(`{"roundId":"r52-%d","turnNo":1,"mice":[%s,
				{"id":"b","position":[300,200],"hp":50,"speed":5,
				"pocket":{"coins":3}}]}`, i, a),
			fmt.Sprintf(`{"roundId":"r52-%d","turnNo":2,"mice":[%s],
				"moves":[{"mouseId":"b","position":[299,200],
				"reason":"trap"}]}`, i, a),
		}
		if tc.turn > 2 {
			states = append(states, fmt.Sprintf(`{"roundId":"r52-%d",
				"turnNo":%d,"mice":[%s]}`, i, tc.turn, a))
		}
		w := model.NewWorld()
		var moves game.Moves
		for _, state := range states {
			if err := w.Update(json.RawMessage(state)); err != nil {
				t.Fatal(err)
			}
			moves, _ = Plan(w, nil, 100*time.Millisecond)
		}
		if len(moves.Mice) != 1 || len(moves.Mice[0].Path) == 0 {
			t.Fatalf("case %d: moves %+v, want a to move", i, moves.Mice)
		}
		path := moves.Mice[0].Path
		if back := path[len(path)-1][0] < 308; back != tc.back {
			t.Fatalf("case %d: path %v, back want %v", i, path, tc.back)
		}
	}
}

func TestMouseWithACapLeads(t *testing.T) {
	// Both are empty, so a would lead by its ID. b wears a cap, which
	// takes one trap's damage: b leads and a follows it.
	for capOn, want := range map[int]string{0: "a: exit", 1: "b: exit"} {
		w := model.NewWorld()
		err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"r53-%d",
			"turnNo":1,"mice":[
			{"id":"a","position":[296,300],"hp":100,"speed":5,
				"pocket":{"cheese":1}},
			{"id":"b","position":[300,300],"hp":100,"speed":5,
				"pocket":{"cheese":1},"equipment":{"cap":%d}}]}`,
			capOn, capOn)))
		if err != nil {
			t.Fatal(err)
		}
		_, debug := Plan(w, nil, 100*time.Millisecond)
		if !strings.Contains(debug.Note, want) {
			t.Fatalf("cap %d: note %q, want %q", capOn, debug.Note, want)
		}
	}
}

func TestWalksOnBesideAWallSeenToStart(t *testing.T) {
	// Round 18521-02c86e, turns 269-272: a column walked up a corridor
	// with a wall on its east side, of which it saw only the cells beside
	// it. The leader stood to the north-east, so each turn the followers
	// turned east into the first unseen cell of that wall and lost the
	// rest of the move. The wall seen at [301,299] and [301,300] probably
	// runs on beside the seen floor (the predicted map gives the next
	// cells 1 in 5), so the follower keeps to the corridor.
	var cells []string
	for y := 290; y <= 300; y++ {
		for x := 298; x <= 300; x++ {
			cells = append(cells, fmt.Sprintf("[%d,%d]", x, y))
		}
	}
	got := planWith(t, predicting, fmt.Sprintf(`{"roundId":"r41",
		"turnNo":1,"size":[901,901],"mice":[
		{"id":"a","position":[307,286],"hp":100,"speed":5,
			"pocket":{"cheese":1}},
		{"id":"b","position":[300,300],"hp":100,"speed":5,
			"pocket":{"cheese":1}}],
		"cells":[%s],"walls":[[301,299],[301,300]]}`,
		strings.Join(cells, ",")))
	b := got["b"]
	if len(b) != 5 {
		t.Fatalf("b's path %v, want 5 steps", b)
	}
	for _, c := range b {
		if c[0] == 301 {
			t.Fatalf("b's path %v turns into the wall's line", b)
		}
	}
}

func TestLeavesASweepBeforeHealing(t *testing.T) {
	// Round 18521-02c86e, turn 827: two mice at 25 HP ate cheese on the
	// lane of the ball that had just hit them, and it crushed both.
	w := model.NewWorld()
	err := w.Update(json.RawMessage(`{"roundId":"r60","turnNo":1,
		"mice":[{"id":"a","position":[52,50],"hp":25,"speed":5,
			"pocket":{"cheese":1}}],
		"traps":[{"type":"ball","position":[50,50],"facing":"right"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	moves, _ := Plan(w, nil, 100*time.Millisecond)
	if len(moves.Mice) != 1 || len(moves.Mice[0].Path) == 0 {
		t.Fatalf("moves %+v, want a step off the lane", moves.Mice)
	}
	for _, c := range moves.Mice[0].Path {
		if c[1] == 50 {
			t.Fatalf("path %v stays on the ball's lane", moves.Mice[0].Path)
		}
	}
}

func TestBlockedMemberStepsOffASweep(t *testing.T) {
	// Same round, turn 795: a member stood on a ball's sweep and the
	// cell it followed its leader to was taken, so it stood and was hit.
	// Here the leader a is walled in on the cell b would step to.
	got := plan(t, `{"roundId":"r61","turnNo":1,
		"mice":[{"id":"a","position":[51,52],"hp":100,"speed":5},
			{"id":"b","position":[52,52],"hp":100,"speed":5}],
		"walls":[[50,52],[51,51],[51,53]],
		"traps":[{"type":"ball","position":[52,49],"facing":"down"}]}`)
	path := got["b"]
	if len(path) == 0 {
		t.Fatal("b stands on the ball's sweep")
	}
	if end := path[len(path)-1]; end[0] == 52 {
		t.Fatalf("path %v ends on the ball's lane", path)
	}
}

func TestMemberKeepsToWalkedCells(t *testing.T) {
	// Same round: 15 of 34 hatch falls were members off the cells their
	// leader had tried. The leader a went round by column 449; the member
	// b follows it there rather than straight down its own column.
	w := model.NewWorld()
	err := w.Update(json.RawMessage(`{"roundId":"r62","turnNo":1,
		"mice":[{"id":"a","position":[450,410],"hp":100,"speed":5},
			{"id":"b","position":[450,400],"hp":100,"speed":5}]}`))
	if err != nil {
		t.Fatal(err)
	}
	w.Walked = map[model.Cell]bool{}
	for y := 400; y <= 410; y++ {
		w.Walked[model.Cell{449, y}] = true
	}
	moves, _ := Plan(w, Preset{"hatch": 32}, 100*time.Millisecond)
	for _, m := range moves.Mice {
		if m.Id == "b" && (len(m.Path) == 0 || m.Path[0][0] != 449) {
			t.Fatalf("b walks %v, want its first step onto column 449",
				m.Path)
		}
	}
}

func TestWalksToAWaypointUntilItArrives(t *testing.T) {
	// Our human sends the squad west along row 300, away from the exit at
	// [450,450]. The order ends once a mouse stands on the cell, and
	// one for another round is dropped.
	w := model.NewWorld()
	step := func(round string, x int) (game.Moves, Debug) {
		err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":%q,
			"turnNo":1,"mice":[{"id":"a","position":[%d,300],"hp":100,
			"speed":5}]}`, round, x)))
		if err != nil {
			t.Fatal(err)
		}
		return Plan(w, nil, 100*time.Millisecond)
	}
	SetWaypoint("r64", cell{290, 300}, nil)
	moves, debug := step("r64", 300)
	if p := moves.Mice[0].Path; len(p) != 5 || p[4][0] != 295 ||
		len(debug.Waypoint) != 2 || debug.Waypoint[0] != 290 {
		t.Fatalf("path %v, debug %+v: want 5 steps west", p, debug)
	}
	moves, debug = step("r64", 290)
	if p := moves.Mice[0].Path; p[0][0] < 290 || debug.Waypoint != nil ||
		!strings.Contains(debug.Note, "waypoint [290,300] reached") {
		t.Fatalf("path %v, debug %+v: want the way to the exit", p, debug)
	}
	SetWaypoint("r64", cell{290, 300}, nil)
	if _, debug = step("r65", 300); debug.Waypoint != nil ||
		!strings.Contains(debug.Note, "dropped") {
		t.Fatalf("debug %+v: want the other round's order dropped", debug)
	}
	// The standing order given again is cancelled; a third click orders.
	SetWaypoint("r65", cell{290, 300}, nil)
	SetWaypoint("r65", cell{290, 300}, nil)
	if _, debug = step("r65", 300); debug.Waypoint != nil ||
		!strings.Contains(debug.Note, "waypoint [290,300] cancelled") {
		t.Fatalf("debug %+v: want the order cancelled", debug)
	}
	SetWaypoint("r65", cell{290, 300}, nil)
	if _, debug = step("r65", 300); len(debug.Waypoint) != 2 ||
		strings.Contains(debug.Note, "cancelled") {
		t.Fatalf("debug %+v: want the order standing again", debug)
	}
	SetWaypoint("r65", cell{290, 300}, nil)
}

func TestLoneMoverWalksRoundItsMates(t *testing.T) {
	// Round 18522-7a4240, turns 360-481: after a jam the leader a moved
	// alone through its mate b, standing one cell ahead. The server cut
	// the path at a wall it had not shown, the cell left was b's, and a
	// lost every step again for 122 turns. It walks round b instead.
	got := plan(t, `{"roundId":"r65","turnNo":2,"mice":[
		{"id":"a","position":[450,300],"hp":100,"speed":5},
		{"id":"b","position":[450,301],"hp":100,"speed":5}],
		"moves":[
		{"mouseId":"a","action":"move","requested":5,"steps":0,
			"reason":"collision","alive":true,"position":[450,300]},
		{"mouseId":"b","action":"move","requested":5,"steps":0,
			"reason":"collision","alive":true,"position":[450,301]}]}`)
	if len(got["a"]) == 0 || len(got["b"]) != 0 {
		t.Fatalf("paths %v, want only the leader a to move", got)
	}
	for _, c := range got["a"] {
		if c[0] == 450 && c[1] == 301 {
			t.Fatalf("path %v crosses the standing mate", got["a"])
		}
	}
}

func TestAWaypointOverridesPresetAndLootButNotHealing(t *testing.T) {
	// A mouse with a coin one cell aside walks straight to the waypoint,
	// whatever the preset; a wounded one with cheese eats first.
	for _, p := range []Preset{eating,
		{"frontier": 20, "eatAhead": 75, "eatAnywhere": 50}} {
		w := model.NewWorld()
		err := w.Update(json.RawMessage(`{"roundId":"r66","turnNo":1,
			"mice":[{"id":"a","position":[300,300],"hp":100,"speed":5,
				"pocket":{"cheese":1}},
				{"id":"b","position":[302,300],"hp":75,"speed":5,
				"pocket":{"cheese":1}}],
			"coins":[[299,301]]}`))
		if err != nil {
			t.Fatal(err)
		}
		SetWaypoint("r66", cell{290, 300}, nil)
		moves, _ := Plan(w, p, 100*time.Millisecond)
		SetWaypoint("", cell{}, nil)
		if _, debug := Plan(w, p, 100*time.Millisecond); !strings.Contains(
			debug.Note, "waypoint [0,0] dropped") {
			t.Fatalf("preset %v: note %q, want the dropped order named",
				p, debug.Note)
		}
		if len(moves.Mice) != 2 || len(moves.Mice[0].Path) != 5 ||
			moves.Mice[0].Path[4][0] != 295 ||
			moves.Mice[0].Path[4][1] != 300 || moves.Mice[1].Heal != 1 {
			t.Fatalf("preset %v: moves %+v, want a 5 steps west along "+
				"row 300 and b eating", p, moves.Mice)
		}
	}
}

func TestMembersKeepAGapInTheColumn(t *testing.T) {
	// D23: a leads toward the exit with b and c in file behind it; with
	// gap 2 each leaves two empty cells before the mouse ahead.
	for _, tc := range []struct {
		gap  float64
		want map[string]int
	}{
		{0, map[string]int{"a": 405, "b": 404, "c": 403}},
		{2, map[string]int{"a": 405, "b": 402, "c": 399}},
	} {
		w := model.NewWorld()
		err := w.Update(json.RawMessage(`{"roundId":"r70","turnNo":1,
			"mice":[{"id":"a","position":[450,400],"hp":100,"speed":5},
				{"id":"b","position":[450,399],"hp":100,"speed":5},
				{"id":"c","position":[450,398],"hp":100,"speed":5}]}`))
		if err != nil {
			t.Fatal(err)
		}
		moves, _ := Plan(w, Preset{"gap": tc.gap}, 100*time.Millisecond)
		if len(moves.Mice) != 3 {
			t.Fatalf("gap %v: moves %+v, want three", tc.gap, moves.Mice)
		}
		for _, m := range moves.Mice {
			if end := m.Path[len(m.Path)-1]; end[1] != tc.want[m.Id] {
				t.Fatalf("gap %v: %s walks %v, want its end on row %d",
					tc.gap, m.Id, m.Path, tc.want[m.Id])
			}
		}
	}
}

func TestFittestMouseLeads(t *testing.T) {
	// D17: of mice close together the one with most HP leads, and of
	// those the one with most cheese: b, though a has the lower ID and c
	// more cheese.
	w := model.NewWorld()
	err := w.Update(json.RawMessage(`{"roundId":"r71","turnNo":1,
		"mice":[{"id":"a","position":[450,400],"hp":100,"speed":5},
			{"id":"b","position":[450,399],"hp":100,"speed":5,
			"pocket":{"cheese":1}},
			{"id":"c","position":[450,398],"hp":70,"speed":5}]}`))
	if err != nil {
		t.Fatal(err)
	}
	_, debug := Plan(w, nil, 100*time.Millisecond)
	if !strings.Contains(debug.Note, "b: exit") ||
		!strings.Contains(debug.Note, "a: follow") {
		t.Fatalf("note %q, want b to lead and a to follow", debug.Note)
	}
}

func TestComesBackForACapInABag(t *testing.T) {
	// A bag one of ours has stood on shows a cap alone: a mouse without
	// one ends its move on it, a mouse wearing one walks on.
	for capOn, steps := range map[int]int{0: 3, 1: 5} {
		got := plan(t, fmt.Sprintf(`{"roundId":"r77-%d","turnNo":1,"mice":[
			{"id":"a","position":[300,300],"hp":100,"speed":5,
			"pocket":{"coins":5,"cheese":2},"equipment":{"cap":%d}}],
			"bags":[{"position":[301,302],"cap":1}]}`, capOn, capOn))
		if a := got["a"]; len(a) != steps {
			t.Fatalf("cap %d: path %v, want %d steps", capOn, a, steps)
		}
	}
}

func TestMostGearedMouseLeads(t *testing.T) {
	// D17: b wears two pieces and leads, though a has more HP and c wears
	// a cap alone.
	w := model.NewWorld()
	err := w.Update(json.RawMessage(`{"roundId":"r74","turnNo":1,
		"mice":[{"id":"a","position":[450,400],"hp":100,"speed":5,
			"pocket":{"cheese":1}},
			{"id":"b","position":[450,399],"hp":100,"speed":5,
			"pocket":{"cheese":1},"equipment":{"armor":1,"boots":1}},
			{"id":"c","position":[450,398],"hp":100,"speed":5,
			"pocket":{"cheese":1},"equipment":{"cap":1}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	_, debug := Plan(w, nil, 100*time.Millisecond)
	if !strings.Contains(debug.Note, "b: exit") ||
		!strings.Contains(debug.Note, "a: follow") ||
		!strings.Contains(debug.Note, "c: follow") {
		t.Fatalf("note %q, want b to lead a and c", debug.Note)
	}
}

func TestMouseTheNextHatchKillsLeadsNoOne(t *testing.T) {
	// D17, after round 18538-1751b2, turns 210 and 497: a leader at 25
	// and at 50 HP wearing more gear than its healthy mates close behind
	// died on a hatch. a wears two pieces but one hatch kills it, so b
	// leads; c, at half HP but wearing a cap, survives one and leads b.
	for _, tc := range []struct{ c, lead string }{
		{`"hp":50`, "b"},
		{`"hp":50,"equipment":{"cap":1}`, "c"},
	} {
		w := model.NewWorld()
		err := w.Update(json.RawMessage(`{"roundId":"r100","turnNo":1,
			"mice":[{"id":"a","position":[450,400],"hp":50,"speed":5,
				"equipment":{"armor":1,"boots":1}},
				{"id":"b","position":[450,394],"hp":100,"speed":5},
				{"id":"c","position":[450,388],` + tc.c + `,"speed":5}]}`))
		if err != nil {
			t.Fatal(err)
		}
		_, debug := Plan(w, nil, 100*time.Millisecond)
		if !strings.Contains(debug.Note, tc.lead+": exit") {
			t.Fatalf("note %q, want %s to lead", debug.Note, tc.lead)
		}
	}
}

func TestCheeseGoesToTheMostGearedOfEquals(t *testing.T) {
	// Both mice are at 50 HP with no cheese, and a is nearer the only
	// piece. It is kept for b, which wears armour.
	got := plan(t, `{"roundId":"r75","turnNo":1,"mice":[
		{"id":"a","position":[300,300],"hp":50,"speed":5},
		{"id":"b","position":[298,300],"hp":50,"speed":5,
			"equipment":{"armor":1}}],
		"cheese":[[301,301]]}`)
	if p := got["a"]; len(p) > 0 && p[len(p)-1][0] == 301 &&
		p[len(p)-1][1] == 301 {
		t.Fatalf("a ends on the cheese: %v", p)
	}
	if p := got["b"]; len(p) == 0 || p[len(p)-1][0] != 301 ||
		p[len(p)-1][1] != 301 {
		t.Fatalf("b's path %v, want it to end on the cheese", p)
	}
}

func TestSplitMemberWalksToTheWaypointItself(t *testing.T) {
	// Round 18525-68941e, turn 416: a teleport took the leader a off
	// while b stood by the waypoint. With no floor known between them b
	// walks to the waypoint itself and a does not slow for it; with the
	// floor of row 300 seen, b follows a and a slows.
	var row []string
	for x := 296; x <= 306; x++ {
		row = append(row, fmt.Sprintf("[%d,300]", x))
	}
	for _, tc := range []struct {
		cells string
		split bool
	}{{"", true}, {strings.Join(row, ","), false}} {
		w := model.NewWorld()
		err := w.Update(json.RawMessage(`{"roundId":"r71","turnNo":1,
			"mice":[{"id":"a","position":[296,300],"hp":100,"speed":5},
				{"id":"b","position":[306,300],"hp":100,"speed":5}],
			"cells":[` + tc.cells + `]}`))
		if err != nil {
			t.Fatal(err)
		}
		SetWaypoint("r71", cell{306, 310}, nil)
		moves, _ := Plan(w, nil, 100*time.Millisecond)
		SetWaypoint("", cell{}, nil)
		if len(moves.Mice) != 2 {
			t.Fatalf("split %v: moves %+v, want two", tc.split, moves.Mice)
		}
		a, b := moves.Mice[0].Path, moves.Mice[1].Path
		end := b[len(b)-1]
		if alone := end[0] == 306 && end[1] == 305; alone != tc.split ||
			(len(a) == 5) != tc.split {
			t.Fatalf("split %v: a walks %v and b %v", tc.split, a, b)
		}
	}
}

func TestABallsSweepCutsNoMemberOff(t *testing.T) {
	// Round 18525-68941e, turns 444-498: the leader a stood in a pocket
	// whose only way out crossed a ball's lane. While the sweep covered
	// that cell b counted as cut off and walked away toward the exit,
	// south-east. It walks toward a instead.
	got := plan(t, `{"roundId":"r72","turnNo":1,"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5},
		{"id":"b","position":[300,310],"hp":100,"speed":5}],
		"walls":[[299,300],[301,300],[300,301]],
		"traps":[{"type":"ball","position":[297,299],"facing":"right"}]}`)
	b := got["b"]
	if len(b) == 0 || b[len(b)-1][1] >= 310 || b[len(b)-1][0] > 302 {
		t.Fatalf("b walks %v, want it to walk north toward a", b)
	}
}

func TestLeavesACellBetweenTwoWalls(t *testing.T) {
	// The exit lies due south. [450,301] is unseen between two seen
	// walls: no way in this maze is one cell wide, so the mouse walks
	// round it (round 18525-68941e, turn 831).
	got := plan(t, `{"roundId":"r73","turnNo":1,"mice":[
		{"id":"a","position":[450,300],"hp":100,"speed":5,
			"pocket":{"cheese":1}}],
		"walls":[[449,301],[451,301]]}`)
	a := got["a"]
	if len(a) == 0 {
		t.Fatal("the mouse stands")
	}
	for _, c := range a {
		if c[0] == 450 && c[1] == 301 {
			t.Fatalf("path %v goes between the two walls", a)
		}
	}
}

func TestLeavesAStepThroughAOneCellGap(t *testing.T) {
	// The exit lies due south. A wall stands west of the unseen
	// [450,301] and another east of the mouse's own cell, so the step
	// south squeezes through a gap one cell wide, which the predicted map
	// gives 1 in 8: the mouse walks round (round 18528-fa04ec, turn 76,
	// [376,41]).
	got := planWith(t, predicting, `{"roundId":"r76","turnNo":1,
		"size":[901,901],"mice":[
		{"id":"a","position":[450,300],"hp":100,"speed":5,
			"pocket":{"cheese":1}}],
		"cells":[[450,300]],"walls":[[449,301],[451,300]]}`)
	a := got["a"]
	if len(a) == 0 {
		t.Fatal("the mouse stands")
	}
	for _, c := range a {
		if c[0] == 450 && c[1] == 301 {
			t.Fatalf("path %v squeezes through the gap", a)
		}
	}
}

func TestFetchesCloseCheeseAndBagsOffTheWay(t *testing.T) {
	// D24. The exit lies south-east; the loot lies 8 cells north-west,
	// off the way, outside ring 2 (D41). A mouse with room for cheese
	// fetches the piece, before the bag; one with a full pocket fetches the bag.
	for held, want := range map[int][2]int{1: {296, 196}, 2: {297, 195}} {
		got := plan(t, fmt.Sprintf(`{"roundId":"r60-%d","turnNo":1,"mice":[
			{"id":"a","position":[300,200],"hp":100,"speed":5,
				"pocket":{"cheese":%d}},
			{"id":"b","position":[300,199],"hp":100,"speed":5,
				"pocket":{"cheese":2},"equipment":{"cap":1}}],
			"cheese":[[296,196]],
			"bags":[{"position":[297,195],"cap":1}]}`, held, held))
		a := got["a"]
		if len(a) == 0 {
			t.Fatalf("held %d: no path", held)
		}
		e := a[len(a)-1]
		if abs(e[0]-want[0])+abs(e[1]-want[1]) >= 8 {
			t.Fatalf("held %d: path %v, want one towards %v", held, a, want)
		}
	}
}

func TestRemembersCheeseOutOfSight(t *testing.T) {
	// D24. The piece seen on turn 1 is not in the state of turn 2: the
	// mouse has turned from it. It still goes there.
	plan(t, `{"roundId":"r61","turnNo":1,"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5}],
		"cheese":[[296,296]]}`)
	a := plan(t, `{"roundId":"r61","turnNo":2,"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5}]}`)["a"]
	if len(a) == 0 || a[len(a)-1][0]+a[len(a)-1][1] >= 600 {
		t.Fatalf("path %v, want one towards the remembered piece", a)
	}
	// Standing on its cell with nothing in sight there forgets it.
	plan(t, `{"roundId":"r61","turnNo":3,"mice":[
		{"id":"a","position":[296,296],"hp":100,"speed":5}]}`)
	a = plan(t, `{"roundId":"r61","turnNo":4,"mice":[
		{"id":"a","position":[297,297],"hp":100,"speed":5}]}`)["a"]
	if len(a) == 0 || a[len(a)-1][0]+a[len(a)-1][1] <= 594 {
		t.Fatalf("path %v, want one away from the piece that is gone", a)
	}
}

func TestFollowerKeepsToSeenFloor(t *testing.T) {
	// Round 18529-a773f4, turn 41. The straight way to the leader a is
	// two unseen cells; the way over seen floor is one cell longer.
	b := plan(t, `{"roundId":"r62","turnNo":1,"mice":[
		{"id":"a","position":[303,300],"hp":100,"speed":5,
			"pocket":{"cheese":2},"equipment":{"cap":1}},
		{"id":"b","position":[300,300],"hp":100,"speed":5,
			"pocket":{"cheese":2},"equipment":{"cap":1}}],
		"cells":[[300,301],[301,301],[302,301],[303,301]]}`)["b"]
	if len(b) == 0 {
		t.Fatal("b stands")
	}
	for _, c := range b {
		if c[1] == 300 && (c[0] == 301 || c[0] == 302) {
			t.Fatalf("path %v crosses unseen cells", b)
		}
	}
}

func TestKeepsACoinThatFallsOffTheWay(t *testing.T) {
	// D26: on turn 1 the coin lies on the way to the exit. On turn 2
	// walls seen since put it far off the way from where the mouse stands,
	// yet the way to it is no longer: the mouse keeps walking to it. In
	// round 18531-a8b623, turns 373-432, the leader stepped between a coin
	// and the exit for 60 turns.
	var walls []string
	for y := 0; y <= 320; y++ {
		walls = append(walls, fmt.Sprintf("[313,%d]", y))
	}
	for x := 200; x <= 312; x++ {
		walls = append(walls, fmt.Sprintf("[%d,301]", x))
	}
	w := model.NewWorld()
	var d Debug
	for _, state := range []string{
		`{"roundId":"r80","turnNo":1,"mice":[
			{"id":"a","position":[300,300],"hp":100,"speed":5,
				"pocket":{"cheese":2}}],"coins":[[312,300,1]]}`,
		`{"roundId":"r80","turnNo":2,"mice":[
			{"id":"a","position":[305,300],"hp":100,"speed":5,
				"pocket":{"cheese":2}}],"coins":[[312,300,1]],
			"walls":[` + strings.Join(walls, ",") + `]}`,
	} {
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		_, d = Plan(w, nil, 100*time.Millisecond)
	}
	if !strings.HasPrefix(d.Note, "a: coin [312,300]") {
		t.Fatalf("note %q, want it to keep walking to the coin", d.Note)
	}
}

func TestLeavesACoinWhoseWayGrewLonger(t *testing.T) {
	// D26: on turn 2 a wall seen since makes the way to the coin longer
	// than on turn 1. The coin still lies on the way to the exit, round
	// the wall, but the mouse drops it and does not take it up again.
	var walls []string
	for y := 295; y <= 301; y++ {
		walls = append(walls, fmt.Sprintf("[304,%d]", y))
	}
	w := model.NewWorld()
	var d Debug
	for _, state := range []string{
		`{"roundId":"r81","turnNo":1,"mice":[
			{"id":"a","position":[300,300],"hp":100,"speed":5,
				"pocket":{"cheese":2}}],"coins":[[306,300,1]]}`,
		`{"roundId":"r81","turnNo":2,"mice":[
			{"id":"a","position":[301,300],"hp":100,"speed":5,
				"pocket":{"cheese":2}}],"coins":[[306,300,1]],
			"walls":[` + strings.Join(walls, ",") + `]}`,
		`{"roundId":"r81","turnNo":3,"mice":[
			{"id":"a","position":[301,302],"hp":100,"speed":5,
				"pocket":{"cheese":2}}],"coins":[[306,300,1]]}`,
	} {
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		_, d = Plan(w, nil, 100*time.Millisecond)
		if strings.Contains(state, `"turnNo":1`) &&
			!strings.HasPrefix(d.Note, "a: coin [306,300]") {
			t.Fatalf("turn 1: note %q, want the coin", d.Note)
		}
		if !strings.Contains(state, `"turnNo":1`) &&
			strings.HasPrefix(d.Note, "a: coin") {
			t.Fatalf("note %q, want the coin dropped", d.Note)
		}
	}
}

func TestLeavesAPassageCellWithAWallBehindIt(t *testing.T) {
	// The exit lies due south. Rooms lie on y 300, so [451,301] and
	// [451,302] are the length of one passage. [451,302] is a seen wall:
	// the unseen [451,301] before it is a wall too, or a dead end one cell
	// deep, and the mouse walks round it. In round 18537-1e418d, turns 218
	// to 326, one mouse lost six moves to such cells.
	got := plan(t, `{"roundId":"r98","turnNo":1,"mice":[
		{"id":"a","position":[451,300],"hp":100,"speed":5,
			"pocket":{"cheese":1}}],
		"cells":[[451,300]],"walls":[[451,302]]}`)
	a := got["a"]
	if len(a) == 0 {
		t.Fatal("the mouse stands")
	}
	for _, c := range a {
		if c[0] == 451 && c[1] == 301 {
			t.Fatalf("path %v steps before the wall", a)
		}
	}
}

func TestAnOrderIsWalkedOverKnownFloor(t *testing.T) {
	// Round 18552-0487ab, turns 78-101. The floor we know runs from
	// [300,300] east to [303,300], south to [303,304] and west to the
	// waypoint [300,304]; the cells straight between are unseen. The
	// leader a takes the known way, east. Its mate b on [302,304], nearer
	// the waypoint than a, walks to the waypoint, not to a.
	var cells []string
	for i := 0; i <= 3; i++ {
		cells = append(cells, fmt.Sprintf("[%d,300]", 300+i),
			fmt.Sprintf("[%d,304]", 300+i), fmt.Sprintf("[303,%d]", 301+i))
	}
	w := model.NewWorld()
	err := w.Update(json.RawMessage(`{"roundId":"r73","turnNo":1,
		"mice":[{"id":"a","position":[300,300],"hp":100,"speed":5},
			{"id":"b","position":[302,304],"hp":100,"speed":5}],
		"cells":[` + strings.Join(cells, ",") + `]}`))
	if err != nil {
		t.Fatal(err)
	}
	SetWaypoint("r73", cell{300, 304}, nil)
	moves, d := Plan(w, nil, 100*time.Millisecond)
	SetWaypoint("", cell{}, nil)
	if len(moves.Mice) != 2 {
		t.Fatalf("moves %+v, want two; note %q", moves.Mice, d.Note)
	}
	a, b := moves.Mice[0].Path, moves.Mice[1].Path
	if end := b[len(b)-1]; a[0][0] != 301 || end[0] != 300 || end[1] != 304 {
		t.Fatalf("a walks %v and b %v; note %q", a, b, d.Note)
	}
}

func TestOnlyAHardyMouseStepsOnASuspectBag(t *testing.T) {
	// D36: a bag that turns up on a cell seen without one marks where a
	// mouse died. The corridor east holds one on [303,300] from turn 2;
	// the west end is walled. A mouse at 50 HP without a cap does not
	// step on it; one above 50 HP, or wearing a cap, walks on over it.
	// A bag there from the first sight of its cell is floor like any
	// other: the mouse at 50 HP walks over it too.
	walls := "[299,300]"
	for x := 299; x <= 310; x++ {
		walls += fmt.Sprintf(",[%d,299],[%d,301]", x, x)
	}
	bag := `"bags":[{"position":[303,300]}]`
	for _, tc := range []struct {
		hp, cap int
		first   string
		over    bool
	}{{50, 0, `"cells":[[303,300]]`, false}, {51, 0, `"cells":[[303,300]]`, true},
		{50, 1, `"cells":[[303,300]]`, true}, {50, 0, bag, true}} {
		w := model.NewWorld()
		var moves game.Moves
		for turn, loot := range []string{tc.first, bag} {
			state := fmt.Sprintf(`{"roundId":"bag-%d-%d-%d","turnNo":%d,
				"mice":[{"id":"a","position":[300,300],"hp":%d,"speed":8,
				"equipment":{"cap":%d}}],"walls":[%s],%s}`,
				tc.hp, tc.cap, len(tc.first), turn+1, tc.hp, tc.cap, walls,
				loot)
			if err := w.Update(json.RawMessage(state)); err != nil {
				t.Fatal(err)
			}
			moves, _ = Plan(w, Preset{"hatch": 32, "hatchDeath": 1600},
				100*time.Millisecond)
		}
		var got [][]int
		for _, m := range moves.Mice {
			got = m.Path
		}
		over := slices.ContainsFunc(got, func(c []int) bool {
			return c[0] == 303 && c[1] == 300
		})
		if over != tc.over {
			t.Fatalf("%d HP, cap %d, first %s: path %v, over the bag %v, want %v",
				tc.hp, tc.cap, tc.first, got, over, tc.over)
		}
	}
}

func TestAMateFirstOnACellMakesItWalked(t *testing.T) {
	// D36: a mate that gets to a cell at step 2 of this turn sets off any
	// hatch there before a mouse that gets there at step 3, not before
	// one that gets there at step 2.
	c := cell{300, 300}
	g := grid{hit: 32, mates: map[cell]int{c: 2}}
	if same, later := g.cost(c, 2), g.cost(c, 3); same != later+
		int(hatchPrice(32, contracts.ClassNone)) || later != unit {
		t.Fatalf("prices %d at the mate's step and %d after", same, later)
	}
}

func TestTurnsToLookAtAProbableWallBehind(t *testing.T) {
	// D38. The exit lies due south. The mouse faces north into a pocket
	// walled north, east and west, so its only way on is south through
	// [450,301], unseen behind it between two walls: the predicted map
	// gives it 1 in 8. With lookBehind it turns south to see the cell;
	// without, it walks.
	state := `{"roundId":"r96","turnNo":1,"size":[901,901],"mice":[
		{"id":"a","position":[450,300],"facing":"up","hp":100,"speed":5,
			"pocket":{"cheese":1}}],
		"cells":[[450,300]],
		"walls":[[449,301],[451,301],[449,300],[451,300],[450,299]]}`
	for _, look := range []float64{0, 0.2} {
		w := model.NewWorld()
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		p := Preset{"wallBet": 8, "probableWall": 0.5, "lookBehind": look}
		moves, _ := Plan(w, p, 100*time.Millisecond)
		if len(moves.Mice) != 1 {
			t.Fatalf("lookBehind %v: moves %+v, want one for a", look, moves)
		}
		m := moves.Mice[0]
		turned := len(m.Path) == 0 && m.Facing == "down"
		if turned != (look > 0) {
			t.Fatalf("lookBehind %v: move %+v", look, m)
		}
	}
}

func TestEndsFacingTheNextUnseenCell(t *testing.T) {
	// D39. The mouse, speed 3, stands at the top of a hook of seen floor
	// whose only way on is the unseen [453,301], right and back up past
	// the hook's end: two walks of 3 steps reach [451,302], one ending
	// with a step down, which leaves that cell behind the mouse, the
	// other with a step right. With faceAhead the move takes the second;
	// without, the planner's own, the first. Either way it ends on
	// [451,302] after 3 steps.
	state := `{"roundId":"r97","turnNo":1,"size":[901,901],"mice":[
		{"id":"a","position":[450,300],"facing":"down","hp":100,"speed":3}],
		"cells":[[450,300],[450,301],[450,302],[451,301],[451,302],
			[452,302],[453,302]],
		"walls":[[450,299],[449,300],[451,300],[449,301],[450,303],
			[449,302],[452,301],[451,303],[452,303],[453,303],[454,302]]}`
	for _, on := range []float64{0, 1} {
		w := model.NewWorld()
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		p := Preset{"wallBet": 8, "probableWall": 0.5, "frontier": 20,
			"faceAhead": on}
		moves, d := Plan(w, p, 100*time.Millisecond)
		if len(moves.Mice) != 1 {
			t.Fatalf("faceAhead %v: moves %+v, want one for a", on, moves)
		}
		path := moves.Mice[0].Path
		if n := len(path); n != 3 || path[n-1][0] != 451 || path[n-1][1] != 302 {
			t.Fatalf("faceAhead %v: path %v, want 3 steps to [451,302]\n%s",
				on, path, d.Note)
		}
		right := path[1][0] == 450 && path[1][1] == 302
		if right != (on > 0) {
			t.Fatalf("faceAhead %v: path %v\n%s", on, path, d.Note)
		}
	}
}

// tieTurns plans turns 1 to n of round with mice standing where state puts
// them; from turn 2 each mouse of tied is told a tie cut its last path to
// no step, and the others walked it. It returns each turn's paths and
// notes.
func tieTurns(t *testing.T, round string, n int, mice, walls string,
	tied ...string) ([]map[string][][]int, []string) {
	t.Helper()
	w := model.NewWorld()
	var paths []map[string][][]int
	var notes []string
	var results []string
	for turn := 1; turn <= n; turn++ {
		if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":%q,
			"turnNo":%d,"mice":[%s],"walls":[%s],"moves":[%s]}`,
			round, turn, mice, walls, strings.Join(results, ",")))); err != nil {
			t.Fatal(err)
		}
		moves, d := Plan(w, nil, 100*time.Millisecond)
		got := map[string][][]int{}
		results = nil
		for _, m := range moves.Mice {
			got[m.Id] = m.Path
			steps, reason := len(m.Path), ""
			if slices.Contains(tied, m.Id) {
				steps, reason = 0, "collision"
			}
			results = append(results, fmt.Sprintf(`{"mouseId":%q,
				"action":"move","requested":%d,"steps":%d,"reason":%q,
				"alive":true}`, m.Id, len(m.Path), steps, reason))
		}
		paths, notes = append(paths, got), append(notes, d.Note)
	}
	return paths, notes
}

func TestTwoMiceTiedOnOneFirstStepPartWays(t *testing.T) {
	// Round 18809-61c552, turns 845-869: the leader a, standing south of
	// a corridor, and its mate b in it sent first steps onto one cell 25
	// turns running and lost them, while c, far off, walked on. Two turns
	// of the same lost path jam them: one moves alone, the other holds.
	paths, notes := tieTurns(t, "tie1", 3, `
		{"id":"a","position":[300,301],"hp":100,"speed":5},
		{"id":"b","position":[301,300],"hp":100,"speed":5},
		{"id":"c","position":[200,200],"hp":100,"speed":5}`,
		`[295,299],[296,299],[297,299],[298,299],[299,299],[300,299],
		[301,299],[302,299],[303,299],[304,299],[305,299],
		[295,301],[296,301],[297,301],[298,301],[299,301],[301,301],
		[302,301],[303,301],[304,301],[305,301],[300,302],[302,300]`, "a", "b")
	first := func(turn int, id string) []int {
		if p := paths[turn][id]; len(p) > 0 {
			return p[0]
		}
		return nil
	}
	if a, b := first(0, "a"), first(0, "b"); a == nil || !slices.Equal(a, b) {
		t.Fatalf("turn 1: first steps %v and %v, want one cell; note:\n%s",
			a, b, notes[0])
	}
	a, b := first(2, "a"), first(2, "b")
	if (a == nil) == (b == nil) || len(paths[2]["c"]) == 0 {
		t.Fatalf("turn 3: paths %v, want one of a and b to move, and c; "+
			"note:\n%s", paths[2], notes[2])
	}
}

func TestOneTiedMouseHoldsNoMate(t *testing.T) {
	// A tie cut b's path to no step two turns running while its mates
	// walked: b is jammed on its own, and a and c walk on.
	paths, notes := tieTurns(t, "tie2", 3, `
		{"id":"a","position":[300,300],"hp":100,"speed":5},
		{"id":"b","position":[298,300],"hp":100,"speed":5},
		{"id":"c","position":[296,300],"hp":100,"speed":5}`, ``, "b")
	if len(paths[2]["a"]) == 0 || len(paths[2]["c"]) == 0 ||
		strings.Contains(notes[2], "hold") {
		t.Fatalf("turn 3: paths %v, want a and c to walk on; note:\n%s",
			paths[2], notes[2])
	}
}
