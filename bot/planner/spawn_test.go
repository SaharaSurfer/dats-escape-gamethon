package planner

import (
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
