package main

import (
	"slices"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func TestLaneLayerSendsTheListsWhenTheyChange(t *testing.T) {
	w := model.NewWorld()
	var l laneLayer
	update := func(raw string) {
		t.Helper()
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	update(`{"roundId":"r","turnNo":1,"size":[20,20]}`)
	if got := l.next(w, nil); got == nil || !got.Full || len(got.Lanes) != 0 ||
		len(got.Paths) != 0 || len(got.Now) != 0 {
		t.Fatalf("first turn: %+v", got)
	}
	// A ball in a corridor walled at x=0 and x=9, all floor seen.
	update(`{"roundId":"r","turnNo":2,"size":[20,20],
	  "cells":[[1,1],[2,1],[3,1],[4,1],[5,1],[6,1],[7,1],[8,1]],
	  "walls":[[0,1],[9,1]],
	  "traps":[{"type":"ball","facing":"right","position":[3,1]}]}`)
	got := l.next(w, nil)
	if got == nil || !got.Full || len(got.Lanes) != 1 {
		t.Fatalf("a new lane: %+v", got)
	}
	corridor := []contracts.LaneRun{
		{Run: [4]int{1, 1, 8, 1}, Kind: contracts.LaneSeen}}
	if !slices.Equal(got.Paths, corridor) {
		t.Fatalf("predicted lane: %+v", got.Paths)
	}
	if len(got.Now) == 0 || len(got.Next) == 0 || len(got.At) != 1 {
		t.Fatalf("an exact sweep: %+v", got)
	}
	update(`{"roundId":"r","turnNo":3,"size":[20,20]}`)
	if got := l.next(w, nil); got == nil || got.Full || len(got.Now) == 0 {
		t.Fatalf("lists unchanged, the ball still sweeps: %+v", got)
	}
}

func TestRunsWriteCellsAsRowAndColumnRuns(t *testing.T) {
	cells := []model.Cell{{1, 1}, {2, 1}, {3, 1}, {5, 4}, {5, 5}, {5, 6},
		{9, 9}, {2, 1}}
	want := [][4]int{{1, 1, 3, 1}, {5, 4, 5, 6}, {9, 9, 9, 9}}
	if got := runs(cells); !slices.Equal(got, want) {
		t.Fatalf("runs: %v, want %v", got, want)
	}
	if got := runs(nil); len(got) != 0 {
		t.Fatalf("no cells: %v", got)
	}
}
