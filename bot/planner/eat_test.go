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

// eating is the eat thresholds of bot/presets.json.
var eating = Preset{"eatAhead": 75, "eatAnywhere": 50}

// eatWorld puts mouse a, with one piece of cheese, at hp on [x,450], in a
// corridor along row 450 from x 430 to the exit at [450,450]. The line of
// a ball crosses the corridor on column 433, seen floor from y 440 to 450.
// We saw the ball on [433,443], rolling down, on turn 1, and it is turn
// 20: the ball is unseen for so long that its sweep bans nothing, but its
// line stays. With walked, every cell is walked floor.
func eatWorld(t *testing.T, x, hp int, walked bool) *model.World {
	t.Helper()
	var cells, walls []string
	for y := 440; y <= 450; y++ {
		cells = append(cells, fmt.Sprintf("[433,%d]", y))
	}
	for x := 430; x <= 450; x++ {
		cells = append(cells, fmt.Sprintf("[%d,450]", x))
		if x != 433 {
			walls = append(walls, fmt.Sprintf("[%d,449]", x))
		}
		walls = append(walls, fmt.Sprintf("[%d,451]", x))
	}
	walls = append(walls, "[429,450]")
	terrain := fmt.Sprintf(`"cells":[%s],"walls":[%s]`,
		strings.Join(cells, ","), strings.Join(walls, ","))
	round := fmt.Sprintf("eat-%d-%d-%t", x, hp, walked)
	w := model.NewWorld()
	for _, state := range []string{
		fmt.Sprintf(`{"roundId":%q,"turnNo":1,%s,"traps":[{"type":"ball",
			"position":[433,443],"facing":"down"}]}`, round, terrain),
		fmt.Sprintf(`{"roundId":%q,"turnNo":20,%s,"mice":[{"id":"a",
			"position":[%d,450],"hp":%d,"speed":8,"pocket":{"cheese":1}}]}`,
			round, terrain, x, hp),
	} {
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
	}
	if walked {
		w.Walked = map[cell]bool{}
		for x := 420; x <= 460; x++ {
			for y := 435; y <= 460; y++ {
				w.Walked[cell{x, y}] = true
			}
		}
	}
	if hazards(w)[cell{433, 450}] {
		t.Fatal("the ball's sweep bans [433,450]; the test wants only its line")
	}
	return w
}

// eats plans the turn and reports whether mouse a eats, failing unless
// it either eats or moves.
func eats(t *testing.T, w *model.World) bool {
	t.Helper()
	moves, d := Plan(w, eating, 100*time.Millisecond)
	var cmd game.CommandMouse
	for _, m := range moves.Mice {
		if m.Id == "a" {
			cmd = m
		}
	}
	if cmd.Heal > 0 && cmd.Path != nil || cmd.Heal == 0 && len(cmd.Path) == 0 {
		t.Fatalf("command %+v, want a heal or a move; note %q", cmd, d.Note)
	}
	return cmd.Heal > 0
}

func TestEatsAtHalfHPOnProvenGround(t *testing.T) {
	// D16: at 50 HP the next hatch kills, so the mouse eats wherever it
	// goes; at 51 on walked floor off any line, it walks on.
	if !eats(t, eatWorld(t, 437, 50, true)) {
		t.Error("at 50 HP the mouse does not eat")
	}
	if eats(t, eatWorld(t, 437, 51, true)) {
		t.Error("at 51 HP the mouse eats before proven ground")
	}
}

func TestEatsBeforeUnprovenGroundAt75HP(t *testing.T) {
	// D16: a hatch takes 50, so at 75 HP a mouse eats before it steps on
	// floor no mouse has walked; at 76 it survives a hatch and walks on.
	if !eats(t, eatWorld(t, 437, 75, false)) {
		t.Error("at 75 HP the mouse steps onto unproven ground uneaten")
	}
	if eats(t, eatWorld(t, 437, 76, false)) {
		t.Error("at 76 HP the mouse eats")
	}
}

