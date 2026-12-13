// Package td extracts, per round, the data the trap-spacing tools need: our
// mice's first entries of cells (with hatch / teleport outcome and the loot
// last seen there), the known hatch and teleport cells with the turn each was
// first revealed, the ball lanes, the whole-round terrain union and the set of
// cells our mice walked. Extract once with cmd/extract (gob cache outside the
// repo), then every analysis tool loads the cache.
package td

import (
	"encoding/gob"
	"math"
	"os"
	"sort"

	"ra/an"
	"ra/bl"
	"ra/rec"
)

type Cell = rec.Cell

// Entry is the first time one of our mice entered a cell in a round.
type Entry struct {
	Turn  int // decision turn
	Cell  Cell
	Hatch bool // a hatch fired under this mouse on this cell this turn
	TP    bool // a teleport threw this mouse from this cell this turn
	Loot  uint8
}

// Known is a trap cell with the decision turn on which it first fired under us.
type Known struct {
	Cell Cell
	Turn int
}

// Lane is a ball lane: cells Lo..Hi along Axis (0: row y=Fixed, 1: column
// x=Fixed). First = turn of the first sighting. Exact = consistent
// deterministic motion (bl.Lane.Oracle ok). Ends = reflection ends observed.
type Lane struct {
	Axis, Fixed, Lo, Hi, First int
	Exact                      bool
	Ends                       int
}

func (l Lane) Cells() []Cell {
	var out []Cell
	for v := l.Lo; v <= l.Hi; v++ {
		if l.Axis == 0 {
			out = append(out, Cell{v, l.Fixed})
		} else {
			out = append(out, Cell{l.Fixed, v})
		}
	}
	return out
}

const (
	Unseen = 0
	Floor  = 1
	Wall   = 2
)

type Round struct {
	ID      string
	Size    int
	Entries []Entry
	Hatches []Known
	TPs     []Known
	Lanes   []Lane
	Terrain []uint8 // Size*Size, first-seen label (Unseen/Floor/Wall)
	Walked  []Cell  // distinct cells our mice entered or stood on
	// diagnostics
	HatchNotEntered, TPNotEntered int
}

func (r *Round) At(c Cell) uint8 {
	if c[0] < 0 || c[1] < 0 || c[0] >= r.Size || c[1] >= r.Size {
		return Wall
	}
	return r.Terrain[c[1]*r.Size+c[0]]
}

func (r *Round) Centre() float64 { return float64((r.Size - 1) / 2) }
func (r *Round) Dist(c Cell) float64 {
	k := r.Centre()
	return math.Hypot(float64(c[0])-k, float64(c[1])-k)
}
func (r *Round) Outer() float64 { return r.Centre() - 18 }
func (r *Round) Inner() float64 { return (r.Outer() + 4) / 2 }

// Zone as in rec.Round.Zone.
func (r *Round) Zone(c Cell) string {
	d := r.Dist(c)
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

// Eligible: the zones where hatches occur (not outer ring, spawn band, exit).
func (r *Round) Eligible(c Cell) bool {
	z := r.Zone(c)
	return z == "mid" || z == "iring" || z == "inner"
}

// Extract builds the per-round data. Rounds without a team log are skipped
// (hatches cannot be told from ball crushes and teleports are unknown).
func Extract(rounds map[string]*rec.Round) []*Round {
	var out []*Round
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		out = append(out, extract(r))
	}
	return out
}

type hk struct {
	turn int
	id   string
}

func extract(r *rec.Round) *Round {
	ix := an.NewIndex(r)
	R := &Round{ID: r.ID, Size: r.Size, Terrain: make([]uint8, r.Size*r.Size)}
	for c, s := range ix.Terrain {
		if c[0] < 0 || c[1] < 0 || c[0] >= r.Size || c[1] >= r.Size {
			continue
		}
		if s.Floor {
			R.Terrain[c[1]*r.Size+c[0]] = Floor
		} else {
			R.Terrain[c[1]*r.Size+c[0]] = Wall
		}
	}
	hatchEv := ix.Hatches()
	hmap := map[hk]rec.Cell{}
	hfirst := map[Cell]int{}
	for _, h := range hatchEv {
		hmap[hk{h.Turn, h.MouseID}] = h.Cell
		if t, ok := hfirst[h.Cell]; !ok || h.Turn < t {
			hfirst[h.Cell] = h.Turn
		}
	}
	tmap := map[hk]rec.Cell{}
	tfirst := map[Cell]int{}
	for _, t := range ix.Teleports() {
		tmap[hk{t.Turn, t.MouseID}] = t.Entrance
		if v, ok := tfirst[t.Entrance]; !ok || t.Turn < v {
			tfirst[t.Entrance] = t.Turn
		}
	}
	for c, t := range hfirst {
		R.Hatches = append(R.Hatches, Known{c, t})
	}
	for c, t := range tfirst {
		R.TPs = append(R.TPs, Known{c, t})
	}
	sortKnown(R.Hatches)
	sortKnown(R.TPs)

	byTurn := map[int][]an.Traversal{}
	for _, t := range ix.Traversals() {
		byTurn[t.Turn] = append(byTurn[t.Turn], t)
	}
	walked := map[Cell]bool{}
	mem := an.NewLootMemory()
	for _, fr := range r.Frames {
		mem.Step(fr)
		for _, m := range fr.State.Mice {
			walked[m.Position] = true
		}
		for _, t := range byTurn[fr.TurnNo] {
			hc, hfired := hmap[hk{t.Turn, t.MouseID}]
			tc, tfired := tmap[hk{t.Turn, t.MouseID}]
			for _, c := range t.Cells {
				first := !walked[c]
				walked[c] = true
				if first {
					st, _ := mem.Status(c)
					R.Entries = append(R.Entries, Entry{Turn: t.Turn, Cell: c,
						Hatch: hfired && hc == c, TP: tfired && tc == c, Loot: uint8(st)})
				}
				// the mouse stops on a hatch or is thrown from a teleport
				if (hfired && hc == c) || (tfired && tc == c) {
					break
				}
			}
		}
	}
	for c := range walked {
		R.Walked = append(R.Walked, c)
	}
	sort.Slice(R.Walked, func(i, j int) bool { return less(R.Walked[i], R.Walked[j]) })
	for _, h := range R.Hatches {
		if !walked[h.Cell] {
			R.HatchNotEntered++
		}
	}
	for _, h := range R.TPs {
		if !walked[h.Cell] {
			R.TPNotEntered++
		}
	}

	bix := bl.NewIndex(r)
	for _, l := range bix.Lanes() {
		lo, hi, ok := l.Oracle()
		if hi-lo < 1 || hi-lo > 80 {
			continue
		}
		if l.SegLo == 0 && l.Ends[0] < 0 || l.SegHi >= r.Size-1 && l.Ends[1] < 0 {
			continue
		}
		R.Lanes = append(R.Lanes, Lane{Axis: l.Line.Axis, Fixed: l.Line.Fixed, Lo: lo, Hi: hi,
			First: l.Sights[0].Turn, Exact: ok, Ends: l.Observed()})
	}
	return R
}

