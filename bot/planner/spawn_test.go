package planner

import (
	"fmt"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// Round 18686-95f4eb, turns 3-20: the server refused a mouse the door of
// the spawn room three mates still stood in, the door was banned for all,
// and the three waited there till the spawn killed them.
func TestASpawnCellIsNoHazardWhileAMateIsInside(t *testing.T) {
	door := cell{38, 545}
	w := model.NewWorld()
	w.State = game.State{
		RoundId: "spawn-door", TurnNo: 4,
		Mice: []game.DtoMouse{
			{Id: "out", Hp: 100, Position: []int{38, 544}, ImmunityTurns: 6},
			{Id: "in", Hp: 100, Position: []int{35, 545}},
		},
		Moves: []game.DtoMoveResult{
			{MouseId: "out", Reason: "spawn", Steps: 2},
		},
	}
	spawns.round = ""
	spawns.sent = map[string][]cell{"out": {{38, 543}, {38, 544}, door}}
	if spawnCells(w)[door] {
		t.Fatal("the door is banned while a mate stands inside the spawn")
	}
	// The mate leaves: the server shows its spawn immunity.
	w.State.TurnNo, w.State.Moves = 5, nil
	w.State.Mice[1].ImmunityTurns = 7
	if !spawnCells(w)[door] {
		t.Fatal("the door is open to mice that have all left the spawn")
	}
	// Immunity runs out; both stay out.
	w.State.TurnNo = 14
	w.State.Mice[0].ImmunityTurns, w.State.Mice[1].ImmunityTurns = 0, 0
	if !spawnCells(w)[door] {
		t.Fatal("the ban was dropped when immunity ran out")
	}
	// A mouse that died is back in its spawn.
	w.State.TurnNo = 30
	w.State.Mice = w.State.Mice[:1]
	spawnCells(w)
	w.State.TurnNo = 36
	w.State.Mice = append(w.State.Mice,
		game.DtoMouse{Id: "in", Hp: 100, Position: []int{35, 545}})
	if spawnCells(w)[door] {
		t.Fatal("the door is banned for a mouse that came back in the spawn")
	}
}

// D37: on the map of 823 the outer ring corridor runs 393 from the
// centre (411,411). The mouse on [411,14] is 6 steps from past it, the
// cheese on [411,10] 4 steps out: 14 steps there and back in, more than
// one turn of immunity holds and less than two.
func TestAnImmuneMouseTakesLootOnlyIfItGetsInInTime(t *testing.T) {
	for immunity, takes := range map[int]bool{1: false, 2: true, 0: true} {
		got := plan(t, fmt.Sprintf(`{"roundId":"immune-loot-%d","turnNo":12,
			"size":[823,823],
			"mice":[{"id":"a","position":[411,14],"hp":100,"speed":8,
				"immunityTurns":%d}],
			"cheese":[[411,10]]}`, immunity, immunity))
		a := got["a"]
		if len(a) == 0 {
			t.Fatalf("immunity %d: no path", immunity)
		}
		if out := a[len(a)-1][1] < 14; out != takes {
			t.Fatalf("immunity %d: path %v, want the cheese taken: %v",
				immunity, a, takes)
		}
	}
}

// D37: the rim is the cells less than rimWidth inside the outer ring.
func TestRimCellsPayTheTax(t *testing.T) {
	defer func(e cell) { exit = e }(exit)
	exit = cell{411, 411}
	g := grid{rimTax: 3, rimWidth: 60}
	rim, inside := cell{411, 411 - 393 + 59}, cell{411, 411 - 393 + 61}
	if g.rimPrice(rim) != 3*unit || g.rimPrice(inside) != 0 {
		t.Fatalf("rim price %d, inside %d", g.rimPrice(rim), g.rimPrice(inside))
	}
}
