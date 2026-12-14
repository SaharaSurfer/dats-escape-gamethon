package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
	"github.com/saharasurfer/dats-escape-gamethon/contracts"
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

// turnMargin is how long after a turn starts the bot wakes to fetch it.
const turnMargin = 50 * time.Millisecond

// run plays round after round. Between rounds it waits and polls.
func (b *bot) run(ctx context.Context) {
	w := model.NewWorld()
	round, played := "", -1
	var logs *logBook
	var layer safeLayer
	var lanes laneLayer
	for ctx.Err() == nil {
		start := time.Now()
		a, err := b.client.fetchState(ctx)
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
		arrived := start.Add(fetch)
		if a.round != round {
			round, played = a.round, -1
			w = model.NewWorld()
			layer = safeLayer{}
			lanes = laneLayer{}
			if err := b.rec.restore(b.server, round, w); err != nil {
				log.Printf("restore: %v", err)
			}
			log.Printf("restored to turn %d in %v",
				w.State.TurnNo, time.Since(start))
			b.startRound(round, start)
			logs = openLogBook(b.rec.dir, b.server, round)
		}
		// A turn we already played: wait for the next one, no plan or send.
		if a.turn == played {
			sleepUntilTurn(arrived, a.next)
			continue
		}
		if err := w.Update(a.raw); err != nil {
			log.Printf("update: %v", err)
			continue
		}

		// The hot path: plan and send before anything else.
		name, by, preset := b.presets.active()
		t := time.Now()
		moves, debug := planner.Plan(w, preset, b.client.budget())
		plan := time.Since(t)
		if by := b.presets.takeRecall(); by != "" {
			if n := alive(w); n > recallThreshold {
				log.Printf("recall by %s dropped: %d mice alive", by, n)
			} else {
				moves.Recall = true
				log.Printf("recall by %s sent on turn %d", by, a.turn)
			}
		}
		t = time.Now()
		reply, err := b.client.sendMoves(ctx, moves)
		send := time.Since(t)
		if err != nil {
			log.Printf("send: %v", err)
		} else {
			w.RecordMoves(moves)
		}
		played = a.turn

		b.publish(contracts.Turn{
			Received: arrived,
			State:    a.raw,
			Moves:    mustJSON(moves),
			Reply:    reply,
			Debug:    mustJSON(withBelief(debug, w)),
			Safe:     layer.next(w),
			Lanes:    lanes.next(w, debug.HitLanes),
			Preset:   name,
			PresetBy: by,
			FetchMs:  ms(fetch),
			PlanMs:   ms(plan),
			SendMs:   ms(send),
		})
		// After the hot path: keep the server's hit and trap log.
		if a.turn%logEvery == 0 {
			if entries, err := b.client.fetchLogs(ctx); err != nil {
				log.Printf("logs: %v", err)
			} else if err := logs.append(entries); err != nil {
				log.Printf("logs: %v", err)
			}
		}
		sleepUntilTurn(arrived, a.next)
	}
	b.rec.close()
}

// recallThreshold is the most mice we may have on the map at the start of
// the turn for the server to take a recall (docs/RULES.md).
const recallThreshold = 2

// alive counts our mice on the map.
func alive(w *model.World) int {
	n := 0
	for _, m := range w.State.Mice {
		if m.Hp > 0 {
			n++
		}
	}
	return n
}

// sleepUntilTurn sleeps until turnMargin after the next turn starts, next
// after the state arrived, and never longer than one turn period.
func sleepUntilTurn(arrived time.Time, next time.Duration) {
	d := time.Until(arrived.Add(next + turnMargin))
	time.Sleep(min(d, turnPeriod+turnMargin))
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
