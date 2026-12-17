package planner

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// teleportWorld is a world of round in which the teleport on [303,300]
// threw a, by the moves of turns 1 and 2, to [306,300]; b stands on
// [298,300].
func teleportWorld(t *testing.T, round string) (*model.World,
	func(turn int, a, b, moves string, p Preset) (game.Moves, Debug)) {
	t.Helper()
	w := model.NewWorld()
	step := func(turn int, a, b, moves string,
		p Preset) (game.Moves, Debug) {
		t.Helper()
		mice := fmt.Sprintf(`[{"id":"a","position":%s,"hp":100,"speed":5}`,
			a)
		if b != "" {
			mice += fmt.Sprintf(`,{"id":"b","position":%s,"hp":100,`+
				`"speed":5}`, b)
		}
		err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":%q,
			"turnNo":%d,"mice":%s],"moves":[%s]}`, round, turn, mice, moves)))
		if err != nil {
			t.Fatal(err)
		}
		return Plan(w, p, 100*time.Millisecond)
	}
	return w, step
}

const throwA = `{"mouseId":"a","action":"move","requested":1,"steps":1,
	"reason":"teleport","alive":true,"position":[306,300]}`

func TestOrderThroughATeleport(t *testing.T) {
	// Our human orders the squad onto the teleport that threw a. a holds
	// where it landed; b steps on the teleport, armed as it is. Once it has
	// thrown b too the order stands for the next squad.
	w, step := teleportWorld(t, "r90")
	step(1, "[302,300]", "[298,300]", "", nil)
	w.RecordMoves(game.Moves{RoundId: "r90", TurnNo: 1,
		Mice: []game.CommandMouse{{Id: "a", Path: [][]int{{303, 300}}}}})
	SetWaypoint("r90", cell{303, 300}, nil)
	step(2, "[306,300]", "[298,300]", throwA, nil)
	moves, debug := step(10, "[306,300]", "[300,300]", "", nil)
	paths := map[string][][]int{}
	for _, m := range moves.Mice {
		paths[m.Id] = m.Path
	}
	b := paths["b"]
	if len(paths["a"]) != 0 || len(b) != 3 || b[2][0] != 303 ||
		b[2][1] != 300 {
		t.Fatalf("paths %v, note %q: want a to hold and b onto the "+
			"teleport", paths, debug.Note)
	}
	w.RecordMoves(moves)
	_, debug = step(11, "[306,300]", "[304,303]",
		`{"mouseId":"b","action":"move","requested":3,"steps":3,
			"reason":"teleport","alive":true,"position":[304,303]}`, nil)
	served := "waypoint [303,300] served: the teleport threw every " +
		"mouse; the order stands"
	if !strings.Contains(debug.Note, served) {
		t.Fatalf("note %q: want the order served and standing", debug.Note)
	}
	// The squad it served plays on by the preset, and the note says so
	// once.
	moves, debug = step(12, "[306,300]", "[304,303]", "", nil)
	if debug.Waypoint != nil || strings.Contains(debug.Note, "waypoint") ||
		len(moves.Mice) == 0 || len(moves.Mice[0].Path) == 0 {
		t.Fatalf("moves %+v, debug %+v: want the squad to the exit",
			moves.Mice, debug)
	}
	// b comes back on the map: the order sends it through again, and a,
	// served, holds.
	_, debug = step(13, "[306,300]", "[298,300]",
		`{"mouseId":"b","action":"move","requested":0,"steps":0,
			"reason":"spawn","alive":true,"position":[298,300]}`, nil)
	if len(debug.Waypoint) != 2 || debug.Waypoint[0] != 303 ||
		!strings.Contains(debug.Note, "b: teleport [303,300]") ||
		!strings.Contains(debug.Note, "a: wait at [306,300]") {
		t.Fatalf("debug %+v: want b sent to the teleport", debug)
	}
	// The order given again is cancelled.
	SetWaypoint("r90", cell{303, 300}, nil)
	_, debug = step(14, "[306,300]", "[298,300]", "", nil)
	if debug.Waypoint != nil || !strings.Contains(debug.Note,
		"waypoint [303,300] cancelled by our human") {
		t.Fatalf("debug %+v: want the order cancelled", debug)
	}
}

// policy is the teleport policy of the presets, with a stall of 5 turns.
var policy = Preset{"stall": 5, "walkOut": 300, "reuseIn": 100,
	"throwHP": 50, "throw": 20}

// stallNotes plays a, with hp HP, by preset p: on turn 1 it steps from
// [302,300] onto the teleport on [303,300], 208 cells from the exit
// [450,450], which throws it to landing. It stands there on turns 6 and 7;
// stallNotes returns the planner's notes of those turns.
func stallNotes(t *testing.T, round string, p Preset, hp int, landing,
	cells string) [2]string {
	t.Helper()
	w := model.NewWorld()
	step := func(turn int, a, moves string) string {
		t.Helper()
		err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":%q,
			"turnNo":%d,"mice":[{"id":"a","position":%s,"hp":%d,
			"speed":5}],"cells":[%s],"moves":[%s]}`, round, turn, a, hp,
			cells, moves)))
		if err != nil {
			t.Fatal(err)
		}
		_, debug := Plan(w, p, 100*time.Millisecond)
		return debug.Note
	}
	step(1, "[302,300]", "")
	w.RecordMoves(game.Moves{RoundId: round, TurnNo: 1,
		Mice: []game.CommandMouse{{Id: "a", Path: [][]int{{303, 300}}}}})
	step(2, landing, fmt.Sprintf(`{"mouseId":"a","action":"move",
		"requested":1,"steps":1,"reason":"teleport","alive":true,
		"position":%s}`, landing))
	return [2]string{step(6, landing, ""), step(7, landing, "")}
}

