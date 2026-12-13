package main

import (
	"slices"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func TestSafeLayerSendsChanges(t *testing.T) {
	w := model.NewWorld()
	var l safeLayer
	step := func(raw string) *contracts.SafeCells {
		t.Helper()
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
		return l.next(w)
	}
	first := step(`{"roundId":"a","turnNo":1,"coins":[[5,5,1]],
		"mice":[{"id":"m","position":[1,1]}]}`)
	want := [][3]int{
		{1, 1, contracts.ClassWalked}, {5, 5, contracts.ClassLoot},
	}
	if !first.Full || !slices.Equal(first.Cells, want) {
		t.Fatalf("first turn %+v", first)
	}
	if same := step(`{"roundId":"a","turnNo":2,
		"mice":[{"id":"m","position":[1,1]}]}`); same != nil {
		t.Fatalf("unchanged turn %+v", same)
	}
	moved := step(`{"roundId":"a","turnNo":3,"cells":[[5,5]],
		"mice":[{"id":"m","position":[2,1]}]}`)
	want = [][3]int{
		{2, 1, contracts.ClassWalked}, {5, 5, contracts.ClassNone},
	}
	if moved.Full || !slices.Equal(moved.Cells, want) {
		t.Fatalf("change %+v", moved)
	}
}
