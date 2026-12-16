package main

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
)

// innerStats measures the inside of ring 2 as /tmp/amc-spine measures the
// server's maps: the floor within radius 196 split into components without
// crossing it, the exit's (the basin) and the others, with their openings,
// clusters of floor at radius 195–196.
type innerStats struct {
	mouths                 int   // open mouths of the exit's frame
	basinRooms, basinJunct int   // rooms all floor, junctions among them
	mainLines, backOuts    []int // cells ring to exit, worst back-out
	lats                   []int // across the mouth's axis at the ring
	pockets, islands       int   // components with and without openings
	openings, overTwo      int   // pockets' openings; pockets with > 2
	pocketRooms, pocketJct int
	sizes                  []int // pockets' floor cells
}

func measureInner(m maze) innerStats {
	w := m.Stride
	c := w / 2
	radius := func(i int) float64 {
		return math.Hypot(float64(i%w-c), float64(i/w-c))
	}
	in := func(i int) bool { return m.Pix[i] != wall && radius(i) < 196 }
	comp := make([]int, len(m.Pix)) // 1 the basin, 0 none
	dist, prev := make([]int, len(m.Pix)), make([]int, len(m.Pix))
	var cells [][]int
	flood := func(start, id int) {
		comp[start] = id
		queue := []int{start}
		for k := 0; k < len(queue); k++ {
			p := queue[k]
			for _, q := range [...]int{p - 1, p + 1, p - w, p + w} {
				if in(q) && comp[q] == 0 {
					comp[q], dist[q], prev[q] = id, dist[p]+1, p
					queue = append(queue, q)
				}
			}
		}
		cells = append(cells, queue)
	}
	for i, v := range m.Pix {
		if v == exit && comp[i] == 0 {
			flood(i, 1)
		}
	}
	for i := range m.Pix {
		if in(i) && comp[i] == 0 {
			flood(i, len(cells)+1)
		}
	}
	var s innerStats
	for _, d := range mouths {
		x := c + frameRing*d.X + planner.ArmLanes[0]*abs(d.Y)
		y := c + frameRing*d.Y + planner.ArmLanes[0]*abs(d.X)
		if m.Pix[y*w+x] != wall {
			s.mouths++
		}
	}
	// Openings: 8-connected clusters at radius 195–196.
	seen := map[int]bool{}
	open := make([]int, len(cells)+1)
	for i := range m.Pix {
		if r := radius(i); !in(i) || r < 195 || seen[i] {
			continue
		}
		cluster := []int{i}
		seen[i] = true
		for k := 0; k < len(cluster); k++ {
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					q := cluster[k] + dy*w + dx
					if in(q) && radius(q) >= 195 && !seen[q] {
						seen[q] = true
						cluster = append(cluster, q)
					}
				}
			}
		}
		open[comp[i]]++
		if comp[i] != 1 {
			continue
		}
		// A spine's main line: the way from its opening to the exit.
		end := cluster[0]
		for _, q := range cluster {
			if dist[q] < dist[end] {
				end = q
			}
		}
		s.mainLines = append(s.mainLines, dist[end]+2)
		var way []int
		for q := end; dist[q] > 0; q = prev[q] {
			way = append(way, q)
		}
		top, back, axis := 0.0, 0.0, 0
		for k := len(way) - 1; k >= 0; k-- {
			r := radius(way[k])
			top, back = max(top, r), max(back, top-r)
			if r <= 30 {
				axis = way[k]
			}
		}
		s.backOuts = append(s.backOuts, int(math.Ceil(back)))
		x, y := end%w-c, end/w-c
		if abs(axis%w-c) >= abs(axis/w-c) {
			s.lats = append(s.lats, y)
		} else {
			s.lats = append(s.lats, x)
		}
	}
	for id := 2; id <= len(cells); id++ {
		switch {
		case open[id] == 0:
			if len(cells[id-1]) >= 40 {
				s.islands++
			}
		case open[id] > 2:
			s.overTwo++
			fallthrough
		default:
			s.pockets++
			s.openings += open[id]
			s.sizes = append(s.sizes, len(cells[id-1]))
		}
	}
	// Rooms with all four cells in a component, 12 to 194 from the centre.
	for y := 4; y < w; y += 4 {
		for x := 4; x < w; x += 4 {
			i := (y-1)*w + x - 1
			r := math.Hypot(float64(x-c)-0.5, float64(y-c)-0.5)
			id := comp[i]
			if r < 12 || r >= 194 || id == 0 || comp[i+1] != id ||
				comp[i+w] != id || comp[i+w+1] != id {
				continue
			}
			n := 0
			for _, d := range axes {
				if m.open(cell{x + min(d[0], 0), y + min(d[1], 0)}, d) {
					n++
				}
			}
			if id == 1 {
				s.basinRooms++
				s.basinJunct += n / 3
			} else if open[id] > 0 {
				s.pocketRooms++
				s.pocketJct += n / 3
			}
		}
	}
	return s
}

