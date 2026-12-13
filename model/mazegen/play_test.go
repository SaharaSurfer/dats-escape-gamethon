package main

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
	"github.com/saharasurfer/dats-escape-gamethon/contracts"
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
			turns, budget, engine, "", "", dist)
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

// A recorded round is one recording of server "sim": a turn per decision,
// the arena's traps on the first only.
func TestRecordWritesARecording(t *testing.T) {
	engine := buildEngine(t)
	dir := t.TempDir()
	const turns = 5
	m := generate(97, 3, true)
	a := populate(m, 3, true)
	if _, err := a.play(3, "frontier", frontier(t), turns, planBudget, engine,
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
	if h.Server != "sim" || len(ts) != turns {
		t.Fatalf("server %q, %d turns; want sim, %d", h.Server, len(ts), turns)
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
	for i, turn := range ts[1:] {
		if turn.Hidden != nil || len(turn.Debug) == 0 || len(turn.Moves) == 0 {
			t.Fatalf("turn %d: hidden %v, debug %s, moves %s",
				i+2, turn.Hidden, turn.Debug, turn.Moves)
		}
	}
}
