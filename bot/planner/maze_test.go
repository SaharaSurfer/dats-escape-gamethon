package planner

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// A maze like the organisers': rooms of 2x2 cells on a lattice of period
// 4, a passage 2 cells wide between neighbours, open or walled over its
// whole 2x2 block. Every room is reachable; loops opens that share of
// the passages a spanning tree leaves shut.
type maze struct {
	size int
	wall map[cell]bool
	// spawn, when set, is where the squad starts; depth then collects,
	// per turn, how near the centre the nearest mouse has been.
	spawn []cell
	depth []int
	// watch, when set, sees the squad after each turn's moves.
	watch func(turn int, mice []game.DtoMouse)
}

const mazeSight = 25 // cells; recordings show terrain revealed this far

func newMaze(rooms int, loops float64, seed int64) maze {
	rng := rand.New(rand.NewSource(seed))
	m := maze{size: 4*rooms + 3, wall: map[cell]bool{}}
	for x := 0; x < m.size; x++ {
		for y := 0; y < m.size; y++ {
			if !roomLine(x) || !roomLine(y) || x < 3 || y < 3 {
				m.wall[cell{x, y}] = true
			}
		}
	}
	type edge struct{ a, b cell }
	var edges []edge
	for i := 0; i < rooms; i++ {
		for j := 0; j < rooms; j++ {
			if i+1 < rooms {
				edges = append(edges, edge{cell{i, j}, cell{i + 1, j}})
			}
			if j+1 < rooms {
				edges = append(edges, edge{cell{i, j}, cell{i, j + 1}})
			}
		}
	}
	rng.Shuffle(len(edges), func(i, j int) {
		edges[i], edges[j] = edges[j], edges[i]
	})
	parent := map[cell]cell{}
	var find func(c cell) cell
	find = func(c cell) cell {
		if p, ok := parent[c]; ok && p != c {
			parent[c] = find(p)
			return parent[c]
		}
		return c
	}
	carve := func(e edge) {
		x, y := 4*e.a[0]+3, 4*e.a[1]+3
		if e.b[0] > e.a[0] {
			x += 2
		} else {
			y += 2
		}
		for dx := 0; dx < 2; dx++ {
			for dy := 0; dy < 2; dy++ {
				delete(m.wall, cell{x + dx, y + dy})
			}
		}
	}
	for _, e := range edges {
		if a, b := find(e.a), find(e.b); a != b {
			parent[a] = b
			carve(e)
		} else if rng.Float64() < loops {
			carve(e)
		}
	}
	c := (m.size - 1) / 2
	for x := c - 4; x <= c+4; x++ {
		for y := c - 4; y <= c+4; y++ {
			delete(m.wall, cell{x, y})
		}
	}
	return m
}

// sees reports whether a mouse at p sees c: in the forward half-plane,
// within mazeSight, no wall on the line between them.
func (m maze) sees(p, facing, c cell) bool {
	dx, dy := c[0]-p[0], c[1]-p[1]
	if dx*facing[0]+dy*facing[1] < 0 || max(abs(dx), abs(dy)) > mazeSight {
		return false
	}
	n := max(abs(dx), abs(dy))
	for k := 1; k < n; k++ {
		x := p[0] + (2*dx*k+n)/(2*n)
		y := p[1] + (2*dy*k+n)/(2*n)
		if dx < 0 {
			x = p[0] - (2*-dx*k+n)/(2*n)
		}
		if dy < 0 {
			y = p[1] - (2*-dy*k+n)/(2*n)
		}
		if m.wall[cell{x, y}] {
			return false
		}
	}
	return true
}

func (m maze) reveal(w *model.World) {
	for _, mo := range w.State.Mice {
		p, f := cell(mo.Position), dirs[mo.Facing]
		for dx := -mazeSight; dx <= mazeSight; dx++ {
			for dy := -mazeSight; dy <= mazeSight; dy++ {
				c := cell{p[0] + dx, p[1] + dy}
				if c[0] < 0 || c[1] < 0 || c[0] >= m.size || c[1] >= m.size ||
					w.Terrain[c] != model.Unknown || !m.sees(p, f, c) {
					continue
				}
				if m.wall[c] {
					w.Terrain[c] = model.Wall
				} else {
					w.Terrain[c] = model.Floor
				}
			}
		}
	}
}

// shortest is the true number of steps from `from` to the exit square.
func (m maze) shortest(from cell) int {
	dist := map[cell]int{from: 0}
	c := (m.size - 1) / 2
	for q := []cell{from}; len(q) > 0; q = q[1:] {
		if abs(q[0][0]-c) <= game.ExitRadius && abs(q[0][1]-c) <= game.ExitRadius {
			return dist[q[0]]
		}
		for _, n := range neighbours(q[0]) {
			if _, seen := dist[n]; !seen && !m.wall[n] && n[0] >= 0 && n[1] >= 0 {
				dist[n] = dist[q[0]] + 1
				q = append(q, n)
			}
		}
	}
	return -1
}

