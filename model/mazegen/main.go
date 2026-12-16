// Command mazegen generates terrain and measures spawn-to-exit routes.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
)

type maze struct {
	*image.Paletted
	starts []image.Point
}

const (
	wall = iota
	floor
	exit
	spawn
	ringFloor
	hatchInk
	teleportInk
	ballInk
)

var palette = color.Palette{
	color.RGBA{31, 37, 45, 255}, color.RGBA{232, 223, 201, 255},
	color.RGBA{41, 155, 94, 255}, color.RGBA{238, 140, 50, 255},
	color.RGBA{112, 203, 202, 255}, color.RGBA{208, 55, 59, 255},
	color.RGBA{130, 55, 201, 255}, color.RGBA{20, 86, 185, 255},
}

type gate struct{ a, b int }

// rings gives the radii of the outer and inner ring corridors: 393 and 198.5
// on an 823 map, as measured (research/recordings-analysis/q3-maze.md:19).
func rings(size int) (outer int, inner float64) {
	outer = size/2 - 18
	return outer, float64(outer+4) / 2
}

// generate builds a map: the maze between the rings from the fitted
// generator or the old regions generator, then the fixed frame (rings, exit,
// spawns).
func generate(size int, seed int64, fitted bool) maze {
	rng := rand.New(rand.NewSource(seed))
	m := maze{Paletted: image.NewPaletted(image.Rect(0, 0, size, size), palette)}
	c := size / 2
	ring, innerRing := rings(size)
	ids := map[image.Point]int{}
	var rooms []image.Point
	var edges []gate
	// A room anchored at (4i,4j) covers residues 3 and 0 on each axis.
	for y := 4; y < size; y += 4 {
		for x := 4; x < size; x += 4 {
			if (x-c)*(x-c)+(y-c)*(y-c) > (ring+4)*(ring+4) {
				continue
			}
			p := image.Pt(x, y)
			for _, q := range []image.Point{image.Pt(x-4, y), image.Pt(x, y-4)} {
				if j, ok := ids[q]; ok {
					edges = append(edges, gate{j, len(rooms)})
				}
			}
			ids[p] = len(rooms)
			rooms = append(rooms, p)
			m.square(p, -1, 0, floor)
		}
	}
	arm := armDraws(c, rand.New(rand.NewSource(seed+2)))
	if fitted {
		m.fitted(rooms, ids, edges, arm, rng)
	} else {
		m.regions(rooms, edges, rng)
	}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			r := math.Hypot(float64(x-c), float64(y-c))
			if math.Abs(r-float64(ring)) <= 1.5 ||
				math.Abs(r-innerRing) <= 1.5 {
				m.SetColorIndex(x, y, ringFloor)
			}
		}
	}
	m.square(image.Pt(c, c), -2, 2, exit)
	m.arms(c, arm)
	// Sample peripheral rooms for route tests; their count is provisional.
	phase := rng.Float64() * 2 * math.Pi
	for i := 0; i < 16; i++ {
		angle := phase + float64(i)*2*math.Pi/16
		at := func(r int) image.Point {
			x := float64(r) * math.Cos(angle)
			y := float64(r) * math.Sin(angle)
			return image.Pt(c+int(math.Round(x)), c+int(math.Round(y)))
		}
		p := at(ring)
		for r := ring + 1; r <= c-5; r++ {
			q := at(r)
			m.SetColorIndex(q.X, p.Y, floor)
			m.SetColorIndex(q.X, q.Y, floor)
			p = q
		}
		m.square(p, -1, 1, spawn)
		m.starts = append(m.starts, p)
	}
	return m
}

// Fitted generator (postmortem/research/mapmodel/cmd/sim/main.go:86–163):
// a Kruskal spanning tree of rooms, braided by opening each other passage
// with probability braid, every passage two cells wide and fully open or
// closed. Kruskal with q=0.2 gives mean room degree 2.39 against 2.43
// observed (research/mapmodel/out/gen.txt:3,11); README section 2 says
// 20–25% of the remaining walls are opened (postmortem/README.md:113).
const braid = 0.2

