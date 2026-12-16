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

func planMoves(t *testing.T, state string) map[string]game.CommandMouse {
	t.Helper()
	w := model.NewWorld()
	// A leader never fights: the mouse "0" leads, out of sight.
	state = strings.Replace(state, `"mice":[`, `"mice":[{"id":"0",
		"position":[300,340],"hp":100,"speed":5},`, 1)
	if err := w.Update(json.RawMessage(state)); err != nil {
		t.Fatal(err)
	}
	moves, _ := Plan(w, nil, 100*time.Millisecond)
	got := map[string]game.CommandMouse{}
	for _, m := range moves.Mice {
		got[m.Id] = m
	}
	return got
}

func TestDashesAtAnEnemyItKillsHoweverItTurns(t *testing.T) {
	// The enemy is 5 cells ahead, and a hit kills it from any side: walk
	// 4 cells and strike its cell.
	got := planMoves(t, `{"roundId":"f1","turnNo":1,
		"mice":[{"id":"a","position":[310,310],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[315,310],"hp":20,"facing":"right",
			"dashCooldown":2,"seenBy":["a"]}]}`)
	a := got["a"]
	if a.Target != "x" || len(a.Path) != 5 || a.Path[4][0] != 315 || a.Boost {
		t.Fatalf("command %+v, want a 4-step dash striking [315,310]", a)
	}
}

func TestNoFrontalDashUnlessItKills(t *testing.T) {
	// D9: face to face, a hit does 20 and invites the reply.
	state := `{"roundId":"f2","turnNo":1,
		"mice":[{"id":"a","position":[310,310],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[313,310],"hp":%d,"facing":"left",
			"dashCooldown":2,"seenBy":["a"]}]}`
	if a := planMoves(t, fmt.Sprintf(state, 100))["a"]; a.Target != "" {
		t.Fatalf("command %+v, want no frontal dash", a)
	}
	if a := planMoves(t, fmt.Sprintf(state, 20))["a"]; a.Target != "x" {
		t.Fatalf("command %+v, want the killing dash", a)
	}
}

func TestNoStrikeBackWithoutAKill(t *testing.T) {
	// D9: an attacker one hit does not kill is left alone.
	got := planMoves(t, `{"roundId":"f4","turnNo":1,
		"mice":[{"id":"a","position":[310,310],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1,"coins":3}}],
		"enemy":[{"id":"x","position":[312,310],"hp":100,"facing":"right",
			"dashCooldown":2,"seenBy":["a"]}]}`)
	if got["a"].Target != "" {
		t.Fatalf("command %+v, want no dash that does not kill", got["a"])
	}
}

func TestLeavesAPassingEnemyAlone(t *testing.T) {
	// One hit in the back leaves the enemy alive: no fight, though its
	// back is open.
	got := planMoves(t, `{"roundId":"f5","turnNo":1,
		"mice":[{"id":"a","position":[310,310],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[315,310],"hp":100,"facing":"right",
			"seenBy":["a"]}]}`)
	if a := got["a"]; a.Target != "" {
		t.Fatalf("command %+v, want the passing enemy left alone", a)
	}
}

func TestDashesAtAnIdleEnemy(t *testing.T) {
	// The enemy stands on [315,310] two turns running, and one hit kills
	// it: a free kill.
	w := model.NewWorld()
	const state = `{"roundId":"f6","turnNo":%d,
		"mice":[{"id":"0","position":[300,340],"hp":100,"speed":5},
			{"id":"a","position":[310,310],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[315,310],"hp":20,"facing":"right",
			"seenBy":["a"]}]}`
	var moves game.Moves
	for turn := 1; turn <= 2; turn++ {
		if err := w.Update(json.RawMessage(fmt.Sprintf(state, turn))); err != nil {
			t.Fatal(err)
		}
		moves, _ = Plan(w, nil, 100*time.Millisecond)
	}
	if a := commandOf(moves, "a"); a.Target != "x" {
		t.Fatalf("command %+v, want a dash at the idle enemy", a)
	}
}

