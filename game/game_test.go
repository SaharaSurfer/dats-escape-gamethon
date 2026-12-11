package game

import (
	"encoding/json"
	"testing"
)

func TestCommandIncludesTurnZero(t *testing.T) {
	b, err := json.Marshal(Moves{RoundId: "r", Mice: []CommandMouse{
		{Id: "m", Path: [][]int{{11, 7}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	var cmd struct {
		Round string         `json:"roundId"`
		Turn  *int           `json:"turnNo"`
		Mice  []CommandMouse `json:"mice"`
	}
	if err := json.Unmarshal(b, &cmd); err != nil {
		t.Fatal(err)
	}
	if cmd.Round != "r" || cmd.Turn == nil || *cmd.Turn != 0 ||
		len(cmd.Mice) != 1 || cmd.Mice[0].Id != "m" {
		t.Fatal(string(b))
	}
}

func TestTrapArmingRoundTrip(t *testing.T) {
	for raw, want := range map[string]bool{
		`{"type":"ball"}`: true, `{"type":"ball","active":true}`: true,
		`{"type":"ball","active":false}`: false, `{"type":"hatch"}`: false,
	} {
		var trap DtoVisibleTrap
		if err := json.Unmarshal([]byte(raw), &trap); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(trap)
		if err != nil {
			t.Fatal(err)
		}
		var again DtoVisibleTrap
		if err := json.Unmarshal(data, &again); err != nil {
			t.Fatal(err)
		}
		if trap.Active != want || again.Active != want || again.Type != trap.Type {
			t.Errorf("%s became %s, expected active=%v", raw, data, want)
		}
	}
}
