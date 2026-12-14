// Package rec loads the gamethon recordings (state JSONL + team logs),
// deduplicates frames by round and turn, and attaches log lines to frames.
//
// Frame N (state.turnNo == N) is the arena at the START of turn N. Its
// moves[] are the RESULTS of the command sent on turn N-1. Team-log lines
// for the processing of turn N-1 arrive ~0.1-0.2 s before frame N is
// received, so a log line at time t belongs to the frame with the smallest
// Received > t.
package rec

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Cell [2]int

func (c Cell) X() int { return c[0] }
func (c Cell) Y() int { return c[1] }

type Pocket struct {
	Cheese int `json:"cheese"`
	Coins  int `json:"coins"`
}
type Equipment struct {
	Boots int `json:"boots"`
	Belt  int `json:"belt"`
	Armor int `json:"armor"`
	Cap   int `json:"cap"`
}
type Mouse struct {
	ID            string    `json:"id"`
	Position      Cell      `json:"position"`
	Facing        string    `json:"facing"`
	HP            int       `json:"hp"`
	Speed         int       `json:"speed"`
	ImmunityTurns int       `json:"immunityTurns"`
	DashCooldown  int       `json:"dashCooldown"`
	Pocket        Pocket    `json:"pocket"`
	Equipment     Equipment `json:"equipment"`
	// enemy only
	TeamID string   `json:"teamId"`
	SeenBy []string `json:"seenBy"`
	Walked []Cell   `json:"walked"`
}
type Bag struct {
	Position Cell `json:"position"`
	Cheese   int  `json:"cheese"`
	Coins    int  `json:"coins"`
	Boots    int  `json:"boots"`
	Belt     int  `json:"belt"`
	Armor    int  `json:"armor"`
	Cap      int  `json:"cap"`
}
type Trap struct {
	Position Cell   `json:"position"`
	Type     string `json:"type"`
	Facing   string `json:"facing"`
	Active   *bool  `json:"active"`
}
type MoveResult struct {
	MouseID   string `json:"mouseId"`
	Action    string `json:"action"`
	Requested int    `json:"requested"`
	Steps     int    `json:"steps"`
	Completed bool   `json:"completed"`
	Alive     bool   `json:"alive"`
	Position  Cell   `json:"position"`
	Facing    string `json:"facing"`
	Reason    string `json:"reason"`
}
type TrapEvent struct {
	MouseID  string `json:"mouseId"`
	Position Cell   `json:"position"`
	Type     string `json:"type"`
}
type State struct {
	RoundID         string       `json:"roundId"`
	TurnNo          int          `json:"turnNo"`
	NextTurnIn      float64      `json:"nextTurnIn"`
	Size            []int        `json:"size"`
	Mice            []Mouse      `json:"mice"`
	Enemy           []Mouse      `json:"enemy"`
	Walls           []Cell       `json:"walls"`
	Cells           []Cell       `json:"cells"`
	Coins           []Cell       `json:"coins"`
	Cheese          []Cell       `json:"cheese"`
	Bags            []Bag        `json:"bags"`
	Traps           []Trap       `json:"traps"`
	Moves           []MoveResult `json:"moves"`
	TrapEvents      []TrapEvent  `json:"trapEvents"`
	EvacuationCells []Cell       `json:"evacuationCells"`
}
type CmdMouse struct {
	ID     string `json:"id"`
	Path   []Cell `json:"path"`
	Target string `json:"target"`
	Heal   int    `json:"heal"`
	Facing string `json:"facing"`
	Recall bool   `json:"recall"`
}
type Command struct {
	Mice    []CmdMouse `json:"mice"`
	RoundID string     `json:"roundId"`
	TurnNo  int        `json:"turnNo"`
}
type LogLine struct {
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

type Frame struct {
	TurnNo   int
	Received time.Time
	File     string
	State    State
	Command  Command
	Preset   string
	PlanMs   float64
	Note     string
	Logs     []LogLine // log lines produced by processing turn TurnNo-1
}

type Round struct {
	ID       string
	Server   string
	Revision string
	Size     int // side length; 911 for old rounds w/o size
	Files    []string
	Frames   []*Frame // sorted by TurnNo, one per turn
	Logs     []LogLine
	// log lines that could not be attached to a frame (recording gaps)
	Orphans []LogLine
}

func (r *Round) Centre() Cell { return Cell{(r.Size - 1) / 2, (r.Size - 1) / 2} }

// OuterRadius/InnerRadius per docs/RULES.md: outer ~ half-size-18, inner ~ (outer+4)/2.
func (r *Round) OuterRadius() float64 { return float64((r.Size-1)/2) - 18 }
func (r *Round) InnerRadius() float64 { return (r.OuterRadius() + 4) / 2 }

type rawLine struct {
	Header *struct {
		Revision string    `json:"revision"`
		Server   string    `json:"server"`
		Round    string    `json:"round"`
		Started  time.Time `json:"started"`
	} `json:"header"`
	Turn *struct {
		Received time.Time       `json:"received"`
		State    json.RawMessage `json:"state"`
		Moves    json.RawMessage `json:"moves"`
		Preset   string          `json:"preset"`
		PlanMs   float64         `json:"planMs"`
		Debug    struct {
			Note string `json:"note"`
		} `json:"debug"`
	} `json:"turn"`
}

var roundRe = regexp.MustCompile(`(\d{5}-[0-9a-f]{6})\.(logs\.)?jsonl$`)

// LoadAll loads every recording in dir. If only is non-empty, restrict to
// rounds whose ID is in it.
func LoadAll(dir string, only map[string]bool) (map[string]*Round, error) {
	entries, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		return nil, err
	}
	sort.Strings(entries)
	rounds := map[string]*Round{}
	for _, path := range entries {
		base := filepath.Base(path)
		m := roundRe.FindStringSubmatch(base)
		if m == nil {
			continue
		}
		id := m[1]
		if only != nil && !only[id] {
			continue
		}
		r := rounds[id]
		if r == nil {
			r = &Round{ID: id}
			rounds[id] = r
		}
		if m[2] != "" {
			if err := r.loadLogs(path); err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			continue
		}
		if err := r.loadStates(path); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	for _, r := range rounds {
		r.finish()
	}
	return rounds, nil
}

func (r *Round) loadStates(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	r.Files = append(r.Files, filepath.Base(path))
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	seen := map[int]bool{}
	for _, fr := range r.Frames {
		seen[fr.TurnNo] = true
	}
	for sc.Scan() {
		var l rawLine
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			return err
		}
		if l.Header != nil {
			r.Server = l.Header.Server
			r.Revision = l.Header.Revision
			continue
		}
		if l.Turn == nil {
			continue
		}
		fr := &Frame{Received: l.Turn.Received, File: filepath.Base(path), Preset: l.Turn.Preset, PlanMs: l.Turn.PlanMs, Note: l.Turn.Debug.Note}
		if err := json.Unmarshal(l.Turn.State, &fr.State); err != nil {
			return err
		}
		if len(l.Turn.Moves) > 0 {
			_ = json.Unmarshal(l.Turn.Moves, &fr.Command)
		}
		fr.TurnNo = fr.State.TurnNo
		if seen[fr.TurnNo] {
			continue // duplicate (restart) frame
		}
		seen[fr.TurnNo] = true
		if len(fr.State.Size) == 2 && r.Size == 0 {
			r.Size = fr.State.Size[0]
		}
		r.Frames = append(r.Frames, fr)
	}
	return sc.Err()
}