func TestNoHitThatKillsOnlyIfTheEnemyDoesNotTurn(t *testing.T) {
	// D40: the enemy faces up, across our facing, so a hit does 30; but it
	// may turn to face us first, and then the hit does 20.
	state := `{"roundId":"f7","turnNo":1,
		"mice":[{"id":"0","position":[300,340],"hp":100,"speed":5},
			{"id":"a","position":[310,310],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[314,310],"hp":%d,"facing":"up",
			"dashCooldown":2,"seenBy":["a"]}]}`
	if a := planMoves(t, fmt.Sprintf(state, 30))["a"]; a.Target != "" {
		t.Fatalf("command %+v, want no hit that a turn survives", a)
	}
	if a := planMoves(t, fmt.Sprintf(state, 20))["a"]; a.Target != "x" {
		t.Fatalf("command %+v, want the hit that kills from any side", a)
	}
}

func TestLeavesAnIdleEnemyItCannotKill(t *testing.T) {
	// The enemy stands still with its back open, but one hit leaves it
	// alive, so the mouse walks on.
	w := model.NewWorld()
	const state = `{"roundId":"f8","turnNo":%d,
		"mice":[{"id":"0","position":[300,340],"hp":100,"speed":5},
			{"id":"a","position":[310,310],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[315,310],"hp":100,"facing":"right",
			"seenBy":["a"]}]}`
	var moves game.Moves
	for turn := 1; turn <= 2; turn++ {
		if err := w.Update(json.RawMessage(fmt.Sprintf(state, turn))); err != nil {
			t.Fatal(err)
		}
		moves, _ = Plan(w, nil, 100*time.Millisecond)
	}
	if a := commandOf(moves, "a"); a.Target != "" {
		t.Fatalf("command %+v, want no attack on a mouse it cannot kill", a)
	}
}

func TestStrikesAnEnemyThatBlocksTheSquad(t *testing.T) {
	// Round 18522-7a4240, turns 357-481: an enemy in armour stood one
	// cell ahead of our file for 125 turns and no mouse struck it. Once
	// it has stood there 3 turns, the carrier a facing it strikes, and
	// its mate b, the leader, walks round the enemy's cell, not through
	// it: a leader never fights.
	w := model.NewWorld()
	const state = `{"roundId":"f8","turnNo":%d,
		"mice":[{"id":"a","position":[750,600],"hp":100,"speed":5,
			"facing":"down","pocket":{"coins":3}},
			{"id":"b","position":[750,599],"hp":100,"speed":5,
			"facing":"down","pocket":{"coins":2}}],
		"enemy":[{"id":"x","position":[750,601],"hp":100,"facing":"left",
			"equipment":{"armor":1},"seenBy":["a"]}]}`
	var moves game.Moves
	for turn := 1; turn <= 4; turn++ {
		if err := w.Update(json.RawMessage(fmt.Sprintf(state, turn))); err != nil {
			t.Fatal(err)
		}
		moves, _ = Plan(w, nil, 100*time.Millisecond)
		for _, m := range moves.Mice {
			if turn == 3 && m.Target != "" {
				t.Fatalf("turn 3: %+v, want no strike yet", m)
			}
		}
	}
	for _, m := range moves.Mice {
		if m.Id == "a" && m.Target != "x" {
			t.Fatalf("a: %+v, want a dash at the blocker", m)
		}
		for _, c := range m.Path {
			if m.Id == "b" && c[0] == 450 && c[1] == 301 {
				t.Fatalf("b walks %v, through the standing enemy", m.Path)
			}
		}
	}
}

func TestNoDashInTheSpawnBand(t *testing.T) {
	// Our human, 2026-12-12: the squad spent too long fighting where it
	// spawns. The same back hit as in
	// TestDashesAtAnEnemyItKillsHoweverItTurns, at the map's edge, is not
	// taken.
	got := planMoves(t, `{"roundId":"f9","turnNo":1,
		"mice":[{"id":"a","position":[10,500],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[15,500],"hp":100,"facing":"right",
			"dashCooldown":2,"seenBy":["a"]}]}`)
	if got["a"].Target != "" {
		t.Fatalf("command %+v, want no dash in the spawn band", got["a"])
	}
}