// run walks a squad of n mice from the east edge until all stand in the
// exit, and returns the turn the first got there and the turn the last
// did (or limit), the steps the squad took, and of those the steps onto
// cells no mouse had walked before (where a hidden hatch could lie). A
// mouse in the exit leaves the map, as on the server.
func (m *maze) run(p Preset, n, limit int, id string) (
	first, all, steps, unwalked int,
) {
	w := &model.World{Terrain: map[cell]model.Terrain{},
		Walked: map[cell]bool{}}
	w.State = game.State{RoundId: id, Size: []int{m.size, m.size}}
	start := m.start()
	for i := 0; i < n; i++ {
		at := cell{start[0] - i%2, start[1] + i/2%2}
		if m.spawn != nil {
			at = m.spawn[i]
		}
		w.State.Mice = append(w.State.Mice, game.DtoMouse{
			Id: fmt.Sprintf("m%d", i), Position: at[:], Facing: "left",
			Hp: maxHP, Speed: baseSpeed})
	}
	facing := map[cell]string{}
	for name, d := range dirs {
		facing[d] = name
	}
	first = limit
	nearest := 1 << 30
	for turns := 1; turns <= limit; turns++ {
		w.State.TurnNo = turns
		m.reveal(w)
		moves, _ := Plan(w, p, time.Second)
		// Mice pass through each other; of two that end on one cell the
		// later one stops a step short.
		w.State.Moves = nil
		walked := make([][]cell, len(w.State.Mice))
		reason := make([]string, len(w.State.Mice))
		for i, mo := range w.State.Mice {
			walked[i] = []cell{cell(mo.Position)}
			for _, cmd := range moves.Mice {
				if cmd.Id != mo.Id {
					continue
				}
				for _, s := range cmd.Path {
					if m.wall[cell{s[0], s[1]}] {
						reason[i] = "wall"
						break
					}
					walked[i] = append(walked[i], cell{s[0], s[1]})
				}
			}
		}
		for again := true; again; {
			again = false
			ends := map[cell]bool{}
			for i := range walked {
				for len(walked[i]) > 1 && ends[walked[i][len(walked[i])-1]] {
					walked[i] = walked[i][:len(walked[i])-1]
					reason[i], again = "collision", true
				}
				ends[walked[i][len(walked[i])-1]] = true
			}
		}
		var stay []game.DtoMouse
		for i := range w.State.Mice {
			mo, path := &w.State.Mice[i], walked[i]
			for k, c := range path[1:] {
				if !w.Walked[c] {
					unwalked++
				}
				w.Walked[c] = true
				mo.Facing = facing[cell{c[0] - path[k][0], c[1] - path[k][1]}]
			}
			end := path[len(path)-1]
			mo.Position = end[:]
			nearest = min(nearest, mapRadius(end, m.size))
			steps += len(path) - 1
			w.State.Moves = append(w.State.Moves, game.DtoMoveResult{
				MouseId: mo.Id, Action: "move", Steps: len(path) - 1,
				Reason: reason[i]})
			if exitGap(end) == 0 {
				first = min(first, turns)
			} else {
				stay = append(stay, *mo)
			}
		}
		if m.watch != nil {
			m.watch(turns, w.State.Mice)
		}
		w.State.Mice = stay
		if m.spawn != nil {
			m.depth = append(m.depth, nearest)
		}
		if len(stay) == 0 {
			return first, turns, steps, unwalked
		}
	}
	return first, limit, steps, unwalked
}

func (m maze) start() cell {
	return cell{m.size - 3, 4*(m.size/8) + 3}
}

// MAZE="rooms seeds squad loops" go test ./bot/planner -run TestMazeRuns -v
// prints, per preset of bot/presets.json or of the file in PRESETS, the
// turn the first mouse reached the exit in each maze, the turn the last
// did, the squad's steps, its steps onto cells no mouse had walked, and
// the maze's true shortest way. The mazes
// have no traps, loot or enemies: it compares ways of finding the exit.
func TestMazeRuns(t *testing.T) {
	args := strings.Fields(os.Getenv("MAZE"))
	if len(args) != 4 {
		t.Skip("set MAZE to run")
	}
	rooms, _ := strconv.Atoi(args[0])
	seeds, _ := strconv.Atoi(args[1])
	squad, _ := strconv.Atoi(args[2])
	loops, _ := strconv.ParseFloat(args[3], 64)
	file := "../presets.json"
	if f := os.Getenv("PRESETS"); f != "" {
		file = f
	}
	presets, err := LoadPresets(file)
	if err != nil {
		t.Fatal(err)
	}
	const limit = 1000
	for name, p := range presets {
		var firsts, alls, steps, unwalked int
		var each []string
		for seed := 1; seed <= seeds; seed++ {
			m := newMaze(rooms, loops, int64(seed))
			f, a, s, u := m.run(p, squad, limit,
				fmt.Sprintf("%s-%d", name, seed))
			firsts, alls, steps, unwalked = firsts+f, alls+a, steps+s, unwalked+u
			each = append(each, fmt.Sprintf("%d/%d/%d/%d/%d", f, a, s, u,
				m.shortest(m.start())))
		}
		fmt.Printf("%-10s mean %4d turns, all in %4d, steps %5d, unwalked %4d"+
			"  (first/all/steps/unwalked/shortest) %s\n", name, firsts/seeds,
			alls/seeds, steps, unwalked, strings.Join(each, " "))
	}
}
