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
	team := split("s1", mice("e", "c", "a", "d", "b"), 2)
	if team["a"] != 0 || team["b"] != 0 || team["c"] != 1 || team["e"] != 1 {
		t.Fatalf("teams %v, want a and b in team 0", team)
	}
	if team := split("s1", mice("c", "d", "e"), 2); team != nil {
		t.Fatalf("teams %v with team 0 dead, want one squad", team)
	}
	if team := split("s1", mice("x", "y", "z"), 2); team["x"] != 0 ||
		team["z"] != 1 {
		t.Fatalf("teams %v, want the new squad split", team)
	}
	if team := split("s2", mice("a", "b", "c"), 0); team != nil {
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