// A pillar cell is floor only when both of its passage neighbours are, and
// then 33.8% of the time (research/recordings-analysis/q3-maze.md:112–113).
const pillarFloor = 0.338

// kruskal joins only rooms of one label, and none of a negative label.
func (m maze) kruskal(rooms []image.Point, edges []gate, label []int,
	rng *rand.Rand) {
	f := newForest(len(rooms))
	shuffle(edges, rng)
	for _, e := range edges {
		if label[e.a] != label[e.b] || label[e.a] < 0 {
			continue
		}
		a, b := f.root(e.a), f.root(e.b)
		if a == b && rng.Float64() >= braid {
			continue
		}
		f[a] = b
		m.carve(rooms[e.a], rooms[e.b], 1, 2)
	}
	// Pillar cells sit at residues 1 and 2 on both axes. Their passage
	// neighbours lie towards the nearer room column and row: two passages
	// of one room, so a floor pillar joins no rooms its passages do not.
	size := m.Rect.Dx()
	for y := 1; y < size-1; y++ {
		for x := 1; x < size-1; x++ {
			if x%4 != 1 && x%4 != 2 || y%4 != 1 && y%4 != 2 {
				continue
			}
			hx, vy := 1, 1
			if x%4 == 1 {
				hx = -1
			}
			if y%4 == 1 {
				vy = -1
			}
			if m.ColorIndexAt(x+hx, y) == floor &&
				m.ColorIndexAt(x, y+vy) == floor && rng.Float64() < pillarFloor {
				m.SetColorIndex(x, y, floor)
			}
		}
	}
}

// regions is the old generator, fitted to rounds 18523–24: rooms grouped
// into regions of up to 12, loops mostly inside a region, partly open gates.
func (m maze) regions(rooms []image.Point, edges []gate, rng *rand.Rand) {
	f := newForest(len(rooms))
	area := make([]int, len(rooms))
	for i := range area {
		area[i] = 1
	}
	shuffle(edges, rng)
	// Most loops stay inside a region. Sparse extra doors preserve deep
	// branches while allowing occasional shortcuts between regions.
	for _, e := range edges {
		a, b := f.root(e.a), f.root(e.b)
		if a != b && area[a]+area[b] <= 12 {
			f[a] = b
			area[b] += area[a]
		}
	}
	region := make([]int, len(rooms))
	for i := range region {
		region[i] = f.root(i)
	}
	f = newForest(len(rooms))
	// Connect interiors before selecting doors between them.
	// Keep the shuffled order within each pass.
	passages := make([]gate, 0, len(edges))
	for _, internal := range []bool{true, false} {
		for _, e := range edges {
			if (region[e.a] == region[e.b]) == internal {
				passages = append(passages, e)
			}
		}
	}
	for _, e := range passages {
		a, b := f.root(e.a), f.root(e.b)
		first, last := 1, 2
		extraDoorPct := 70
		if region[e.a] != region[e.b] {
			extraDoorPct = 8
		}
		if a == b && rng.Intn(100) >= extraDoorPct {
			// A partly open gate is a two-wide dead end one cell deep.
			if rng.Intn(2) == 0 {
				continue
			}
			first = 1 + rng.Intn(2)
			last = first
		}
		f[a] = b
		m.carve(rooms[e.a], rooms[e.b], first, last)
	}
	for _, p := range rooms {
		m.carvePillar(p, rng)
	}
}

// forest is a union-find over rooms.
type forest []int

func newForest(n int) forest {
	f := make(forest, n)
	for i := range f {
		f[i] = i
	}
	return f
}

func (f forest) root(i int) int {
	for i != f[i] {
		f[i] = f[f[i]]
		i = f[i]
	}
	return i
}

func shuffle(edges []gate, rng *rand.Rand) {
	rng.Shuffle(len(edges), func(i, j int) {
		edges[i], edges[j] = edges[j], edges[i]
	})
}

