package main

import (
	"bytes"
	"testing"
)

func TestSpawnRoutes(t *testing.T) {
	for _, fitted := range []bool{true, false} {
		for _, size := range []int{97, 823, 911} {
			m := generate(size, 1, fitted)
			if !bytes.Equal(m.Pix, generate(size, 1, fitted).Pix) {
				t.Fatal("same seed produced different terrain", size)
			}
			if bytes.Equal(m.Pix, generate(size, 2, fitted).Pix) {
				t.Fatal("two seeds produced identical terrain", size)
			}
			dist := m.distances()
			for _, p := range m.starts {
				if m.ColorIndexAt(p.X, p.Y) != spawn || dist[p.Y*m.Stride+p.X] <= 0 {
					t.Fatal("invalid spawn or no path to exit", size, p)
				}
			}
		}
	}
}

func TestSurveyRequiresCompleteWindow(t *testing.T) {
	board := []byte{floor, floor, floor, unknown, wall, floor}
	var c coverage
	c.sample(board, 0, 3, 3, 1)
	c.sample(board, 0, 3, 2, 2)
	c.sample(board, 1, 3, 2, 2)
	if c.open != 1 || c.known != 2 {
		t.Fatal(c)
	}
}

func TestLargeBranchHasOnlyOneEntrance(t *testing.T) {
	m := generate(823, 1, false)
	before := m.distances()
	for i, tile := range m.Pix {
		if tile != wall && before[i] < 0 {
			t.Fatalf("floor unreachable before closing entrance at index %d", i)
		}
	}
	// Close the two lanes of a measured branch in the final, ringed map.
	m.SetColorIndex(623, 538, wall)
	m.SetColorIndex(624, 538, wall)
	after := m.distances()
	lost := 0
	for i, tile := range m.Pix {
		if tile != wall && after[i] < 0 {
			lost++
		}
	}
	if lost != 415 {
		t.Fatalf("closing the entrance isolated %d floor cells, want 415", lost)
	}
}

func TestUnknownGapPreventsPocketProof(t *testing.T) {
	const w = 64
	board := bytes.Repeat([]byte{floor}, w*w)
	for y := 10; y <= 22; y++ {
		for x := 10; x <= 20; x++ {
			if x == 10 || x == 20 || y == 10 || y == 22 {
				board[y*w+x] = wall
			}
		}
	}
	board[10*w+14], board[10*w+15] = floor, floor
	p := pockets(board, w)
	if len(p) != 1 || p[0].width != 2 || len(p[0].floor) != 99 {
		t.Fatal("expected a 99-cell room behind a two-cell entrance")
	}
	board[22*w+14] = unknown
	if len(pockets(board, w)) != 0 {
		t.Fatal("a route through unseen terrain cannot be ruled out")
	}
}

func TestInteriorRoomsAndPassages(t *testing.T) {
	for _, fitted := range []bool{true, false} {
		m := generate(823, 1, fitted)
		var chambers coverage
		for y := 480; y <= 544; y += 4 {
			for x := 480; x <= 544; x += 4 {
				i := (y-1)*m.Stride + x - 1
				chambers.sample(m.Pix, i, m.Stride, 6, 6)
				// Partial gates have a solid end across both passage lanes.
				for j := 1; j <= 2; j++ {
					if m.tile(cell{x + j, y}) != m.tile(cell{x + j, y - 1}) ||
						m.tile(cell{x, y + j}) != m.tile(cell{x - 1, y + j}) {
						t.Fatal("one-wide passage", x, y)
					}
				}
				// The fitted generator has no partial gates.
				if fitted && (m.tile(cell{x + 1, y}) != m.tile(cell{x + 2, y}) ||
					m.tile(cell{x, y + 1}) != m.tile(cell{x, y + 2})) {
					t.Fatal("partly open passage", x, y)
				}
			}
		}
		// Fitted pillar cells are independent, so a 6×6 chamber (four floor
		// corners) is rare there.
		if !fitted && (chambers.open == 0 || chambers.open == chambers.known) {
			t.Fatal("expected a mixture of chambers and divided rooms", chambers)
		}
	}
}
