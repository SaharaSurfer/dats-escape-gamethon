package model

import (
	"fmt"
	"slices"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

func TestLaneKeptAfterItsTrackForgetsIt(t *testing.T) {
	// The cycle of TestHiddenBallCycle: known on turn 121, contradicted
	// on 122, when the track falls back to its last sighting.
	w := NewWorld()
	frame := func(turn int, facing string) {
		t.Helper()
		trap := ""
		if facing != "" {
			trap = fmt.Sprintf(`{"type":"ball","facing":%q,"position":[341,47]}`,
				facing)
		}
		raw := fmt.Sprintf(`{"roundId":"r","turnNo":%d,"size":[823,823],
			"cells":[[341,47],[342,47],[343,47],[344,47]],"walls":[[345,47]],
			"traps":[%s]}`, turn, trap)
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	frame(118, "right")
	frame(119, "left")
	frame(120, "")
	frame(121, "right")
	known := w.Lanes()
	if len(known) != 1 || known[0].Period == 0 ||
		!known[0].LoSeen || !known[0].HiSeen || known[0].Vertical {
		t.Fatalf("lane with a known schedule: %+v", known)
	}
	// It is in sight on 341 now; the schedule says the same.
	got := w.Balls[0].cycleDanger(121)
	if len(got) == 0 || got[0] != (Cell{341, 47}) {
		t.Fatal(got)
	}
	frame(122, "")
	if l := w.Balls[0].lane; *l != w.sightLane(w.Balls[0].LastSeen) {
		t.Fatalf("the track should fall back to its sighting: %+v", l)
	}
	if got := w.Lanes(); !slices.Equal(got, known) {
		t.Fatalf("lane forgotten: %+v, had %+v", got, known)
	}
	if len(w.Balls[0].cycle.options) != 0 {
		t.Fatal("a contradicted schedule still predicts")
	}
	for range 50 {
		frame(w.State.TurnNo+1, "")
	}
	if got := w.Lanes(); !slices.Equal(got, known) {
		t.Fatalf("lane forgotten by turn %d: %+v", w.State.TurnNo, got)
	}
	if err := w.Update([]byte(`{"roundId":"next","turnNo":1}`)); err != nil {
		t.Fatal(err)
	}
	if len(w.Lanes()) != 0 {
		t.Fatal("a lane outlived its round")
	}
}

func TestLaneRecordsMerge(t *testing.T) {
	a := laneRecord{axis: 0, fixed: 1, lo: 3, hi: 6, closedLo: true, period: 3}
	for _, tc := range []struct {
		name  string
		other laneRecord
		want  laneRecord
	}{
		{"inside", laneRecord{axis: 0, fixed: 1, lo: 4, hi: 5}, a},
		{"same span adds an end",
			laneRecord{axis: 0, fixed: 1, lo: 3, hi: 6, closedHi: true},
			laneRecord{axis: 0, fixed: 1, lo: 3, hi: 6, closedLo: true,
				closedHi: true, period: 3}},
		{"past a closed end",
			laneRecord{axis: 0, fixed: 1, lo: 1, hi: 4},
			laneRecord{axis: 0, fixed: 1, lo: 1, hi: 6}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !a.touches(tc.other) {
				t.Fatal("spans should touch")
			}
			if got := a.merged(tc.other); got != tc.want {
				t.Fatalf("%+v, want %+v", got, tc.want)
			}
		})
	}
	for _, other := range []laneRecord{
		{axis: 0, fixed: 2, lo: 3, hi: 6},
		{axis: 1, fixed: 1, lo: 3, hi: 6},
		{axis: 0, fixed: 1, lo: 8, hi: 9}, // a wall cell may lie between
	} {
		if a.touches(other) {
			t.Errorf("%+v should not touch %+v", other, a)
		}
	}
}

func TestBallCrushIsNotAHatch(t *testing.T) {
	const ball = `{"type":"ball","facing":"right","active":true,"position":[9,1]}`
	for _, tc := range []struct {
		name, alive, traps string
		hatch              bool
	}{
		{"a fatal stop beside a ball in view", `false`, ball, false},
		{"a survivor's stop beside a ball in view", `true`, ball, true},
		{"a fatal stop with no ball known", `false`, ``, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := NewWorld()
			for _, raw := range []string{
				`{"roundId":"r","turnNo":1,"mice":[{"id":"m","position":[2,1]}]}`,
				`{"roundId":"r","turnNo":2,"traps":[` + tc.traps + `],
				 "moves":[{"mouseId":"m","reason":"trap","alive":` + tc.alive +
					`,"position":[5,1]}]}`,
			} {
				if err := w.Update([]byte(raw)); err != nil {
					t.Fatal(err)
				}
			}
			if _, ok := w.Traps[Cell{5, 1}]; ok != tc.hatch {
				t.Fatalf("hatch %v, want %v", ok, tc.hatch)
			}
		})
	}
}

func TestBallLineLaterClearsACrushHatch(t *testing.T) {
	w := NewWorld()
	for _, raw := range []string{
		`{"roundId":"r","turnNo":1,"mice":[{"id":"m","position":[2,1]},
		  {"id":"n","position":[2,8]}]}`,
		`{"roundId":"r","turnNo":2,"moves":[
		  {"mouseId":"m","reason":"trap","position":[5,1]},
		  {"mouseId":"n","reason":"trap","position":[5,8]}]}`,
		`{"roundId":"r","turnNo":3,"traps":[
		  {"type":"ball","facing":"right","position":[3,1]}]}`,
		`{"roundId":"r","turnNo":4,"traps":[
		  {"type":"ball","facing":"right","position":[9,1]}]}`,
	} {
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := w.Traps[Cell{5, 1}]; ok {
		t.Fatal("a fatal stop on a ball line is still a hatch")
	}
	if w.Traps[Cell{5, 8}].Type != "hatch" {
		t.Fatal("a fatal stop off every ball line was dropped")
	}
	got := w.Lanes()
	want := []contracts.BallLane{{Lo: [2]int{2, 1}, Hi: [2]int{9, 1}}}
	if !slices.Equal(got, want) {
		t.Fatalf("%+v, want %+v", got, want)
	}
}

func TestALaneIsAtLeastTheShortestLaneLong(t *testing.T) {
	// Round 18692-8213d7, turn 417: a ball seen once on [559,426] rolling
	// down, the wall on [559,429] in view, [559,424] never seen.
	w := NewWorld()
	raw := `{"roundId":"r","turnNo":417,"size":[823,823],
		"cells":[[559,419],[559,420],[559,421],[559,422],[559,423],
			[559,425],[559,426],[559,427],[559,428]],
		"walls":[[559,418],[559,429]],
		"traps":[{"type":"ball","active":true,"facing":"down","position":[559,426]}]}`
	if err := w.Update([]byte(raw)); err != nil {
		t.Fatal(err)
	}
	if l := w.Balls[0].lane; l.lo != 421 || l.hi != 426 {
		t.Fatalf("lane %+v, want 421..426: 8 cells up from the wall", l)
	}
	raw = `{"roundId":"r","turnNo":418,"size":[823,823]}`
	if err := w.Update([]byte(raw)); err != nil {
		t.Fatal(err)
	}
	// It bounced off the wall and stands on 424, to sweep up to 419 and
	// back to 420: the two cells by the wall are free this turn.
	got := w.BallDanger(w.Balls[0])
	want := []Cell{{559, 424}, {559, 423}, {559, 422}, {559, 421}, {559, 420},
		{559, 419}, {559, 420}}
	if !slices.Equal(got, want) {
		t.Fatalf("sweep %v, want %v", got, want)
	}
}