// carve opens steps first..last of the two-wide passage from room p to q.
func (m maze) carve(p, q image.Point, first, last int) {
	step := q.Sub(p).Div(4)
	side := image.Pt(step.Y, step.X)
	for d := first; d <= last; d++ {
		v := p.Add(step.Mul(d))
		m.SetColorIndex(v.X, v.Y, floor)
		m.SetColorIndex(v.X-side.X, v.Y-side.Y, floor)
	}
}

// Pillar shape weights fitted to rounds 18523–24 (see maze-headless.md).
// Rows count eligible corners; the last row is a diagonal pair.
var pillarCounts = [...][4]int{
	{}, {29, 23, 0, 0}, {127, 35, 27, 0}, {11, 34, 26, 0},
	{28, 17, 7, 7}, {0, 8, 0, 0},
}

func (m maze) carvePillar(p image.Point, rng *rand.Rand) {
	corners := [...]image.Point{{1, 1}, {2, 1}, {2, 2}, {1, 2}}
	mask := 0
	for i, v := range corners {
		x, y := p.X+v.X, p.Y+v.Y
		// An open corner touched the two passages leading back to its room.
		if m.ColorIndexAt(p.X+3*(v.X-1), y) == floor &&
			m.ColorIndexAt(x, p.Y+3*(v.Y-1)) == floor {
			mask |= 1 << i
		}
	}
	if mask == 0 {
		return
	}
	row := bits.OnesCount(uint(mask))
	if mask == 5 || mask == 10 {
		row = 5
	}
	count := pillarCounts[row]
	draw := rng.Intn(count[0] + count[1] + count[2] + count[3])
	if draw < count[0] {
		return
	}
	shape := 1
	if draw >= count[0]+count[1] {
		shape = 3 // Two adjacent corners.
	}
	if draw >= count[0]+count[1]+count[2] {
		shape = 15 // Four corners complete a 6×6 room.
	}
	var options [4]int
	n := 0
	for range 4 {
		if shape&mask == shape {
			options[n] = shape
			n++
		}
		shape = ((shape << 1) & 15) | (shape >> 3)
	}
	chosen := options[rng.Intn(n)]
	for i, v := range corners {
		if chosen&(1<<i) != 0 {
			m.SetColorIndex(p.X+v.X, p.Y+v.Y, floor)
		}
	}
}

func (m maze) square(p image.Point, low, high int, v uint8) {
	for y := low; y <= high; y++ {
		for x := low; x <= high; x++ {
			m.SetColorIndex(p.X+x, p.Y+y, v)
		}
	}
}

// armLengths are the lengths, in cells past the exit's frame, of the 64
// arms seen to their end on the server's maps of rounds 18782-18834, and
// how many were that long (bot/planner/exit.go, D42).
var armLengths = map[int]int{6: 1, 7: 8, 10: 5, 11: 5, 12: 1, 14: 7, 15: 5,
	16: 1, 18: 6, 19: 1, 22: 5, 23: 1, 26: 1, 27: 6, 28: 2, 30: 2, 31: 3,
	32: 1, 34: 1, 40: 1, 43: 1}

// mouths are the sides of the exit's frame, in the order armDraws draws
// them.
var mouths = [4]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

// frameRing is the Chebyshev distance of the exit's frame from the centre.
const frameRing = 3

// armDraws draws the arm of each mouth: its length from armLengths, 0 for
// a closed mouth, each mouth open with planner.MouthOpen and at least one
// open. None where no room line runs through the centre on this size. The
// draws come from their own source, so the loot and spawns of a seed stay
// as they were.
func armDraws(c int, rng *rand.Rand) (arm [4]int) {
	if (c+planner.ArmLanes[0])%4 != 3 {
		return arm
	}
	var lengths []int
	for n, k := range armLengths {
		for range k {
			lengths = append(lengths, n)
		}
	}
	slices.Sort(lengths)
	open := [4]bool{}
	for open == [4]bool{} {
		for i := range open {
			open[i] = rng.Float64() < planner.MouthOpen
		}
	}
	for i := range arm {
		if open[i] {
			arm[i] = lengths[rng.Intn(len(lengths))]
		}
	}
	return arm
}

