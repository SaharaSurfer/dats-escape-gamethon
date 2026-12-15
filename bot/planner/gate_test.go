package planner

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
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

func TestMateLooksRoundWhileOneTakesTheTeleport(t *testing.T) {
	// D25, after round 18564-53787c, turns 340-640: four mice took the
	// teleport on [408,184] 50 times between them, one every five turns
	// with the rest standing beside it. Here the teleport on [303,300]
	// threw b ahead; a, nearest it, takes it, and c looks round its own
	// ground instead of standing behind a.
	const round = "r64"
	w := model.NewWorld()
	step := func(state string) (map[string][][]int, string) {
		t.Helper()
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		moves, d := Plan(w, Preset{"frontier": 20}, 100*time.Millisecond)
		got := map[string][][]int{}
		for _, m := range moves.Mice {
			got[m.Id] = m.Path
		}
		return got, d.Note
	}
	const mice = `"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5,
			"pocket":{"cheese":2},"equipment":{"cap":1}},
		{"id":"b","position":%s,"hp":100,"speed":5,
			"pocket":{"cheese":2},"equipment":{"cap":1}},
		{"id":"c","position":[298,300],"hp":100,"speed":5,
			"pocket":{"cheese":2},"equipment":{"cap":1}}]`
	step(fmt.Sprintf(`{"roundId":%q,"turnNo":1,`+mice+`,
		"cells":[[301,300],[299,300],[298,301],[298,302]],
		"walls":[[297,300],[298,299],[299,299],[300,299],[301,299],
			[299,301],[300,301],[301,301],[297,301],[299,302],[297,302]]}`,
		round, "[302,300]"))
	w.RecordMoves(game.Moves{RoundId: round, TurnNo: 1,
		Mice: []game.CommandMouse{{Id: "b", Path: [][]int{{303, 300}}}}})
	step(fmt.Sprintf(`{"roundId":%q,"turnNo":2,`+mice+`,
		"moves":[{"mouseId":"b","action":"move","requested":1,"steps":1,
			"reason":"teleport","alive":true,"position":[306,300]}]}`,
		round, "[306,300]"))
	var floor []string
	for y := 300; y <= 310; y++ {
		floor = append(floor, fmt.Sprintf("[306,%d]", y))
	}
	got, note := step(fmt.Sprintf(`{"roundId":%q,"turnNo":10,`+mice+`,
		"cells":[%s]}`, round, "[306,310]", strings.Join(floor, ",")))
	if a := got["a"]; len(a) != 3 || a[2][0] != 303 {
		t.Fatalf("a: path %v, want three steps onto the teleport; note %q",
			a, note)
	}
	if !strings.Contains(note, "c: look") {
		t.Fatalf("note %q, want c looking round", note)
	}
	if c := got["c"]; len(c) == 0 || c[len(c)-1][0] == 303 {
		t.Fatalf("c: path %v, want a way to the unseen", c)
	}
}

