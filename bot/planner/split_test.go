package planner

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func TestSplitsANewSquadByID(t *testing.T) {
	// D33: the first mice by ID make team 0; a team that has lost every
	// mouse leaves one squad, and the next squad is split anew.
	mice := func(ids ...string) (live []game.DtoMouse) {
		for _, id := range ids {
			live = append(live, game.DtoMouse{Id: id})
		}
		return live
	}
	team := split("s1", mice("e", "c", "a", "d", "b"), 2, false)
	if team["a"] != 0 || team["b"] != 0 || team["c"] != 1 || team["e"] != 1 {
		t.Fatalf("teams %v, want a and b in team 0", team)
	}
	if team := split("s1", mice("c", "d", "e"), 2, false); team != nil {
		t.Fatalf("teams %v with team 0 dead, want one squad", team)
	}
	if team := split("s1", mice("x", "y", "z"), 2, false); team["x"] != 0 ||
		team["z"] != 1 {
		t.Fatalf("teams %v, want the new squad split", team)
	}
	if team := split("s2", mice("a", "b", "c"), 0, false); team != nil {
		t.Fatalf("teams %v with no split set", team)
	}
}

func TestEachTeamFollowsItsOwnLeader(t *testing.T) {
	// D33: five mice in file, split 2 + 3: two mice lead, one per team,
	// and the others follow.
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(`{"roundId":"s3","turnNo":1,
		"mice":[
		{"id":"a","position":[100,300],"hp":100,"speed":5,"facing":"right"},
		{"id":"b","position":[99,300],"hp":100,"speed":5,"facing":"right"},
		{"id":"c","position":[98,300],"hp":100,"speed":5,"facing":"right"},
		{"id":"d","position":[97,300],"hp":100,"speed":5,"facing":"right"},
		{"id":"e","position":[96,300],"hp":100,"speed":5,"facing":"right"}]}`,
	)); err != nil {
		t.Fatal(err)
	}
	_, d := Plan(w, Preset{"split": 2}, 100*time.Millisecond)
	if n := strings.Count(d.Note, ": follow "); n != 3 {
		t.Fatalf("%d followers, want 3; note:\n%s", n, d.Note)
	}
	for _, id := range []string{"a: follow", "c: follow"} {
		if strings.Contains(d.Note, id) {
			t.Fatalf("%s, want it to lead; note:\n%s", id, d.Note)
		}
	}
}

func TestAnOrderForSomeMiceLeavesTheOthersToThePreset(t *testing.T) {
	// Our human, 2026-12-12: each team takes its own order, and an order
	// names the mice that obey it. c and d walk west to their waypoint as
	// the second team, a and b on to the exit; then a and b get an order
	// of their own, and each order is cancelled apart from the other.
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(`{"roundId":"o1","turnNo":1,
		"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5},
		{"id":"b","position":[301,300],"hp":100,"speed":5},
		{"id":"c","position":[302,300],"hp":100,"speed":5},
		{"id":"d","position":[303,300],"hp":100,"speed":5}]}`,
	)); err != nil {
		t.Fatal(err)
	}
	west := func(moves game.Moves) map[string]bool {
		out := map[string]bool{}
		for _, cmd := range moves.Mice {
			out[cmd.Id] = len(cmd.Path) > 0 && cmd.Path[len(cmd.Path)-1][0] < 300
		}
		return out
	}
	SetWaypoint("o1", cell{290, 300}, []string{"d", "c"})
	moves, d := Plan(w, nil, 100*time.Millisecond)
	if got := west(moves); got["a"] || got["b"] || !got["c"] || !got["d"] {
		t.Fatalf("west %v, want only c and d; note:\n%s", got, d.Note)
	}
	if len(d.Orders) != 1 || d.Orders[0].Position != [2]int{290, 300} ||
		len(d.Orders[0].Mice) != 2 || d.Teams["c"] != 1 || d.Teams["d"] != 1 ||
		d.Teams["a"] != 0 || len(d.Teams) != 4 {
		t.Fatalf("orders %+v, teams %v", d.Orders, d.Teams)
	}
	SetWaypoint("o1", cell{300, 290}, []string{"a", "b"})
	if _, d = Plan(w, nil, 100*time.Millisecond); len(d.Orders) != 2 ||
		d.Orders[0].Position != [2]int{300, 290} ||
		d.Orders[1].Position != [2]int{290, 300} {
		t.Fatalf("orders %+v, want one for each team", d.Orders)
	}
	SetWaypoint("o1", cell{290, 300}, []string{"c", "d"})
	if _, d = Plan(w, nil, 100*time.Millisecond); len(d.Orders) != 1 ||
		d.Orders[0].Position != [2]int{300, 290} ||
		!strings.Contains(d.Note, "waypoint [290,300] cancelled") {
		t.Fatalf("orders %+v, want only a and b's; note:\n%s", d.Orders,
			d.Note)
	}
	// With no order left the squad is one column again.
	SetWaypoint("o1", cell{300, 290}, []string{"a", "b"})
	Plan(w, nil, 100*time.Millisecond)
	if _, d = Plan(w, nil, 100*time.Millisecond); len(d.Orders) != 0 ||
		d.Orders == nil || d.Teams != nil {
		t.Fatalf("orders %+v, teams %v, want none", d.Orders, d.Teams)
	}
}

