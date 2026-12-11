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
	"net/http"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// errNoRound means the server has no round for us to play right now.
var errNoRound = errors.New("no active round")

// errNoActiveGame is the server's errCode when no round is running.
const errNoActiveGame = 23

// requestGap keeps us under the server's rate limit. The Snake 3D rules
// name no limit; 3 requests per second held in past events.
const requestGap = 350 * time.Millisecond

// turnMargin is how long after a turn starts we fetch its game state.
const turnMargin = 30 * time.Millisecond

// observe is the body that reads the game state without commanding: the
// generated Moves omits an empty snakes list, so it is spelled out.
var observe = json.RawMessage(`{"snakes":[]}`)

type client struct {
	base  string
	token string
	http  http.Client
	lim   limiter

	// round is the active round's name; lastTurn tells when it ends.
	round    string
	lastTurn int
	// nextTurn is when the turn after the last fetched one starts.
	nextTurn time.Time
}

func newClient(base, token string) *client {
	return &client{
		base:  base,
		token: token,
		http:  http.Client{Timeout: 5 * time.Second},
		lim:   limiter{gap: requestGap},
	}
}

// waitTurn sleeps until the next turn starts.
func (c *client) waitTurn(ctx context.Context) error {
	return sleepUntil(ctx, c.nextTurn)
}

// fetchState returns the current turn's game state, the name of its round
// and how many refetches it took, or errNoRound when the server has no
// round for us.
func (c *client) fetchState(
	ctx context.Context,
) (raw json.RawMessage, round string, refetches int, err error) {
	var s struct {
		Turn         int `json:"turn"`
		TickRemainMs int `json:"tickRemainMs"`
	}
	for {
		if raw, err = c.post(ctx, observe); err != nil {
			return nil, "", refetches, err
		}
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, "", refetches, err
		}
		// A turn we already played: fetch again, the limiter spacing it.
		if c.round == "" || s.Turn != c.lastTurn {
			break
		}
		refetches++
	}
	// Cap the wait at one tick: the rules give 1 s, "may change".
	wait := min(time.Duration(s.TickRemainMs)*time.Millisecond, time.Second)
	c.nextTurn = time.Now().Add(wait + turnMargin)
	if c.round == "" || s.Turn < c.lastTurn {
		if c.round, err = c.activeRound(ctx); err != nil {
			return nil, "", refetches, err
		}
	}
	c.lastTurn = s.Turn
	return raw, c.round, refetches, nil
}

// activeRound names the running round from the rounds schedule.
func (c *client) activeRound(ctx context.Context) (string, error) {
	raw, code, err := c.do(ctx, http.MethodGet, "/api/rounds", nil)
	if err != nil {
		return "", err
	}
	if code != http.StatusOK {
		return "", fmt.Errorf("rounds: %d %s", code, raw)
	}
	var l game.SwaggerRoundListResponse
	if err := json.Unmarshal(raw, &l); err != nil {
		return "", err
	}
	for _, r := range l.Rounds {
		if r.Status == "active" {
			return r.Name, nil
		}
	}
	return "", errNoRound
}

// sendMoves sends the planner's moves and returns the server's reply.
func (c *client) sendMoves(
	ctx context.Context,
	moves game.Moves,
) (json.RawMessage, error) {
	if len(moves.Snakes) == 0 {
		return nil, nil
	}
	return c.post(ctx, moves)
}

// post sends a body to the one game endpoint, which answers every request
// with the game state.
func (c *client) post(ctx context.Context, body any) (json.RawMessage, error) {
	raw, code, err := c.do(ctx, http.MethodPost, "/api/move", body)
	if err != nil {
		return nil, err
	}
	if code == http.StatusOK {
		return raw, nil
	}
	var e struct {
		ErrCode int `json:"errCode"`
	}
	if json.Unmarshal(raw, &e) == nil && e.ErrCode == errNoActiveGame {
		return nil, errNoRound
	}
	return nil, fmt.Errorf("move: %d %s", code, raw)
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

func sleepUntil(ctx context.Context, at time.Time) error {
	t := time.NewTimer(time.Until(at))
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
