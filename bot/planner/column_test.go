package planner

import (
	"github.com/saharasurfer/dats-escape-gamethon/model"
	"testing"
	"time"
)

func TestFollowersKeepToWalkedCellsBehindTheScout(t *testing.T) {
	w := model.NewWorld()
	err := w.Update([]byte(`{"roundId":"scout-gap","turnNo":8,
	"size":[901,901],"mice":[
	{"id":"a","position":[450,400],"hp":100,"speed":8},
	{"id":"b","position":[450,396],"hp":100,"speed":8},
	{"id":"c","position":[450,392],"hp":100,"speed":8}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for y := 390; y <= 440; y++ { // short of the exit: no known way (D44)
		c := cell{450, y}
		w.Terrain[c] = model.Floor
		if y <= 400 {
			w.Walked[c] = true
		}
	}
	moves, debug := Plan(w, Preset{"scout": 1, "gap": 3}, time.Second)
	want := map[string]cell{"a": {450, 408}, "b": {450, 400}, "c": {450, 396}}
	if len(moves.Mice) != len(want) {
		t.Fatal(debug.Note)
	}
	for _, m := range moves.Mice {
		if len(m.Path) == 0 || cell(m.Path[len(m.Path)-1]) != want[m.Id] {
			t.Fatal(debug.Note)
		}
		for _, p := range m.Path {
			if m.Id != "a" && !w.Walked[cell(p)] {
				t.Fatal(m.Id, p)
			}
		}
	}
}

func TestConnectedSpaceBeyondEntrance(t *testing.T) {
	g := grid{terrain: map[cell]model.Terrain{}, room: 8}
	from := cell{10, 10}
	g.terrain[from] = model.Floor
	for y := 5; y <= 10; y++ {
		g.terrain[cell{9, y}] = model.Wall
		g.terrain[cell{11, y}] = model.Wall
	}
	f := field{size: 25, dist: make([]int32, 25*25)}
	for i := range f.dist {
		f.dist[i] = 10 * unit
	}
	north, south := cell{10, 9}, cell{10, 11}
	f.dist[f.at(north)] = 9 * unit
	path, goal, _ := frontierPath(g, f, from, 1, 1, cell{}, false, 1, nil)
	if goal != south || len(path) == 0 || path[0] != south {
		t.Fatal(path, goal)
	}
	f.dist[f.at(north)] = unit // enough progress to outweigh the narrow passage
	_, goal, _ = frontierPath(g, f, from, 1, 1, cell{}, false, 1, nil)
	if goal != north {
		t.Fatal(goal)
	}
}
