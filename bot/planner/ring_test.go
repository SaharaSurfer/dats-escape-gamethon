package planner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// ringCorridor is a state on the 823 map, centre [411,411], with mice at
// the given cells of a corridor along row 411 from x 596 to 625, walled on
// both sides and at its west end: the only known way on runs east, out
// across ring 2, whose outer wall lies at x 612 on that row.
func ringCorridor(round string, mice ...[2]int) string {
	var walls []string
	for x := 595; x <= 625; x++ {
		walls = append(walls, fmt.Sprintf("[%d,410]", x), fmt.Sprintf("[%d,412]", x))
	}
	walls = append(walls, "[595,411]")
	var cells, ms []string
	for x := 596; x <= 625; x++ {
		cells = append(cells, fmt.Sprintf("[%d,411]", x))
	}
	for i, m := range mice {
		ms = append(ms, fmt.Sprintf(
			`{"id":"%c","position":[%d,%d],"hp":100,"speed":8}`,
			'a'+i, m[0], m[1]))
	}
	return fmt.Sprintf(`{"roundId":%q,"turnNo":1,"size":[823,823],
		"mice":[%s],"cells":[%s],"walls":[%s]}`, round,
		strings.Join(ms, ","), strings.Join(cells, ","), strings.Join(walls, ","))
}

func outside(path [][]int) bool {
	for _, c := range path {
		if outsideRing2(cell{c[0], c[1]}) {
			return true
		}
	}
	return false
}

func TestRing2Edge(t *testing.T) {
	locateExit(&game.State{Size: []int{823, 823}})
	// Distance 196-200 is the corridor, 201 its outer wall.
	for x, out := range map[int]bool{411 + 196: false, 411 + 200: false,
		411 + 201: true} {
		if got := outsideRing2(cell{x, 411}); got != out {
			t.Errorf("[%d,411] outside %v, want %v", x, got, out)
		}
	}
	if outsideRing2(cell{411 + 141, 411 + 141}) { // distance 199.4
		t.Error("[552,552] counted outside")
	}
}

func TestStaysInsideRing2(t *testing.T) {
	// Inside the ring the only known way leaves it: the mouse gets no
	// route out.
	got := plan(t, ringCorridor("r31-in", [2]int{606, 411}))
	if outside(got["a"]) {
		t.Fatalf("path %v leaves ring 2", got["a"])
	}
	// Dropped outside the ring, by a hatch or a teleport, the same
	// corridor is a way: the mouse is free to walk it.
	got = plan(t, ringCorridor("r31-out", [2]int{614, 411}))
	if len(got["a"]) == 0 {
		t.Fatal("a mouse outside the ring stands")
	}
}

func TestMemberDoesNotFollowItsLeaderOut(t *testing.T) {
	// The leader a stands outside the ring, its member b inside.
	got := plan(t, ringCorridor("r31-follow", [2]int{616, 411},
		[2]int{604, 411}))
	if len(got["a"]) == 0 || !outside(got["a"][len(got["a"])-1:]) {
		t.Fatalf("leader's path %v, want it to walk on outside", got["a"])
	}
	if outside(got["b"]) {
		t.Fatalf("member's path %v follows its leader out of ring 2",
			got["b"])
	}
}

// RECORDINGS=<dir> go test ./bot/planner -run TestRecordedSquadStaysInRing2
// walks the squad of round 18790-a79eaa from where it stood on turn 570,
// over the ground the round saw, to the end of the round. Mouse 9243167f
// stood 7 cells from the exit then; the recorded squad walked out of ring 2
// by turn 825.
func TestRecordedSquadStaysInRing2(t *testing.T) {
	dir := os.Getenv("RECORDINGS")
	if dir == "" {
		t.Skip("RECORDINGS is not set")
	}
	m, spawn := recMaze(t,
		filepath.Join(dir, "test-20261215-162231-18790-a79eaa.jsonl"), 570)
	presets, err := LoadPresets("../presets.json")
	if err != nil {
		t.Fatal(err)
	}
	m.spawn = spawn
	m.watch = func(turn int, mice []game.DtoMouse) {
		for _, mo := range mice {
			if outsideRing2(cell(mo.Position)) {
				t.Fatalf("turn %d: %s at %v, outside ring 2", 569+turn,
					mo.Id, mo.Position)
			}
		}
	}
	m.run(presets["frontier"], len(spawn), 900-570, "r31-18790")
}
