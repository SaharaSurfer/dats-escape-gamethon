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

func TestMouseLeftBehindTakesTheTeleport(t *testing.T) {
	// D25, after round 18528-fa04ec, turn 559. The teleport on [303,300]
	// throws b to [306,300], and b walks on. No seen floor joins a to it,
	// so a steps on the teleport, armed as it is: b need only be ahead.
	for _, ahead := range []int{45, 10} {
		if a := leftBehindPath(t, ahead); len(a) != 3 ||
			a[2][0] != 303 || a[2][1] != 300 {
			t.Fatalf("b %d ahead: path %v, want three steps onto the "+
				"teleport", ahead, a)
		}
	}
}

// leftBehindPath is a's path once the teleport has thrown b, which walked
// on ahead cells.
func leftBehindPath(t *testing.T, ahead int) [][]int {
	t.Helper()
	round := fmt.Sprintf("r63-%d", ahead)
	w := model.NewWorld()
	step := func(state string) []game.CommandMouse {
		t.Helper()
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		moves, _ := Plan(w, nil, 100*time.Millisecond)
		return moves.Mice
	}
	const mice = `"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5,
			"pocket":{"cheese":2},"equipment":{"cap":1}},
		{"id":"b","position":%s,"hp":100,"speed":5,
			"pocket":{"cheese":2},"equipment":{"cap":1}}]`
	step(fmt.Sprintf(`{"roundId":%q,"turnNo":1,`+mice+`,
		"cells":[[301,300]]}`, round, "[302,300]"))
	w.RecordMoves(game.Moves{RoundId: round, TurnNo: 1,
		Mice: []game.CommandMouse{{Id: "b", Path: [][]int{{303, 300}}}}})
	step(fmt.Sprintf(`{"roundId":%q,"turnNo":2,`+mice+`,
		"moves":[{"mouseId":"b","action":"move","requested":1,"steps":1,
			"reason":"teleport","alive":true,"position":[306,300]}]}`,
		round, "[306,300]"))
	var floor []string
	for y := 300; y <= 300+ahead; y++ {
		floor = append(floor, fmt.Sprintf("[306,%d]", y))
	}
	var a [][]int
	for _, m := range step(fmt.Sprintf(`{"roundId":%q,"turnNo":10,`+mice+`,
		"cells":[%s]}`, round, fmt.Sprintf("[306,%d]", 300+ahead),
		strings.Join(floor, ","))) {
		if m.Id == "a" {
			a = m.Path
		}
	}
	return a
}
