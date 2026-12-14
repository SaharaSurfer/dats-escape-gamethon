// Package maze holds the observed terrain of each round (first-seen label
// and turn per cell), cached by cmd/maze-extract, plus lattice helpers.
package maze

import (
	"encoding/gob"
	"math"
	"os"
	"sort"
)

const (
	Unseen = 0
	Floor  = 1
	Wall   = 2
)

type Round struct {
	ID      string
	Size    int
	Lab     []uint8             // Size*Size, Unseen/Floor/Wall
	Turn    []uint16            // first-seen turn
	Conf    int                 // within-round contradictions
	Paths   map[string][][2]int // unused placeholder
	MiceAt  [][2]int            // every own mouse position seen (all turns)
	MaxTurn int
}

func (r *Round) Idx(x, y int) int { return y*r.Size + x }
func (r *Round) In(x, y int) bool { return x >= 0 && y >= 0 && x < r.Size && y < r.Size }
func (r *Round) At(x, y int) uint8 {
	if !r.In(x, y) {
		return Unseen
	}
	return r.Lab[y*r.Size+x]
}
func (r *Round) C() float64 { return float64((r.Size - 1) / 2) }
func (r *Round) Dist(x, y int) float64 {
	c := r.C()
	return math.Hypot(float64(x)-c, float64(y)-c)
}
func (r *Round) Outer() float64 { return r.C() - 18 }
func (r *Round) Inner() float64 { return (r.Outer() + 4) / 2 }

// Angle in degrees, east=0, clockwise (y grows downward), [0,360).
func (r *Round) Angle(x, y int) float64 {
	c := r.C()
	a := math.Atan2(float64(y)-c, float64(x)-c) * 180 / math.Pi
	if a < 0 {
		a += 360
	}
	return a
}

// Band: "spawn" (d >= outer+3), "oring" (|d-outer|<3), "mid", "iring", "inner", "exit".
func (r *Round) Band(x, y int) string {
	d := r.Dist(x, y)
	in, out := r.Inner(), r.Outer()
	switch {
	case d <= 3:
		return "exit"
	case d < in-3:
		return "inner"
	case d < in+3:
		return "iring"
	case d < out-3:
		return "mid"
	case d < out+3:
		return "oring"
	default:
		return "spawn"
	}
}

// Lattice class: 'R' room (both mod4 in {0,3}), 'P' pillar (both in {1,2}),
// 'G' gate/passage (mixed).
func Class(x, y int) byte {
	a := x%4 == 1 || x%4 == 2
	b := y%4 == 1 || y%4 == 2
	switch {
	case !a && !b:
		return 'R'
	case a && b:
		return 'P'
	}
	return 'G'
}

func Save(path string, rs []*Round) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return gob.NewEncoder(f).Encode(rs)
}

func Load(path string) []*Round {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	var rs []*Round
	if err := gob.NewDecoder(f).Decode(&rs); err != nil {
		panic(err)
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i].ID < rs[j].ID })
	return rs
}

// Raster prints an ASCII window ('.' floor '#' wall '?' unseen).
func (r *Round) Raster(x0, y0, x1, y1 int) string {
	s := ""
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			switch r.At(x, y) {
			case Floor:
				s += "."
			case Wall:
				s += "#"
			default:
				s += "?"
			}
		}
		s += "\n"
	}
	return s
}

// Groups of rounds measured to share one map (cmd/maze-reuse: every pair
// with overlapping interior passage cells agrees 100%).
var Groups = [][]string{
	{"18510", "18511", "18512", "18513", "18514", "18515"},
	{"18516", "18517", "18518"},
}

// Maps merges rounds of the same map (Groups) into one Round each; others
// pass through. Merged ID = first ID + "+".
func Maps(rs []*Round) []*Round {
	var out []*Round
	used := map[*Round]bool{}
	for _, g := range Groups {
		var m *Round
		for _, r := range rs {
			for _, p := range g {
				if len(r.ID) >= 5 && r.ID[:5] == p {
					if m == nil {
						m = &Round{ID: r.ID + "+", Size: r.Size, Lab: make([]uint8, len(r.Lab)), Turn: make([]uint16, len(r.Lab))}
					}
					for i, l := range r.Lab {
						if l != 0 && m.Lab[i] == 0 {
							m.Lab[i] = l
						}
					}
					used[r] = true
				}
			}
		}
		if m != nil {
			out = append(out, m)
		}
	}
	for _, r := range rs {
		if !used[r] {
			out = append(out, r)
		}
	}
	return out
}

// Interior reports passage cells away from the exit, ring corridors and ring
// walls, and the rim: the part of the map generated afresh per map.
func (r *Round) Interior(x, y int) bool {
	d := r.Dist(x, y)
	return d >= 12 && d < r.Outer()-7 && (d < r.Inner()-7 || d > r.Inner()+7)
}

// GroupKey names the map a round belongs to (shared by reused-map rounds).
func GroupKey(id string) string {
	for _, g := range Groups {
		for _, p := range g {
			if len(id) >= 5 && id[:5] == p {
				return "G" + g[0]
			}
		}
	}
	return id
}
