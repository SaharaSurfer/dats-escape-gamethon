// extract: build the per-round trap dataset (gob cache) used by the other
// tools, and print an inventory.
//
// go run ./cmd/extract <recordings dir> <cache.gob>
package main

import (
	"fmt"
	"os"

	"ra/rec"
	"ra/td"
)

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	rs := td.Extract(rounds)
	if err := td.Save(os.Args[2], rs); err != nil {
		panic(err)
	}
	fmt.Println("round\tsize\tentries\tentries_elig\thatch_entries\ttp_entries\thatches\ttps\tlanes\tlanes_exact\twalked\thatch_not_walked\ttp_not_walked")
	var E, EE, HE, TE, H, T, L, LX int
	for _, r := range rs {
		ee, he, te := 0, 0, 0
		for _, e := range r.Entries {
			if r.Eligible(e.Cell) {
				ee++
			}
			if e.Hatch {
				he++
			}
			if e.TP {
				te++
			}
		}
		lx := 0
		for _, l := range r.Lanes {
			if l.Exact {
				lx++
			}
		}
		fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", r.ID, r.Size, len(r.Entries), ee, he, te,
			len(r.Hatches), len(r.TPs), len(r.Lanes), lx, len(r.Walked), r.HatchNotEntered, r.TPNotEntered)
		E += len(r.Entries)
		EE += ee
		HE += he
		TE += te
		H += len(r.Hatches)
		T += len(r.TPs)
		L += len(r.Lanes)
		LX += lx
	}
	fmt.Printf("TOTAL %d rounds\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", len(rs), E, EE, HE, TE, H, T, L, LX)
}
