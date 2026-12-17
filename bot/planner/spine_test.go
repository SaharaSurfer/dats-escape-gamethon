package planner

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// ringStretch is a seen stretch of ring 2's corridor north of the exit of
// the 823 map, centre [411,411], from column x0 to x1: its floor, its
// outer wall, walls capping both ends and its inner edge walled 3 cells
// deep but for a 2-lane opening at each of openings, beyond which the
// inside of the ring is unseen.
func ringStretch(x0, x1 int, openings ...int) grid {
	exit = cell{411, 411}
	g := grid{terrain: map[cell]model.Terrain{}, fence: true}
	opening := map[int]bool{}
	for _, o := range openings {
		opening[o], opening[o+1] = true, true
	}
	for x := x0 - 1; x <= x1+1; x++ {
		for y := 190; y <= 260; y++ {
			c := cell{x, y}
			switch r := radius(c); {
			case r < ring2Inner()-3:
			case x < x0 || x > x1 || r >= ring2Edge():
				g.terrain[c] = model.Wall
			case r >= ring2Inner() || opening[x]:
				g.terrain[c] = model.Floor
			default:
				g.terrain[c] = model.Wall
			}
		}
	}
	return g
}

// lattice lays seen lattice rooms (by room index: cells 4i+3 and 4i+4)
// over g, joined by the passages in links and walled everywhere else in
// the box of cells x0-x1, y0-y1.
func lattice(g grid, rooms []cell, links [][2]cell, x0, y0, x1, y1 int) {
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			g.terrain[cell{x, y}] = model.Wall
		}
	}
	floor := func(x0, y0, w, h int) {
		for x := x0; x < x0+w; x++ {
			for y := y0; y < y0+h; y++ {
				g.terrain[cell{x, y}] = model.Floor
			}
		}
	}
	for _, r := range rooms {
		floor(4*r[0]+3, 4*r[1]+3, 2, 2)
	}
	for _, l := range links {
		a, b := l[0], l[1]
		if b[0] < a[0] || b[1] < a[1] {
			a, b = b, a
		}
		if a[1] == b[1] {
			floor(4*a[0]+5, 4*a[1]+3, 2, 2) // east of a
		} else {
			floor(4*a[0]+3, 4*a[1]+5, 2, 2) // south of a
		}
	}
}

// line is a corridor of rooms in column i from row j0 to j1.
func line(i, j0, j1 int) ([]cell, [][2]cell) {
	var rooms []cell
	var links [][2]cell
	for j := j0; j <= j1; j++ {
		rooms = append(rooms, cell{i, j})
		if j > j0 {
			links = append(links, [2]cell{{i, j - 1}, {i, j}})
		}
	}
	return rooms, links
}

// braid is a block of rooms in columns i0-i1, rows j0-j1, every passage
// between them open.
func braid(i0, i1, j0, j1 int) ([]cell, [][2]cell) {
	var rooms []cell
	var links [][2]cell
	for i := i0; i <= i1; i++ {
		for j := j0; j <= j1; j++ {
			rooms = append(rooms, cell{i, j})
			if i > i0 {
				links = append(links, [2]cell{{i - 1, j}, {i, j}})
			}
			if j > j0 {
				links = append(links, [2]cell{{i, j - 1}, {i, j}})
			}
		}
	}
	return rooms, links
}

// deep is the ring stretch over columns 395-460 with an opening on column
// 411, into the rooms and links given (column 101-103, rows 54-63, below
// it), and a fresh one on column 431, 20 cells off the axis. The rooms'
// only frontier is the passage south of room [102,63].
func deep(rooms []cell, links [][2]cell) grid {
	g := ringStretch(395, 460, 411, 431)
	lattice(g, rooms, links, 405, 216, 418, 258)
	for y := 213; y <= 218; y++ { // the way in from the ring
		g.terrain[cell{411, y}], g.terrain[cell{412, y}] =
			model.Floor, model.Floor
	}
	for _, c := range []cell{{411, 257}, {412, 257}, {411, 258}, {412, 258}} {
		delete(g.terrain, c)
	}
	return g
}

