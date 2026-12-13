package dense

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

var t0 = time.Date(2026, 12, 12, 14, 0, 0, 0, time.UTC)

func at(turn int) time.Time { return t0.Add(time.Duration(turn) * time.Second) }

// just before the game state of turn arrives, as the team log is written
func before(turn int) time.Time { return at(turn).Add(-100 * time.Millisecond) }

func turn(t *testing.T, no int, state string) contracts.Line {
	t.Helper()
	raw := json.RawMessage(`{"roundId":"r","size":[823,823],"turnNo":` +
		itoa(no) + `,` + state + `}`)
	return contracts.Line{Turn: &contracts.Turn{Received: at(no), State: raw}}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

const id = "aaaaaaaa-0000-0000-0000-000000000000"

// mice is the "mice" field with mouse id at x, y.
func mice(hp, x, y int) string {
	return `"mice":[{"id":"` + id + `","hp":` + itoa(hp) +
		`,"position":[` + itoa(x) + `,` + itoa(y) + `]}]`
}

// A squad dies, a new one respawns at once with the same ids: two trips.
func TestTripsSplitOnRespawnWithSameIDs(t *testing.T) {
	logs := []Log{
		{"mouse " + id + " fell into a hatch at [411 300] and took damage 50" +
			" (HP 50/100)", before(2)},
		{"mouse " + id + " was killed by a hit", before(3)},
		{"no mice left in the maze — respawned 1 in respawn room 7", before(3)},
		{"mouse " + id + " killed enemy ff, +1 points (total 1)", before(4)},
		{"trip lost 1 mice — points penalty -1 (0.5% each)", at(5)},
	}
	c := NewCounter(logs)
	for _, l := range []contracts.Line{
		{Header: &contracts.Header{Server: "test", Round: "r"}},
		turn(t, 1, mice(100, 411, 300)+`,"cells":[[411,300],[411,301]]`),
		turn(t, 2, mice(50, 411, 300)+`,"cells":[[411,300]]`),
		turn(t, 3, mice(100, 411, 1)+`,"cells":[[411,1]]`),
		turn(t, 4, mice(100, 411, 1)),
		turn(t, 5, `"moves":[{"mouseId":"`+id+
			`","alive":true,"position":[411,411]}]`),
	} {
		if err := c.Add(l); err != nil {
			t.Fatal(err)
		}
	}
	r := c.Round()
	if len(r.Trips) != 2 {
		t.Fatalf("trips %d, want 2", len(r.Trips))
	}
	a, b := r.Trips[0], r.Trips[1]
	// Turn 3 shows the same id at the rim: the respawn line makes it a
	// new mouse, and the old one was killed by a hit.
	if len(a.Deaths) != 1 || a.Deaths[0].Cause != Enemy ||
		a.Deaths[0].Turn != 3 {
		t.Errorf("trip 1 deaths %+v, want one enemy death on turn 3", a.Deaths)
	}
	if a.HPLost[Hatch] != 50 || a.HPLost[Enemy] != 50 || a.NewCells != 2 {
		t.Errorf("trip 1 hp %v cells %d", a.HPLost, a.NewCells)
	}
	if *a.Ring2 != 0 || a.Best[id] != 111 {
		t.Errorf("trip 1 ring2 %v best %v", *a.Ring2, a.Best)
	}
	if b.Start != 3 || b.Evacuated != 1 || *b.Exit != 2 || b.Kills != 1 ||
		b.SpawnKills != 1 || b.Back != nil {
		t.Errorf("trip 2 %+v", b)
	}
	if r.Score == nil || *r.Score != 0 {
		t.Errorf("score %v, want 0", r.Score)
	}
}

// Enemy hits in the spawn band count on their own, a death by its last HP;
// a hit further in does not.
func TestSpawnEnemyHP(t *testing.T) {
	hit := func(hp int) string {
		return "mouse " + id + " was hit in the side for 30 from [410 20] (HP " +
			itoa(hp) + ")"
	}
	c := NewCounter([]Log{{hit(70), before(2)}, {hit(40), before(3)},
		{hit(10), before(4)}, {hit(0), before(5)},
		{"mouse " + id + " was killed by a hit", before(5)}})
	for _, l := range []contracts.Line{
		turn(t, 1, mice(100, 411, 20)),
		turn(t, 2, mice(70, 411, 20)),
		turn(t, 3, mice(40, 411, 100)),
		turn(t, 4, mice(10, 411, 20)),
		turn(t, 5, `"cells":[[411,20]]`),
	} {
		if err := c.Add(l); err != nil {
			t.Fatal(err)
		}
	}
	if r := c.Round(); r.SpawnEnemyHP != 70 || r.HPLost[Enemy] != 100 {
		t.Errorf("spawn enemy hp %d, enemy hp %v; want 70 and 100",
			r.SpawnEnemyHP, r.HPLost)
	}
}

// Without a team log a trap event names the cause.
func TestTrapEventNamesCauseWithoutLog(t *testing.T) {
	c := NewCounter(nil)
	for _, l := range []contracts.Line{
		turn(t, 1, mice(75, 411, 100)),
		turn(t, 2, `"trapEvents":[{"mouseId":"`+id+`","type":"ball"}]`),
	} {
		if err := c.Add(l); err != nil {
			t.Fatal(err)
		}
	}
	r := c.Round()
	if r.Score != nil || r.Deaths[Ball] != 1 || r.HPLost[Ball] != 75 {
		t.Errorf("score %v deaths %v hp %v", r.Score, r.Deaths, r.HPLost)
	}
}

// DENSE_RECORDINGS is the recordings directory, as unpacked from the
// release; the test skips without it.
func TestFinal18569(t *testing.T) {
	dir := os.Getenv("DENSE_RECORDINGS")
	if dir == "" {
		t.Skip("DENSE_RECORDINGS not set")
	}
	r, err := ReadRound(dir, "final-18569-25af83")
	if err != nil {
		t.Fatal(err)
	}
	if r.Evacuated != 3 || r.Score == nil || *r.Score != 193 {
		t.Errorf("evacuated %d score %v, want 3 and 193", r.Evacuated, r.Score)
	}
}