func TestNoDashWhileImmune(t *testing.T) {
	// D37: the back hit of TestDashesAtAnEnemyItKillsHoweverItTurns kills,
	// but a dash ends the mouse's own spawn immunity.
	got := planMoves(t, `{"roundId":"f11","turnNo":1,
		"mice":[{"id":"a","position":[310,310],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1},"immunityTurns":3}],
		"enemy":[{"id":"x","position":[315,310],"hp":50,"facing":"right",
			"dashCooldown":2,"seenBy":["a"]}]}`)
	if a := got["a"]; a.Target != "" {
		t.Fatalf("command %+v, want no dash while immune", a)
	}
}

func commandOf(moves game.Moves, id string) game.CommandMouse {
	for _, m := range moves.Mice {
		if m.Id == id {
			return m
		}
	}
	return game.CommandMouse{}
}

func TestALeaderNeverFights(t *testing.T) {
	// Our human, 2026-12-12: the same back hit a member takes in
	// TestDashesAtAnEnemyItKillsHoweverItTurns, the squad's leader leaves.
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(`{"roundId":"f10","turnNo":1,
		"mice":[{"id":"a","position":[310,310],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[315,310],"hp":100,"facing":"right",
			"dashCooldown":2,"seenBy":["a"]}]}`)); err != nil {
		t.Fatal(err)
	}
	moves, _ := Plan(w, nil, 100*time.Millisecond)
	if a := commandOf(moves, "a"); a.Target != "" {
		t.Fatalf("command %+v, want no dash by the leader", a)
	}
}

func TestCellsNearAnEnemyCostMore(t *testing.T) {
	// D9: the squad keeps away from enemy mice.
	s := &game.State{Enemy: []game.DtoEnemyMouse{{Id: "x", Hp: 100,
		Position: []int{315, 310}}}}
	g := grid{foes: nearFoes(s)}
	if near, far := g.cost(cell{310, 301}, 0), g.cost(cell{310, 300}, 0); near !=
		far+wary*unit {
		t.Fatalf("cost %d within a dash of the enemy, %d beyond", near, far)
	}
}

func TestSurvives(t *testing.T) {
	// D40: the sum of one turn's hits must kill however the enemy turns,
	// if its team sees a striker, and after it eats all its cheese at its
	// facing; armour takes the largest hits.
	x := func(hp, cheese, armor int) game.DtoEnemyMouse {
		return game.DtoEnemyMouse{Hp: hp, Facing: "right",
			Pocket:    game.DtoMousePocket{Cheese: cheese},
			Equipment: game.DtoMouseEquipment{Armor: armor}}
	}
	for _, c := range []struct {
		name    string
		e       game.DtoEnemyMouse
		attacks []string
		seen    bool
		want    bool
	}{
		{"one back hit, the enemy turns", x(50, 0, 0),
			[]string{"right"}, true, true},
		{"one back hit, unseen", x(50, 0, 0), []string{"right"}, false, false},
		{"one back hit, unseen, it eats", x(50, 1, 0),
			[]string{"right"}, false, true},
		{"one hit kills from the front", x(20, 0, 0),
			[]string{"right"}, true, false},
		{"two across kill from any side", x(50, 0, 0),
			[]string{"right", "up"}, true, false},
		{"two across, 1 HP more", x(51, 0, 0),
			[]string{"right", "up"}, true, true},
		{"two across, it eats", x(50, 1, 0),
			[]string{"right", "up"}, true, true},
		{"three kill after it eats", x(20, 1, 0),
			[]string{"right", "up", "left"}, true, false},
		{"it eats, but not past full HP", x(70, 2, 0),
			[]string{"right", "up", "left"}, true, false},
		{"armour takes one", x(50, 0, 1), []string{"right", "up"}, true, true},
		{"three through armour", x(50, 0, 1),
			[]string{"right", "up", "left"}, true, false},
	} {
		if got := survives(c.e, c.attacks, c.seen); got != c.want {
			t.Errorf("%s: survives %v, want %v", c.name, got, c.want)
		}
	}
}

