package contracts

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Line is one line of a recording and one message of the live stream.
// Exactly one field is set: a recording starts with a Header, then has one
// Turn per game state.
type Line struct {
	Header *Header `json:"header,omitempty"`
	Turn   *Turn   `json:"turn,omitempty"`
}

// Header describes the round a recording belongs to.
type Header struct {
	// Revision is the commit the bot was built from, "+dirty" when the
	// working copy had changes.
	Revision string `json:"revision"`
	// Server is "test" or "final".
	Server  string    `json:"server"`
	Round   string    `json:"round"`
	Started time.Time `json:"started"`
}

// Mismatch names a prediction rule that disagreed with the observed turn.
type Mismatch struct {
	Rule    string `json:"rule"`
	SnakeID string `json:"snakeId"`
}

// Turn is one game state and what the bot did with it.
type Turn struct {
	Mismatches []Mismatch `json:"mismatches,omitempty"`
	Received   time.Time  `json:"received"`
	// State is the game state exactly as the server sent it.
	State json.RawMessage `json:"state"`
	// Moves is what the bot sent, Reply what the server answered.
	Moves json.RawMessage `json:"moves"`
	Reply json.RawMessage `json:"reply"`
	// Debug is the planner's debug output.
	Debug    json.RawMessage `json:"debug"`
	Preset   string          `json:"preset"`
	PresetBy string          `json:"presetBy"`
	// FetchMs is the round trip that fetched State, PlanMs the planning
	// time and SendMs the round trip that sent Moves.
	FetchMs float64 `json:"fetchMs"`
	PlanMs  float64 `json:"planMs"`
	SendMs  float64 `json:"sendMs"`
	// Refetches counts the game states before State that repeated a turn
	// the bot had already played.
	Refetches int `json:"refetches,omitempty"`
}

// Control is a message from a viewer to a live bot. Exactly one field is set.
type Control struct {
	SetPreset *SetPreset `json:"setPreset,omitempty"`
}

// SetPreset makes the live bot play by the named preset.
type SetPreset struct {
	Name string `json:"name"`
	By   string `json:"by"`
}

// ReadRecording reads a recording from a file path or an http(s) URL.
func ReadRecording(src string) (Header, []Turn, error) {
	var r io.ReadCloser
	if strings.HasPrefix(src, "http") {
		resp, err := http.Get(src)
		if err != nil {
			return Header{}, nil, err
		}
		if resp.StatusCode != http.StatusOK {
			_ = resp.Body.Close()
			return Header{}, nil, fmt.Errorf("GET %s", resp.Status)
		}
		r = resp.Body
	} else {
		f, err := os.Open(src)
		if err != nil {
			return Header{}, nil, err
		}
		r = f
	}
	defer func() { _ = r.Close() }()

	var h Header
	var turns []Turn
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		var l Line
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			return h, turns, err
		}
		switch {
		case l.Header != nil:
			h = *l.Header
		case l.Turn != nil:
			turns = append(turns, *l.Turn)
		}
	}
	return h, turns, sc.Err()
}
