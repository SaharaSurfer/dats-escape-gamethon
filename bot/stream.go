package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/coder/websocket"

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
			// A turn is ~250 KB of JSON that repeats between turns; remote
			// viewers need it compressed. Clients that do not offer
			// permessage-deflate get plain frames.
			CompressionMode: websocket.CompressionContextTakeover,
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
	}
}

// routes serves the live stream, the presets and the recordings.
func routes(h *hub, p *presets, dir string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /ws", h.serveWS(p))
	mux.HandleFunc("GET /presets", listPresets(p))
	mux.HandleFunc("GET /recordings", listRecordings(dir))
	mux.Handle("GET /recordings/",
		http.StripPrefix("/recordings/", gzipFiles(http.Dir(dir))))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		mux.ServeHTTP(w, r)
	})
}

// gzipFiles serves files gzipped to clients that accept it: recordings are
// tens of MB of JSON that shrink about 3x, and remote viewers fetch them
// over a slow link. Other clients get the plain file server, ranges included.
func gzipFiles(dir http.Dir) http.Handler {
	plain := http.FileServer(dir)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			plain.ServeHTTP(w, r)
			return
		}
		f, err := dir.Open(r.URL.Path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer func() { _ = f.Close() }()
		if st, err := f.Stat(); err != nil || st.IsDir() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Vary", "Accept-Encoding")
		z, _ := gzip.NewWriterLevel(w, gzip.BestSpeed)
		if _, err := io.Copy(z, f); err != nil {
			return
		}
		_ = z.Close()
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
			if strings.HasSuffix(e.Name(), ".jsonl") {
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