func TestASplitTeamTakesItsOwnOrder(t *testing.T) {
	// D33: under the split preset an order for the second team's mice
	// leaves the teams as they are, and the first team plays on.
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(`{"roundId":"o2","turnNo":1,
		"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5},
		{"id":"b","position":[301,300],"hp":100,"speed":5},
		{"id":"c","position":[302,300],"hp":100,"speed":5},
		{"id":"d","position":[303,300],"hp":100,"speed":5},
		{"id":"e","position":[304,300],"hp":100,"speed":5}]}`,
	)); err != nil {
		t.Fatal(err)
	}
	SetWaypoint("o2", cell{290, 300}, []string{"c", "d", "e"})
	moves, d := Plan(w, Preset{"split": 2}, 100*time.Millisecond)
	for _, cmd := range moves.Mice {
		end := cmd.Path[len(cmd.Path)-1][0]
		if second := cmd.Id > "b"; second != (end < 300) {
			t.Fatalf("%s ends at x %d; note:\n%s", cmd.Id, end, d.Note)
		}
	}
	if len(d.Orders) != 1 || len(d.Orders[0].Mice) != 3 ||
		d.Teams["a"] != 0 || d.Teams["b"] != 0 || d.Teams["e"] != 1 {
		t.Fatalf("orders %+v, teams %v", d.Orders, d.Teams)
	}
	SetWaypoint("o2", cell{290, 300}, []string{"c", "d", "e"})
	Plan(w, Preset{"split": 2}, 100*time.Millisecond)
}

func TestATeamJamsApartFromTheOther(t *testing.T) {
	// Round 18556-b24bc5, turns 343-378: the first team tied for a cell
	// 36 turns running while the second walked on, so no jam was seen.
	// One mouse of the jammed team moves alone; the other team plays on.
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(`{"roundId":"j1","turnNo":2,
		"mice":[
		{"id":"a","position":[300,300],"hp":100,"speed":5},
		{"id":"b","position":[300,301],"hp":100,"speed":5},
		{"id":"c","position":[340,300],"hp":100,"speed":5},
		{"id":"d","position":[340,301],"hp":100,"speed":5}],
		"moves":[
		{"mouseId":"a","action":"move","requested":5,"steps":0,
			"reason":"collision","alive":true,"position":[300,300]},
		{"mouseId":"b","action":"move","requested":5,"steps":0,
			"reason":"collision","alive":true,"position":[300,301]},
		{"mouseId":"c","action":"move","requested":5,"steps":5,
			"alive":true,"position":[340,300]},
		{"mouseId":"d","action":"move","requested":5,"steps":5,
			"alive":true,"position":[340,301]}]}`)); err != nil {
		t.Fatal(err)
	}
	moves, d := Plan(w, Preset{"split": 2}, 100*time.Millisecond)
	moved := map[string]bool{}
	for _, cmd := range moves.Mice {
		moved[cmd.Id] = len(cmd.Path) > 0
	}
	if !moved["a"] || moved["b"] || !moved["c"] || !moved["d"] {
		t.Fatalf("moved %v, want a alone of its team, and c and d; note:\n%s",
			moved, d.Note)
	}
}