// armEnd is the distance from the centre c, along a mouth's lanes in sign
// s, of the closed passage that ends an arm of length n.
func armEnd(c, s, n int) int {
	end := frameRing + n
	for v := c + end*s; v%4 == 3 || v%4 == 0; v += s {
		end++
	}
	return end
}

// arms stamps the exit's frame as the server's maps have it (D42): the
// exit square walled all round at distance 3 but for a mouth on each
// side, from which an arm of the drawn length runs straight out along the
// lanes, then ends at a closed passage. A wall that would cut floor off the
// exit stays open, so every room keeps its way there.
func (m maze) arms(c int, arm [4]int) {
	lanes := planner.ArmLanes
	if arm == [4]int{} {
		return // no room line through the centre on this size
	}
	reach := m.reach()
	// shut walls the cells of at, unless that cuts floor off the exit.
	shut := func(at []image.Point) {
		was := make([]uint8, len(at))
		lost := 0
		for i, p := range at {
			if was[i] = m.ColorIndexAt(p.X, p.Y); was[i] != wall {
				lost++
			}
			m.SetColorIndex(p.X, p.Y, wall)
		}
		if r := m.reach(); r < reach-lost {
			for i, p := range at {
				m.SetColorIndex(p.X, p.Y, was[i])
			}
		} else {
			reach = r
		}
	}
	const ring = frameRing
	for i, d := range mouths {
		across := image.Pt(abs(d.Y), abs(d.X))
		at := func(k, off int) image.Point {
			return image.Pt(c, c).Add(d.Mul(k)).Add(across.Mul(off))
		}
		mouth := func(k int) []image.Point {
			return []image.Point{at(k, lanes[0]), at(k, lanes[1])}
		}
		var frame []image.Point
		for off := -ring; off <= ring; off++ {
			if off != lanes[0] && off != lanes[1] {
				frame = append(frame, at(ring, off))
			}
		}
		shut(frame)
		n := arm[i]
		if n == 0 {
			shut(mouth(ring))
			continue
		}
		for k := ring; k < ring+n; k++ {
			for _, p := range mouth(k) {
				if m.ColorIndexAt(p.X, p.Y) == wall {
					m.SetColorIndex(p.X, p.Y, floor)
				}
			}
		}
		reach = m.reach()
		// An arm ends at a passage, closed: the passage and the pillars
		// beside it, as a pillar is floor only between open passages.
		end := armEnd(c, d.X+d.Y, n)
		var closed []image.Point
		for k := end; k <= end+1; k++ {
			for off := lanes[0] - 1; off <= lanes[1]+1; off++ {
				closed = append(closed, at(k, off))
			}
		}
		shut(closed)
	}
}

// reach counts the cells a mouse reaches from the exit.
func (m maze) reach() int {
	n := 0
	for _, d := range m.distances() {
		if d >= 0 {
			n++
		}
	}
	return n
}

// Distances use the complete terrain, reserved for evaluating the generator.
func (m maze) distances() []int {
	size := m.Rect.Dx()
	dist := make([]int, len(m.Pix))
	var queue []int
	for i, v := range m.Pix {
		dist[i] = -1
		if v == exit {
			dist[i] = 0
			queue = append(queue, i)
		}
	}
	for i := 0; i < len(queue); i++ {
		p := queue[i]
		// The generator leaves a solid border around the circular map.
		for _, q := range [...]int{p - 1, p + 1, p - size, p + size} {
			// Reverse search: the forward move cannot enter a spawn.
			if m.Pix[p] == spawn && m.Pix[q] != spawn {
				continue
			}
			if m.Pix[q] != wall && dist[q] < 0 {
				dist[q] = dist[p] + 1
				queue = append(queue, q)
			}
		}
	}
	return dist
}

