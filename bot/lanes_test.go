package main

import (
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func TestLaneLayerSendsTheListWhenItChanges(t *testing.T) {
	w := model.NewWorld()
	var l laneLayer
	update := func(raw string) {
		t.Helper()
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	update(`{"roundId":"r","turnNo":1}`)
	if got := l.next(w); got == nil || !got.Full || len(got.Lanes) != 0 {
		t.Fatalf("first turn: %+v", got)
	}
	update(`{"roundId":"r","turnNo":2,"traps":[
	  {"type":"ball","facing":"right","position":[3,1]}]}`)
	if got := l.next(w); got == nil || !got.Full || len(got.Lanes) != 1 {
		t.Fatalf("a new lane: %+v", got)
	}
	update(`{"roundId":"r","turnNo":3}`)
	if got := l.next(w); got != nil {
		t.Fatalf("nothing changed: %+v", got)
	}
}
