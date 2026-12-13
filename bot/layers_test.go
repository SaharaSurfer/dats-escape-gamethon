package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

func TestRecordingsAreServedWithTheLayersOfThisBuild(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	line := func(turn, x string) string {
		return `{"turn":{"state":{"roundId":"r1","turnNo":` + turn +
			`,"size":[20,20],"cells":[[` + x + `,5]],` +
			`"mice":[{"id":"m","hp":100,"position":[` + x + `,5]}]},` +
			`"preset":"kept"}}` + "\n"
	}
	// A restart split the round: the second file starts from the first's world.
	write("test-20261211-160000-r1.jsonl", `{"header":{"round":"r1"}}`+"\n"+
		line("1", "5")+line("2", "6"))
	write("test-20261211-161000-r1.jsonl", line("3", "7"))
	write("test-r1.logs.jsonl", "as stored\n")
	srv := httptest.NewServer(routes(newHub(), nil, dir))
	defer srv.Close()
	get := func(name string) string {
		resp, err := http.Get(srv.URL + "/recordings/" + name)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		return string(body)
	}

	first := strings.Split(strings.TrimSpace(
		get("test-20261211-160000-r1.jsonl")), "\n")
	if len(first) != 3 || first[0] != `{"header":{"round":"r1"}}` {
		t.Fatalf("first file: %q", first)
	}
	var l contracts.Line
	if err := json.Unmarshal([]byte(first[1]), &l); err != nil {
		t.Fatal(err)
	}
	if l.Turn.Safe == nil || !l.Turn.Safe.Full || l.Turn.Preset != "kept" ||
		l.Turn.Lanes == nil || !l.Turn.Lanes.Full {
		t.Fatalf("turn 1 lost its layer or its fields: %s", first[1])
	}

	l = contracts.Line{}
	if err := json.Unmarshal(
		[]byte(get("test-20261211-161000-r1.jsonl")), &l); err != nil {
		t.Fatal(err)
	}
	// Cells walked in the first file are in the second file's full layer.
	walked := 0
	for _, c := range l.Turn.Safe.Cells {
		if c[2] == contracts.ClassWalked {
			walked++
		}
	}
	if !l.Turn.Safe.Full || walked < 3 {
		t.Fatalf("second file's layer forgot the first: %+v", l.Turn.Safe)
	}
	// The predicted map starts full in each file, beside the recorded debug.
	var debug struct {
		Belief *contracts.Belief `json:"belief"`
	}
	if err := json.Unmarshal(l.Turn.Debug, &debug); err != nil {
		t.Fatal(err)
	}
	if debug.Belief == nil || !debug.Belief.Full || len(debug.Belief.D) == 0 {
		t.Fatalf("second file's predicted map is not full: %s", l.Turn.Debug)
	}
	if got := get("test-r1.logs.jsonl"); got != "as stored\n" {
		t.Fatalf("team log changed: %q", got)
	}
}
