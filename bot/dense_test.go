package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/model/dense"
)

func TestDenseServesTheRoundAcrossItsFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	// A restart split the round into two files; the second repeats turn 2.
	line := func(turn string) string {
		return `{"turn":{"state":{"roundId":"r1","turnNo":` + turn +
			`,"mice":[{"id":"m","hp":100,"position":[5,5]}]}}}` + "\n"
	}
	write("test-20261211-160000-r1.jsonl", line("1")+line("2"))
	write("test-20261211-161000-r1.jsonl", line("2")+line("3"))
	srv := httptest.NewServer(routes(newHub(), nil, dir))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/dense/test-r1")
	if err != nil {
		t.Fatal(err)
	}
	var r dense.Round
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if r.Turns != 3 || len(r.Trips) != 1 {
		t.Errorf("turns %d trips %d, want 3 and 1", r.Turns, len(r.Trips))
	}

	resp, err = http.Get(srv.URL + "/dense/test-r2")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("unknown round: status %d, want 404", resp.StatusCode)
	}
}
