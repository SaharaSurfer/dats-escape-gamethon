// Bot is one live bot. Run one per game server:
//
//	bot -server test -base https://games-test.datsteam.dev -addr :8081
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
)

func main() {
	server := flag.String("server", "test", `"test" or "final"`)
	base := flag.String("base", "", "game server URL")
	addr := flag.String("addr", ":8081", "address for viewers")
	flag.Parse()

	token, err := os.ReadFile(".game-token")
	if err != nil {
		log.Fatal(err)
	}
	p, err := newPresets("bot/presets.json")
	if err != nil {
		log.Fatal(err)
	}
	h := newHub()
	go func() {
		log.Fatal(http.ListenAndServe(*addr, routes(h, p, "recordings")))
	}()

	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	b := &bot{
		server:   *server,
		revision: revision(),
		client:   newClient(*base, strings.TrimSpace(string(token))),
		rec:      &recorder{dir: "recordings"},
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
