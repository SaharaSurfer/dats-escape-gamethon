package contracts

import (
	"runtime/debug"
	"strings"
	"time"
)

// RecordingName is the file name of the recording a bot or the simulator
// starts for round at: <server>-<date>-<time>-<round>.jsonl. A viewer
// lists rounds by it.
func RecordingName(server, round string, at time.Time) string {
	return server + "-" + at.UTC().Format("20060102-150405") + "-" +
		FileSafe(round) + ".jsonl"
}

// LogName is the file name of round's team log beside its recordings.
func LogName(server, round string) string {
	return server + "-" + FileSafe(round) + ".logs.jsonl"
}

// FileSafe is round as it appears in a file name.
func FileSafe(round string) string {
	return strings.Map(func(c rune) rune {
		if strings.ContainsRune("/\\: ", c) {
			return '_'
		}
		return c
	}, round)
}

// Revision is the commit this binary was built from, for Header.Revision.
func Revision() string {
	info, _ := debug.ReadBuildInfo()
	rev, dirty := "unknown", ""
	for _, s := range info.Settings {
		switch {
		case s.Key == "vcs.revision":
			rev = s.Value[:min(12, len(s.Value))]
		case s.Key == "vcs.modified" && s.Value == "true":
			dirty = "+dirty"
		}
	}
	return rev + dirty
}
