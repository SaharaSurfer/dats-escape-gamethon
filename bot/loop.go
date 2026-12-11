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
func (b *bot) run(ctx context.Context) {
	w := model.NewWorld()
	round := ""
	// last is the world before the latest game state and sent what we
	// sent from it, for checking the prediction once the next one arrives.
	var last *model.World
	var sent game.Moves
	for ctx.Err() == nil {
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
		if r != round {
			round = r
			w = model.NewWorld()
			last = nil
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
		t = time.Now()
		reply, err := b.client.sendMoves(ctx, moves)
		send := time.Since(t)
		if err != nil {
			log.Printf("send: %v", err)
		}

		var misses []contracts.Mismatch
		if last != nil {
			misses = model.Check(last, sent, w.State)
		}
		last = &before
		sent, _, err = model.Applied(moves, reply, w.State.Turn)
		if err != nil {
			log.Printf("receipt: %v", err)
			last = nil
		}

		b.publish(contracts.Turn{
			Mismatches: misses,
			Refetches:  refetches,
			Received:   start.Add(fetch),
			State:      raw,
			Moves:      mustJSON(moves),
			Reply:      reply,
			Debug:      mustJSON(debug),
			Preset:     name,
			PresetBy:   by,
			FetchMs:    ms(fetch),
			PlanMs:     ms(plan),
			SendMs:     ms(send),
		})
	}
	b.rec.close()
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
