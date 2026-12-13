package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/coder/websocket"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
	"github.com/saharasurfer/dats-escape-gamethon/contracts"
)

// hub fans the live stream out to every connected viewer. Each viewer gets
// the current header, then the newest turn: a viewer that falls behind skips
// turns and never slows the bot.
type hub struct {
	mu      sync.Mutex
	header  []byte
	turn    []byte
	hseq    int
	tseq    int
	viewers map[chan struct{}]bool
}

func newHub() *hub {
	return &hub{viewers: map[chan struct{}]bool{}}
}

func (h *hub) publishHeader(line []byte) {
	h.mu.Lock()
	h.header, h.turn = line, nil
	h.hseq++
	h.notify()
	h.mu.Unlock()
}

func (h *hub) publishTurn(line []byte) {
	h.mu.Lock()
	h.turn = line
	h.tseq++
	h.notify()
	h.mu.Unlock()
}

// notify wakes every viewer without blocking. Call with h.mu held.
func (h *hub) notify() {
	for ch := range h.viewers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// serveWS streams lines to one viewer and applies its control messages.
func (h *hub) serveWS(p *presets) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{"*"},
		})
		if err != nil {
			return
		}
		defer func() { _ = c.CloseNow() }()
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()

		go readControls(ctx, cancel, c, p)

		wake := make(chan struct{}, 1)
		wake <- struct{}{}
		h.mu.Lock()
		h.viewers[wake] = true
		h.mu.Unlock()
		defer func() {
			h.mu.Lock()
			delete(h.viewers, wake)
			h.mu.Unlock()
		}()

		sentH, sentT := 0, 0
		for {
			select {
			case <-ctx.Done():
				return
			case <-wake:
			}
			h.mu.Lock()
			header, turn, hseq, tseq := h.header, h.turn, h.hseq, h.tseq
			h.mu.Unlock()
			if hseq != sentH && header != nil {
				if c.Write(ctx, websocket.MessageText, header) != nil {
					return
				}
				sentH = hseq
			}
			if tseq != sentT && turn != nil {
				if c.Write(ctx, websocket.MessageText, turn) != nil {
					return
				}
				sentT = tseq
			}
		}
	}
}

func readControls(
	ctx context.Context,
	cancel context.CancelFunc,
	c *websocket.Conn,
	p *presets,
) {
	defer cancel()
	for {
		_, b, err := c.Read(ctx)
		if err != nil {
			return
		}
		var m contracts.Control
		if err := json.Unmarshal(b, &m); err != nil {
			log.Printf("control: %v", err)
			continue
		}
		if s := m.SetPreset; s != nil {
			if err := p.set(s.Name, s.By); err != nil {
				log.Printf("set_preset: %v", err)
				continue
			}
			log.Printf("preset %q set by %s", s.Name, s.By)
		}
		if r := m.Recall; r != nil {
			p.recall(r.By)
			log.Printf("recall asked by %s", r.By)
		}
		if wp := m.Waypoint; wp != nil {
			planner.SetWaypoint(wp.Round, wp.Position, wp.Mice)
			log.Printf("waypoint %v set by %s", wp.Position, wp.By)
		}
	}
}

// routes serves the live stream, the presets, the recordings and their
// dense numbers.
func routes(h *hub, p *presets, dir string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /ws", h.serveWS(p))
	mux.HandleFunc("GET /presets", listPresets(p))
	mux.HandleFunc("GET /recordings", listRecordings(dir))
	mux.Handle("GET /recordings/",
		http.StripPrefix("/recordings/", http.FileServer(http.Dir(dir))))
	mux.HandleFunc("GET /dense/{key}", serveDense(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		// The viewer reads recording headers with Range, which needs a
		// preflight.
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Headers", "range")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func listPresets(p *presets) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		names, err := p.names()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, names)
	}
}

func listRecordings(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		entries, err := os.ReadDir(dir)
		if err != nil && !os.IsNotExist(err) {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		names := []string{}
		for _, e := range entries {
			// Team logs sit beside the recordings but are not rounds.
			n := e.Name()
			if strings.HasSuffix(n, ".jsonl") &&
				!strings.HasSuffix(n, ".logs.jsonl") {
				names = append(names, e.Name())
			}
		}
		writeJSON(w, names)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
