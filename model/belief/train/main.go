// Train retrains the predicted map's tables from a recordings directory
// and writes them where the bot embeds them:
//
//	go run ./model/belief/train recordings
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/saharasurfer/dats-escape-gamethon/model/belief"
)

func main() {
	out := flag.String("o", "model/belief/tables.gz", "tables file")
	flag.Parse()
	rounds, err := belief.ReadRounds(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	t := belief.Train(rounds)
	var b bytes.Buffer
	if err := t.Encode(&b); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, b.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d rounds, keys %d/%d/%d, %d bytes\n", len(rounds),
		len(t.Lat), len(t.K3), len(t.K5), b.Len())
}