func TestEatsBeforeCrossingABallLineAt75HP(t *testing.T) {
	// D16: a ball takes 75, so at 75 HP a mouse eats before its path
	// crosses a ball's line, though every cell is walked; the ball on
	// column 433 has not been seen for 19 turns.
	if !eats(t, eatWorld(t, 430, 75, true)) {
		t.Error("at 75 HP the mouse crosses the ball's line uneaten")
	}
	if eats(t, eatWorld(t, 430, 76, true)) {
		t.Error("at 76 HP the mouse eats before the line")
	}
}

func TestNeverEatsOnABallLine(t *testing.T) {
	// D14: a ball crushes a mouse that eats on its way, so a mouse at
	// 25 HP on the ball's line steps off it first, and eats beside it.
	if eats(t, eatWorld(t, 433, 25, true)) {
		t.Error("the mouse eats on the ball's line")
	}
	if !eats(t, eatWorld(t, 432, 25, true)) {
		t.Error("the mouse beside the line does not eat")
	}
}

func TestEatsInsteadOfStandingAt75HP(t *testing.T) {
	// A mouse walled in on walked floor would stand, so at 75 HP it eats
	// for free; at 76 it stands.
	for hp, want := range map[int]int{75: 1, 76: 0} {
		w := model.NewWorld()
		err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"stand-%d",
			"turnNo":1,"mice":[{"id":"a","position":[10,10],"hp":%d,
				"speed":8,"pocket":{"cheese":1}}],
			"walls":[[9,10],[11,10],[10,9],[10,11]]}`, hp, hp)))
		if err != nil {
			t.Fatal(err)
		}
		moves, d := Plan(w, eating, 100*time.Millisecond)
		heals := 0
		for _, m := range moves.Mice {
			heals += m.Heal
			if len(m.Path) > 0 {
				t.Fatalf("at %d HP: command %+v, want none to move", hp, m)
			}
		}
		if heals != want {
			t.Errorf("at %d HP: %d heals, want %d; note %q", hp, heals, want,
				d.Note)
		}
	}
}

func TestEatsEnoughPiecesInOneTurn(t *testing.T) {
	// Eating takes the turn, so a mouse eats in one turn the fewest
	// pieces that lift it above eatAhead: at 25 HP two (25 to 100), not
	// one now and one next turn. It eats no piece that restores nothing,
	// nor one a mouse already above eatAhead does not need.
	for _, tc := range []struct{ hp, cheese, want int }{
		{25, 2, 2}, {25, 1, 1}, {20, 3, 2}, {50, 2, 1}, {75, 2, 1},
	} {
		w := model.NewWorld()
		err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":"pieces-%d-%d",
			"turnNo":1,"mice":[{"id":"a","position":[10,10],"hp":%d,
				"speed":8,"pocket":{"cheese":%d}}],
			"walls":[[9,10],[11,10],[10,9],[10,11]]}`,
			tc.hp, tc.cheese, tc.hp, tc.cheese)))
		if err != nil {
			t.Fatal(err)
		}
		moves, d := Plan(w, eating, 100*time.Millisecond)
		if len(moves.Mice) != 1 || moves.Mice[0].Heal != tc.want {
			t.Errorf("at %d HP with %d cheese: moves %+v, want heal %d; note %q",
				tc.hp, tc.cheese, moves.Mice, tc.want, d.Note)
		}
	}
}

