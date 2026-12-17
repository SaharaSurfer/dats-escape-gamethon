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
		if a := leftBehindPath(t, ahead, ""); len(a) != 3 ||
			a[2][0] != 303 || a[2][1] != 300 {
			t.Fatalf("b %d ahead: path %v, want three steps onto the "+
				"teleport", ahead, a)
		}
	}
}

// leftBehindPath is a's path once the teleport has thrown b, which walked
// on ahead cells, with coins (a JSON list) lying about.
func leftBehindPath(t *testing.T, ahead int, coins string) [][]int {
	t.Helper()
	round := fmt.Sprintf("r63-%d%s", ahead, coins)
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
	if coins != "" {
		coins = `"coins":` + coins + `,`
	}
	for _, m := range step(fmt.Sprintf(`{"roundId":%q,"turnNo":10,`+mice+`,
		%s"cells":[%s]}`, round, fmt.Sprintf("[306,%d]", 300+ahead), coins,
		strings.Join(floor, ","))) {
		if m.Id == "a" {
			a = m.Path
		}
	}
	return a
}

func TestAMouseOnItsWayToATeleportTakesACoinInOneMove(t *testing.T) {
	// D25: a, left behind with room for coins, takes the coin 2 steps off
	// before the teleport on [303,300], and passes one 7 steps off, more
	// than its move of 5. Round 18900-aaa0b1, turns 222-332: de1422 with
	// 1 of 7 coins walked to teleports for 181 turns past coins 1-8 off.
	if a := leftBehindPath(t, 45, `[[300,302,1]]`); len(a) != 2 ||
		a[1][0] != 300 || a[1][1] != 302 {
		t.Fatalf("path %v, want two steps to the coin on [300,302]", a)
	}
	if a := leftBehindPath(t, 45, `[[300,307,1]]`); len(a) != 3 ||
		a[2][0] != 303 || a[2][1] != 300 {
		t.Fatalf("path %v, want three steps onto the teleport", a)
	}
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

// terrainJSON is g's known terrain as a state's cells and walls.
func terrainJSON(g grid) string {
	var floor, walls []string
	for c, t := range g.terrain {
		switch t {
		case model.Floor:
			floor = append(floor, fmt.Sprintf("[%d,%d]", c[0], c[1]))
		case model.Wall:
			walls = append(walls, fmt.Sprintf("[%d,%d]", c[0], c[1]))
		}
	}
	return fmt.Sprintf(`"cells":[%s],"walls":[%s]`,
		strings.Join(floor, ","), strings.Join(walls, ","))
}

// pocketGateNote is the planner's note once the teleport on [445,215], on
// ring 2's corridor north of the exit, has thrown b into the rooms given,
// sealed from the ring, and b walked on in; a stands on the corridor.
func pocketGateNote(t *testing.T, round string, p Preset, rooms []cell,
	links [][2]cell) string {
	t.Helper()
	g := deep(rooms, links)
	for y := 216; y <= 218; y++ { // no way in from the ring
		g.terrain[cell{411, y}], g.terrain[cell{412, y}] =
			model.Wall, model.Wall
	}
	terrain := terrainJSON(g)
	w := model.NewWorld()
	step := func(turn int, b, moves string) string {
		t.Helper()
		err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":%q,
			"turnNo":%d,"size":[823,823],"mice":[
			{"id":"a","position":[440,215],"hp":100,"speed":5,
				"pocket":{"cheese":2},"equipment":{"cap":1}},
			{"id":"b","position":%s,"hp":100,"speed":5,
				"pocket":{"cheese":2},"equipment":{"cap":1}}],%s,
			"moves":[%s]}`, round, turn, b, terrain, moves)))
		if err != nil {
			t.Fatal(err)
		}
		_, d := Plan(w, p, 100*time.Millisecond)
		return d.Note
	}
	step(1, "[444,215]", "")
	w.RecordMoves(game.Moves{RoundId: round, TurnNo: 1,
		Mice: []game.CommandMouse{{Id: "b", Path: [][]int{{445, 215}}}}})
	step(2, "[411,240]", `{"mouseId":"b","action":"move","requested":1,
		"steps":1,"reason":"teleport","alive":true,"position":[411,240]}`)
	return step(10, "[411,250]", "")
}

func TestNoMateFollowsAThrowIntoAPocket(t *testing.T) {
	// D25, D46: the field takes unseen cells as open, so b, thrown into
	// rooms sealed from the ring, reads nearer the exit than a on the
	// ring. In rounds 18900 (turns 161, 195) and 18911 (turn 272) such
	// a mate drew mice off the spine into pockets. With spineBet a
	// follows b into a braid, a pocket's shape, no more; into a corridor
	// of rooms, likelier a spine than not, it still does.
	braid, braidLinks := braid(101, 103, 54, 63)
	corridor, corridorLinks := line(102, 54, 63)
	for _, c := range []struct {
		name  string
		p     Preset
		rooms []cell
		links [][2]cell
		want  bool
	}{
		{"braid", Preset{"frontier": 20}, braid, braidLinks, true},
		{"braid, spineBet", Preset{"frontier": 20, "spineBet": 30}, braid,
			braidLinks, false},
		{"corridor, spineBet", Preset{"frontier": 20, "spineBet": 30},
			corridor, corridorLinks, true},
	} {
		note := pocketGateNote(t, "r67 "+c.name, c.p, c.rooms, c.links)
		if got := strings.Contains(note, "a: teleport [445,215]"); got != c.want {
			t.Errorf("%s: note %q, a to the teleport want %v", c.name, note,
				c.want)
		}
	}
}

func TestNoChainWalkThroughTheUnseenInsideRing2(t *testing.T) {
	// Ticket 28, D46: the teleport on [430,395] threw b onto the floor we
	// know joins the exit [411,411]. a, 44 cells from the exit on floor
	// joined to nothing we know, walks for it through the unseen; with
	// spineBet, inside ring 2, it looks round as a leader would instead.
	// In round 18906, turns 835-899, a mouse with 7 coins on [427,391]
	// walked so for [556,374], and its coins burned.
	var floor []string
	for x := 409; x <= 413; x++ {
		for y := 395; y <= 413; y++ {
			floor = append(floor, fmt.Sprintf("[%d,%d]", x, y))
		}
	}
	for x := 378; x <= 382; x++ {
		floor = append(floor, fmt.Sprintf("[%d,380]", x))
	}
	cells := strings.Join(floor, ",")
	for _, c := range []struct {
		name string
		p    Preset
		want string
	}{
		{"frontier", Preset{"frontier": 20}, "a: teleport [430,395]"},
		{"spineBet", Preset{"frontier": 20, "spineBet": 30}, "a: look"},
	} {
		round := "r68 " + c.name
		w := model.NewWorld()
		step := func(turn int, b, moves string) string {
			t.Helper()
			err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":%q,
				"turnNo":%d,"size":[823,823],"mice":[
				{"id":"a","position":[380,380],"hp":100,"speed":5,
					"pocket":{"cheese":2},"equipment":{"cap":1}},
				{"id":"b","position":%s,"hp":100,"speed":5,
					"pocket":{"cheese":2},"equipment":{"cap":1}}],
				"cells":[%s],"moves":[%s]}`, round, turn, b, cells, moves)))
			if err != nil {
				t.Fatal(err)
			}
			_, d := Plan(w, c.p, 100*time.Millisecond)
			return d.Note
		}
		step(1, "[429,395]", "")
		w.RecordMoves(game.Moves{RoundId: round, TurnNo: 1,
			Mice: []game.CommandMouse{{Id: "b", Path: [][]int{{430, 395}}}}})
		step(2, "[411,398]", `{"mouseId":"b","action":"move","requested":1,
			"steps":1,"reason":"teleport","alive":true,"position":[411,398]}`)
		if note := step(10, "[411,405]", ""); !strings.Contains(note, c.want) {
			t.Errorf("%s: note %q, want %q", c.name, note, c.want)
		}
	}
}

