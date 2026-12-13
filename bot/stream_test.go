package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestListRecordingsSkipsTeamLogs(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{
		"test-20261211-160000-r1.jsonl",
		"test-r1.logs.jsonl",
		"notes.txt",
	} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w := httptest.NewRecorder()
	listRecordings(dir)(w, httptest.NewRequest("GET", "/recordings", nil))
	var names []string
	if err := json.Unmarshal(w.Body.Bytes(), &names); err != nil {
		t.Fatal(err)
	}
	want := []string{"test-20261211-160000-r1.jsonl"}
	if !slices.Equal(names, want) {
		t.Fatalf("got %v, want %v", names, want)
	}
}
