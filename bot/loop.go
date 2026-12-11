package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// bot is one live bot: it plays every round on its server until stopped.
type bot struct {
	server   string
	revision string
	client   *client
	rec      *recorder
	hub      *hub
	presets  *presets
}

// run plays round after round. Between rounds it waits and polls.
//
// The round loop only fetches, plans and hands the moves to the sender, so
// waiting for a move reply never delays the next turn's fetch.
func (b *bot) run(ctx context.Context) {
	jobs := make(chan job, 2)
	done := make(chan struct{})
	go func() {
		b.send(ctx, jobs)
		close(done)
	}()
	w := model.NewWorld()
	round := ""
	for ctx.Err() == nil {
		if b.client.waitTurn(ctx) != nil {
			break
		}
		start := time.Now()
		raw, r, refetches, err := b.client.fetchState(ctx)
		fetch := time.Since(start)
		if errors.Is(err, errNoRound) {
			round = ""
			time.Sleep(2 * time.Second)
			continue
		}
		if err != nil {
			log.Printf("fetch: %v", err)
			continue
		}
		fresh := r != round
		if fresh {
			round = r
			w = model.NewWorld()
			b.startRound(round, start)
		}
		before := *w
		if err := w.Update(raw); err != nil {
			log.Printf("update: %v", err)
			continue
		}

		// The hot path: plan and send before anything else.
		name, by, preset := b.presets.active()
		t := time.Now()
		moves, debug := planner.Plan(w, preset, b.client.budget())
		plan := time.Since(t)
		jobs <- job{
			fresh:  fresh,
			before: before,
			after:  w.State,
			moves:  moves,
			turn: contracts.Turn{
				Refetches: refetches,
				Received:  start.Add(fetch),
				State:     raw,
				Moves:     mustJSON(moves),
				Debug:     mustJSON(debug),
				Preset:    name,
				PresetBy:  by,
				FetchMs:   ms(fetch),
				PlanMs:    ms(plan),
			},
		}
	}
	close(jobs)
	<-done
	b.rec.close()
}

// job is one turn's moves on their way to the server, with what the sender
// needs to check and record them.
type job struct {
	// fresh marks a round's first turn.
	fresh bool
	// before is the world the previous turn's moves were planned from;
	// after is this turn's game state.
	before model.World
	after  game.State
	moves  game.Moves
	turn   contracts.Turn
}

// send sends each turn's moves in turn order, then checks the previous
// turn's prediction against this turn's state and records the turn.
func (b *bot) send(ctx context.Context, jobs <-chan job) {
	// sent is what the server applied from the previous turn's moves;
	// ok says whether it is known.
	var sent game.Moves
	ok := false
	for j := range jobs {
		t := time.Now()
		reply, err := b.client.sendMoves(ctx, j.moves)
		j.turn.SendMs = ms(time.Since(t))
		j.turn.Reply = reply
		if err != nil {
			log.Printf("send: %v", err)
		}
		if ok && !j.fresh {
			j.turn.Mismatches = model.Check(&j.before, sent, j.after)
		}
		sent, _, err = model.Applied(j.moves, reply, j.after.Turn)
		ok = err == nil
		if !ok {
			log.Printf("receipt: %v", err)
		}
		b.publish(j.turn)
	}
}

func (b *bot) startRound(round string, at time.Time) {
	log.Printf("round %q", round)
	h := contracts.Header{
		Revision: b.revision,
		Server:   b.server,
		Round:    round,
		Started:  at,
	}
	line := mustJSON(contracts.Line{Header: &h})
	if err := b.rec.start(b.server, round, at); err != nil {
		log.Printf("record: %v", err)
	}
	b.write(line)
	b.hub.publishHeader(line)
}

func (b *bot) publish(t contracts.Turn) {
	line := mustJSON(contracts.Line{Turn: &t})
	b.write(line)
	b.hub.publishTurn(line)
}

func (b *bot) write(line []byte) {
	if b.rec.f == nil {
		return
	}
	if err := b.rec.write(line); err != nil {
		log.Printf("record: %v", err)
	}
}

func mustJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func ms(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1000
}
