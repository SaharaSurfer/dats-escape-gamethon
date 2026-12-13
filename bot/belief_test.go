package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func TestDebugCarriesBelief(t *testing.T) {
	w := model.NewWorld()
	state := `{"roundId":"r","turnNo":1,"size":[41,41],
		"cells":[[20,20]],"walls":[[21,20]]}`
	if err := w.Update(json.RawMessage(state)); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(withBelief(planner.Debug{Note: "n"}, w))
	s := string(b)
	if !strings.Contains(s, `"note":"n"`) ||
		!strings.Contains(s, `"belief":{"q":15,"d":[`) ||
		!strings.Contains(s, `"full":true`) {
		t.Fatalf("debug %s", s)
	}
	b, _ = json.Marshal(withBelief(planner.Debug{}, w))
	if !strings.Contains(string(b), `"belief":{"q":15,"d":[]}`) {
		t.Fatalf("second debug %s", b)
	}
	b, _ = json.Marshal(withBelief(planner.Debug{}, model.NewWorld()))
	if strings.Contains(string(b), "belief") {
		t.Fatalf("a world without size sends no belief: %s", b)
	}
}
