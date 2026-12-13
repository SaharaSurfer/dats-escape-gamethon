package belief

import (
	"bytes"
	"os"
	"testing"
)

// A corridor of floor along y=8 with walls above and below.
func corridor() (floors, walls [][]int) {
	for x := 4; x < 12; x++ {
		floors = append(floors, []int{x, 8})
		walls = append(walls, []int{x, 7}, []int{x, 9})
	}
	return
}

func TestDeltaSendsChangesOnly(t *testing.T) {
	b := New(31, Embedded())
	if d := b.Delta(); !d.Full || len(d.D) != 0 {
		t.Fatalf("first delta of an empty map: %+v", d)
	}
	b = New(31, Embedded())
	fl, wl := corridor()
	b.Observe(fl, wl)
	first := b.Delta()
	if !first.Full || first.Q != Levels || len(first.D) == 0 ||
		len(first.D)%3 != 0 {
		t.Fatalf("first delta: %+v", first)
	}
	for i := 0; i < len(first.D); i += 3 {
		x, y, q := first.D[i], first.D[i+1], first.D[i+2]
		if y == 8 && x >= 4 && x < 12 || q < 0 || q > Levels {
			t.Fatalf("cell (%d,%d) level %d", x, y, q)
		}
		if max(4-x, x-11, 0) > 2 || max(7-y, y-9, 0) > 2 {
			t.Fatalf("cell (%d,%d) is not within 2 of a seen one", x, y)
		}
	}
	// Seeing the same cells again changes nothing.
	b.Observe(fl, wl)
	if d := b.Delta(); d.Full || len(d.D) != 0 {
		t.Fatalf("unchanged turn: %+v", d)
	}
	// Opening the corridor's end changes only cells near it.
	b.Observe([][]int{{12, 8}}, nil)
	d := b.Delta()
	for i := 0; i < len(d.D); i += 3 {
		if x, y := d.D[i], d.D[i+1]; max(10-x, x-14, 0) > 0 || max(6-y, y-10, 0) > 0 {
			t.Fatalf("cell (%d,%d) changed far from the new one", x, y)
		}
	}
	if b.P(12, 8) != 1 || b.P(4, 7) != 0 {
		t.Fatal("seen cells must be certain")
	}
	if p := b.P(25, 25); p <= 0 || p >= 1 {
		t.Fatalf("far cell p = %v", p)
	}
}

func TestDeltaOfNoBelief(t *testing.T) {
	var b *Belief
	if b.Delta() != nil {
		t.Fatal("a nil belief sends nothing")
	}
}

func TestEncodeRoundTrip(t *testing.T) {
	e := Embedded()
	var buf bytes.Buffer
	if err := e.Encode(&buf); err != nil {
		t.Fatal(err)
	}
	d, err := Decode(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.K5) != len(e.K5) || len(d.Votes) != len(e.Votes) || d.p0 != e.p0 {
		t.Fatal("tables changed in a round trip")
	}
	for k, c := range e.K5 {
		if d.K5[k] != c {
			t.Fatalf("key %x: %v, want %v", k, d.K5[k], c)
		}
	}
}

// BELIEF_RECORDINGS=recordings reruns the held-out evaluation.
func TestHeldOut(t *testing.T) {
	dir := os.Getenv("BELIEF_RECORDINGS")
	if dir == "" {
		t.Skip("BELIEF_RECORDINGS is unset")
	}
	rounds, err := ReadRounds(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := Evaluate(rounds)
	if acc := r.Frontier.OK / r.Frontier.N; acc < 0.87 {
		t.Errorf("frontier accuracy %.3f, want at least 0.87", acc)
	}
	if m := r.Cost[len(r.Cost)/2]; m.Microseconds() >= 1000 {
		t.Errorf("median update %v, want under 1 ms", m)
	}
}