// The inside of ring 2 on seeds 1–10 at 823 against the server's maps.
func TestInsideRing2(t *testing.T) {
	farMaps := 0
	for seed := int64(1); seed <= 10; seed++ {
		s := measureInner(generate(823, seed, true))
		perMouth := float64(s.basinRooms) / float64(s.mouths)
		junctions := float64(s.basinJunct) / float64(s.basinRooms)
		pocketJct := float64(s.pocketJct) / float64(s.pocketRooms)
		t.Logf("seed %d: mouths %d basin rooms %d (%.0f a mouth) junctions"+
			" %.1f%%; main lines %v back-outs %v lats %v; pockets %d"+
			" openings %d islands %d pocket junctions %.1f%%; sizes %v",
			seed, s.mouths, s.basinRooms, perMouth, 100*junctions,
			s.mainLines, s.backOuts, s.lats, s.pockets, s.openings, s.islands,
			100*pocketJct, s.sizes)
		if perMouth < 85 || perMouth > 120 || junctions < 0.1 ||
			junctions > 0.2 {
			t.Errorf("seed %d: spines %.0f rooms a mouth, %.1f%% junctions",
				seed, perMouth, 100*junctions)
		}
		if len(s.mainLines) != s.mouths {
			t.Errorf("seed %d: %d openings of the basin for %d mouths", seed,
				len(s.mainLines), s.mouths)
		}
		for k, n := range s.mainLines {
			if n < 260 || n > 340 || s.backOuts[k] > 5 {
				t.Errorf("seed %d: main line %d cells, backs out %d", seed, n,
					s.backOuts[k])
			}
		}
		for _, l := range s.lats {
			if abs(l) > 40 {
				farMaps++
				break
			}
		}
		if s.overTwo > 0 || s.openings < 50 || s.openings > 100 ||
			pocketJct < 0.35 || pocketJct > 0.5 {
			t.Errorf("seed %d: %d pockets with more than 2 openings, %d"+
				" openings, %.1f%% junctions", seed, s.overTwo, s.openings,
				100*pocketJct)
		}
	}
	if farMaps > 2 {
		t.Errorf("%d maps of 10 have a spine opening more than 40 off", farMaps)
	}
}

// With MAZE_GRID_DIR set, writes the maps of seeds 1 and 2 at 823 there in
// /tmp/amc-spine's format: row-major bytes, 1 floor, 2 wall.
func TestWriteGrids(t *testing.T) {
	dir := os.Getenv("MAZE_GRID_DIR")
	if dir == "" {
		t.Skip("MAZE_GRID_DIR not set")
	}
	for seed := int64(1); seed <= 2; seed++ {
		m := generate(823, seed, true)
		grid := make([]byte, len(m.Pix))
		for i, v := range m.Pix {
			grid[i] = 1
			if v == wall {
				grid[i] = 2
			}
		}
		name := filepath.Join(dir, "seed"+strconv.FormatInt(seed, 10)+".grid")
		if err := os.WriteFile(name, grid, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