func TestMouseWaitingOnATeleportLooksRound(t *testing.T) {
	// DECISIONS, Squad shape: a mouse waiting on a teleport for its throw
	// is not idle. The teleport on [303,300] threw b on turn 1 and is
	// armed again on turn 6; a, left behind, stands on it meanwhile.
	// It turns to look round, dashes at an enemy it can kill, and on
	// turn 6 gets no command: the throw comes before it acts.
	const round = "r65"
	w := model.NewWorld()
	step := func(state string) (map[string]game.CommandMouse, string) {
		t.Helper()
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		moves, d := Plan(w, nil, 100*time.Millisecond)
		got := map[string]game.CommandMouse{}
		for _, m := range moves.Mice {
			got[m.Id] = m
		}
		return got, d.Note
	}
	const mice = `"mice":[
		{"id":"a","position":%s,"hp":100,"speed":5,"facing":"down",
			"pocket":{"cheese":2},"equipment":{"cap":1}},
		{"id":"b","position":%s,"hp":100,"speed":5,
			"pocket":{"cheese":2},"equipment":{"cap":1}}]`
	step(fmt.Sprintf(`{"roundId":%q,"turnNo":1,`+mice+`,
		"cells":[[301,300]]}`, round, "[300,300]", "[302,300]"))
	w.RecordMoves(game.Moves{RoundId: round, TurnNo: 1,
		Mice: []game.CommandMouse{{Id: "b", Path: [][]int{{303, 300}}}}})
	step(fmt.Sprintf(`{"roundId":%q,"turnNo":2,`+mice+`,
		"moves":[{"mouseId":"b","action":"move","requested":1,"steps":1,
			"reason":"teleport","alive":true,"position":[306,300]}]}`,
		round, "[300,300]", "[306,300]"))
	var floor []string
	for y := 300; y <= 310; y++ {
		floor = append(floor, fmt.Sprintf("[306,%d]", y))
	}
	on := func(turn int, enemy string) (game.CommandMouse, string) {
		t.Helper()
		got, note := step(fmt.Sprintf(`{"roundId":%q,"turnNo":%d,`+mice+`,
			"cells":[%s],"enemy":[%s]}`, round, turn, "[303,300]",
			"[306,310]", strings.Join(floor, ","), enemy))
		return got["a"], note
	}
	a, note := on(3, "")
	if !strings.Contains(note, "a: teleport [303,300], waiting on it") ||
		a.Facing != "up" || len(a.Path) > 0 {
		t.Fatalf("turn 3: command %+v, want a turn about on the "+
			"teleport; note %q", a, note)
	}
	// Facing down, it strikes the enemy below: a kill from any side.
	a, note = on(4, `{"id":"x","position":[303,304],"hp":20,
		"facing":"down","dashCooldown":2,"seenBy":["a"]}`)
	if a.Target != "x" {
		t.Fatalf("turn 4: command %+v, want a dash at x; note %q", a, note)
	}
	if a, note = on(6, ""); a.Id != "" ||
		!strings.Contains(note, "a: thrown by the teleport on [303,300]") {
		t.Fatalf("turn 6: command %+v, want none; note %q", a, note)
	}
}

