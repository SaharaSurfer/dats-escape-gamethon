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
	// where it landed; b steps on the teleport, armed as it is, and the
	// order ends once it has thrown b too.
	w, step := teleportWorld(t, "r90")
	step(1, "[302,300]", "[298,300]", "", nil)
	w.RecordMoves(game.Moves{RoundId: "r90", TurnNo: 1,
		Mice: []game.CommandMouse{{Id: "a", Path: [][]int{{303, 300}}}}})
	SetWaypoint("r90", cell{303, 300})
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
	if !strings.Contains(debug.Note,
		"waypoint [303,300] reached: the teleport threw every mouse") {
		t.Fatalf("note %q: want the order reached", debug.Note)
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
