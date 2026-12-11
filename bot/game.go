package main

// Everything specific to one game's API lives in this file. At kickoff,
// rewrite it for the new game; the rest of the bot stays.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// errNoRound means the server has no round for us to play right now.
var errNoRound = errors.New("no active round")

// requestGap keeps us under the server's rate limit, 3 requests per second
// in past events.
//
// Kickoff: set it from the rules.
const requestGap = 350 * time.Millisecond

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

// fetchState returns the current game state and the name of its round, or
// errNoRound when the server has no round for us.
//
// Kickoff: GET the game state endpoint with c.do.
func (c *client) fetchState(
	ctx context.Context,
) (json.RawMessage, string, error) {
	return nil, "", errNoRound
}

// sendMoves sends the planner's moves and returns the server's reply.
//
// Kickoff: POST the moves with c.do; skip the request when there are none.
func (c *client) sendMoves(
	ctx context.Context,
	moves game.Moves,
) (json.RawMessage, error) {
	return nil, nil
}

// budget is how long the planner may think: until the next request slot,
// since the moves cannot be sent earlier anyway.
func (c *client) budget() time.Duration {
	return max(c.lim.free(), 20*time.Millisecond)
}

//nolint:unused // Kickoff: fetchState and sendMoves call it.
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
