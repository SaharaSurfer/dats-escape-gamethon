package planner

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// hazardWorld feeds states to a fresh world.
func hazardWorld(t *testing.T, states ...string) *model.World {
	t.Helper()
	w := model.NewWorld()
	for _, s := range states {
		if err := w.Update(json.RawMessage(s)); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

// rowCells lists the cells [x,y] for x from lo to hi.
func rowCells(lo, hi, y int) string {
	var c []string
	for x := lo; x <= hi; x++ {
		c = append(c, fmt.Sprintf("[%d,%d]", x, y))
	}
	return strings.Join(c, ",")
}

// sameSets checks that the hazards publish the planner's own sets.
func sameSets(t *testing.T, w *model.World, hs []BallHazard) {
	t.Helper()
	now, next := map[cell]bool{}, map[cell]bool{}
	for _, h := range hs {
		for _, c := range h.Now {
			now[c] = true
		}
		for _, c := range h.Next {
			next[c] = true
		}
	}
	if !maps.Equal(now, sweeps(w)) || !maps.Equal(next, nextSweeps(w)) {
		t.Fatalf("hazards %v / %v, planner %v / %v",
			now, next, sweeps(w), nextSweeps(w))
	}
}

func TestOneSightingInAWalledCorridorPredictsTheWholeCorridor(t *testing.T) {
	// Round 18686, turn 652: a ball on [260,412] facing down, walls on
	// [260,409] and [260,421], floor seen between. The model has seen it
	// roll 2 cells; the lane is the corridor.
	var c []string
	for y := 410; y <= 420; y++ {
		c = append(c, fmt.Sprintf("[260,%d]", y))
	}
	w := hazardWorld(t, fmt.Sprintf(`{"roundId":"r","turnNo":652,
		"size":[823,823],"cells":[%s],"walls":[[260,409],[260,421]],
		"traps":[{"type":"ball","position":[260,412],"facing":"down"}]}`,
		strings.Join(c, ",")))
	hs := BallHazards(w)
	if len(hs) != 1 {
		t.Fatalf("%d hazards", len(hs))
	}
	want := []contracts.LaneRun{{Run: [4]int{260, 410, 260, 420},
		Kind: contracts.LaneSeen}}
	if !slices.Equal(hs[0].Lane, want) {
		t.Fatalf("lane %+v, want %+v", hs[0].Lane, want)
	}
	if hs[0].At == nil || *hs[0].At != (cell{260, 412}) {
		t.Fatalf("ball at %v", hs[0].At)
	}
	// It rolls down to [260,418] this turn, then bounces at [260,420].
	if !slices.Contains(hs[0].Now, cell{260, 418}) ||
		!slices.Contains(hs[0].Next, cell{260, 420}) {
		t.Fatalf("now %v next %v", hs[0].Now, hs[0].Next)
	}
	sameSets(t, w, hs)
}

func TestUnseenStretchToASeenWallIsProbableLane(t *testing.T) {
	// Floor seen on [1..8,5], the wall on [0,5] and [15,5] seen,
	// [9..14,5] never seen.
	w := hazardWorld(t, fmt.Sprintf(`{"roundId":"r","turnNo":1,
		"size":[50,50],"cells":[%s],"walls":[[0,5],[15,5]],
		"traps":[{"type":"ball","position":[3,5],"facing":"right"}]}`,
		rowCells(1, 8, 5)))
	hs := BallHazards(w)
	want := []contracts.LaneRun{
		{Run: [4]int{1, 5, 8, 5}, Kind: contracts.LaneSeen},
		{Run: [4]int{9, 5, 14, 5}, Kind: contracts.LaneProbable},
	}
	if len(hs) != 1 || !slices.Equal(hs[0].Lane, want) {
		t.Fatalf("lane %+v, want %+v", hs, want)
	}
	sameSets(t, w, hs)
}

func TestNoProbableLaneWithoutAWallInReach(t *testing.T) {
	// Past [8,5] nothing is seen for longer than any lane: the lane
	// ends where seen floor does, and a ball may run on.
	w := hazardWorld(t, fmt.Sprintf(`{"roundId":"r","turnNo":1,
		"size":[500,500],"cells":[%s],"walls":[[0,5]],
		"traps":[{"type":"ball","position":[3,5],"facing":"right"}]}`,
		rowCells(1, 8, 5)))
	hs := BallHazards(w)
	want := []contracts.LaneRun{
		{Run: [4]int{1, 5, 8, 5}, Kind: contracts.LaneSeen}}
	if len(hs) != 1 || !slices.Equal(hs[0].Lane, want) {
		t.Fatalf("lane %+v, want %+v", hs, want)
	}
}

func TestStaleBallPublishesItsLikeliestSweep(t *testing.T) {
	// The world of TestStaleBallKeepsItsLikeliestSweep: on turn 12 the
	// ball last seen on turn 1 sweeps [56..62,50].
	var c []string
	for x := 40; x <= 65; x++ {
		c = append(c, fmt.Sprintf("[%d,50]", x))
	}
	w := hazardWorld(t,
		fmt.Sprintf(`{"roundId":"r","turnNo":1,"cells":[%s],
			"walls":[[39,50],[71,50]],
			"traps":[{"type":"ball","position":[50,50],"facing":"right"}]}`,
			strings.Join(c, ",")),
		`{"roundId":"r","turnNo":12}`)
	hs := BallHazards(w)
	if len(hs) != 1 {
		t.Fatalf("%d hazards", len(hs))
	}
	var want []cell
	for x := 56; x <= 62; x++ {
		want = append(want, cell{x, 50})
	}
	got := slices.Clone(hs[0].Now)
	slices.SortFunc(got, func(a, b cell) int { return a[0] - b[0] })
	if !slices.Equal(got, want) || len(hs[0].Next) == 0 || hs[0].At == nil {
		t.Fatalf("stale ball: now %v next %v at %v", hs[0].Now, hs[0].Next,
			hs[0].At)
	}
	// Seen floor runs to [65,50]; the wall on [71,50] closes the rest.
	lane := []contracts.LaneRun{
		{Run: [4]int{40, 50, 65, 50}, Kind: contracts.LaneSeen},
		{Run: [4]int{66, 50, 70, 50}, Kind: contracts.LaneProbable},
	}
	if !slices.Equal(hs[0].Lane, lane) {
		t.Fatalf("lane %+v, want %+v", hs[0].Lane, lane)
	}
	sameSets(t, w, hs)
}

func TestWideDangerHasNoNextSweep(t *testing.T) {
	// Two turns after one sighting in a corridor of unseen ends, the
	// ball may be anywhere in its widened zone: banned now, with no
	// exact next sweep and no cell to stand on.
	w := hazardWorld(t,
		fmt.Sprintf(`{"roundId":"r","turnNo":1,"cells":[%s],
			"traps":[{"type":"ball","position":[50,50],"facing":"right"}]}`,
			rowCells(48, 52, 50)),
		`{"roundId":"r","turnNo":3}`)
	hs := BallHazards(w)
	if len(hs) != 1 || len(hs[0].Now) <= exactSweep || hs[0].Next != nil ||
		hs[0].At != nil {
		t.Fatalf("%+v", hs)
	}
	sameSets(t, w, hs)
}
