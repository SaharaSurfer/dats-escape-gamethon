package dense

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

// recordingName is how the bot names a recording: the server, the time it
// opened the file and the round. A round spans several files when the bot
// restarted; the time sorts them.
var recordingName = regexp.MustCompile(`^([a-z]+)-\d{8}-\d{6}-(.+)\.jsonl$`)

// Rounds groups the recordings in dir by round: a key is "<server>-<round>",
// as the team log is named, and its files are oldest first.
func Rounds(dir string) (map[string][]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, e := range entries {
		if m := recordingName.FindStringSubmatch(e.Name()); m != nil {
			key := m[1] + "-" + m[2]
			out[key] = append(out[key], filepath.Join(dir, e.Name()))
		}
	}
	for _, files := range out {
		sort.Strings(files)
	}
	return out, nil
}

// RoundOf is the key in Rounds of a recording file, or "".
func RoundOf(file string) string {
	if m := recordingName.FindStringSubmatch(filepath.Base(file)); m != nil {
		return m[1] + "-" + m[2]
	}
	return ""
}

// ReadRound computes the numbers of the round key from its recordings in
// dir, oldest first, and its team log when there is one. A line cut short
// by a restart ends its file.
func ReadRound(dir, key string) (Round, error) {
	all, err := Rounds(dir)
	if err != nil {
		return Round{}, err
	}
	if len(all[key]) == 0 {
		return Round{}, fmt.Errorf("%w: no recordings of %s", fs.ErrNotExist, key)
	}
	logs, err := readLogs(filepath.Join(dir, key+".logs.jsonl"))
	if err != nil {
		return Round{}, err
	}
	c := NewCounter(logs)
	for _, name := range all[key] {
		if err := c.addFile(name); err != nil {
			return Round{}, err
		}
	}
	return c.Round(), nil
}

func (c *Counter) addFile(name string) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	dec := json.NewDecoder(bufio.NewReader(f))
	for {
		var l contracts.Line
		if dec.Decode(&l) != nil {
			return nil
		}
		if err := c.Add(l); err != nil {
			return err
		}
	}
}

func readLogs(name string) ([]Log, error) {
	f, err := os.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var logs []Log
	dec := json.NewDecoder(bufio.NewReader(f))
	for {
		var l Log
		if dec.Decode(&l) != nil {
			return logs, nil
		}
		logs = append(logs, l)
	}
}
