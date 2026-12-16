// Eval measures the predicted map held out by map (belief.Evaluate) and
// prints the scores, the online update cost and the viewer's payload:
//
//	go run ./model/belief/eval recordings
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/model/belief"
)

func main() {
	flag.Parse()
	rounds, err := belief.ReadRounds(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	r := belief.Evaluate(rounds)
	fmt.Printf("%d rounds, %d maps, %d folds by map\n\n",
		len(rounds), r.Maps, belief.Folds)
	fmt.Println("| held-out cells | n | accuracy | log-loss | calibration |\n" +
		"|---|---|---|---|---|")
	for _, s := range []struct {
		name string
		s    belief.Score
	}{{"near", r.Near}, {"deep", r.Deep}, {"frontier", r.Frontier},
		{"interior frontier", r.Interior}, {"ring frontier", r.Ring},
		{"inside ring 2 frontier", r.Inside}} {
		fmt.Printf("| %s | %.0f | %.3f | %.3f | %+.2f |\n", s.name, s.s.N,
			s.s.OK/s.s.N, s.s.LogLoss/s.s.N, s.s.Calibration())
	}
	at := func(v []int) string {
		return fmt.Sprintf("median %d p95 %d max %d",
			v[len(v)/2], v[len(v)*95/100], v[len(v)-1])
	}
	c := r.Cost
	fmt.Printf("\nupdate over %d turns: median %v p95 %v max %v\n", len(c),
		c[len(c)/2].Round(time.Microsecond), c[len(c)*95/100].Round(time.Microsecond),
		c[len(c)-1].Round(time.Microsecond))
	fmt.Printf("cells sent per turn: %s\n", at(r.Sent))
	fmt.Printf("payload bytes per turn: %s\n", at(r.Bytes))
	fmt.Printf("first (full) payload bytes: %s\n", at(r.Full))
}
