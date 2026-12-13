package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

// logEvery is how many turns pass between two reads of /api/logs. The
// server keeps a few hundred lines, more than ten turns produce.
const logEvery = 10

// logEntry is one line of /api/logs: who hit whom from where, hatches,
// teleports, kills. Recordings hold none of this.
type logEntry struct {
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

// fetchLogs returns the server's latest event log lines.
func (c *client) fetchLogs(ctx context.Context) ([]logEntry, error) {
	raw, status, err := c.do(ctx, http.MethodGet, "/api/logs", nil)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("logs %d: %s", status, raw)
	}
	var entries []logEntry
	return entries, json.Unmarshal(raw, &entries)
}

// logBook appends the round's server log, one entry per line, to
// <server>-<round>.logs.jsonl beside the recordings, skipping entries it
// already holds.
type logBook struct {
	path string
	last time.Time
}

func openLogBook(dir, server, round string) *logBook {
	b := &logBook{path: filepath.Join(dir,
		server+"-"+contracts.FileSafe(round)+".logs.jsonl")}
	f, err := os.Open(b.path)
	if err != nil {
		return b
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var e logEntry
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.Time.After(b.last) {
			b.last = e.Time
		}
	}
	return b
}

func (b *logBook) append(entries []logEntry) error {
	f, err := os.OpenFile(b.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	slices.SortStableFunc(entries, func(x, y logEntry) int {
		return x.Time.Compare(y.Time)
	})
	for _, e := range entries {
		if !e.Time.After(b.last) {
			continue
		}
		if _, err := f.Write(append(mustJSON(e), '\n')); err != nil {
			return err
		}
		b.last = e.Time
	}
	return nil
}
