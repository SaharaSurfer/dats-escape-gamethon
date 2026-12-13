package belief

import (
	"bufio"
	"encoding/json"
	"maps"
	"os"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model/dense"
)

// Round is what the squads saw in one recorded round: each seen cell
// with its label and the turn it was first seen, in turn order.
type Round struct {
	ID      string
	Size    int
	MaxTurn int
	Seen    []Sight
}

// Sight is a cell's first sighting.
type Sight struct {
	I    int32 // y*Size + x
	Lab  uint8
	Turn uint16
}

// ReadRounds reads the recordings in dir, one round at a time, keeping
// only first sightings.
func ReadRounds(dir string) ([]*Round, error) {
	all, err := dense.Rounds(dir)
	if err != nil {
		return nil, err
	}
	var out []*Round
	for _, key := range slices.Sorted(maps.Keys(all)) {
		r, err := readRound(all[key])
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

func readRound(files []string) (*Round, error) {
	r := &Round{}
	lab := map[int32]Sight{}
	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		dec := json.NewDecoder(bufio.NewReader(f))
		for {
			var l contracts.Line
			if dec.Decode(&l) != nil { // a line cut short by a restart ends its file
				break
			}
			if l.Turn == nil {
				continue
			}
			var s struct {
				RoundID string  `json:"roundId"`
				TurnNo  int     `json:"turnNo"`
				Size    []int   `json:"size"`
				Cells   [][]int `json:"cells"`
				Walls   [][]int `json:"walls"`
			}
			if err := json.Unmarshal(l.Turn.State, &s); err != nil {
				_ = f.Close()
				return nil, err
			}
			r.ID = s.RoundID
			if r.Size == 0 && len(s.Size) == 2 {
				r.Size = s.Size[0]
			}
			r.MaxTurn = max(r.MaxTurn, s.TurnNo)
			for _, layer := range []struct {
				lab uint8
				pts [][]int
			}{{floor, s.Cells}, {wall, s.Walls}} {
				for _, p := range layer.pts {
					// Cells past 911 cannot be on any map; sizes come later.
					if len(p) != 2 || p[0] < 0 || p[1] < 0 || p[0] >= 1<<12 || p[1] >= 1<<12 {
						continue
					}
					k := int32(p[1]<<12 | p[0])
					if _, ok := lab[k]; !ok {
						lab[k] = Sight{I: k, Lab: layer.lab, Turn: uint16(s.TurnNo)}
					}
				}
			}
		}
		_ = f.Close()
	}
	if r.Size == 0 {
		r.Size = 911 // rounds 18510–18514 predate the size field
	}
	for k, s := range lab {
		x, y := int(k&(1<<12-1)), int(k>>12)
		if x < r.Size && y < r.Size {
			s.I = int32(y*r.Size + x)
			r.Seen = append(r.Seen, s)
		}
	}
	slices.SortFunc(r.Seen, func(a, b Sight) int {
		return int(a.Turn)*1<<24 + int(a.I) - int(b.Turn)*1<<24 - int(b.I)
	})
	return r, nil
}

// reused lists the rounds that shared one map, by round number: no map
// was reused after round 18519 (postmortem/README.md, Maze structure).
var reused = [][]string{
	{"18510", "18511", "18512", "18513", "18514", "18515"},
	{"18516", "18517", "18518"},
}

// MapKey names the map a round played on.
func MapKey(id string) string {
	for _, g := range reused {
		if len(id) >= 5 && slices.Contains(g, id[:5]) {
			return g[0]
		}
	}
	return id
}

// Map is the rounds played on one map and the label of each cell seen in
// any of them.
type Map struct {
	Key    string
	Size   int
	Rounds []*Round
	Lab    []uint8
}

// Maps groups rounds by map, in key order.
func Maps(rounds []*Round) []*Map {
	by := map[string]*Map{}
	for _, r := range rounds {
		k := MapKey(r.ID)
		m := by[k]
		if m == nil {
			m = &Map{Key: k, Size: r.Size, Lab: make([]uint8, r.Size*r.Size)}
			by[k] = m
		}
		m.Rounds = append(m.Rounds, r)
		for _, s := range r.Seen {
			if m.Lab[s.I] == unknown {
				m.Lab[s.I] = s.Lab
			}
		}
	}
	out := make([]*Map, 0, len(by))
	for _, k := range slices.Sorted(maps.Keys(by)) {
		out = append(out, by[k])
	}
	return out
}

// Votes counts, per map size and cell, the maps that saw floor and wall
// there.
type Votes map[int]*vote

type vote struct{ fl, wl []uint16 }

// NewVotes counts the votes of maps.
func NewVotes(ms []*Map) Votes {
	v := Votes{}
	for _, m := range ms {
		t := v[m.Size]
		if t == nil {
			t = &vote{fl: make([]uint16, len(m.Lab)), wl: make([]uint16, len(m.Lab))}
			v[m.Size] = t
		}
		for i, l := range m.Lab {
			switch l {
			case floor:
				t.fl[i]++
			case wall:
				t.wl[i]++
			}
		}
	}
	return v
}

// Of is the vote on each cell of a map of size, leaving out the map own
// (nil for a new map): 0 none, 1 wall, 2 floor, 3 mixed.
func (v Votes) Of(size int, own []uint8) []uint8 {
	t := v[size]
	out := make([]uint8, size*size)
	if t == nil {
		return out
	}
	for i := range out {
		f, w := int(t.fl[i]), int(t.wl[i])
		if own != nil {
			switch own[i] {
			case floor:
				f--
			case wall:
				w--
			}
		}
		switch {
		case f+w == 0:
		case f == 0:
			out[i] = 1
		case w == 0:
			out[i] = 2
		default:
			out[i] = 3
		}
	}
	return out
}

// Step is how often, in turns, training and scoring take a snapshot.
const Step = 20

// farEvery thins the training cells with no known cell within 2.
const farEvery = 16

// Snapshot is what a round knew at turn T.
type Snapshot struct {
	T    int
	g    geom
	k    []uint8
	near []uint16 // known cells within 2 (Chebyshev)
}

// Target is a cell unknown at the snapshot's turn and seen later.
type Target struct {
	X, Y     int
	Floor    bool
	Near     bool // a known cell within 2
	Frontier bool // beside known floor
	Keys     [3]uint64
}

// Replay calls fn for every Step-th turn of r with each target, its keys
// computed with the votes of other maps.
func Replay(r *Round, votes []uint8, fn func(s *Snapshot, t Target)) {
	s := &Snapshot{g: newGeom(r.Size), k: make([]uint8, r.Size*r.Size),
		near: make([]uint16, r.Size*r.Size)}
	next := 0
	for s.T = Step; s.T < r.MaxTurn; s.T += Step {
		for ; next < len(r.Seen) && int(r.Seen[next].Turn) <= s.T; next++ {
			s.reveal(r.Seen[next])
		}
		for _, c := range r.Seen[next:] {
			i := int(c.I)
			x, y := i%r.Size, i/r.Size
			t := Target{X: x, Y: y, Floor: c.Lab == floor, Near: s.near[i] > 0}
			if !t.Near && i%farEvery != 0 {
				continue
			}
			t.Frontier = s.frontier(x, y)
			t.Keys = keys(s.k, s.g, x, y, votes[i])
			fn(s, t)
		}
	}
}

func (s *Snapshot) reveal(c Sight) {
	s.k[c.I] = c.Lab
	S := s.g.size
	x, y := int(c.I)%S, int(c.I)/S
	for ny := max(y-2, 0); ny <= min(y+2, S-1); ny++ {
		for nx := max(x-2, 0); nx <= min(x+2, S-1); nx++ {
			s.near[ny*S+nx]++
		}
	}
}

func (s *Snapshot) frontier(x, y int) bool {
	S := s.g.size
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+d[0], y+d[1]
		if nx >= 0 && ny >= 0 && nx < S && ny < S && s.k[ny*S+nx] == floor {
			return true
		}
	}
	return false
}

