package main

import (
	"encoding/json"
	"fmt"
	"image"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
)

const unknown = 255

// Use each round's own known cells as a mask for both maps.
func compareRecordings(m maze, paths []string) error {
	rounds := map[string][]byte{}
	var order []string
	for _, path := range paths {
		h, turns, err := contracts.ReadRecording(path)
		if err != nil {
			return err
		}
		if h.Round == "" || len(turns) == 0 {
			return fmt.Errorf("%s: expected a round recording with turns", path)
		}
		board := rounds[h.Round]
		if board == nil {
			board = make([]byte, len(m.Pix))
			for i := range board {
				board[i] = unknown
			}
			rounds[h.Round] = board
			order = append(order, h.Round)
		}
		for _, t := range turns {
			var s game.State
			if err := json.Unmarshal(t.State, &s); err != nil {
				return err
			}
			if len(s.Size) != 2 || s.Size[0] != m.Stride || s.Size[1] != m.Stride {
				return fmt.Errorf("%s: size %v differs from -size %d",
					path, s.Size, m.Stride)
			}
			for _, mouse := range s.Mice {
				s.Cells = append(s.Cells, mouse.Position)
			}
			for layer, points := range [...][][]int{s.Walls, s.Cells} {
				for _, p := range points {
					if len(p) != 2 || !image.Pt(p[0], p[1]).In(m.Rect) {
						return fmt.Errorf("%s: invalid coordinate %v", path, p)
					}
					i := p[1]*m.Stride + p[0]
					if board[i] != unknown && board[i] != byte(layer) {
						return fmt.Errorf("%s: terrain changed at %v", path, p)
					}
					board[i] = byte(layer)
				}
			}
		}
	}
	fmt.Println("full simulation", pocketStats(m.Pix, m.Stride))
	for _, round := range order {
		board := rounds[round]
		sim := slices.Clone(board)
		for i, v := range board {
			if v != unknown {
				sim[i] = m.Pix[i]
			}
		}
		fmt.Println(round, "recording", geometry(board, m.Stride),
			pocketStats(board, m.Stride))
		fmt.Println(round, "simulated", geometry(sim, m.Stride),
			pocketStats(sim, m.Stride))
	}
	return nil
}

type coverage struct{ open, known int }

// Count a window only when every cell was visible in the recording.
func (v *coverage) sample(board []byte, i, stride, width, height int) {
	open := true
	for dy := range height {
		for dx := range width {
			switch board[i+dy*stride+dx] {
			case unknown:
				return
			case wall:
				open = false
			}
		}
	}
	v.known++
	if open {
		v.open++
	}
}

func (v coverage) String() string {
	return fmt.Sprintf("%d/%d", v.open, v.known)
}

func geometry(board []byte, size int) string {
	c := size / 2
	var rooms, gates, straight coverage
	var runs []int
	inner := float64(c-14) / 2
	for i, v := range board {
		x, y := i%size, i/size
		r2 := (x-c)*(x-c) + (y-c)*(y-c)
		if v == unknown || r2 < 40*40 || r2 > (c-31)*(c-31) ||
			(float64(r2) >= (inner-8)*(inner-8) &&
				float64(r2) <= (inner+8)*(inner+8)) {
			continue
		}
		switch {
		case x%4 == 3 && y%4 == 3:
			rooms.sample(board, i, size, 6, 6)
			straight.sample(board, i, size, 18, 1)
			straight.sample(board, i, size, 1, 18)
		case x%4 == 1 && y%4 == 3, x%4 == 3 && y%4 == 1:
			gates.sample(board, i, size, 2, 2)
		}
		if v != wall {
			continue
		}
		for _, step := range []int{1, size} {
			n := 0
			j := i + step
			for j < len(board) && (step != 1 || j%size != 0) &&
				board[j] != wall && board[j] != unknown {
				n++
				j += step
			}
			if n > 0 && j < len(board) && board[j] == wall &&
				(step != 1 || j%size != 0) {
				runs = append(runs, n)
			}
		}
	}
	var p90, p99 int
	if len(runs) > 0 {
		slices.Sort(runs)
		p90 = runs[(len(runs)-1)*90/100]
		p99 = runs[(len(runs)-1)*99/100]
	}
	return fmt.Sprintf("rooms=%s gates=%s straight18=%s runs=%d p90=%d p99=%d",
		rooms, gates, straight, len(runs), p90, p99)
}
