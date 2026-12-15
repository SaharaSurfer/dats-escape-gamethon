// Command mapreuse compares the terrain of recorded rounds to tell whether
// the server reused a map (../map-reuse-and-leaders.md).
//
//	go run . -dir ../../../recordings -old 18648-18768 -new 18769
//
// Each coordinate is labelled by its first sighting in a round: floor from
// `cells`, wall from `walls`. The rim, both ring corridors, the exit and
// the lattice rooms are the same on every map, so identity is judged on the
// remaining interior cells.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type cell = [2]int

// terrain maps a coordinate to true for wall, false for floor.
type terrain map[cell]bool

type round struct {
	id     string // five-digit round number
	server string // file prefix: test or final
	file   string
	size   [2]int
	spawn  []cell // mouse positions on turn 1
	seen   terrain
}

func main() {
	dir := flag.String("dir", "recordings", "recordings directory")
	oldRange := flag.String("old", "18648-18768", "rounds of the old map, first-last")
	newFrom := flag.String("new", "18769", "first round of the new map; later rounds join it")
	flag.Parse()
	oldFirst, oldLast, ok := strings.Cut(*oldRange, "-")
	if !ok {
		log.Fatalf("-old wants first-last, got %q", *oldRange)
	}

	rounds := loadAll(*dir)
	oldMap, newMap := terrain{}, terrain{}
	var newRounds []*round
	conflicts := 0
	for _, r := range rounds {
		switch {
		case r.id >= oldFirst && r.id <= oldLast && r.server == "test":
			conflicts += merge(oldMap, r.seen)
		case r.id >= *newFrom:
			merge(newMap, r.seen)
			newRounds = append(newRounds, r)
		}
	}
	fmt.Printf("old map %s: %d cells, %d conflicts between its rounds\n", *oldRange, len(oldMap), conflicts)
	fmt.Printf("new map %s on: %d cells from %d rounds\n\n", *newFrom, len(newMap), len(newRounds))

	fmt.Println("## New rounds against the old map")
	for _, r := range newRounds {
		fmt.Printf("%s %s\n", r.id, compare(r.seen, oldMap))
	}

	fmt.Println("\n## New rounds against each other")
	for i, a := range newRounds {
		for _, b := range newRounds[i+1:] {
			fmt.Printf("%s vs %s %s\n", a.id, b.id, compare(a.seen, b.seen))
		}
	}

	fmt.Println("\n## Earlier rounds that could be the new map (all final rounds listed)")
	for _, r := range rounds {
		if r.id >= *newFrom {
			continue
		}
		c := compare(r.seen, newMap)
		if r.server == "final" || c.fixedAgree+c.fixedDis+c.interiorAgree+c.interiorDis >= 200 && c.rate() < 0.02 {
			fmt.Printf("%s %s %s size %v %s\n", r.id, r.server, r.file, r.size, c)
		}
	}

	fmt.Println("\n## Turn-1 spawn, westmost mouse")
	for _, r := range rounds[max(0, len(rounds)-12):] {
		if len(r.spawn) == 0 {
			fmt.Println(r.id, "no turn-1 frame")
			continue
		}
		fmt.Println(r.id, r.spawn[0])
	}
}

// loadAll reads every arena recording in dir and merges the files of one
// round, sorted by round ID.
func loadAll(dir string) []*round {
	var files []string
	for _, p := range []string{"test-2026*.jsonl", "final-2026*.jsonl"} {
		m, err := filepath.Glob(filepath.Join(dir, p))
		if err != nil {
			log.Fatal(err)
		}
		files = append(files, m...)
	}
	sort.Strings(files)
	byID := map[string]*round{}
	for _, f := range files {
		r := load(f)
		if prev, ok := byID[r.id]; ok {
			merge(prev.seen, r.seen)
			if r.size[0] != 0 {
				prev.size = r.size
			}
			continue
		}
		byID[r.id] = r
	}
	rounds := make([]*round, 0, len(byID))
	for _, r := range byID {
		rounds = append(rounds, r)
	}
	sort.Slice(rounds, func(i, j int) bool { return rounds[i].id < rounds[j].id })
	return rounds
}

func load(path string) *round {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	base := filepath.Base(path)
	server, _, _ := strings.Cut(base, "-")
	r := &round{server: server, file: base, seen: terrain{}}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<20), 64<<20)
	for sc.Scan() {
		var line struct {
			Header *struct{ Round string } `json:"header"`
			Turn   *struct {
				State struct {
					TurnNo int    `json:"turnNo"`
					Size   []int  `json:"size"`
					Cells  []cell `json:"cells"`
					Walls  []cell `json:"walls"`
					Mice   []struct {
						Position cell `json:"position"`
					} `json:"mice"`
				} `json:"state"`
			} `json:"turn"`
		}
		if err := json.Unmarshal(sc.Bytes(), &line); err != nil {
			log.Fatalf("%s: %v", path, err)
		}
		if line.Header != nil {
			r.id = line.Header.Round[:5]
			continue
		}
		if line.Turn == nil {
			continue
		}
		s := line.Turn.State
		if len(s.Size) == 2 {
			r.size = [2]int{s.Size[0], s.Size[1]}
		}
		if s.TurnNo <= 1 && r.spawn == nil {
			for _, m := range s.Mice {
				r.spawn = append(r.spawn, m.Position)
			}
			sort.Slice(r.spawn, func(i, j int) bool { return r.spawn[i][0] < r.spawn[j][0] })
		}
		for _, c := range s.Cells {
			if _, ok := r.seen[c]; !ok {
				r.seen[c] = false
			}
		}
		for _, c := range s.Walls {
			if _, ok := r.seen[c]; !ok {
				r.seen[c] = true
			}
		}
	}
	if err := sc.Err(); err != nil {
		log.Fatalf("%s: %v", path, err)
	}
	return r
}

// merge adds src's labels missing from dst and returns how many shared
// coordinates disagree.
func merge(dst, src terrain) (conflicts int) {
	for c, wall := range src {
		if prev, ok := dst[c]; !ok {
			dst[c] = wall
		} else if prev != wall {
			conflicts++
		}
	}
	return conflicts
}

type comparison struct{ fixedAgree, fixedDis, interiorAgree, interiorDis int }

// rate is the share of shared interior cells that disagree.
func (c comparison) rate() float64 {
	n := c.interiorAgree + c.interiorDis
	if n == 0 {
		return 0
	}
	return float64(c.interiorDis) / float64(n)
}

func (c comparison) String() string {
	return fmt.Sprintf("fixed %d/%d interior %d/%d agree/disagree (%.1f%% interior disagree)",
		c.fixedAgree, c.fixedDis, c.interiorAgree, c.interiorDis, 100*c.rate())
}

func compare(a, b terrain) comparison {
	var c comparison
	for pos, wall := range a {
		other, ok := b[pos]
		if !ok {
			continue
		}
		switch {
		case fixed(pos) && wall == other:
			c.fixedAgree++
		case fixed(pos):
			c.fixedDis++
		case wall == other:
			c.interiorAgree++
		default:
			c.interiorDis++
		}
	}
	return c
}

// fixed reports a cell that is the same on every 823×823 map: the rim and
// outer ring, the inner ring band, the exit, or a lattice room cell (both
// coordinates 0 or 3 modulo 4).
func fixed(c cell) bool {
	r := math.Hypot(float64(c[0]-411), float64(c[1]-411))
	if r >= 390 || r >= 195 && r <= 202 || r < 8 {
		return true
	}
	room := func(v int) bool { return v%4 == 0 || v%4 == 3 }
	return room(c[0]) && room(c[1])
}
