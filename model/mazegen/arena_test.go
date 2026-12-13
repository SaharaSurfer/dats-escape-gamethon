package main

import (
	"bytes"
	"image"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBothRingsAreWalkableCircuits(t *testing.T) {
	m := generate(823, 1)
	for _, r := range []int{393, 198} {
		c := m.Stride / 2
		// Check a connected walk through each quadrant in the ring corridor.
		start := cell{c + r, c}
		queue := []cell{start}
		seen := map[cell]bool{start: true}
		for i := 0; i < len(queue); i++ {
			for _, d := range axes {
				q := add(queue[i], d)
				dx, dy := q[0]-c, q[1]-c
				dist := dx*dx + dy*dy
				if dist < (r-2)*(r-2) || dist > (r+2)*(r+2) ||
					m.tile(q) == wall || seen[q] {
					continue
				}
				queue = append(queue, q)
				seen[q] = true
			}
		}
		for _, q := range []cell{{c - r, c}, {c, c + r}, {c, c - r}} {
			if !seen[q] {
				t.Fatalf("ring %d is disconnected at %v", r, q)
			}
		}
	}
}

func TestTrapPlacement(t *testing.T) {
	m := generate(161, 9)
	a := populate(m, 9, true)
	b := populate(m, 9, false)
	if len(a.sites) == 0 || len(a.balls) == 0 || len(b.sites)+len(b.balls) != 0 {
		t.Fatal("missing hazard treatment or control")
	}
	if !bytes.Equal(a.picture().Pix, populate(m, 9, true).picture().Pix) {
		t.Fatal("same seed produced different trap positions")
	}
	safe := m.spawnProtection()
	for p := range a.sites {
		if safe[p] || m.tile(p) == wall || m.tile(p) == exit {
			t.Fatal("invalid stationary site", p)
		}
		for dx := -2; dx <= 2; dx++ {
			for dy := -2; dy <= 2; dy++ {
				d := abs(dx) + abs(dy)
				if _, ok := a.sites[add(p, cell{dx, dy})]; ok && d > 0 && d < 3 {
					t.Fatal("stationary traps too close", p, dx, dy)
				}
			}
		}
	}
	for _, b := range a.balls {
		if safe[b.pos] || !m.longLane(b.pos, b.dir) {
			t.Fatal("invalid ball site", b)
		}
	}
}

// Compile the scalar rendering of the actual CUDA rules, including turn phases.
func TestRoundRules(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "check")
	cmd := exec.Command("c++", "-std=c++17", "-I", "native",
		"native/round_test.cpp", "-o", bin)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	if output, err := exec.Command(bin).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
}

func TestSafeDistanceExcludesEntireLane(t *testing.T) {
	m := maze{Paletted: image.NewPaletted(image.Rect(0, 0, 20, 7), palette),
		starts: []image.Point{image.Pt(2, 3)}}
	for x := 2; x <= 17; x++ {
		m.SetColorIndex(x, 3, floor)
	}
	m.SetColorIndex(2, 3, spawn)
	m.SetColorIndex(17, 3, exit)
	a := arena{maze: m}
	if got := a.safeDistance(); got != 15 {
		t.Fatal(got)
	}
	a.balls = []ball{{cell{10, 3}, cell{1, 0}}}
	if got := a.safeDistance(); got != -1 {
		t.Fatal(got)
	}
	if m.tile(cell{10, 3}) != floor {
		t.Fatal("oracle changed the playable board")
	}
}
