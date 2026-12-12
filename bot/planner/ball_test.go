package planner

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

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
