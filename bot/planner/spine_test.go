package planner

import (
	"testing"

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