func TestSpineEvidenceTellsACorridorFromABraid(t *testing.T) {
	// D46: a corridor's rooms each add 0.435 to the log-odds, a junction's
	// take 1.10 off.
	rooms, links := line(102, 54, 63)
	g := deep(rooms, links)
	k, ok := newSpines(g, 30).at(cell{411, 240})
	if !ok || k.rooms != 10 || k.junctions != 0 ||
		k.odds-spineIn < 3 || k.certain {
		t.Fatalf("corridor of 10 rooms: got %+v", k)
	}
	rooms, links = braid(101, 103, 54, 63)
	g = deep(rooms, links)
	k, _ = newSpines(g, 30).at(cell{411, 240})
	if k.rooms != 30 || k.junctions < 5 || k.odds-spineIn > -3 {
		t.Fatalf("braid of 30 rooms: got %+v", k)
	}
	// A room with two sides open and two unseen counts nothing.
	rooms, links = line(102, 54, 56)
	g = deep(rooms, links)
	for _, x := range []int{409, 410, 413, 414} {
		for _, y := range []int{223, 224} {
			delete(g.terrain, cell{x, y})
		}
	}
	k, _ = newSpines(g, 30).at(cell{411, 223})
	if k.rooms != 3 || k.corridors != 2 || k.junctions != 0 {
		t.Fatalf("unsettled middle room: got %+v", k)
	}
}

func TestSpinePriceOfAnUnseenCell(t *testing.T) {
	// D46: an opening near an axis is likelier a spine's; on the ring's
	// corridor each cell toward the band is cheaper; outside ring 2
	// nothing is priced.
	exit = cell{411, 411}
	s := newSpines(grid{terrain: map[cell]model.Terrain{}}, 30)
	in, off := s.unseen(cell{421, 300}, nil), s.unseen(cell{511, 300}, nil)
	if in >= off {
		t.Errorf("inside, lat 10 costs %d, lat 100 %d", in, off)
	}
	near, far := s.unseen(cell{471, 222}, nil), s.unseen(cell{511, 240}, nil)
	if near >= far {
		t.Errorf("on the ring, lat 60 costs %d, lat 100 %d", near, far)
	}
	if band := s.unseen(cell{421, 213}, nil); band != in {
		t.Errorf("on the ring in the band %d, a fresh opening there %d",
			band, in)
	}
	if out := s.unseen(cell{411, 100}, nil); out != 0 {
		t.Errorf("outside ring 2: %d", out)
	}
	if newSpines(grid{}, 0) != nil {
		t.Error("spineBet 0 builds a spine test")
	}
}

// aimed is the unseen cell the leader at from heads for, the spine test at
// bet.
func aimed(g grid, from cell, bet float64) cell {
	g.spine = newSpines(g, bet)
	f := newField(g, exit, game.ExitRadius)
	_, unseen, _ := frontierPath(g, f, from, 5, 20, cell{}, false, 1, nil)
	return unseen
}

func TestFrontierPathWalksTheRingToTheBand(t *testing.T) {
	// D46: on ring 2's corridor at 80 cells off the axis, an opening 78
	// off lies 2 cells away and one 30 off, in the band, 50 away. With
	// spineBet the leader walks to the one in the band; without it, it
	// takes the nearer.
	g := ringStretch(401, 500, 441, 489)
	from := cell{491, 230}
	if u := aimed(g, from, 30); u[0] != 441 && u[0] != 442 {
		t.Errorf("spineBet 30: heads for %v, want the opening on 441", u)
	}
	if u := aimed(g, from, 0); u[0] != 489 && u[0] != 490 {
		t.Errorf("spineBet 0: heads for %v, want the opening on 489", u)
	}
}