// struckWorld is a corridor along row 451 from x 430 to 450, below the
// exit at [450,450], with a closet of one cell off it on [side,452], all
// walked floor. Mouse a, with two pieces of cheese, stands on at with hp
// on each turn of hps, one turn after another; no ball was ever seen. It
// returns the command of the last turn.
func struckWorld(t *testing.T, side int, at cell,
	hps ...int) game.CommandMouse {
	t.Helper()
	cells := []string{"[450,450]"}
	walls := []string{"[450,449]", "[451,450]", "[451,451]"}
	for x := 430; x <= 450; x++ {
		cells = append(cells, fmt.Sprintf("[%d,451]", x))
		if x != side {
			walls = append(walls, fmt.Sprintf("[%d,452]", x))
		}
		if x != 450 {
			walls = append(walls, fmt.Sprintf("[%d,450]", x))
		}
	}
	cells = append(cells, fmt.Sprintf("[%d,452]", side))
	walls = append(walls, "[429,451]", fmt.Sprintf("[%d,453]", side))
	terrain := fmt.Sprintf(`"cells":[%s],"walls":[%s]`,
		strings.Join(cells, ","), strings.Join(walls, ","))
	round := fmt.Sprintf("struck-%d-%v-%v", side, at, hps)
	w := model.NewWorld()
	var moves game.Moves
	var d Debug
	for i, hp := range hps {
		err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":%q,
			"turnNo":%d,%s,"mice":[{"id":"a","position":[%d,%d],"hp":%d,
			"speed":8,"pocket":{"cheese":2}}]}`, round, i+1, terrain, at[0],
			at[1], hp)))
		if err != nil {
			t.Fatal(err)
		}
		w.Walked = map[cell]bool{}
		for c := range w.Terrain {
			w.Walked[c] = true
		}
		moves, d = Plan(w, eating, 100*time.Millisecond)
	}
	for _, m := range moves.Mice {
		if m.Id == "a" {
			return m
		}
	}
	t.Fatalf("no command for a; note %q", d.Note)
	return game.CommandMouse{}
}

func TestStepsOffTheLineOfABallThatJustHit(t *testing.T) {
	// The server reports no ball hit and the ball is out of sight, but a
	// mouse that lost 75 HP since the last turn was hit by one, which
	// rolls on along its row or column: in round 18658-79abd7, turn 457,
	// mouse 9d7035cc ate on [675,433], 2 cells down the column from the
	// hit, and the ball rolled back over it. It steps off first.
	cmd := struckWorld(t, 441, cell{440, 451}, 100, 25)
	if cmd.Heal > 0 {
		t.Fatalf("the mouse just hit eats on the ball's line: %+v", cmd)
	}
	if n := len(cmd.Path); n == 0 || cmd.Path[n-1][0] != 441 ||
		cmd.Path[n-1][1] != 452 {
		t.Errorf("path %v, want it to end beside the corridor on [441,452]",
			cmd.Path)
	}
}

func TestStepsOffOnlyALineThatCanHoldALane(t *testing.T) {
	// A lane has 8 cells at least, so the column through [440,451], two
	// cells between seen walls, holds none: the ball rolls on the row,
	// and one step down into the closet leaves it.
	cmd := struckWorld(t, 440, cell{440, 451}, 100, 25)
	if len(cmd.Path) != 1 || cmd.Path[0][0] != 440 || cmd.Path[0][1] != 452 {
		t.Errorf("command %+v, want one step down to [440,452]", cmd)
	}
	// In the closet neither line holds a lane, so no ball rolls there.
	if cmd := struckWorld(t, 441, cell{441, 452}, 100, 25); cmd.Heal == 0 {
		t.Errorf("command %+v, want a heal in the closet", cmd)
	}
}

func TestEatsWhereNoBallJustHit(t *testing.T) {
	// At 25 HP for two turns running nothing just hit the mouse, and a
	// loss of 50 is a hatch's; a loss of 80 is no ball's either, since
	// only a ball's 75 ends in 5 (enemy hits of 50 and 30 in round
	// 18668-bd54f1, turn 28): it eats on the spot.
	for _, hps := range [][]int{{25, 25}, {75, 25}, {100, 20}} {
		if cmd := struckWorld(t, 441, cell{440, 451}, hps...); cmd.Heal == 0 {
			t.Errorf("HP %v: command %+v, want a heal", hps, cmd)
		}
	}
}

func TestWalksOnFromAKnownBallLine(t *testing.T) {
	// Only a mouse a ball just hit stops to step off: one at 25 HP on a
	// line we know walks on to the exit as before and eats off the line.
	moves, d := Plan(eatWorld(t, 433, 25, true), eating, 100*time.Millisecond)
	for _, m := range moves.Mice {
		if n := len(m.Path); m.Id == "a" && (n == 0 || m.Path[n-1][0] <= 434) {
			t.Errorf("command %+v, want a walk towards the exit; note %q",
				m, d.Note)
		}
	}
}
