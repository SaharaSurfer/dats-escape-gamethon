package planner

import "github.com/saharasurfer/dats-escape-gamethon/game"

// Ticket 31: a mouse inside ring 2 does not walk back out across it. Ring
// 2 is the inner ring corridor, floor on every map at distance 196-200
// from the centre of the 823 map, with its outer wall at 201
// (postmortem/README.md, Maze structure). The outer ring runs 18 cells
// inside the middle of the map's edge (393 on that map), and ring 2's
// corridor, 5 cells wide, is centred at half of that plus 2 (198.5).
//
// In round 18790-a79eaa, mouse 9243167f stood 4 cells from the exit on
// turn 573, behind the wall on row 414 that closed the exit's south side.
// The way to the exit takes unseen cells as open at their guess (D36), so
// the leader went on to the frontier whose way on through the unseen
// looked shortest: as each turned out walled, the next lay farther out
// along the unseen patch west of the exit (from 9fb18271 the way was 166
// steps, 37 of them unseen, on turn 602; 249 steps, 66 unseen, on turn
// 603; 353 steps, 140 unseen, on turn 675). The squad followed it out to
// 196 cells by turn 825. Fenced in, the squad works the floor inside the
// ring and the ring corridor itself, which reaches every other opening.

// outerRingInset is how far inside the middle of the map's edge the outer
// ring's corridor runs.
const outerRingInset = 18

// ring2Edge is the radius of ring 2's outer wall.
func ring2Edge() float64 {
	return float64(exit[0]-outerRingInset+4)/2 + 2.5
}

// ring2Inner is the radius of ring 2's inner edge: its corridor is 5 cells
// wide.
func ring2Inner() float64 { return ring2Edge() - 5 }

// outsideRing2 reports that c lies beyond ring 2's corridor: on its outer
// wall or farther from the exit.
func outsideRing2(c cell) bool {
	return radius(c) >= ring2Edge()
}

// fenced reports that c is closed to the mouse g plans for: it stands
// inside ring 2 and c lies outside. A hatch or a teleport that drops a
// mouse outside the ring frees it, and it heads back in by the way to the
// exit. D49: an exit cell is closed to a mouse that forages: it would
// leave there.
func (g grid) fenced(c cell) bool {
	return g.fence && outsideRing2(c) || g.forage && inExit(c)
}

// inExit reports that c is a cell of the exit's square.
func inExit(c cell) bool {
	return abs(c[0]-exit[0]) <= game.ExitRadius &&
		abs(c[1]-exit[1]) <= game.ExitRadius
}