func TestMatesRetakeTheTeleportAnEvacueeTook(t *testing.T) {
	// Ticket 28, after round 18674-62b6ef, turns 425-446: the teleport on
	// [408,440] threw df14b0 east of the wall that sealed the squad's
	// corridor, and it walked out; its mates, with no seen way to the
	// exit, never took the teleport again. Here the exit is [20,20], the
	// squad's corridor x 10-12, open only to the unseen south, is walled
	// off by x 13, and the teleport on [12,30] threw d to [16,30], from
	// where it walked out up x 16. The carrier a goes for the teleport
	// before b, nearer it with no coin, which queues beside it, and goes
	// again after a throw that lands it back in the corridor.
	const round = "r66"
	w := model.NewWorld()
	var floor, walls []string
	for x := 10; x <= 12; x++ {
		for y := 25; y <= 35; y++ {
			floor = append(floor, fmt.Sprintf("[%d,%d]", x, y))
		}
	}
	for y := 24; y <= 36; y++ {
		walls = append(walls, fmt.Sprintf("[9,%d]", y),
			fmt.Sprintf("[13,%d]", y))
	}
	for x := 10; x <= 12; x++ {
		walls = append(walls, fmt.Sprintf("[%d,24]", x))
	}
	for y := 20; y <= 30; y++ {
		floor = append(floor, fmt.Sprintf("[16,%d]", y))
	}
	for x := 17; x <= 22; x++ {
		for y := 18; y <= 22; y++ {
			floor = append(floor, fmt.Sprintf("[%d,%d]", x, y))
		}
	}
	terrain := fmt.Sprintf(`"cells":[%s],"walls":[%s]`,
		strings.Join(floor, ","), strings.Join(walls, ","))
	const mouse = `{"id":%q,"position":%s,"hp":100,"speed":5,` +
		`"pocket":{"cheese":2,"coins":%d},"equipment":{"cap":1}}`
	step := func(turn int, d, a, moves string) (map[string][][]int, string) {
		t.Helper()
		mice := []string{fmt.Sprintf(mouse, "a", a, 7),
			fmt.Sprintf(mouse, "b", "[11,31]", 0)}
		if d != "" {
			mice = append(mice, fmt.Sprintf(mouse, "d", d, 7))
		}
		err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":%q,
			"turnNo":%d,"size":[41,41],"mice":[%s],%s,"moves":[%s]}`,
			round, turn, strings.Join(mice, ","), terrain, moves)))
		if err != nil {
			t.Fatal(err)
		}
		moves2, d2 := Plan(w, Preset{"frontier": 20}, 100*time.Millisecond)
		w.RecordMoves(moves2)
		got := map[string][][]int{}
		for _, m := range moves2.Mice {
			got[m.Id] = m.Path
		}
		return got, d2.Note
	}
	step(1, "[11,30]", "[10,33]", "")
	w.RecordMoves(game.Moves{RoundId: round, TurnNo: 1,
		Mice: []game.CommandMouse{{Id: "d", Path: [][]int{{12, 30}}}}})
	step(2, "[16,30]", "[10,33]", `{"mouseId":"d","action":"move",
		"requested":1,"steps":1,"reason":"teleport","alive":true,
		"position":[16,30]}`)
	step(3, "[16,25]", "[10,33]", "")
	got, note := step(4, "", "[10,33]", "")
	if a := got["a"]; !strings.Contains(note, "a: teleport [12,30]") ||
		len(a) == 0 || a[len(a)-1][0] != 12 || a[len(a)-1][1] != 30 {
		t.Fatalf("a: path %v, want onto the teleport; note %q", a, note)
	}
	if b := got["b"]; !strings.Contains(note, "b: teleport") ||
		len(b) > 0 && b[len(b)-1][0] == 12 && b[len(b)-1][1] == 30 {
		t.Fatalf("b: path %v, want beside the teleport, leaving the throw "+
			"to the carrier; note %q", b, note)
	}
	// The throw lands a back in the corridor: it takes the teleport again.
	step(5, "", "[12,30]", "")
	got, note = step(10, "", "[11,26]", "")
	if a := got["a"]; !strings.Contains(note, "a: teleport [12,30]") {
		t.Fatalf("a: path %v after a bad landing, want the teleport "+
			"again; note %q", a, note)
	}
}

func TestQueuePutsCoinCarriersFirst(t *testing.T) {
	// DECISIONS, Squad shape: mates queue one per throw, coin carriers
	// first. a stands on the gate with no coin, b went for it last turn
	// with one, c carries five, d none, and e, not left behind, three.
	gate := map[cell]bool{{10, 10}: true}
	mouse := func(id string, x, coins int) game.DtoMouse {
		return game.DtoMouse{Id: id, Position: []int{x, 10},
			Pocket: game.DtoMousePocket{Coins: coins}}
	}
	live := []game.DtoMouse{mouse("a", 10, 0), mouse("b", 30, 1),
		mouse("c", 20, 5), mouse("d", 11, 0), mouse("e", 12, 3)}
	left := map[string]bool{"a": true, "b": true, "c": true, "d": true}
	var got []string
	for _, mo := range queue(live, left, gate, map[string]bool{"b": true}) {
		got = append(got, mo.Id)
	}
	if want := "b c a d"; strings.Join(got, " ") != want {
		t.Fatalf("queue %v, want %s", got, want)
	}
}

func TestPricedByTheShareOfLandings(t *testing.T) {
	// D27: a throw is priced by its expected tries. The teleport on
	// [10,10] threw our mice four times: three onto the seen corridor
	// y 10 beside it, once onto [10,18] beyond the wall on y 15.
	known := grid{terrain: map[cell]model.Terrain{}, seenOnly: true}
	for x := 5; x <= 15; x++ {
		known.terrain[cell{x, 10}] = model.Floor
		known.terrain[cell{x, 18}] = model.Floor
		known.terrain[cell{x, 15}] = model.Wall
	}
	jumps := map[cell][]cell{{10, 10}: {{12, 10}, {8, 10}, {10, 18},
		{12, 10}}}
	got := priced(known, jumps, 20, func(cell) bool { return true })
	// 4 throws for 3 landings on that ground, at 20 steps a try.
	third := int(math.Round(20 * unit * 4 / 3.0))
	want := []landing{{cell{12, 10}, third},
		{cell{8, 10}, third}, {cell{10, 18}, 80 * unit}}
	if !slices.Equal(got[cell{10, 10}], want) {
		t.Fatalf("priced %v, want %v", got, want)
	}
	if got = priced(known, jumps, 20,
		func(cell) bool { return false }); len(got) > 0 {
		t.Fatalf("priced %v, want none where the policy takes no throw", got)
	}
}
