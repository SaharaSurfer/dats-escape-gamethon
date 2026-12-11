package model

import (
	"encoding/json"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

func TestApplied(t *testing.T) {
	sent := game.Moves{Snakes: []game.CommandSnake{{Id: "a"}}}
	for _, tc := range []struct {
		reply string
		late  bool
	}{
		{"", false}, {"null", false}, {"{}", false}, {`{"turn":0}`, false},
		{`{"turn":3}`, false}, {`{"turn":4}`, true},
	} {
		got, late, err := Applied(sent, json.RawMessage(tc.reply), 3)
		empty := len(got.Snakes) == 0
		if err != nil || late != tc.late || empty != tc.late {
			t.Errorf("%q: moves %v, late %v, err %v", tc.reply, got, late, err)
		}
	}
	if _, _, err := Applied(sent, json.RawMessage(`{"turn":"x"}`), 3); err == nil {
		t.Fatal("invalid receipt turn was accepted")
	}
}
