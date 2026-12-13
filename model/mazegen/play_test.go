package main

import (
	"encoding/json"
	"maps"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model/dense"
)

// buildEngine compiles the CPU arena for a test.
func buildEngine(t *testing.T) string {
	t.Helper()
	engine := filepath.Join(t.TempDir(), "round")
	build := exec.Command("c++", "-std=c++17", "-O2", "-x", "c++",
		"native/round.cu", "-o", engine)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	return engine
}

func frontier(t *testing.T) planner.Preset {
	t.Helper()
	presets, err := planner.LoadPresets("../../bot/presets.json")
	if err != nil {
		t.Fatal(err)
	}
	return presets["frontier"]
}

// A decision whose budget reaches the deadline is a wait, however fast the
// planner really is; one within it keeps its moves.
func TestBudgetOverDeadlineLosesTheTurn(t *testing.T) {
	engine := buildEngine(t)
	p := frontier(t)
	const turns = 20
	m := generate(97, 3, true)
	dist := m.distances()
	play := func(budget time.Duration) result {
		t.Helper()
		r, err := populate(m, 3, true).play(3, "frontier", p,
			turns, 0, budget, engine, "", "", dist)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	// The default deadline is 1.5 s.
	if r := play(2 * time.Second); r.MissedDeadlines != turns || r.Walked != 0 {
		t.Fatalf("over budget: %d late, %d walked", r.MissedDeadlines, r.Walked)
	}
	if r := play(planBudget); r.MissedDeadlines != 0 || r.Walked == 0 {
		t.Fatalf("within budget: %d late, %d walked", r.MissedDeadlines, r.Walked)
	}
}

// A recorded round is one recording of server "sim": a turn per decision
// and the final state, the arena's traps on the first only.
func TestRecordWritesARecording(t *testing.T) {
	engine := buildEngine(t)
	dir := t.TempDir()
	const turns = 5
	m := generate(97, 3, true)
	a := populate(m, 3, true)
	if _, err := a.play(3, "frontier", frontier(t), turns, 0, planBudget, engine,
		"", dir, m.distances()); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "sim-*-3-97-frontier-*.jsonl"))
	if len(files) != 1 {
		t.Fatalf("recordings %v, want one", files)
	}
	h, ts, err := contracts.ReadRecording(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if h.Server != "sim" || len(ts) != turns+1 {
		t.Fatalf("server %q, %d turns; want sim, %d", h.Server, len(ts), turns+1)
	}
	want := a.hidden()
	if len(want.Hatches) == 0 || len(want.Lanes) == 0 {
		t.Fatalf("arena without hatches or balls: %+v", want)
	}
	if got := ts[0].Hidden; got == nil ||
		len(got.Hatches) != len(want.Hatches) ||
		len(got.Teleports) != len(want.Teleports) ||
		len(got.Lanes) != len(a.balls) {
		t.Fatalf("first turn's hidden layer %+v, want %+v", got, want)
	}
	for i, turn := range ts[1:turns] {
		if turn.Hidden != nil || len(turn.Debug) == 0 || len(turn.Moves) == 0 {
			t.Fatalf("turn %d: hidden %v, debug %s, moves %s",
				i+2, turn.Hidden, turn.Debug, turn.Moves)
		}
	}
}

// checkDense fails unless the dense numbers of r count its deaths by cause,
// kills, evacuations and score as the arena does.
func checkDense(t *testing.T, r result) {
	t.Helper()
	d := r.Dense
	want := map[string]int{dense.Hatch: int(r.HatchDeaths),
		dense.Ball: int(r.BallDeaths), dense.Spawn: int(r.SpawnDeaths),
		dense.Enemy: int(r.EnemyDeaths)}
	maps.DeleteFunc(want, func(_ string, n int) bool { return n == 0 })
	if !maps.Equal(d.Deaths, want) || d.Evacuated != int(r.Evacuated) ||
		d.CoinsOut != int(r.Delivered) || d.Kills != int(r.Kills) ||
		d.Score == nil || *d.Score != int(r.Score) {
		t.Fatalf("dense deaths %v, %d kills, %d evacuated, %d coins, score %v; "+
			"arena deaths %v, %d kills, %d evacuated, %d coins, score %d",
			d.Deaths, d.Kills, d.Evacuated, d.CoinsOut, d.Score, want, r.Kills,
			r.Evacuated, r.Delivered, r.Score)
	}
}

