package main

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
)

// A decision whose budget reaches the deadline is a wait, however fast the
// planner really is; one within it keeps its moves.
func TestBudgetOverDeadlineLosesTheTurn(t *testing.T) {
	engine := filepath.Join(t.TempDir(), "round")
	build := exec.Command("c++", "-std=c++17", "-O2", "-x", "c++",
		"native/round.cu", "-o", engine)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	presets, err := planner.LoadPresets("../../bot/presets.json")
	if err != nil {
		t.Fatal(err)
	}
	const turns = 20
	m := generate(97, 3)
	dist := m.distances()
	play := func(budget time.Duration) result {
		t.Helper()
		r, err := populate(m, 3, true).play(3, "frontier", presets["frontier"],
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