func (r *Round) loadLogs(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var l LogLine
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			return err
		}
		r.Logs = append(r.Logs, l)
	}
	return sc.Err()
}

func (r *Round) finish() {
	if r.Size == 0 {
		r.Size = 911 // rounds 18510-18513 and 18514-3dbb93 predate the size field
	}
	sort.Slice(r.Frames, func(i, j int) bool { return r.Frames[i].TurnNo < r.Frames[j].TurnNo })
	sort.Slice(r.Logs, func(i, j int) bool { return r.Logs[i].Time.Before(r.Logs[j].Time) })
	// attach logs: frame with smallest Received > t, provided the previous
	// frame is the immediately preceding turn (else the log falls in a gap).
	j := 0
	for _, l := range r.Logs {
		for j < len(r.Frames) && !r.Frames[j].Received.After(l.Time) {
			j++
		}
		if j >= len(r.Frames) {
			r.Orphans = append(r.Orphans, l)
			continue
		}
		fr := r.Frames[j]
		if j > 0 && r.Frames[j-1].TurnNo != fr.TurnNo-1 {
			// gap in recording: log belongs to an unrecorded turn, unless it
			// is within 1.5 s of this frame (then it is this frame's result).
			if fr.Received.Sub(l.Time) > 1500*time.Millisecond {
				r.Orphans = append(r.Orphans, l)
				continue
			}
		}
		fr.Logs = append(fr.Logs, l)
	}
}

// Sorted returns rounds sorted by ID.
func Sorted(rounds map[string]*Round) []*Round {
	out := make([]*Round, 0, len(rounds))
	for _, r := range rounds {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ---- log parsing helpers ----

var cellRe = regexp.MustCompile(`\[(\d+) (\d+)\]`)
var uuidRe = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
var numRe = regexp.MustCompile(`-?\d+`)

// Cells returns all [x y] cells in a log message, in order.
func (l LogLine) Cells() []Cell {
	var out []Cell
	for _, m := range cellRe.FindAllStringSubmatch(l.Message, -1) {
		x, _ := strconv.Atoi(m[1])
		y, _ := strconv.Atoi(m[2])
		out = append(out, Cell{x, y})
	}
	return out
}

// MouseID returns the first UUID in the message.
func (l LogLine) MouseID() string { return uuidRe.FindString(l.Message) }

// Has reports whether the message contains s.
func (l LogLine) Has(s string) bool { return strings.Contains(l.Message, s) }

// Ints returns all integers in the message after stripping UUIDs.
func (l LogLine) Ints() []int {
	s := uuidRe.ReplaceAllString(l.Message, "")
	var out []int
	for _, m := range numRe.FindAllString(s, -1) {
		n, _ := strconv.Atoi(m)
		out = append(out, n)
	}
	return out
}

// Dist is the Euclidean distance from the centre.
func (r *Round) Dist(c Cell) float64 {
	cx, cy := float64(r.Centre()[0]), float64(r.Centre()[1])
	dx, dy := float64(c[0])-cx, float64(c[1])-cy
	return sqrt(dx*dx + dy*dy)
}

func sqrt(v float64) float64 {
	// avoid importing math in callers' hot path; fine precision for distances
	if v <= 0 {
		return 0
	}
	x := v
	for i := 0; i < 40; i++ {
		x = (x + v/x) / 2
	}
	return x
}

// Zone names the radial band of a cell: "exit" (<=3), "inner" (inside inner
// ring), "iring" (inner ring corridor +-3), "mid" (between rings), "oring"
// (outer ring +-3), "spawn" (outside the outer ring).
func (r *Round) Zone(c Cell) string {
	d := r.Dist(c)
	in, out := r.InnerRadius(), r.OuterRadius()
	switch {
	case d <= 3:
		return "exit"
	case d < in-3:
		return "inner"
	case d < in+3:
		return "iring"
	case d < out-3:
		return "mid"
	case d < out+3:
		return "oring"
	default:
		return "spawn"
	}
}