// scoreRecording fails unless the one round recorded in dir scores as r.
func scoreRecording(t *testing.T, dir string, r result) {
	t.Helper()
	rounds, err := dense.Rounds(dir)
	if err != nil || len(rounds) != 1 {
		t.Fatalf("rounds %v, %v; want one", rounds, err)
	}
	for key := range rounds {
		scored, err := dense.ReadRound(dir, key)
		if err != nil {
			t.Fatal(err)
		}
		scored.Round = ""
		if !reflect.DeepEqual(scored, r.Dense) {
			t.Fatalf("recording scores %+v, round printed %+v", scored, r.Dense)
		}
	}
}

// The dense numbers of a played round count its deaths by cause, its
// evacuations and its score as the arena does, and score its recording the
// same.
func TestDenseNumbersMatchTheArena(t *testing.T) {
	engine := buildEngine(t)
	p := frontier(t)
	// Seed 7 lost mice to balls and the spawn when this test was written.
	m := generate(201, 7, true)
	dist := m.distances()
	dir := t.TempDir()
	r, err := populate(m, 7, true).play(7, "frontier", p, 300, 0, planBudget,
		engine, "", dir, dist)
	if err != nil {
		t.Fatal(err)
	}
	checkDense(t, r)
	scoreRecording(t, dir, r)
	// A squad that only waits dies on its spawn, whatever the planner does.
	r, err = populate(m, 7, true).play(7, "frontier", p, 40, 0, 2*time.Second,
		engine, "", "", dist)
	if err != nil {
		t.Fatal(err)
	}
	if r.SpawnDeaths == 0 {
		t.Fatalf("waiting squad lost %d at spawn", r.SpawnDeaths)
	}
	checkDense(t, r)
}

// Opponents reach the planner as the live server sends them: seen by mice
// of the state, with facing, cooldown and walked cells. Their hits, kills
// and our deaths count in the dense numbers as in the arena, and a round
// without them prints no field of theirs.
func TestOpponents(t *testing.T) {
	engine := buildEngine(t)
	m := generate(201, 7, true)
	dir := t.TempDir()
	r, err := populate(m, 7, true).play(7, "frontier", frontier(t), 300, 4,
		planBudget, engine, "", dir, m.distances())
	if err != nil {
		t.Fatal(err)
	}
	checkDense(t, r)
	scoreRecording(t, dir, r)
	files, _ := filepath.Glob(filepath.Join(dir, "sim-2*.jsonl"))
	_, turns, err := contracts.ReadRecording(files[0])
	if err != nil {
		t.Fatal(err)
	}
	seen, walked := 0, 0
	for _, turn := range turns {
		var s game.State
		if err = json.Unmarshal(turn.State, &s); err != nil {
			t.Fatal(err)
		}
		mice := map[string]bool{}
		for _, mo := range s.Mice {
			mice[mo.Id] = true
		}
		for _, e := range s.Enemy {
			seen++
			if len(e.Walked) > 0 {
				walked++
			}
			if len(e.SeenBy) == 0 || e.Hp <= 0 || e.Facing == "" ||
				e.DashCooldown > 3 || m.zone(cell(e.Position)) != zoneOuter {
				t.Fatalf("turn %d: enemy %+v", s.TurnNo, e)
			}
			for _, id := range e.SeenBy {
				if !mice[id] {
					t.Fatalf("turn %d: enemy %s seen by %s", s.TurnNo, e.Id, id)
				}
			}
		}
	}
	if seen == 0 || walked == 0 {
		t.Fatalf("%d enemy sightings, %d with walked cells", seen, walked)
	}
	off, err := populate(m, 7, true).play(7, "frontier", frontier(t), 20, 0,
		planBudget, engine, "", "", m.distances())
	if err != nil {
		t.Fatal(err)
	}
	line, _ := json.Marshal(off)
	if strings.Contains(string(line), `"Kills":`) ||
		strings.Contains(string(line), `"EnemyDeaths":`) {
		t.Fatalf("round without opponents prints %s", line)
	}
}