func TestLeftBehindOnlyByAMateLikelierOnTheSpine(t *testing.T) {
	// D46: a braid of 30 rooms, a braid of 6 and a corridor of 10 rooms
	// inside ring 2. A mate in a pocket's shape leaves behind no mouse on
	// the ring or on a likelier component, but one on a worse one; a
	// mate in the corridor, likelier a spine than not, leaves any behind.
	g := ringStretch(380, 460, 411)
	big, bigLinks := braid(98, 100, 54, 63)
	lattice(g, big, bigLinks, 393, 216, 406, 258)
	small, smallLinks := braid(102, 103, 54, 56)
	lattice(g, small, smallLinks, 409, 216, 418, 230)
	corridor, corridorLinks := line(106, 54, 63)
	lattice(g, corridor, corridorLinks, 425, 216, 430, 258)
	s := newSpines(g, 30)
	bigAt, smallAt, corridorAt, ring := cell{395, 240}, cell{411, 224},
		cell{427, 240}, cell{420, 212}
	for _, c := range []struct {
		name     string
		mate, at cell
		want     bool
	}{
		{"small braid, mouse in the corridor", smallAt, corridorAt, false},
		{"small braid, mouse on the ring", smallAt, ring, false},
		{"small braid, mouse in the big braid", smallAt, bigAt, true},
		{"corridor, mouse in the small braid", corridorAt, smallAt, true},
		{"corridor, mouse on the ring", corridorAt, ring, true},
	} {
		if got := s.behind(c.mate, c.at); got != c.want {
			mate, _ := s.at(c.mate)
			own, _ := s.at(c.at)
			t.Errorf("%s: left behind %v, want %v (mate %+v, own %+v)",
				c.name, got, c.want, mate, own)
		}
	}
	if !(*spines)(nil).behind(smallAt, corridorAt) {
		t.Error("with no spine test every mouse may be left behind")
	}
}
