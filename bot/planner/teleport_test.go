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

func TestStuckMouseTriesATeleport(t *testing.T) {
	// D27: a mouse that has got no nearer the exit for the preset's
	// "stuck" turns walks back onto the teleport that threw it.
	w, step := teleportWorld(t, "r91")
	p := Preset{"stuck": 5}
	step(1, "[302,300]", "", "", p)
	w.RecordMoves(game.Moves{RoundId: "r91", TurnNo: 1,
		Mice: []game.CommandMouse{{Id: "a", Path: [][]int{{303, 300}}}}})
	step(2, "[306,300]", "", throwA, p)
	for _, turn := range []int{6, 7} {
		want := turn == 7
		_, debug := step(turn, "[306,300]", "", "", p)
		if got := strings.Contains(debug.Note,
			"a: teleport [303,300]"); got != want {
			t.Fatalf("turn %d: note %q, teleport want %v", turn,
				debug.Note, want)
		}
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
