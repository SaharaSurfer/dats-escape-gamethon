package belief

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// terrain is a random map of size 201: each cell floor or wall.
func terrain(seed uint64) []uint8 {
	rng := rand.New(rand.NewPCG(seed, 0))
	lab := make([]uint8, 201*201)
	for i := range lab {
		lab[i] = floor + uint8(rng.IntN(2))
	}
	return lab
}

// sight is a round that saw the cells of lab with x in [155,170) and y in
// [y0,y1), all of them in the interior of a map of size 201, or only the
// cells keep allows.
func sight(id string, lab []uint8, y0, y1 int, keep func(i int) bool) *Round {
	r := &Round{ID: id, Size: 201, MaxTurn: 100}
	for y := y0; y < y1; y++ {
		for x := 155; x < 170; x++ {
			if i := y*201 + x; keep == nil || keep(i) {
				r.Seen = append(r.Seen, Sight{I: int32(i), Lab: lab[i]})
			}
		}
	}
	return r
}

func TestMapsGroupsRoundsByTerrain(t *testing.T) {
	a, b, c := terrain(1), terrain(2), terrain(3)
	tell := newGeom(201).telling()
	rounds := []*Round{
		// A reused map, as the test server played 18648–18768.
		sight("18648-aa", a, 90, 110, nil),
		sight("18700-bb", a, 95, 105, nil),
		// A fresh map on the same cells.
		sight("18808-cc", b, 90, 110, nil),
		// Another fresh map that agrees with a only on the cells every map
		// shares.
		sight("18809-dd", a, 90, 110, func(i int) bool { return !tell[i] }),
		// Two rounds of one map that share no cell, linked by a third.
		sight("18769-ee", c, 90, 100, nil),
		sight("18771-ff", c, 100, 110, nil),
		sight("18775-gg", c, 90, 110, nil),
		// The bot rejoined round 18808 after a restart and saw little.
		sight("18808-hh", b, 90, 92, nil),
	}
	got := map[string][]string{}
	for _, m := range Maps(rounds) {
		for _, r := range m.Rounds {
			got[m.Key] = append(got[m.Key], r.ID)
		}
		slices.Sort(got[m.Key])
	}
	want := map[string][]string{
		"18648-aa": {"18648-aa", "18700-bb"},
		"18808-cc": {"18808-cc", "18808-hh"},
		"18809-dd": {"18809-dd"},
		"18769-ee": {"18769-ee", "18771-ff", "18775-gg"},
	}
	if len(got) != len(want) {
		t.Fatalf("maps %v, want %v", got, want)
	}
	for k, w := range want {
		if !slices.Equal(got[k], w) {
			t.Errorf("map %s: %v, want %v", k, got[k], w)
		}
	}
}
