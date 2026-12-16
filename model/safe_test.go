package model

import (
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

func TestSafeSquare(t *testing.T) {
	w := NewWorld()
	for _, raw := range []string{
		`{"roundId":"a","turnNo":8,"walls":[[11,9]],
		 "mice":[{"id":"m","position":[20,20]}],
		 "trapEvents":[{"type":"hatch","position":[10,10]}],
		 "coins":[[12,11,1],[30,30,2]],"bags":[{"position":[31,30]}],
		 "cells":[[32,30]]}`,
		`{"roundId":"a","turnNo":9,"cells":[[30,30],[32,30]],
		 "bags":[{"position":[32,30]}]}`,
	} {
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	got := w.SafeCells()
	for c, want := range map[Cell]int{
		{10, 10}: contracts.ClassNone, // the hatch itself
		{11, 9}:  contracts.ClassNone, // a wall
		{9, 10}:  contracts.ClassNearTrap,
		{8, 8}:   contracts.ClassNearTrap,
		{12, 12}: contracts.ClassNearTrap,
		{12, 11}: contracts.ClassNearTrap, // the square beats the coin
		{13, 13}: contracts.ClassTrapRing,
		{7, 10}:  contracts.ClassTrapRing,
		{14, 10}: contracts.ClassNone,
		{20, 20}: contracts.ClassWalked,
		{30, 30}: contracts.ClassNone,       // seen gone
		{31, 30}: contracts.ClassNone,       // there from the first sight
		{32, 30}: contracts.ClassSuspectBag, // turned up on seen floor
	} {
		if got[c] != want {
			t.Errorf("%v: class %d, want %d", c, got[c], want)
		}
	}
}

func TestSafeLane(t *testing.T) {
	for _, tc := range []struct {
		name  string
		walls string
		lane  bool
	}{
		{"wall seen past the span", `[[10,1]]`, true},
		{"no end seen", `[]`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := NewWorld()
			for _, raw := range []string{
				`{"roundId":"a","turnNo":1,"cells":[[5,1],[5,2]],"traps":[
				 {"type":"ball","position":[3,1],"facing":"right"}]}`,
				`{"roundId":"a","turnNo":2,"walls":` + tc.walls + `,
				 "traps":[{"type":"ball","position":[9,1],"facing":"right"}],
				 "bags":[{"position":[5,1]},{"position":[5,2]}]}`,
			} {
				if err := w.Update([]byte(raw)); err != nil {
					t.Fatal(err)
				}
			}
			got := w.SafeCells()
			lane := contracts.ClassNone
			ring := contracts.ClassNone
			bag := contracts.ClassSuspectBag
			if tc.lane {
				lane = contracts.ClassNearLane
				ring = contracts.ClassTrapRing
				bag = lane
			}
			for c, want := range map[Cell]int{
				{2, 1}:  lane,
				{9, 1}:  lane,
				{6, 3}:  lane,
				{0, -1}: lane,
				{6, 4}:  ring,
				{12, 1}: ring,
				{5, 1}:  lane, // a bag on the line is never suspect
				{5, 2}:  bag,
				{10, 1}: contracts.ClassNone,
			} {
				if got[c] != want {
					t.Errorf("%v: class %d, want %d", c, got[c], want)
				}
			}
		})
	}
}