func less(a, b Cell) bool {
	if a[0] != b[0] {
		return a[0] < b[0]
	}
	return a[1] < b[1]
}

func sortKnown(k []Known) {
	sort.Slice(k, func(i, j int) bool {
		if k[i].Turn != k[j].Turn {
			return k[i].Turn < k[j].Turn
		}
		return less(k[i].Cell, k[j].Cell)
	})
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
	return rs
}

// ---- geometry ----

func Abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func Cheb(a, b Cell) int {
	dx, dy := Abs(a[0]-b[0]), Abs(a[1]-b[1])
	if dx > dy {
		return dx
	}
	return dy
}

func Manh(a, b Cell) int { return Abs(a[0]-b[0]) + Abs(a[1]-b[1]) }

// Eucl returns the Euclidean distance rounded up to an integer bin.
func Eucl(a, b Cell) int {
	dx, dy := float64(a[0]-b[0]), float64(a[1]-b[1])
	return int(math.Ceil(math.Hypot(dx, dy) - 1e-9))
}

type Metric struct {
	Name string
	F    func(a, b Cell) int
}

var Metrics = []Metric{{"cheb", Cheb}, {"manh", Manh}, {"eucl", Eucl}}

// ---- lattice ----

// Mod4 returns v mod 4 in 0..3.
func Mod4(v int) int { return ((v % 4) + 4) % 4 }

// Class: 'R' room cell (both coordinates ≡ 0 or 3 mod 4), 'P' pillar (both
// ≡ 1 or 2), 'G' passage (mixed). Same convention as recordings-analysis/maze.
func Class(c Cell) byte {
	a := Mod4(c[0]) == 1 || Mod4(c[0]) == 2
	b := Mod4(c[1]) == 1 || Mod4(c[1]) == 2
	switch {
	case !a && !b:
		return 'R'
	case a && b:
		return 'P'
	}
	return 'G'
}

// Block is the 4×4 lattice block holding a cell: one room (coords 4k-1, 4k),
// its east/south passages and one pillar.
func Block(c Cell) [2]int { return [2]int{floorDiv(c[0]+1, 4), floorDiv(c[1]+1, 4)} }

func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// ---- statistics ----

// BinomCDF P(X<=k) for X~Bin(n,p).
func BinomCDF(k, n int, p float64) float64 {
	if k >= n {
		return 1
	}
	if p <= 0 {
		return 1
	}
	if p >= 1 {
		return 0
	}
	s := 0.0
	lp, lq := math.Log(p), math.Log1p(-p)
	for i := 0; i <= k; i++ {
		lc, _ := math.Lgamma(float64(n + 1))
		a, _ := math.Lgamma(float64(i + 1))
		b, _ := math.Lgamma(float64(n - i + 1))
		s += math.Exp(lc - a - b + float64(i)*lp + float64(n-i)*lq)
	}
	return s
}

// Upper95 is the one-sided 95% Clopper-Pearson upper bound for k of n.
func Upper95(k, n int) float64 {
	if n == 0 {
		return 1
	}
	lo, hi := float64(k)/float64(n), 1.0
	for i := 0; i < 60; i++ {
		m := (lo + hi) / 2
		if BinomCDF(k, n, m) > 0.05 {
			lo = m
		} else {
			hi = m
		}
	}
	return hi
}

// Lower95 is the one-sided 95% Clopper-Pearson lower bound.
func Lower95(k, n int) float64 {
	if k == 0 {
		return 0
	}
	lo, hi := 0.0, float64(k)/float64(n)
	for i := 0; i < 60; i++ {
		m := (lo + hi) / 2
		// P(X>=k | m) = 1 - CDF(k-1)
		if 1-BinomCDF(k-1, n, m) < 0.05 {
			lo = m
		} else {
			hi = m
		}
	}
	return lo
}

func Pct(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return 100 * float64(a) / float64(b)
}
