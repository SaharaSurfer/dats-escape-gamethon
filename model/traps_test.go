package model

import (
	"fmt"
	"slices"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

func TestTrapMemory(t *testing.T) {
	w := NewWorld()
	update := func(raw string) {
		t.Helper()
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	update(`{"roundId":"a","turnNo":8,"trapEvents":[
		{"type":"teleport","position":[1,2]},
		{"type":"hatch","position":[2,1]},
		{"type":"ball","position":[1,2]}]}`)
	before := *w
	update(`{"roundId":"a","turnNo":13}`)
	trap := w.Traps[Cell{1, 2}]
	if trap.Type != "teleport" || trap.FiredTurn != 7 ||
		trap.Active(11) || !trap.Active(12) || w.Traps[Cell{2, 1}].Type != "hatch" {
		t.Fatal(w.Traps)
	}
	update(`{"roundId":"a","turnNo":14,"trapEvents":[
		{"type":"teleport","position":[1,2]}]}`)
	if w.Traps[Cell{1, 2}].FiredTurn != 13 || before.Traps[Cell{1, 2}] != trap {
		t.Fatal("snapshot or latest firing lost")
	}
	update(`{"roundId":"b","turnNo":14}`)
	if len(w.Traps) != 0 {
		t.Fatal("traps leaked across rounds")
	}
}

func TestBallSweep(t *testing.T) {
	w := NewWorld()
	if err := w.Update([]byte(`{"roundId":"a","turnNo":2,"walls":[[3,1]],
		"traps":[{"type":"ball","active":true,"position":[1,1],"facing":"right"},
		{"type":"ball","active":false,"position":[8,1],"facing":"left"}]
	}`)); err != nil {
		t.Fatal(err)
	}
	ball := w.State.Traps[0]
	want := []Cell{{1, 1}, {2, 1}, {1, 1}, {0, 1}, {-1, 1}, {-2, 1}, {-3, 1}}
	if got := w.BallPath(ball); !slices.Equal(got, want) {
		t.Fatalf("sweep %v, want %v", got, want)
	}
	next := Step(w, game.Moves{}, nil)
	active, off := next.State.Traps[0], next.State.Traps[1]
	if Cell(active.Position) != want[6] || active.Facing != "left" ||
		Cell(w.State.Traps[0].Position) != want[0] ||
		w.State.Traps[0].Facing != "right" ||
		len(w.BallPath(off)) != 0 || !slices.Equal(off.Position, []int{6, 1}) {
		t.Fatal(next.State.Traps)
	}
	w.Terrain[Cell{0, 1}] = Wall
	if got := w.BallPath(ball); !slices.Equal(got, []Cell{
		{1, 1}, {2, 1}, {1, 1}, {2, 1}, {1, 1}, {2, 1}, {1, 1},
	}) {
		t.Fatal(got)
	}
}

func TestTrapResultsAndUnseenBall(t *testing.T) {
	w := NewWorld()
	update := func(raw string) {
		t.Helper()
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	update(`{"roundId":"r","turnNo":143,"mice":[{"id":"a","position":[2,1]}],
		"cells":[[1,2],[2,2],[3,2]],
		"traps":[{"position":[2,2],"type":"ball","facing":"right","active":true}]}`)
	w.RecordMoves(game.Moves{RoundId: "r", TurnNo: 143, Mice: []game.CommandMouse{
		{Id: "a", Path: [][]int{{2, 2}, {3, 2}, {4, 2}}},
	}})
	update(`{"roundId":"r","turnNo":144,"moves":[
		{"mouseId":"a","reason":"teleport","steps":2,"position":[9,9]},
		{"mouseId":"b","reason":"trap","position":[1,1]},
		{"mouseId":"c","reason":"trap","position":[2,2]}],
		"trapEvents":[{"mouseId":"c","type":"ball","position":[2,2]}]}`)
	if len(w.Traps) != 2 || w.Traps[Cell{3, 2}].Type != "teleport" ||
		w.Traps[Cell{1, 1}].Type != "hatch" ||
		!slices.Equal(w.Throws[Cell{3, 2}], []Cell{{9, 9}}) {
		t.Fatal(w.Traps)
	}
	tr := w.Balls[0]
	if tr.SeenTurn != 143 || Cell(tr.Current.Position) != (Cell{8, 2}) ||
		!slices.Contains(w.BallDanger(tr), Cell{3, 2}) {
		t.Fatal(tr, w.BallDanger(tr))
	}
	update(`{"roundId":"r","turnNo":146,
		"traps":[{"position":[1,2],"type":"ball","facing":"left","active":true}]}`)
	if len(w.Balls) != 1 || w.Balls[0].SeenTurn != 146 ||
		Cell(tr.LastSeen.Position) != (Cell{2, 2}) {
		t.Fatal(w.Balls)
	}
	update(`{"roundId":"new","turnNo":146}`)
	if len(w.Balls) != 0 || len(w.Traps) != 0 || len(w.Throws) != 0 {
		t.Fatal("round memory leaked")
	}
}

func TestUnseenBallLaneCrossesUnknownUntilWallOrReach(t *testing.T) {
	w := NewWorld()
	w.State.TurnNo = 21
	w.Terrain = map[Cell]Terrain{
		{20, 20}: Floor, {23, 20}: Floor, {24, 20}: Wall,
	}
	b := game.DtoVisibleTrap{Type: "ball", Position: []int{20, 20},
		Facing: "left", Active: true}
	track := BallTrack{LastSeen: b, Current: b, SeenTurn: 20}
	danger := w.BallDanger(track)
	// One turn unseen plus the coming turn gives a reach of twelve.
	for x := 8; x <= 23; x++ {
		if !slices.Contains(danger, Cell{x, 20}) {
			t.Fatalf("missed lane cell %d", x)
		}
	}
	if len(danger) != 16 {
		t.Fatal(danger)
	}
	// If neither end could reach unknown floor, only the next sweep matters.
	for x := 8; x < 24; x++ {
		w.Terrain[Cell{x, 20}] = Floor
	}
	if !slices.Equal(w.BallDanger(track), w.BallPath(b)) {
		t.Fatal("widened a predictable sweep")
	}
}

func TestResightedBallTurnaround(t *testing.T) {
	// Round 18516: without the earlier downwards sighting at y=730,
	// both y=723 (one bounce) and y=730 (three bounces) fit 656 -> 660.
	for _, earlier := range []bool{false, true} {
		w := NewWorld()
		record := func(turn int, ball string) {
			t.Helper()
			raw := fmt.Sprintf(`{"roundId":"r","turnNo":%d,
				"cells":[[255,733],[255,734],[255,735],[255,736],[255,737]],
				"walls":[[255,738]],"traps":[%s]}`, turn, ball)
			if err := w.Update([]byte(raw)); err != nil {
				t.Fatal(err)
			}
		}
		sight := func(turn, y int, facing string) {
			record(turn, fmt.Sprintf(`{"type":"ball","active":true,
				"position":[255,%d],"facing":"%s"}`, y, facing))
		}
		if earlier {
			sight(636, 730, "down")
		}
		sight(656, 736, "up")
		sight(660, 734, "down")
		if w.Balls[0].lane.closedLo != earlier {
			t.Fatalf("bad inference %+v", w.Balls[0])
		}
		if !earlier {
			continue
		}
		if w.Terrain[Cell{255, 722}] != Unknown {
			t.Fatal("inferred wall in observed terrain")
		}
		record(663, "")
		tr := w.Balls[0]
		if Cell(tr.Current.Position) != (Cell{255, 724}) ||
			tr.Current.Facing != "down" {
			t.Fatal(tr.Current)
		}
		// The three sightings fix both ends even before turn 664.
		if slices.Contains(w.BallDanger(tr), Cell{255, 734}) {
			t.Fatal(w.BallDanger(tr))
		}
		sight(664, 730, "down")
		if w.Balls[0].disputed ||
			slices.Contains(w.BallDanger(w.Balls[0]), Cell{255, 724}) {
			t.Fatal("resighting failed to confirm the new projection")
		}
	}
}

// Round 18545: the top end at y=104 lies in a corridor of visible floor.
func TestBallReversesOnFloor(t *testing.T) {
	w := NewWorld()
	sightings := map[int]string{
		11: `{"position":[639,107],"facing":"down","type":"ball"}`,
		12: `{"position":[639,111],"facing":"up","type":"ball"}`,
		13: `{"position":[639,105],"facing":"up","type":"ball"}`,
		14: `{"position":[639,109],"facing":"down","type":"ball"}`,
		17: `{"position":[639,111],"facing":"down","type":"ball"}`,
	}
	for turn := 11; turn <= 25; turn++ {
		// On unobserved turns the corridor has left the field of view.
		cells := "[]"
		if sightings[turn] != "" {
			cells = `[[639,103],[639,104],[639,105],[639,106],[639,107],
				[639,108],[639,109],[639,110],[639,111],[639,112]]`
		}
		if err := w.Update([]byte(fmt.Sprintf(`{"roundId":"r","turnNo":%d,
			"walls":[[639,95],[639,113]],"cells":%s,"traps":[%s]}`,
			turn, cells, sightings[turn]))); err != nil {
			t.Fatal(err)
		}
		b := w.Balls[0]
		danger := w.BallDanger(b)
		switch turn {
		case 14:
			if b.disputed || b.lane.lo != 104 || !b.lane.closedLo ||
				w.Terrain[Cell{639, 103}] != Floor {
				t.Fatal("missed turnaround on walkable floor", b)
			}
		case 16:
			// Exact motion retains the learned end beyond the field of view.
			if b.Current.Position[1] != 105 || b.Current.Facing != "down" ||
				!slices.Contains(danger, Cell{639, 111}) ||
				slices.Contains(danger, Cell{639, 99}) {
				t.Fatal(b.Current, danger)
			}
		case 21, 25:
			lo, hi := 104, 109
			if turn == 25 {
				lo, hi = 107, 112
			}
			if b.disputed {
				t.Fatal("expected confirmation at turn 17")
			}
			for _, c := range danger {
				if c[1] < lo || c[1] > hi {
					t.Fatal(turn, danger)
				}
			}
			for y := lo; y <= hi; y++ {
				if !slices.Contains(danger, Cell{639, y}) {
					t.Fatal(turn, danger)
				}
			}
		}
	}
}

func TestBallCannotReturnThroughKnownFloorTooSoon(t *testing.T) {
	w := NewWorld()
	w.Terrain = map[Cell]Terrain{}
	for x := 11; x <= 18; x++ {
		w.Terrain[Cell{x, 20}] = Floor
	}
	w.State.TurnNo = 5
	b := game.DtoVisibleTrap{Type: "ball", Position: []int{10, 20},
		Facing: "right"}
	p := w.BallDanger(BallTrack{LastSeen: b, SeenTurn: 4})
	// It has 6..12 steps since the sighting. The earliest bounce is at x=18.
	if len(p) != 9 || p[0] != (Cell{14, 20}) || p[8] != (Cell{22, 20}) {
		t.Fatal(p)
	}
}

func TestNewlySeenWallCorrectsProjectedBall(t *testing.T) {
	w := NewWorld()
	for _, raw := range []string{
		`{"roundId":"r","turnNo":1,"traps":[{"type":"ball",
			"position":[20,20],"active":true,"facing":"right"}]}`,
		`{"roundId":"r","turnNo":2}`,
		`{"roundId":"r","turnNo":3,"walls":[[24,20]]}`,
	} {
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	got := w.Balls[0].Current
	if Cell(got.Position) != (Cell{14, 20}) || got.Facing != "left" {
		t.Fatal(got)
	}
}

func TestAmbiguousBallMatchDoesNotTransferInferredEnd(t *testing.T) {
	w := NewWorld()
	for _, raw := range []string{
		`{"roundId":"r","turnNo":8,"traps":[
			{"type":"ball","facing":"right","position":[20,30]},
			{"type":"ball","facing":"right","position":[24,30]}]}`,
		`{"roundId":"r","turnNo":9,"traps":[
			{"type":"ball","facing":"left","position":[22,30]}]}`,
	} {
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	l := w.Balls[0].lane
	if l.closedLo || l.closedHi || l.lo != 22 || l.hi != 23 {
		t.Fatalf("ambiguous sighting inherited %+v", l)
	}
}

func TestFreshBallMayBounceOffUnseenWall(t *testing.T) {
	// Round 18524, turn 111. The wall at [619,645] appeared on turn 112,
	// after four mice at [619,643] had already been hit.
	w := NewWorld()
	raw := `{"roundId":"18524-5ae1a4","turnNo":111,
		"cells":[[619,638],[619,639],[619,640],[619,641],
			[619,642],[619,643],[619,644]],
		"traps":[{"type":"ball","facing":"down","position":[619,644]}]}`
	if err := w.Update([]byte(raw)); err != nil {
		t.Fatal(err)
	}
	danger := w.BallDanger(w.Balls[0])
	if len(danger) != 13 {
		t.Fatalf("want 13 possible cells, got %v", danger)
	}
	for y := 638; y <= 650; y++ {
		if !slices.Contains(danger, Cell{619, y}) {
			t.Fatalf("missing [619,%d] from %v", y, danger)
		}
	}
}

func TestVisibleBallArmingAndMapEdge(t *testing.T) {
	w := NewWorld()
	raw := `{"roundId":"r","turnNo":1,"size":[9,3],
		"cells":[[3,1],[4,1],[5,1],[6,1],[7,1],[8,1]],"traps":[
		{"type":"ball","facing":"right","position":[7,1]},
		{"type":"ball","facing":"down","position":[1,1],"active":false}]}`
	if err := w.Update([]byte(raw)); err != nil {
		t.Fatal(err)
	}
	want := []Cell{{7, 1}, {8, 1}, {7, 1}, {6, 1}, {5, 1}, {4, 1}, {3, 1}}
	for i, trap := range w.State.Traps {
		if i == 1 {
			want = nil
		}
		path, danger := w.BallPath(trap), w.BallDanger(w.Balls[i])
		if !slices.Equal(path, want) || !slices.Equal(danger, want) {
			t.Fatalf("trap %d: path %v, danger %v, want %v", i, path, danger, want)
		}
	}
	raw = `{"roundId":"r","turnNo":198,"size":[9,3]}`
	if err := w.Update([]byte(raw)); err != nil {
		t.Fatal(err)
	}
	for _, track := range w.Balls {
		for _, c := range append(w.BallDanger(track), Cell(track.Current.Position)) {
			if c[0] < 0 || c[0] >= 9 || c[1] < 0 || c[1] >= 3 {
				t.Fatalf("projected outside map: %v", c)
			}
		}
	}
}

func TestRearmedHatchUnderWalkingMouse(t *testing.T) {
	w := NewWorld()
	for _, raw := range []string{
		`{"roundId":"r","turnNo":18,
		"trapEvents":[{"type":"hatch","position":[703,652]}]}`,
		`{"roundId":"r","turnNo":22,
		"mice":[{"id":"a","hp":100,"position":[703,652]}]}`,
	} {
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	before := *w
	if err := w.Update([]byte(`{"roundId":"r","turnNo":23,
		"mice":[{"id":"a","hp":50,"position":[703,647]}],
		"moves":[{"mouseId":"a","action":"move","steps":5,
		"completed":true,"alive":true}]}`)); err != nil {
		t.Fatal(err)
	}
	cell := Cell{703, 652}
	trap := w.Traps[cell]
	if trap.FiredTurn != 22 || trap.Active(26) || !trap.Active(27) ||
		before.Traps[cell].FiredTurn != 17 {
		t.Fatalf("hatch before %+v, after %+v", before.Traps[cell], trap)
	}
}

func TestWaitingTeleport(t *testing.T) {
	// Round 18547: frame 650 shows a mouse on [423,395] after it waited
	// at the known entrance [427,403] with no move result.
	for _, tc := range []struct {
		name    string
		frame   int
		mouseID string
		pos     string
		walk    bool
		result  string
		fired   int
	}{
		{"waiting", 650, "a", "[423,395]", false, "", 649},
		{"stayed", 650, "a", "[427,403]", false, "", 644},
		{"other mouse", 650, "b", "[423,395]", false, "", 644},
		{"gap", 652, "a", "[423,395]", false, "", 644},
		{"out of range", 650, "a", "[400,390]", false, "", 644},
		{"sent walk", 650, "a", "[426,403]", true, "", 644},
		{"executed walk", 650, "a", "[426,403]", false,
			`{"mouseId":"a","action":"move","steps":1}`, 644},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := NewWorld()
			for _, raw := range []string{
				`{"roundId":"r","turnNo":645,"trapEvents":[
				{"type":"teleport","position":[427,403]}]}`,
				`{"roundId":"r","turnNo":649,"mice":[
				{"id":"a","position":[427,403]}]}`,
			} {
				if err := w.Update([]byte(raw)); err != nil {
					t.Fatal(err)
				}
			}
			if tc.walk {
				w.RecordMoves(game.Moves{RoundId: "r", TurnNo: 649,
					Mice: []game.CommandMouse{{Id: "a", Path: [][]int{{426, 403}}}}})
			}
			before := *w
			raw := fmt.Sprintf(`{"roundId":"r","turnNo":%d,
				"mice":[{"id":"%s","position":%s}],"moves":[%s]}`,
				tc.frame, tc.mouseID, tc.pos, tc.result)
			if err := w.Update([]byte(raw)); err != nil {
				t.Fatal(err)
			}
			at := Cell{427, 403}
			if w.Traps[at].FiredTurn != tc.fired ||
				before.Traps[at].FiredTurn != 644 {
				t.Fatal(w.Traps[at], before.Traps[at])
			}
			// Ticket 28: the world keeps where the throw landed.
			thrown := tc.fired == 649
			if got := w.Throws[at]; thrown != slices.Equal(got,
				[]Cell{{423, 395}}) || !thrown && got != nil ||
				before.Throws != nil {
				t.Fatal(w.Throws, before.Throws)
			}
		})
	}
}

func TestHiddenBallCycle(t *testing.T) {
	// Round 18555, row 47. The only observed floor is on the right.
	w := NewWorld()
	frame := func(turn int, facing string, cells string) {
		t.Helper()
		trap := ""
		if facing != "" {
			trap = fmt.Sprintf(`{"type":"ball","facing":%q,"position":[341,47]}`,
				facing)
		}
		raw := fmt.Sprintf(`{"roundId":"r","turnNo":%d,"size":[823,823],
			"cells":[%s],"walls":[[345,47]],"traps":[%s]}`, turn, cells, trap)
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	const floor = "[341,47],[342,47],[343,47],[344,47]"
	frame(118, "right", floor)
	frame(119, "left", floor)
	frame(120, "", floor)
	frame(121, "right", floor)
	before := *w
	b := before.Balls[0]
	want := []Cell{{341, 47}, {342, 47}, {343, 47}, {344, 47},
		{343, 47}, {342, 47}, {341, 47}}
	if !slices.Equal(before.BallDanger(b), want) {
		t.Fatal(before.BallDanger(b))
	}
	hypothetical := b.Current
	hypothetical.Facing = "left"
	if path := before.BallPath(hypothetical); path[6] != (Cell{335, 47}) {
		t.Fatal(path)
	}
	hypothetical.Position = []int{335, 47}
	if path := before.BallPath(hypothetical); path[6] != (Cell{341, 47}) {
		t.Fatal(path)
	}
	frame(122, "", floor) // predicted ball would be visible at x=341
	if len(w.Balls[0].cycle.options) != 0 || !w.Balls[0].disputed ||
		len(before.Balls[0].cycle.options) != 1 {
		t.Fatal("contradiction should invalidate only the new snapshot")
	}
	if w.Terrain[Cell{335, 47}] != Unknown {
		t.Fatal("a ball's inferred lane changed the visible terrain")
	}
}

func TestVisibleEmptyCellResolvesBallCycle(t *testing.T) {
	// Round 18554. Sightings alone fit both [207,228] and [221,228].
	w := NewWorld()
	for turn := 691; turn <= 701; turn++ {
		trap := ""
		switch turn {
		case 691, 692, 698, 699:
			facing := "right"
			if turn == 692 || turn == 699 {
				facing = "left"
			}
			trap = fmt.Sprintf(`{"type":"ball","facing":%q,"position":[225,203]}`,
				facing)
		}
		raw := fmt.Sprintf(`{"roundId":"r","turnNo":%d,"size":[823,823],
			"cells":[[225,203],[226,203],[227,203],[228,203]],
			"walls":[[229,203]],"traps":[%s]}`, turn, trap)
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	b := w.Balls[0]
	if !slices.Equal(b.cycle.options, []ballCycle{{207, 228}}) ||
		slices.Contains(w.BallDanger(b), Cell{228, 203}) {
		t.Fatal(b, w.BallDanger(b))
	}
}

func TestRepeatedBallOpensCrossingBetweenSweeps(t *testing.T) {
	// Round 18558-993201. All three nine-cell-wide lanes that remain
	// possible after turn 53 leave the crossing clear on two turns in three.
	w := NewWorld()
	for turn := 49; turn <= 70; turn++ {
		trap := ""
		if (turn-49)%3 == 0 {
			trap = `{"type":"ball","facing":"left","position":[493,748]}`
		}
		raw := fmt.Sprintf(`{"roundId":"r","turnNo":%d,"size":[823,823],
			"cells":[[491,748],[492,748],[493,748],[494,748]],
			"walls":[[490,748]],"traps":[%s]}`, turn, trap)
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
		if turn < 53 {
			continue
		}
		want := [...][2]int{{491, 499}, {495, 502}, {493, 499}}[(turn-49)%3]
		danger := w.BallDanger(w.Balls[0])
		for x := 490; x <= 512; x++ {
			if slices.Contains(danger, Cell{x, 748}) != (x >= want[0] && x <= want[1]) {
				t.Fatalf("turn %d, want x=%v, got %v", turn, want, danger)
			}
		}
	}
}