func TestFrontierPathLeavesABraidedPocket(t *testing.T) {
	// D46: 10 rooms deep in a braid the leader heads back out for the
	// fresh opening on column 431; in a corridor it keeps on south, and
	// so it does in the braid without spineBet.
	from := cell{411, 255}
	south := func(u cell) bool { return u[1] == 257 }
	fresh := func(u cell) bool { return manhattan(u, cell{431, 218}) <= 4 }
	rooms, links := braid(101, 103, 54, 63)
	g := deep(rooms, links)
	if u := aimed(g, from, 30); !fresh(u) {
		t.Errorf("braid, spineBet 30: heads for %v, want the fresh opening", u)
	}
	if u := aimed(g, from, 0); !south(u) {
		t.Errorf("braid, spineBet 0: heads for %v, want south", u)
	}
	// A speck of floor seen from afar beside the way on, joined to
	// nothing we know, does not make it a fresh opening.
	g.terrain[cell{411, 258}] = model.Floor
	if u := aimed(g, from, 30); !fresh(u) {
		t.Errorf("braid by a speck: heads for %v, want the fresh opening", u)
	}
	rooms, links = line(102, 54, 63)
	g = deep(rooms, links)
	if u := aimed(g, from, 30); !south(u) {
		t.Errorf("corridor, spineBet 30: heads for %v, want south", u)
	}
}

func TestSpineWayOnGivesDepthInAPocketNothing(t *testing.T) {
	exit = cell{411, 411}
	s := newSpines(grid{terrain: map[cell]model.Terrain{}}, 30)
	deep, shallow := cell{511, 511}, cell{531, 511} // both off the band
	if s.unseen(deep, nil) != s.unseen(shallow, nil) {
		t.Fatal("the two cells should cost the same")
	}
	near, far := s.wayOn(20*unit, deep, nil), s.wayOn(150*unit, shallow, nil)
	if far-near > 2*unit {
		t.Errorf("way on %d from 20 steps off and %d from 150: depth "+
			"where a spine is unlikely should earn next to nothing", near, far)
	}
	if out := (cell{411, 100}); s.wayOn(20*unit, out, nil) != 20*unit {
		t.Error("outside ring 2 the way on costs what the field says")
	}
}

func TestSpineRoomsCountAgainstOnlyPastTheDoor(t *testing.T) {
	// D46: a component's rooms count against it only from its 8th settled
	// room on. Below the opening on column 411, three rooms of column 102
	// branch east and west into the unseen: 3 junctions, nothing else
	// settled. Its odds stay at the prior, and the leader in it heads on
	// into it rather than out to the fresh opening on column 431, as in
	// round 18904 on turn 135.
	rooms, links := line(102, 54, 56)
	g := deep(rooms, links)
	for _, j := range []int{54, 55, 56} {
		for _, x := range []int{409, 410, 413, 414} { // the passages
			for _, y := range []int{4*j + 3, 4*j + 4} {
				g.terrain[cell{x, y}] = model.Floor
			}
		}
		for _, x := range []int{405, 406, 407, 408, 415, 416, 417, 418} {
			for _, y := range []int{4*j + 3, 4*j + 4} {
				delete(g.terrain, cell{x, y})
			}
		}
	}
	from := cell{411, 223}
	k, _ := newSpines(g, 30).at(from)
	if k.junctions != 3 || k.corridors != 0 || k.odds != spineIn {
		t.Fatalf("3 junctions at the door: got %+v, want odds %v", k, spineIn)
	}
	if u := aimed(g, from, 30); manhattan(u, cell{431, 218}) <= 4 {
		t.Errorf("3 junctions at the door: heads for %v, the fresh opening", u)
	}
}

// thrownOut is a corridor and a braid inside ring 2, apart: the rooms of
// column 102, rows 54-63 (cells 411-412, 219-256), and of columns
// 105-107, the same rows (cells 423-432), each walled in its box but for
// an unseen passage south of its last row. The teleport on [411,240], in
// the corridor, has thrown a mouse to [427,240], in the braid.
func thrownOut() (grid, map[cell][]cell) {
	exit = cell{411, 411}
	g := grid{terrain: map[cell]model.Terrain{}}
	rooms, links := line(102, 54, 63)
	lattice(g, rooms, links, 405, 216, 418, 258)
	rooms, links = braid(105, 107, 54, 63)
	lattice(g, rooms, links, 421, 216, 434, 258)
	for _, x := range []int{411, 412, 427, 428} {
		for _, y := range []int{257, 258} {
			delete(g.terrain, cell{x, y})
		}
	}
	return g, map[cell][]cell{{411, 240}: {{427, 240}}}
}