func TestStrikesTheBackOfAnEnemyThatCannotSeeIt(t *testing.T) {
	// D40: the enemy faces away, so it cannot turn to meet a strike it
	// does not see coming: one hit in the back kills it at 50 HP. Its
	// mate y, facing our mouse, sees it coming: no strike.
	state := `{"roundId":"f14","turnNo":1,
		"mice":[{"id":"a","position":[310,310],"hp":100,"speed":5,
			"facing":"right"}],
		"enemy":[{"id":"x","position":[315,310],"hp":50,"facing":"right",
			"teamId":"t","dashCooldown":2,"seenBy":["a"]}%s]}`
	if a := planMoves(t, fmt.Sprintf(state, ""))["a"]; a.Target != "x" {
		t.Fatalf("command %+v, want the back strike", a)
	}
	y := `,{"id":"y","position":[310,316],"hp":100,"facing":"up",
		"teamId":"t","dashCooldown":2,"seenBy":["a"]}`
	if a := planMoves(t, fmt.Sprintf(state, y))["a"]; a.Target != "" {
		t.Fatalf("command %+v, want no strike that y sees coming", a)
	}
}

func TestStrikeTogetherForAKill(t *testing.T) {
	// D40: the enemy faces down, so it sees both mice at its sides and may
	// turn to face either: at 50 HP neither hit kills alone, and both
	// together do 50 at any facing, so both strike.
	state := `{"roundId":"f12","turnNo":1,
		"mice":[{"id":"a","position":[310,310],"hp":100,"speed":5,
			"facing":"right"},
			{"id":"b","position":[315,316],"hp":100,"speed":5,
			"facing":"up"}],
		"enemy":[{"id":"x","position":[315,310],"hp":50,"facing":"down",
			"pocket":{"cheese":%d},"dashCooldown":2,"seenBy":["a","b"]}]}`
	got := planMoves(t, fmt.Sprintf(state, 0))
	if got["a"].Target != "x" || got["b"].Target != "x" {
		t.Fatalf("a %+v, b %+v: want both to strike x", got["a"], got["b"])
	}
	// With a cheese it may eat to 100 HP: no strike.
	got = planMoves(t, fmt.Sprintf(state, 1))
	if got["a"].Target != "" || got["b"].Target != "" {
		t.Fatalf("a %+v, b %+v: want no strike at a mouse that can eat",
			got["a"], got["b"])
	}
}

func TestNoDashAlongAMate(t *testing.T) {
	// D40: the server cuts a dash on a cell another mouse stands on, and
	// the dash is spent.
	got := planMoves(t, `{"roundId":"f13","turnNo":1,
		"mice":[{"id":"a","position":[310,310],"hp":100,"speed":5,
			"facing":"right"},
			{"id":"c","position":[312,310],"hp":100,"speed":5,
			"facing":"down"}],
		"enemy":[{"id":"x","position":[315,310],"hp":20,"facing":"right",
			"dashCooldown":2,"seenBy":["a"]}]}`)
	if got["a"].Target != "" {
		t.Fatalf("command %+v, want no dash through c", got["a"])
	}
}

func TestExposed(t *testing.T) {
	// D40: an enemy whose dash is ready reaches 14 steps and strikes in
	// its sight, the forward half with the sides.
	e := []game.DtoEnemyMouse{{Hp: 100, Facing: "right",
		Position: []int{300, 300}}}
	for c, want := range map[cell]bool{
		{315, 300}: true, {316, 300}: false, {300, 315}: true,
		{299, 300}: false,
	} {
		if got := exposed(c, e); got != want {
			t.Errorf("%v: exposed %v, want %v", c, got, want)
		}
	}
	e[0].DashCooldown = 1
	if exposed(cell{305, 300}, e) {
		t.Errorf("exposed to an enemy whose dash is not ready")
	}
}
