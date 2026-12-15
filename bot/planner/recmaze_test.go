package planner

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// recMaze is the ground a recorded round saw, as a maze: every cell the
// round never saw as floor is a wall, so a squad can get as deep as the
// recorded ones did and no deeper. spawn is where the squad alive on the
// given turn stood then.
func recMaze(t *testing.T, file string, turn int) (maze, []cell) {
	_, turns, err := contracts.ReadRecording(file)
	if err != nil {
		t.Fatal(err)
	}
	floor := map[cell]bool{}
	var spawn []cell
	var size int
	lo, hi := cell{1 << 30, 1 << 30}, cell{}
	for _, tu := range turns {
		var s game.State
		if err := json.Unmarshal(tu.State, &s); err != nil {
			t.Fatal(err)
		}
		if len(s.Size) == 2 {
			size = s.Size[0]
		}
		for _, c := range s.Cells {
			at := cell{c[0], c[1]}
			floor[at] = true
			lo = cell{min(lo[0], at[0]), min(lo[1], at[1])}
			hi = cell{max(hi[0], at[0]), max(hi[1], at[1])}
		}
		if s.TurnNo == turn {
			for _, mo := range s.Mice {
				spawn = append(spawn, cell(mo.Position))
			}
		}
	}
	const rim = mazeSight + 5
	m := maze{size: size, wall: map[cell]bool{}}
	for x := lo[0] - rim; x <= hi[0]+rim; x++ {
		for y := lo[1] - rim; y <= hi[1]+rim; y++ {
			if !floor[cell{x, y}] {
				m.wall[cell{x, y}] = true
			}
		}
	}
	return m, spawn
}

// RECMAZE="file turn turns" go test ./bot/planner -run TestRecordedMaze -v
// walks a squad from where the recorded squad stood on that turn, over
// the ground the round saw, and prints per preset the turn the nearest mouse
// first got within each 20 cells of the centre. It compares ways of finding
// the way on ground like the server's; it has no traps, loot or enemies.
func TestRecordedMaze(t *testing.T) {
	args := strings.Fields(os.Getenv("RECMAZE"))
	if len(args) != 3 {
		t.Skip("set RECMAZE to run")
	}
	turn, _ := strconv.Atoi(args[1])
	limit, _ := strconv.Atoi(args[2])
	m, spawn := recMaze(t, args[0], turn)
	if len(spawn) == 0 {
		t.Fatal("no mice on that turn")
	}
	file := "../presets.json"
	if f := os.Getenv("PRESETS"); f != "" {
		file = f
	}
	presets, err := LoadPresets(file)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for name := range presets {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		m.spawn, m.depth = spawn, nil
		_, _, steps, unwalked := m.run(presets[name], len(spawn), limit,
			fmt.Sprintf("%s-rec", name))
		// The turn the nearest mouse first got within each radius.
		var each []string
		at := mapRadius(spawn[0], m.size) / 20 * 20
		for i, r := range m.depth {
			for ; r <= at; at -= 20 {
				each = append(each, fmt.Sprintf("%d@%d", at, i+1))
			}
		}
		fmt.Printf("%-10s steps %5d, unwalked %5d, radius@turn: %s\n",
			name, steps, unwalked, strings.Join(each, " "))
	}
}

// mapRadius is how far c lies from the centre of a map of that size.
func mapRadius(c cell, size int) int {
	mid := float64(size-1) / 2
	return int(math.Hypot(float64(c[0])-mid, float64(c[1])-mid))
}
