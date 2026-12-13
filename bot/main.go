// Bot is one live bot. Run one per game server:
//
//	bot -server test -base https://games-test.datsteam.dev -addr :8081
//
// With -play=false it joins no round and needs no token: it only serves
// the recordings, the presets and an empty live stream to viewers.
//
//	bot -play=false -addr :8083
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/saharasurfer/dats-escape-gamethon/model/belief"
)

func main() {
	server := flag.String("server", "test", `"test" or "final"`)
	base := flag.String("base", "", "game server URL")
	addr := flag.String("addr", ":8081", "address for viewers")
	play := flag.Bool("play", true, "play rounds on the game server")
	dir := flag.String("recordings", "recordings", "recordings directory")
	flag.Parse()

	p, err := newPresets("bot/presets.json")
	if err != nil {
		log.Fatal(err)
	}
	h := newHub()
	serve := func() { log.Fatal(http.ListenAndServe(*addr, routes(h, p, *dir))) }
	if !*play {
		log.Printf("serving recordings from %s on %s, not playing", *dir, *addr)
		serve()
	}

	token, err := os.ReadFile(".game-token")
	if err != nil {
		log.Fatal(err)
	}
	go serve()
	belief.Embedded() // decode the predicted map's tables before the first turn

	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	b := &bot{
		server:   *server,
		revision: revision(),
		client:   newClient(*base, strings.TrimSpace(string(token))),
		rec:      &recorder{dir: *dir},
		hub:      h,
		presets:  p,
	}
	log.Printf("%s bot %s playing %s, viewers on %s",
		b.server, b.revision, *base, *addr)
	b.run(ctx)
}

// revision is the commit this binary was built from.
func revision() string {
	info, _ := debug.ReadBuildInfo()
	rev, dirty := "unknown", ""
	for _, s := range info.Settings {
		switch {
		case s.Key == "vcs.revision":
			rev = s.Value[:min(12, len(s.Value))]
		case s.Key == "vcs.modified" && s.Value == "true":
			dirty = "+dirty"
		}
	}
	return rev + dirty
}
