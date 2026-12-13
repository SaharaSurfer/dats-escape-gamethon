package main

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func TestInterval(t *testing.T) {
	mean, half := interval([]float64{1, 2, 3, 4})
	// s = √(5/3), t(0.975, 3) = 3.182.
	if mean != 2.5 || math.Abs(half-3.182*math.Sqrt(5.0/3)/2) > 1e-9 {
		t.Fatal(mean, half)
	}
	if _, half = interval([]float64{1}); !math.IsNaN(half) {
		t.Fatal("one map has an interval", half)
	}
	// The expansion takes over from the table within 0.001: t(0.975, 31)
	// is 2.0395.
	if math.Abs(tQuantile(31)-2.0395) > 0.001 {
		t.Fatal(tQuantile(31))
	}
}

// A build against itself differs by exactly 0 on every map, with rounds
// in parallel.
func TestSelfPairIsZero(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "mazegen")
	if err := compile("../..", bin); err != nil {
		t.Fatal(err)
	}
	b := build{"self", "../..", bin, "frontier"}
	args := []string{"-size", "97", "-turns", "40"}
	n, err := playPairs([2]build{b, b}, args, []int64{1, 2, 3}, 4)
	if err != nil {
		t.Fatal(err)
	}
	for m := range n[0] {
		if n[0][m]["Dense.newCells"] == 0 {
			t.Fatal("no cells seen on map", m)
		}
		for k, v := range n[0][m] {
			if n[1][m][k] != v {
				t.Fatalf("map %d: %s is %v and %v", m, k, v, n[1][m][k])
			}
		}
	}
	var out strings.Builder
	if err = compare(&out, n[0], n[1]); err != nil {
		t.Fatal(err)
	}
	t.Log("\n" + out.String())
	if !strings.Contains(out.String(), "Score") {
		t.Fatal(out.String())
	}
}
