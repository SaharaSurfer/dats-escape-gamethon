package model

import "testing"

func TestRoundMemory(t *testing.T) {
	w := NewWorld()
	for i, raw := range []string{
		`{"roundId":"a","turnNo":1,"walls":[[2,3]],
		 "mice":[{"id":"a","position":[1,1]}]}`,
		`{"roundId":"a","turnNo":2,"cells":[[5,6]],
		 "mice":[{"id":"a","position":[5,6]}]}`,
		`{"roundId":"b","turnNo":1}`,
	} {
		before := *w
		if err := w.Update([]byte(raw)); err != nil {
			t.Fatal(err)
		}
		if i == 1 && (w.Terrain[Cell{2, 3}] != Wall ||
			before.Terrain[Cell{5, 6}] != Unknown || w.FirstSeen["a"] != (Cell{1, 1})) {
			t.Fatal("lost memory or snapshot")
		}
		if i == 2 && (len(w.Terrain) != 0 || len(w.FirstSeen) != 0) {
			t.Fatal("terrain leaked across rounds")
		}
	}
}
