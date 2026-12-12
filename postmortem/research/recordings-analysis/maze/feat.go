package maze

import "math"

// Knowledge is a terrain view: label at (x,y), 0 = unknown.
type Knowledge func(x, y int) uint8

// PassageState of passage block (bx,by) under K: 1 open (a line of two
// floor cells along the joining axis), 2 closed (both lines hold a wall),
// 0 unknown. skip, if set, is a block treated as unknown (held out).
func PassageState(K Knowledge, bx, by int) uint8 {
	x0, y0 := 2*bx-1, 2*by-1
	horiz := bx%2 == 1 // rooms left/right
	var lines [2][2][2]int
	if horiz {
		lines = [2][2][2]int{{{x0, y0}, {x0 + 1, y0}}, {{x0, y0 + 1}, {x0 + 1, y0 + 1}}}
	} else {
		lines = [2][2][2]int{{{x0, y0}, {x0, y0 + 1}}, {{x0 + 1, y0}, {x0 + 1, y0 + 1}}}
	}
	closed := 0
	for _, l := range lines {
		a, b := K(l[0][0], l[0][1]), K(l[1][0], l[1][1])
		if a == Floor && b == Floor {
			return 1
		}
		if a == Wall || b == Wall {
			closed++
		}
	}
	if closed == 2 {
		return 2
	}
	return 0
}

// PassageRooms returns the two room blocks a passage joins.
func PassageRooms(bx, by int) [2][2]int {
	if bx%2 == 1 {
		return [2][2]int{{bx - 1, by}, {bx + 1, by}}
	}
	return [2][2]int{{bx, by - 1}, {bx, by + 1}}
}

// RoomPassages returns the 4 passages of a room block.
func RoomPassages(rx, ry int) [4][2]int {
	return [4][2]int{{rx - 1, ry}, {rx + 1, ry}, {rx, ry - 1}, {rx, ry + 1}}
}

// BandOf names the radial band of a block centre for a map.
func (r *Round) BandOfBlock(bx, by int) string {
	x, y := BlockCentre(bx, by)
	c := r.C()
	d := math.Hypot(x-c, y-c)
	in, out := r.Inner(), r.Outer()
	switch {
	case d < 12:
		return "exit"
	case d < in-8:
		return "inner"
	case d < in+10:
		return "iring"
	case d < out-9:
		return "mid"
	case d < out+7:
		return "oring"
	}
	return "spawn"
}

// Orientation of a passage relative to the centre: "radial", "oblique",
// "tangential" (angle between joining axis and centre direction <30, 30-60, >60).
func (r *Round) Orientation(bx, by int) string {
	x, y := BlockCentre(bx, by)
	c := r.C()
	dx, dy := x-c, y-c
	d := math.Hypot(dx, dy)
	if d == 0 {
		return "radial"
	}
	jx, jy := 1.0, 0.0
	if bx%2 == 0 {
		jx, jy = 0, 1
	}
	a := math.Acos(math.Min(1, math.Abs(jx*dx+jy*dy)/d)) * 180 / math.Pi
	switch {
	case a < 30:
		return "radial"
	case a > 60:
		return "tangential"
	}
	return "oblique"
}