func run() error {
	size := flag.Int("size", 823, "odd map width, in cells")
	seed := flag.Int64("seed", 1, "terrain seed")
	out := flag.String("out", "", "optional output PNG")
	play := flag.String("play", "", "play a complete round with this bot preset")
	turns := flag.Int("turns", 900, "turns through final settlement")
	traps := flag.Bool("traps", true, "place hatches, teleports and balls")
	engine := flag.String("engine", "", "optional round engine executable")
	timing := flag.String("timing", "", "recorded submission deadlines")
	record := flag.String("record", "", "directory to record the round in")
	generator := flag.String("maze", "fitted",
		"maze generator: fitted (research) or regions (old)")
	survey := flag.Int("survey", 0,
		"print statistics of this many maps from -seed on beside the measured ones")
	revs := flag.String("pair", "",
		"compare revisions A,B (or one for both) with presets -play A,B")
	maps := flag.Int("maps", 16, "maps from -seed on that -pair plays")
	workers := flag.Int("workers", 4, "rounds -pair plays at a time")
	// 16 groups put the HP lost to enemies in the spawn band within the
	// range of live rounds (model/mazegen/README.md, Opponents).
	opponents := flag.Int("opponents", 16,
		"groups of three opponents patrolling ring 1; 0 for none")
	flag.Parse()
	if *turns < 1 {
		return fmt.Errorf("turns must be positive")
	}
	if *opponents < 0 || *opponents > 64 {
		return fmt.Errorf("opponents must be between 0 and 64 groups")
	}
	started := time.Now()
	if *size < 97 || *size > 2047 || *size%2 == 0 {
		return fmt.Errorf("size must be odd and between 97 and 2047")
	}
	if *generator != "fitted" && *generator != "regions" {
		return fmt.Errorf("unknown maze generator %q", *generator)
	}
	fitted := *generator == "fitted"
	if *survey > 0 {
		printSurvey(*size, *seed, *survey, fitted)
		return nil
	}
	if *revs != "" {
		if *maps < 1 || *workers < 1 || *play == "" {
			return fmt.Errorf("-pair needs -play, and -maps and -workers ≥ 1")
		}
		args := []string{"-size", strconv.Itoa(*size), "-turns",
			strconv.Itoa(*turns), "-maze", *generator,
			"-traps=" + strconv.FormatBool(*traps),
			"-opponents", strconv.Itoa(*opponents)}
		if *timing != "" {
			abs, err := filepath.Abs(*timing)
			if err != nil {
				return err
			}
			args = append(args, "-timing", abs)
		}
		return pair(strings.Split(*revs, ","), strings.Split(*play, ","), args,
			*seed, *maps, *workers)
	}
	m := generate(*size, *seed, fitted)
	dist := m.distances()
	minimum, maximum := len(dist), 0
	for _, p := range m.starts {
		d := dist[p.Y*m.Stride+p.X]
		if d < 0 {
			return fmt.Errorf("unreachable spawn %v", p)
		}
		minimum, maximum = min(minimum, d), max(maximum, d)
	}
	a := populate(m, *seed, *traps)
	generation := time.Since(started)
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			return err
		}
		if err = png.Encode(f, a.picture()); err != nil {
			_ = f.Close()
			return err
		}
		if err = f.Close(); err != nil {
			return err
		}
	}
	fmt.Printf("size=%d seed=%d spawns=%d shortest_steps=%d..%d\n",
		*size, *seed, len(m.starts), minimum, maximum)
	fmt.Printf("hatches=%d teleports=%d balls=%d generation=%v\n",
		a.nHatch, len(a.sites)-a.nHatch, len(a.balls), generation)
	fmt.Printf("safe_steps=%d\n", a.safeDistance())
	if flag.NArg() > 0 {
		if err := compareRecordings(m, flag.Args()); err != nil {
			return err
		}
	}
	if *play != "" {
		presets, err := planner.LoadPresets("bot/presets.json")
		if err != nil {
			return err
		}
		p, ok := presets[*play]
		if !ok {
			return fmt.Errorf("unknown preset %q", *play)
		}
		r, err := a.play(*seed, *play, p, *turns, *opponents, planBudget,
			*engine, *timing, *record, dist)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(r)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