// Ring tells whether the target lies within 8 of the inner ring or 6 of
// the outer ring, where the frame decides most cells.
func (s *Snapshot) Ring(t Target) bool {
	d := s.g.dist(t.X, t.Y)
	return abs(d-s.g.inner) <= 8 || abs(d-s.g.outer) <= 6
}

// Interior tells whether the target lies away from the exit, the rings
// and the rim: the part generated afresh per map.
func (s *Snapshot) Interior(t Target) bool {
	d := s.g.dist(t.X, t.Y)
	return d >= 12 && d < s.g.outer-9 && abs(d-s.g.inner) > 10
}

func abs(v float64) float64 { return max(v, -v) }

// Train counts every round's targets. Each map trains with the votes of
// the others, as a new map in play has only theirs; the tables keep the
// votes of all maps for play.
func Train(rounds []*Round) *Tables {
	maps := Maps(rounds)
	votes := NewVotes(maps)
	t := NewTables()
	for _, m := range maps {
		v := votes.Of(m.Size, m.Lab)
		for _, r := range m.Rounds {
			Replay(r, v, func(_ *Snapshot, c Target) { t.Add(c.Keys, c.Floor) })
		}
	}
	for size := range votes {
		t.Votes[size] = votes.Of(size, nil)
	}
	t.Finish()
	return t
}
