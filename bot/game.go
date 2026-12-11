package main

// Everything specific to one game's API lives in this file. At kickoff,
// rewrite it for the new game; the rest of the bot stays.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// errNoRound means the server has no round for us to play right now.
var errNoRound = errors.New("no active round")

// requestGap keeps us under the server's rate limit: 3 requests per second
// per token, with a margin for jitter.
const requestGap = 350 * time.Millisecond

// turnPeriod is the planned turn length from the rules; the server may
// change it after test rounds.
const turnPeriod = 1500 * time.Millisecond

// arena is what the round loop needs from one game state.
type arena struct {
	raw   json.RawMessage
	round string
	turn  int
	// next is how long until the next turn starts, from when the state
	// arrived.
	next time.Duration
}

type client struct {
	base  string
	token string
	http  http.Client
	lim   limiter
}

func newClient(base, token string) *client {
	return &client{
		base:  base,
		token: token,
		http:  http.Client{Timeout: 5 * time.Second},
		lim:   limiter{gap: requestGap},
	}
}

// fetchState returns the current game state, or errNoRound when the server
// has no round for us.
func (c *client) fetchState(ctx context.Context) (arena, error) {
	raw, status, err := c.do(ctx, http.MethodGet, "/api/arena", nil)
	if err != nil {
		return arena{}, err
	}
	// OQ1: assumes a non-200 arena reply or one without roundId means no
	// round is running.
	if status != http.StatusOK {
		log.Printf("arena %d: %s", status, raw)
		return arena{}, errNoRound
	}
	var s struct {
		RoundID    string  `json:"roundId"`
		TurnNo     int     `json:"turnNo"`
		NextTurnIn float64 `json:"nextTurnIn"`
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return arena{}, err
	}
	if s.RoundID == "" {
		return arena{}, errNoRound
	}
	return arena{
		raw:   raw,
		round: s.RoundID,
		turn:  s.TurnNo,
		next:  time.Duration(s.NextTurnIn * float64(time.Second)),
	}, nil
}

// sendMoves sends the planner's moves and returns the server's reply. It
// sends nothing when no mouse has a command.
func (c *client) sendMoves(
	ctx context.Context,
	moves game.Moves,
) (json.RawMessage, error) {
	if len(moves.Mice) == 0 && !moves.Recall {
		return nil, nil
	}
	raw, status, err := c.do(ctx, http.MethodPost, "/api/move", moves)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return raw, fmt.Errorf("move %d: %s", status, raw)
	}
	return raw, nil
}

// budget is how long the planner may think: until the next request slot,
// since the moves cannot be sent earlier anyway.
func (c *client) budget() time.Duration {
	return max(c.lim.free(), 20*time.Millisecond)
}

func (c *client) do(
	ctx context.Context,
	method, path string,
	body any,
) (json.RawMessage, int, error) {
	if err := c.lim.wait(ctx); err != nil {
		return nil, 0, err
	}
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, r)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("X-Auth-Token", c.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	return raw, resp.StatusCode, err
}
