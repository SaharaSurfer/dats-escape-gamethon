package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// serveRecordings serves the files in dir. A recording gets its layers
// computed again on the way out, by replaying it through this build's
// model, so a round recorded by an older bot shows the layers too. Team
// logs and Range requests are served as stored.
func serveRecordings(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Base(r.URL.Path)
		if !strings.HasSuffix(name, ".jsonl") ||
			strings.HasSuffix(name, ".logs.jsonl") ||
			r.Header.Get("Range") != "" {
			files.ServeHTTP(w, r)
			return
		}
		world := model.NewWorld()
		for _, earlier := range earlierFiles(dir, name) {
			if err := replay(earlier, world, nil); err != nil {
				log.Printf("layers: %v", err)
			}
		}
		w.Header().Set("Content-Type", "application/jsonl")
		err := replay(filepath.Join(dir, name), world, w)
		switch {
		case errors.Is(err, os.ErrNotExist):
			http.NotFound(w, r)
		case err != nil:
			log.Printf("layers: %v", err)
		}
	})
}

// earlierFiles lists the round's recordings written before name: a bot
// restart splits a round into several files, and the model needs them all.
func earlierFiles(dir, name string) []string {
	// <server>-<date>-<time>-<round>.jsonl
	parts := strings.SplitN(name, "-", 4)
	if len(parts) < 4 {
		return nil
	}
	all, _ := filepath.Glob(filepath.Join(dir, parts[0]+"-*-"+parts[3]))
	slices.Sort(all) // the timestamp sorts them
	i, _ := slices.BinarySearch(all, filepath.Join(dir, name))
	return all[:i]
}

// replay feeds one recording to world and writes its lines to out, each
// turn carrying the layers world gives after that turn. With a nil out it
// only feeds the world, so the next file starts with full layers.
func replay(path string, world *model.World, out io.Writer) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	var layer safeLayer
	var lanes laneLayer
	in := bufio.NewReader(f)
	for {
		line, err := in.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			if out == nil {
				feed(line, world)
			} else if _, werr := out.Write(
				relayer(line, world, &layer, &lanes)); werr != nil {
				return werr
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// feed gives world the turn in a recording line, if it is one.
func feed(line []byte, world *model.World) {
	var l struct {
		Turn *contracts.Turn `json:"turn"`
	}
	if json.Unmarshal(line, &l) == nil && l.Turn != nil {
		_ = world.UpdateRecorded(*l.Turn)
	}
}

// relayer returns the recording line with its layers replaced by world's.
// A line the model cannot read is returned as it is.
func relayer(line []byte, world *model.World, layer *safeLayer,
	lanes *laneLayer) []byte {
	var top map[string]json.RawMessage
	if json.Unmarshal(line, &top) != nil || top["turn"] == nil {
		return line
	}
	var t contracts.Turn
	var fields map[string]json.RawMessage
	if json.Unmarshal(top["turn"], &t) != nil ||
		json.Unmarshal(top["turn"], &fields) != nil ||
		world.UpdateRecorded(t) != nil {
		return line
	}
	if s := layer.next(world); s != nil {
		fields["safe"] = mustJSON(s)
	} else {
		delete(fields, "safe")
	}
	if b := world.Belief.Delta(); b != nil {
		var debug map[string]json.RawMessage
		if json.Unmarshal(fields["debug"], &debug) != nil || debug == nil {
			debug = map[string]json.RawMessage{} // no debug output recorded
		}
		debug["belief"] = mustJSON(b)
		fields["debug"] = mustJSON(debug)
	}
	var planned struct {
		HitLanes []contracts.BallLane `json:"hitLanes"`
	}
	_ = json.Unmarshal(fields["debug"], &planned) // none in old recordings
	if l := lanes.next(world, planned.HitLanes); l != nil {
		fields["lanes"] = mustJSON(l)
	} else {
		delete(fields, "lanes")
	}
	top["turn"] = mustJSON(fields)
	return append(mustJSON(top), '\n')
}
