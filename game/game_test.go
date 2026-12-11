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
