package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestLogBookAppendsOnlyNewEntries(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 11, 16, 45, 0, 0, time.UTC)
	e := func(s int, m string) logEntry {
		return logEntry{Message: m, Time: at.Add(time.Duration(s) * time.Second)}
	}
	b := openLogBook(dir, "test", "r/1")
	if err := b.append([]logEntry{e(2, "b"), e(1, "a")}); err != nil {
		t.Fatal(err)
	}
	// A restarted bot reopens the book and sees the same lines again.
	b = openLogBook(dir, "test", "r/1")
	if err := b.append([]logEntry{e(1, "a"), e(2, "b"), e(3, "c")}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(b.path)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Count(string(raw), "\n")
	if got != 3 || !strings.Contains(string(raw), `"message":"c"`) ||
		strings.Index(string(raw), `"a"`) > strings.Index(string(raw), `"b"`) {
		t.Fatalf("log book\n%s\nwant a, b, c once each in order", raw)
	}
}
