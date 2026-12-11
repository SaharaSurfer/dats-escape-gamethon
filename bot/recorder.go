package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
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
	name := server + "-" + at.UTC().Format("20060102-150405") + "-" +
		fileSafe(round) + ".jsonl"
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

// fileSafe is round as it appears in a recording's file name.
func fileSafe(round string) string {
	return strings.Map(func(c rune) rune {
		if strings.ContainsRune("/\\: ", c) {
			return '_'
		}
		return c
	}, round)
}

// restore replays the round's earlier recordings into w, oldest first, so
// a restart mid-round keeps the terrain, traps and balls already seen. A
// line cut short by a crash ends its file.
func (r *recorder) restore(server, round string, w *model.World) error {
	names, err := filepath.Glob(filepath.Join(r.dir,
		server+"-*-"+fileSafe(round)+".jsonl"))
	if err != nil {
		return err
	}
	for _, name := range names { // the timestamp sorts them
		f, err := os.Open(name)
		if err != nil {
			return err
		}
		dec := json.NewDecoder(f)
		for {
			var l contracts.Line
			if dec.Decode(&l) != nil {
				break
			}
			if l.Turn != nil {
				if err := w.UpdateRecorded(*l.Turn); err != nil {
					_ = f.Close()
					return err
				}
			}
		}
		_ = f.Close()
	}
	return nil
}
