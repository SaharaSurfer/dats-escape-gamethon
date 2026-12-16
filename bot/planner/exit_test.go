package planner

import (
	"fmt"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// nearPocket boxes the exit at [450,450] in seen walls. The squad stands
// at radius 6 in a seen corridor along row 456, from x 450 to 495. Off it
// two unseen channels lead to the exit: at [465,455], radius 16, one 5
// cells long that the predicted map takes for walls; at [490,455],
// radius 40, one straight back west along row 450 that it takes for
// floor. So it was in round 18812-7a447e, turns 336-420: the leader stood
// at radius 5, walled off, and the frontiers whose way on looked shortest
// lay farther out each time, to radius 104.
func nearPocket() grid {
	exit = cell{450, 450}
	g := grid{terrain: map[cell]model.Terrain{}}
	for x := 440; x <= 500; x++ {
		for y := 440; y <= 470; y++ {
			g.terrain[cell{x, y}] = model.Wall
		}
	}
	set := func(x0, y0, x1, y1 int, t model.Terrain) {
		for x := x0; x <= x1; x++ {
			for y := y0; y <= y1; y++ {
				if t == model.Unknown {
					delete(g.terrain, cell{x, y})
				} else {
					g.terrain[cell{x, y}] = t
				}
			}
		}
	}
	set(448, 448, 452, 452, model.Unknown) // the exit
	set(450, 456, 495, 456, model.Floor)   // the corridor
	set(453, 450, 490, 450, model.Unknown) // the way back west
	set(490, 451, 490, 455, model.Unknown)
	set(465, 451, 465, 455, model.Unknown) // the way through walls
	walls := map[cell]float64{}
	for y := 451; y <= 455; y++ {
		walls[cell{465, y}] = 0.01
	}
	g.guess = guessing(901, walls)
	g.guess.cut = 0.001 // none a probable wall (D29)
	return g
}

func TestFrontierPathKeepsWithinTheExitFence(t *testing.T) {
	// D42: the way on through the walls looks dearer than the one by
	// [490,455], so without a fence the leader walks 40 cells out. Fenced
	// at its squad's best radius, 6, plus 20, it looks at [465,455].
	g := nearPocket()
	from := cell{450, 456}
	f := newField(g, exit, game.ExitRadius)
	if _, unseen, _ := frontierPath(g, f, from, 8, 20, cell{}, false, 1,
		nil); unseen != (cell{490, 455}) {
		t.Fatalf("no fence: want [490,455], got %v", unseen)
	}
	g.exitFence, g.exitSlack = 26, 20
	if _, unseen, _ := frontierPath(g, f, from, 8, 20, cell{}, false, 1,
		nil); unseen != (cell{465, 455}) {
		t.Fatalf("fenced: want [465,455], got %v", unseen)
	}
	// D26: nor does it keep walking to an unseen cell past the fence.
	if _, unseen, _ := frontierPath(g, f, from, 8, 20, cell{490, 455}, true,
		1, nil); unseen != (cell{465, 455}) {
		t.Fatalf("kept: want [465,455], got %v", unseen)
	}
}

func TestExitFenceWidensOutOfAClosedPocket(t *testing.T) {
	// D42: with [465,455] seen walled, no frontier lies
	// within the fence: it widens by its slack until [490,455] counts,
	// rather than leave the squad standing.
	g := nearPocket()
	g.terrain[cell{465, 455}] = model.Wall
	g.exitFence, g.exitSlack = 26, 20
	f := newField(g, exit, game.ExitRadius)
	p, unseen, _ := frontierPath(g, f, cell{450, 456}, 8, 20, cell{}, false,
		1, nil)
	if unseen != (cell{490, 455}) || len(p) == 0 || p[0] != (cell{451, 456}) {
		t.Fatalf("want a step east to [490,455], got %v to %v",
			p, unseen)
	}
}

func TestExitFenceFollowsTheSquadsBestRadius(t *testing.T) {
	exit = cell{411, 411}
	at := func(round string, pos map[string]cell) float64 {
		s := &game.State{RoundId: round}
		var live []game.DtoMouse
		for id, c := range pos {
			live = append(live, game.DtoMouse{Id: id,
				Position: []int{c[0], c[1]}})
		}
		return exitFence(s, live, 30, 20)
	}
	if got := at("f1", map[string]cell{"a": {411, 451}}); got != 0 {
		t.Fatalf("radius 40: fence %v, want none", got)
	}
	if got := at("f1", map[string]cell{"a": {411, 451},
		"b": {411, 436}}); got != 45 {
		t.Fatalf("radius 25: fence %v, want 45", got)
	}
	// Walked back out, the squad keeps its best.
	if got := at("f1", map[string]cell{"a": {411, 451},
		"b": {411, 511}}); got != 45 {
		t.Fatalf("walked out: fence %v, want 45", got)
	}
	// The best of a mouse no longer alive does not count.
	if got := at("f1", map[string]cell{"a": {411, 451}}); got != 0 {
		t.Fatalf("its mate gone: fence %v, want none", got)
	}
	if got := at("f2", map[string]cell{"b": {411, 511}}); got != 0 {
		t.Fatalf("next round: fence %v, want none", got)
	}
}

func TestExitFrameWallsTheRingAndOpensTheArms(t *testing.T) {
	// D42: the ring round the exit square is wall but for the mouths on
	// lanes 411 and 412; the first 6 cells of an arm are floor as often
	// as a mouth is open, every time once the mouth is seen open, and no
	// more than the predicted map says past a wall seen on the arm. The
	// cells round them keep their guess, here 1.
	exit = cell{411, 411}
	half := func(cell) float64 { return 0.5 }
	q := guessing(823, nil)
	terrain := map[cell]model.Terrain{{416, 412}: model.Wall,
		{411, 408}: model.Floor, {412, 408}: model.Floor}
	exitFrame(q, terrain, half, 8)
	for c, want := range map[cell]float64{
		{414, 410}: 0, {414, 413}: 0, {408, 408}: 0, {413, 414}: 0,
		{414, 411}: MouthOpen, {415, 412}: MouthOpen, // east, up to the wall
		{416, 411}: 0.5, {417, 411}: 0.5, // past it
		{408, 411}: MouthOpen, {403, 412}: MouthOpen, {402, 411}: 1, // west
		{411, 407}: 1, {412, 403}: 1, // north, its mouth seen open
	} {
		if got := q.floor(c); float32(got) != float32(want) {
			t.Errorf("%v: floor %v, want %v", c, got, want)
		}
	}
}

func TestCarrierNearTheExitTakesOnlyLootOnItsWay(t *testing.T) {
	// D42: 20 cells north of the exit a carrier leaves a coin 6 cells off
	// its way, which it takes 150 cells out, and still fetches cheese as
	// far off (our human, 2026-12-16: cheese stays important). In round
	// 18819-821e6e, turns 284-300, the leader at radius 13 took a coin, a
	// bag and a coin round the exit, and the squad never got out.
	for _, tc := range []struct {
		y, cheese int
		loot      string
		takes     bool
	}{
		{430, 1, "coins", false},
		{300, 1, "coins", true},
		{430, 0, "cheese", true},
	} {
		lootAt := fmt.Sprintf(`[456,%d,1]`, tc.y)
		if tc.loot == "cheese" {
			lootAt = fmt.Sprintf(`[456,%d]`, tc.y)
		}
		got := plan(t, fmt.Sprintf(`{"roundId":"r41-%d-%s","turnNo":1,"mice":[
			{"id":"a","position":[450,%d],"hp":100,"speed":8,
				"pocket":{"coins":3,"cheese":%d}}],
			"%s":[%s]}`, tc.y, tc.loot, tc.y, tc.cheese, tc.loot, lootAt))
		a := got["a"]
		took := len(a) > 0 && a[len(a)-1][0] == 456
		if took != tc.takes {
			t.Errorf("%s at row %d: path %v, takes it %v, want %v",
				tc.loot, tc.y, a, took, tc.takes)
		}
	}
}
