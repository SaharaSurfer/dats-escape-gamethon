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

func generate(size int, seed int64) maze {
	rng := rand.New(rand.NewSource(seed))
	m := maze{Paletted: image.NewPaletted(image.Rect(0, 0, size, size), palette)}
	c := size / 2
	ring := c - 18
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
	parent := make([]int, len(rooms))
	area := make([]int, len(rooms))
	for i := range parent {
		parent[i] = i
		area[i] = 1
	}
	root := func(i int) int {
		for i != parent[i] {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	rng.Shuffle(len(edges), func(i, j int) {
		edges[i], edges[j] = edges[j], edges[i]
	})
	// Most loops stay inside a region. Sparse extra doors preserve deep
	// branches while allowing occasional shortcuts between regions.
	for _, e := range edges {
		a, b := root(e.a), root(e.b)
		if a != b && area[a]+area[b] <= 12 {
			parent[a] = b
			area[b] += area[a]
		}
	}
	region := make([]int, len(rooms))
	for i := range region {
		region[i] = root(i)
	}
	for i := range parent {
		parent[i] = i
	}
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
		a, b := root(e.a), root(e.b)
		p, q := rooms[e.a], rooms[e.b]
		step := q.Sub(p).Div(4)
		side := image.Pt(step.Y, step.X)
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
		parent[a] = b
		for d := first; d <= last; d++ {
			v := p.Add(step.Mul(d))
			m.SetColorIndex(v.X, v.Y, floor)
			m.SetColorIndex(v.X-side.X, v.Y-side.Y, floor)
		}
	}
	for _, p := range rooms {
		m.carvePillar(p, rng)
	}
	innerRing := float64(ring+4) / 2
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
	trace := flag.String("trace", "", "mouse positions and outcomes in JSONL")
	flag.Parse()
	if *turns < 1 {
		return fmt.Errorf("turns must be positive")
	}
	started := time.Now()
	if *size < 97 || *size > 2047 || *size%2 == 0 {
		return fmt.Errorf("size must be odd and between 97 and 2047")
	}
	m := generate(*size, *seed)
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
		r, err := a.play(*seed, *play, p, *turns, planBudget, *engine, *timing,
			*trace, dist)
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