func TestOutOfIsTheTeleportOffTheLikelierComponent(t *testing.T) {
	// D48: a mouse anywhere in the braid was thrown out of the corridor;
	// one in the corridor was thrown out of nothing, and nor was one on
	// floor with no settled room or in a second corridor as likely a
	// spine.
	g, throws := thrownOut()
	g.terrain[cell{440, 240}] = model.Floor
	throws[cell{411, 240}] = append(throws[cell{411, 240}], cell{440, 240})
	s := newSpines(g, 30)
	if e, ok := s.outOf(cell{431, 252}, throws); !ok || e != (cell{411, 240}) {
		t.Errorf("in the braid: out of %v %v, want [411,240]", e, ok)
	}
	if e, ok := s.outOf(cell{411, 225}, throws); ok {
		t.Errorf("in the corridor: out of %v", e)
	}
	if e, ok := s.outOf(cell{440, 240}, throws); ok {
		t.Errorf("on a cell of floor: out of %v", e)
	}
	rooms, links := line(106, 54, 63)
	lattice(g, rooms, links, 421, 216, 434, 258)
	if e, ok := newSpines(g, 30).outOf(cell{427, 240}, throws); ok {
		t.Errorf("in a second corridor: out of %v", e)
	}
}

// planThrownOut plans turn 10 of round with the mice of at, by ID, in the
// world of thrownOut, with spineBet bet, and returns the note.
func planThrownOut(t *testing.T, round string, at map[string]cell,
	bet float64) string {
	t.Helper()
	g, throws := thrownOut()
	var floor, walls, mice []string
	for c, k := range g.terrain {
		s := fmt.Sprintf("[%d,%d]", c[0], c[1])
		if k == model.Wall {
			walls = append(walls, s)
		} else {
			floor = append(floor, s)
		}
	}
	for id, c := range at {
		mice = append(mice, fmt.Sprintf(`{"id":%q,"position":[%d,%d],`+
			`"hp":100,"speed":8}`, id, c[0], c[1]))
	}
	w := model.NewWorld()
	if err := w.Update(json.RawMessage(fmt.Sprintf(`{"roundId":%q,
		"turnNo":10,"size":[823,823],"mice":[%s],"cells":[%s],"walls":[%s]}`,
		round, strings.Join(mice, ","), strings.Join(floor, ","),
		strings.Join(walls, ",")))); err != nil {
		t.Fatal(err)
	}
	w.Throws = throws
	_, d := Plan(w, Preset{"frontier": 20, "spineBet": bet}, time.Second)
	return d.Note
}

func TestAThrownLeaderWalksBackToTheSpine(t *testing.T) {
	// D48, after round 18910-d981e9, turn 388: the leader thrown alone
	// into the braid heads back for the corridor; without spineBet it
	// looks for the exit.
	for _, bet := range []float64{30, 0} {
		note := planThrownOut(t, fmt.Sprintf("back-%v", bet),
			map[string]cell{"a": {427, 240}}, bet)
		if back := strings.Contains(note, "a: back "); back != (bet > 0) {
			t.Errorf("spineBet %v: walks back %v, note:\n%s", bet, back, note)
		}
	}
}

func TestMatesOnTheSpineDoNotFollowAThrownLeader(t *testing.T) {
	// D48, after round 18893-cf356a, turns 526-543: the teleport threw the
	// leader a into the braid, nearer the exit than b. b, still in the
	// corridor, leads on, before 0 far off, and does not take the
	// teleport; a follows it.
	note := planThrownOut(t, "stay", map[string]cell{
		"a": {427, 250}, "b": {411, 225}, "0": {300, 150}}, 30)
	if !strings.HasPrefix(note, "b: ") || strings.Contains(note, "b: teleport") ||
		!strings.Contains(note, "a: follow ") {
		t.Errorf("want b leading on and a following it, note:\n%s", note)
	}
}
