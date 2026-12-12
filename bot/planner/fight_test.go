package planner

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func planMoves(t *testing.T, state string) map[string]game.CommandMouse {
	t.Helper()
	w := model.NewWorld()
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

func TestDashesIntoAnEnemysBack(t *testing.T) {
	// Both face right; the enemy is 5 cells ahead, so a hit lands on its
	// back: walk 4 cells and strike its cell.
	got := planMoves(t, `{"roundId":"f1","turnNo":1,
		"mice":[{"id":"a","position":[10,10],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[15,10],"hp":100,"facing":"right",
			"dashCooldown":2,"seenBy":["a"]}]}`)
	a := got["a"]
	if a.Target != "x" || len(a.Path) != 5 || a.Path[4][0] != 15 || a.Boost {
		t.Fatalf("command %+v, want a 4-step dash striking [15,10]", a)
	}
}

func TestNoFrontalDashUnlessItKills(t *testing.T) {
	// D9: face to face, a hit does 20 and invites the reply.
	state := `{"roundId":"f2","turnNo":1,
		"mice":[{"id":"a","position":[10,10],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[13,10],"hp":%d,"facing":"left",
			"dashCooldown":2,"seenBy":["a"]}]}`
	if a := planMoves(t, fmt.Sprintf(state, 100))["a"]; a.Target != "" {
		t.Fatalf("command %+v, want no frontal dash", a)
	}
	if a := planMoves(t, fmt.Sprintf(state, 20))["a"]; a.Target != "x" {
		t.Fatalf("command %+v, want the killing dash", a)
	}
}

func TestCarrierStrikesBackAtAnAttacker(t *testing.T) {
	// D9: a carrier fights only to defend itself.
	got := planMoves(t, `{"roundId":"f4","turnNo":1,
		"mice":[{"id":"a","position":[10,10],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1,"coins":3}}],
		"enemy":[{"id":"x","position":[12,10],"hp":100,"facing":"right",
			"dashCooldown":2,"seenBy":["a"]}]}`)
	if got["a"].Target != "x" {
		t.Fatalf("command %+v, want the carrier to strike back", got["a"])
	}
}

func TestLeavesAPassingEnemyAlone(t *testing.T) {
	// The enemy has not attacked and is seen for the first time: no fight,
	// though its back is open.
	got := planMoves(t, `{"roundId":"f5","turnNo":1,
		"mice":[{"id":"a","position":[10,10],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[15,10],"hp":100,"facing":"right",
			"seenBy":["a"]}]}`)
	if a := got["a"]; a.Target != "" {
		t.Fatalf("command %+v, want the passing enemy left alone", a)
	}
}

func TestDashesAtAnIdleEnemy(t *testing.T) {
	// The enemy stands on [15,10] two turns running, and one hit in the
	// back kills it: a free kill.
	w := model.NewWorld()
	const state = `{"roundId":"f6","turnNo":%d,
		"mice":[{"id":"a","position":[10,10],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[15,10],"hp":50,"facing":"right",
			"seenBy":["a"]}]}`
	var moves game.Moves
	for turn := 1; turn <= 2; turn++ {
		if err := w.Update(json.RawMessage(fmt.Sprintf(state, turn))); err != nil {
			t.Fatal(err)
		}
		moves, _ = Plan(w, nil, 100*time.Millisecond)
	}
	if a := moves.Mice[0]; a.Target != "x" {
		t.Fatalf("command %+v, want a dash at the idle enemy", a)
	}
}

func TestSideHitOnAnAttacker(t *testing.T) {
	// The enemy faces up, across our facing: a side hit, taken only because
	// it is attacking.
	state := `{"roundId":"f7","turnNo":1,
		"mice":[{"id":"a","position":[10,10],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[14,10],"hp":100,"facing":"up",
			"dashCooldown":%d,"seenBy":["a"]}]}`
	if a := planMoves(t, fmt.Sprintf(state, 0))["a"]; a.Target != "" {
		t.Fatalf("command %+v, want no side hit on a bystander", a)
	}
	if a := planMoves(t, fmt.Sprintf(state, 2))["a"]; a.Target != "x" {
		t.Fatalf("command %+v, want a side hit on the attacker", a)
	}
}

func TestLeavesAnIdleEnemyItCannotKill(t *testing.T) {
	// The enemy stands still with its back open, but one hit leaves it
	// alive, so the mouse walks on.
	w := model.NewWorld()
	const state = `{"roundId":"f8","turnNo":%d,
		"mice":[{"id":"a","position":[10,10],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[15,10],"hp":100,"facing":"right",
			"seenBy":["a"]}]}`
	var moves game.Moves
	for turn := 1; turn <= 2; turn++ {
		if err := w.Update(json.RawMessage(fmt.Sprintf(state, turn))); err != nil {
			t.Fatal(err)
		}
		moves, _ = Plan(w, nil, 100*time.Millisecond)
	}
	if a := moves.Mice[0]; a.Target != "" {
		t.Fatalf("command %+v, want no attack on a mouse it cannot kill", a)
	}
}

func TestStrikesAnEnemyThatBlocksTheSquad(t *testing.T) {
	// Round 18522-7a4240, turns 357-481: an enemy in armour stood one
	// cell ahead of our file for 125 turns and no mouse struck it. Once
	// it has stood there 3 turns, the carrier a facing it strikes, and
	// its mate b walks round the enemy's cell, not through it.
	w := model.NewWorld()
	const state = `{"roundId":"f8","turnNo":%d,
		"mice":[{"id":"a","position":[450,300],"hp":100,"speed":5,
			"facing":"down","pocket":{"coins":2}},
			{"id":"b","position":[450,299],"hp":100,"speed":5,
			"facing":"down","pocket":{"coins":3}}],
		"enemy":[{"id":"x","position":[450,301],"hp":100,"facing":"left",
			"equipment":{"armor":1},"seenBy":["a"]}]}`
	var moves game.Moves
	for turn := 1; turn <= 4; turn++ {
		if err := w.Update(json.RawMessage(fmt.Sprintf(state, turn))); err != nil {
			t.Fatal(err)
		}
		moves, _ = Plan(w, nil, 100*time.Millisecond)
		if turn == 3 && moves.Mice[0].Target != "" {
			t.Fatalf("turn 3: %+v, want no strike yet", moves.Mice[0])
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

func TestHuntsDeepInTheMaze(t *testing.T) {
	// Our human, 2026-12-12: within the deep share of the radius round the
	// exit (450,450) a carrier strikes a passing enemy that carries cheese
	// or gear it lacks, and leaves an empty one alone; a fighter strikes
	// any; nearer the edge both walk on.
	state := `{"roundId":"f9","turnNo":1,
		"mice":[{"id":"a","position":[%d,450],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1,"coins":%d}}],
		"enemy":[{"id":"x","position":[%d,450],"hp":100,"facing":"up",
			"pocket":{"cheese":%d},"seenBy":["a"]}]}`
	deep := Preset{"deep": 50}
	for _, c := range []struct {
		x, coins, cheese int
		want             string
	}{
		{400, 2, 1, "x"}, {400, 2, 0, ""}, {400, 0, 0, "x"}, {100, 0, 1, ""},
	} {
		w := model.NewWorld()
		if err := w.Update(json.RawMessage(fmt.Sprintf(state,
			c.x, c.coins, c.x+4, c.cheese))); err != nil {
			t.Fatal(err)
		}
		moves, _ := Plan(w, deep, 100*time.Millisecond)
		if a := moves.Mice[0]; a.Target != c.want {
			t.Errorf("%+v: command %+v, want target %q", c, a, c.want)
		}
	}
}

func TestHuntsTheCapBeforeTheBiggerHit(t *testing.T) {
	// A back hit on y does 50; the side hit on x does 30, but x wears a
	// cap our mouse lacks.
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(`{"roundId":"f10","turnNo":1,
		"mice":[{"id":"a","position":[420,450],"hp":100,"speed":5,
			"facing":"right","pocket":{"cheese":1}}],
		"enemy":[{"id":"x","position":[424,450],"hp":100,"facing":"up",
			"equipment":{"cap":1},"seenBy":["a"]},
			{"id":"y","position":[426,450],"hp":100,"facing":"right",
			"seenBy":["a"]}]}`)); err != nil {
		t.Fatal(err)
	}
	moves, _ := Plan(w, Preset{"deep": 50}, 100*time.Millisecond)
	if a := moves.Mice[0]; a.Target != "x" {
		t.Fatalf("command %+v, want the dash at the cap", a)
	}
}

func TestStrikesFirstPastTheSpawnBand(t *testing.T) {
	// D32, our human, 2026-12-12: with strike set, a fighter past the spawn
	// band strikes a passing enemy in the side, and its mate joins from the
	// front; a carrier, a mouse still immune and a mouse in the band walk
	// on. In rounds 18548 to 18550 enemies hit our mice 115 times, 58 of
	// them in the back; in 86 an enemy stood in line within 8 cells of a
	// mouse of ours the turn before.
	state := `{"roundId":"f11","turnNo":1,
		"mice":[{"id":"a","position":[%d,450],"hp":100,"speed":5,
			"facing":"right","pocket":{"coins":%d},"immunityTurns":%d},
			{"id":"b","position":[%d,446],"hp":100,"speed":5,"facing":"down"}],
		"enemy":[{"id":"x","position":[%d,450],"hp":100,"facing":"up",
			"seenBy":["a","b"]}]}`
	for _, c := range []struct {
		x, coins, immune int
		a, b             string
	}{
		{200, 0, 0, "x", "x"}, {200, 2, 0, "", ""}, {200, 0, 3, "", ""},
		{10, 0, 0, "", ""},
	} {
		w := model.NewWorld()
		if err := w.Update(json.RawMessage(fmt.Sprintf(state,
			c.x, c.coins, c.immune, c.x+4, c.x+4))); err != nil {
			t.Fatal(err)
		}
		moves, d := Plan(w, Preset{"strike": 1}, 100*time.Millisecond)
		got := map[string]string{}
		for _, m := range moves.Mice {
			got[m.Id] = m.Target
		}
		if got["a"] != c.a || got["b"] != c.b {
			t.Errorf("%+v: targets %v; note %q", c, got, d.Note)
		}
	}
}
