package planner

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// filling is a preset with D49 on from turn 510.
var filling = Preset{"frontier": 20, "fillFrom": 510}

// fillWorld is a corridor of walked floor due north of the exit, column
// 450 from row 150 down to the exit, walled on both sides and at its north
// end. With east above 0 a passage of seen floor leads that many cells
// east along row 400, walled on both sides; open, its end lies unseen.
func fillWorld(t *testing.T, state string, east int, open bool) *model.World {
	t.Helper()
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(state)); err != nil {
		t.Fatal(err)
	}
	w.Terrain[cell{450, 149}] = model.Wall
	for y := 150; y < 450; y++ {
		w.Terrain[cell{450, y}] = model.Floor
		w.Walked[cell{450, y}] = true
		if y < 448 {
			w.Terrain[cell{449, y}] = model.Wall
			w.Terrain[cell{451, y}] = model.Wall
		}
	}
	for x := 451; x <= 450+east; x++ {
		w.Terrain[cell{x, 399}] = model.Wall
		w.Terrain[cell{x, 400}] = model.Floor
		w.Terrain[cell{x, 401}] = model.Wall
	}
	if east > 0 && !open {
		w.Terrain[cell{451 + east, 400}] = model.Wall
	}
	return w
}

// fillPlan plans the world and returns the note and each mouse's move.
func fillPlan(w *model.World) (string, map[string][][]int) {
	moves, d := Plan(w, filling, 100*time.Millisecond)
	paths := map[string][][]int{}
	for _, m := range moves.Mice {
		paths[m.Id] = m.Path
	}
	return d.Note, paths
}

func mouseAt(id string, y, coins int) string {
	return fmt.Sprintf(`{"id":%q,"position":[450,%d],"hp":100,"speed":8,
		"pocket":{"cheese":2,"coins":%d}}`, id, y, coins)
}

func TestAMouseWithRoomLeavesWhileARespawnPays(t *testing.T) {
	// D49. On turn 1 the way out, 299 known steps, ends long before
	// fillFrom: the mouse walks it at once, coin or none (D44).
	w := fillWorld(t, `{"roundId":"d49-early","turnNo":1,"mice":[`+
		mouseAt("a", 150, 1)+`]}`, 20, true)
	if note, _ := fillPlan(w); !strings.HasPrefix(note, "a: out ") {
		t.Fatalf("note %q, want a out", note)
	}
}

func TestAMouseWithRoomFillsUpAfterFillFrom(t *testing.T) {
	// D49. On turn 600, 48 known steps from the exit, the mouse has room:
	// it takes a coin 30 known steps off its way, which the field puts
	// far off the way out, or with none it walks to the frontier at the
	// passage's end, and never toward the exit.
	for i, tc := range []struct {
		coin bool
		goal string
	}{
		{true, "coin [480,400]"},
		{false, "exit"},
	} {
		state := fmt.Sprintf(`{"roundId":"d49-fill-%d","turnNo":600,
			"mice":[%s]`, i, mouseAt("a", 400, 1))
		if tc.coin {
			state += `,"coins":[[480,400,1]]`
		}
		w := fillWorld(t, state+"}", 30, !tc.coin)
		note, paths := fillPlan(w)
		if !strings.Contains(note, "a: fills until turn 881 (way 48)\n") ||
			!strings.Contains(note, "a: "+tc.goal+" ") {
			t.Errorf("coin %v: note %q, want a to fill and %s", tc.coin, note,
				tc.goal)
		}
		if p := paths["a"]; len(p) == 0 || p[len(p)-1][0] <= 450 {
			t.Errorf("coin %v: path %v, want east along row 400", tc.coin, p)
		}
	}
}

func TestAFullMouseLeavesAndItsFillingMateDoesNotFollow(t *testing.T) {
	// D49. b is full and wears a cap, so it would lead: it walks out
	// alone, and a, with room, leads itself to the frontier east.
	state := `{"roundId":"d49-full","turnNo":600,"mice":[` +
		mouseAt("a", 400, 0) + `,
		{"id":"b","position":[450,420],"hp":100,"speed":8,
		"equipment":{"cap":1},"pocket":{"cheese":2,"coins":5}}]}`
	w := fillWorld(t, state, 30, true)
	note, paths := fillPlan(w)
	if !strings.Contains(note, "b: out ") ||
		!strings.Contains(note, "a: exit ") {
		t.Fatalf("note %q, want b out and a to its frontier", note)
	}
	for _, c := range paths["a"] {
		if c[1] > 400 {
			t.Fatalf("a's path %v steps toward the exit", paths["a"])
		}
	}
}

func TestAFillingMouseLeavesByItsDeadline(t *testing.T) {
	// D49. 48 known steps out at speed 8 the mouse fills until turn 881
	// and leaves from then on. Once it leaves it keeps on, though 18 steps
	// from the exit its deadline would be turn 886.
	for _, tc := range []struct {
		turn, y int
	}{
		{881, 400},
		{882, 430},
	} {
		w := fillWorld(t, fmt.Sprintf(`{"roundId":"d49-late","turnNo":%d,
			"mice":[%s]}`, tc.turn, mouseAt("a", tc.y, 1)), 30, true)
		if note, _ := fillPlan(w); !strings.HasPrefix(note, "a: out ") {
			t.Fatalf("turn %d: note %q, want a out", tc.turn, note)
		}
	}
}

func TestAFillingMouseWithNothingToForageLeaves(t *testing.T) {
	// D49. The corridor and its passage are walled all round: no coin, no
	// frontier, so the mouse walks out.
	w := fillWorld(t, `{"roundId":"d49-none","turnNo":600,"mice":[`+
		mouseAt("a", 400, 1)+`]}`, 30, false)
	if note, _ := fillPlan(w); !strings.Contains(note, "a: out ") {
		t.Fatalf("note %q, want a out", note)
	}
}