func TestStuckMouseTriesATeleport(t *testing.T) {
	// D27: a mouse that has got no nearer the exit for the preset's stall
	// turns walks back onto the teleport that threw it. The throw to
	// [306,300], over cells never seen, is a landing it keeps: its clock
	// starts on turn 2. Outside walkOut, or at throwHP HP, or with spineBet
	// inside ring 2, it takes none.
	for _, c := range []struct {
		name string
		p    Preset
		hp   int
		want bool
	}{
		{"policy", policy, 100, true},
		{"outside walkOut", Preset{"stall": 5, "walkOut": 200}, 100, false},
		{"at throwHP", policy, 50, false},
		// D46: [303,300] lies 208 cells from the exit [450,450], inside
		// ring 2's outer edge at 220: there the spine rule leads.
		{"spineBet", Preset{"stall": 5, "walkOut": 300, "reuseIn": 100,
			"throwHP": 50, "throw": 20, "spineBet": 30}, 100, false},
	} {
		notes := stallNotes(t, "r91 "+c.name, c.p, c.hp, "[306,300]", "")
		for k, turn := range []int{6, 7} {
			want := c.want && turn == 7
			if got := strings.Contains(notes[k],
				"a: teleport [303,300]"); got != want {
				t.Fatalf("%s, turn %d: note %q, teleport want %v", c.name,
					turn, notes[k], want)
			}
		}
	}
}

func TestThrowBackOnWalkedGroundKeepsTheClock(t *testing.T) {
	// D27, ticket 28: the throw lands a farther from the exit, on seen
	// floor joined to where it stood, so its clock runs on from turn 1 and
	// it steps back on the teleport on turn 6, once the stall is up.
	notes := stallNotes(t, "r93", policy, 100, "[298,300]",
		"[298,300],[299,300],[300,300],[301,300],[302,300],[303,300]")
	if !strings.Contains(notes[0], "a: teleport [303,300]") {
		t.Fatalf("turn 6: note %q, want a back onto the teleport", notes[0])
	}
}

func TestStallEndsAfterGateTriesThrows(t *testing.T) {
	// Ticket 28: throws that gain nothing are tried again at once, but
	// gateTries of them in one stall restart the clocks: the squad looks
	// round for another "stall" turns.
	w := model.NewWorld()
	at := func(turn int) []game.DtoMouse {
		t.Helper()
		if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"r94",
			"turnNo":%d,"mice":[{"id":"a","position":[300,300],"hp":100}]}`,
			turn))); err != nil {
			t.Fatal(err)
		}
		return w.State.Mice
	}
	locateExit(&w.State)
	known := grid{terrain: w.Terrain, seenOnly: true}
	for turn := 1; turn <= 6; turn++ {
		if got := stalled(w, known, at(turn), false, 5); got != (turn == 6) {
			t.Fatalf("turn %d: stalled %v", turn, got)
		}
	}
	live := at(7)
	w.Throws = map[cell][]cell{{303, 300}: make([]cell, gateTries)}
	if stalled(w, known, live, false, 5) ||
		stalled(w, known, at(8), false, 5) {
		t.Fatal("still stalled after gateTries throws")
	}
}

func TestNoCommandToAMouseTheTeleportThrows(t *testing.T) {
	// postmortem/README.md, section 2, Teleports: a mouse standing on a
	// teleport is thrown the turn it is armed again, before it acts, and
	// the server drops its command (528 times in our rounds). The
	// teleport on [303,300] threw a on turn 1; a walked back onto it
	// while it recharged, and it is armed again on turn 6.
	w, step := teleportWorld(t, "r92")
	step(1, "[302,300]", "", "", nil)
	w.RecordMoves(game.Moves{RoundId: "r92", TurnNo: 1,
		Mice: []game.CommandMouse{{Id: "a", Path: [][]int{{303, 300}}}}})
	step(2, "[306,300]", "", throwA, nil)
	if moves, _ := step(5, "[303,300]", "", "", nil); len(moves.Mice) == 0 {
		t.Fatalf("turn 5: no command, want a still free to act")
	}
	moves, debug := step(6, "[303,300]", "", "", nil)
	if len(moves.Mice) > 0 ||
		!strings.Contains(debug.Note, "a: thrown by the teleport on [303,300]") {
		t.Fatalf("turn 6: commands %+v, want none; note %q", moves.Mice,
			debug.Note)
	}
}
