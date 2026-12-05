package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// recorder appends lines to one recording file per round.
type recorder struct {
	dir string
	f   *os.File
}

// start closes the current recording and opens a new one.
func (r *recorder) start(server, round string, at time.Time) error {
	r.close()
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return err
	}
	safe := strings.Map(func(c rune) rune {
		if strings.ContainsRune("/\\: ", c) {
			return '_'
		}
		return c
	}, round)
	name := server + "-" + at.UTC().Format("20060102-150405") + "-" +
		safe + ".jsonl"
	f, err := os.Create(filepath.Join(r.dir, name))
	r.f = f
	return err
}

func (r *recorder) write(line []byte) error {
	_, err := r.f.Write(append(line, '\n'))
	return err
}

func (r *recorder) close() {
	if r.f != nil {
		_ = r.f.Close()
		r.f = nil
	}
}
