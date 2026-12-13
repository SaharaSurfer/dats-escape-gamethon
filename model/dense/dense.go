// Package dense computes the dense numbers of a round (postmortem/README.md,
// section 1, Measuring progress) from its recording lines and its team log.
// Score is too sparse to compare changes; these numbers move every round.
//
// A trip is one squad, from its first game state to its last. A respawned
// squad reuses the old squad's mouse ids, so trips are split by time: a
// trip starts at a game state with mice after one with none, or after a
// team log line saying the squad respawned.
//
// Team log lines between two recorded game states are the events of that
// transition: the server writes them about 0.1–0.2 s before the next state
// arrives.
package dense

import (
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// Causes of HP loss and death. "trap" is a hatch or a ball the game state
// does not tell apart; "unknown" has neither a trap event nor a log line.
const (
	Hatch   = "hatch"
	Ball    = "ball"
	Enemy   = "enemy"
	Spawn   = "spawn"
	Trap    = "trap"
	Unknown = "unknown"
)

// maxHP is the squad's starting HP (docs/RULES.md); the game state has no
// field for it.
const maxHP = 100

// spawnBand is how far inside the middle of the map's edge the spawn band
// begins (D9; spawnBand in bot/planner).
const spawnBand = 26

// Log is one line of a team log (<server>-<round>.logs.jsonl).
type Log struct {
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

// Round is the dense numbers of one round. Totals sum the trips.
type Round struct {
	Server string `json:"server"`
	Round  string `json:"round"`
	// Turns is the number of recorded game states.
	Turns int `json:"turns"`
	// Score is the running total of the team log; absent without one.
	Score       *int               `json:"score,omitempty"`
	Evacuated   int                `json:"evacuated"`
	CoinsOut    int                `json:"coinsOut"`
	Kills       int                `json:"kills"`
	Deaths      map[string]int     `json:"deaths"`
	HPLost      map[string]int     `json:"hpLost"`
	NewCells    int                `json:"newCells"`
	HPPerCell   map[string]float64 `json:"hpPerCell"`
	SpawnKills  int                `json:"spawnKills"`
	SpawnDeaths int                `json:"spawnDeaths"`
	// SpawnEnemyHP is the HP lost to enemy hits in the spawn band; absent
	// when none, as in a simulated round without opponents.
	SpawnEnemyHP int    `json:"spawnEnemyHp,omitempty"`
	Trips        []Trip `json:"trips"`
}

// Trip is the dense numbers of one squad. Turn counts start at the trip's
// first recorded game state.
type Trip struct {
	Start int `json:"start"`
	End   int `json:"end"`
	Mice  int `json:"mice"`
	// Ring1 and Ring2 are the turns until a mouse was first inside the
	// outer and the inner ring corridor; Exit until the first evacuation.
	Ring1 *int `json:"ring1,omitempty"`
	Ring2 *int `json:"ring2,omitempty"`
	Exit  *int `json:"exit,omitempty"`
	// Best is each mouse's smallest distance to the centre, BestAll the
	// squad's.
	Best    map[string]float64 `json:"best"`
	BestAll float64            `json:"bestAll"`
	// Back is the turns until a mouse was as close to the centre as the
	// previous trip ever got; absent on the first trip or when it never was.
	Back *int `json:"back,omitempty"`
	// NewCells counts cells first seen in the round during this trip.
	NewCells  int                `json:"newCells"`
	HPLost    map[string]int     `json:"hpLost"`
	HPPerCell map[string]float64 `json:"hpPerCell"`
	// CoinsPast2 sums each mouse's most coins carried inside ring 2.
	CoinsPast2   int     `json:"coinsPast2"`
	Deaths       []Death `json:"deaths"`
	Evacuated    int     `json:"evacuated"`
	CoinsOut     int     `json:"coinsOut"`
	Recalled     int     `json:"recalled"`
	Kills        int     `json:"kills"`
	SpawnKills   int     `json:"spawnKills"`
	SpawnDeaths  int     `json:"spawnDeaths"`
	SpawnEnemyHP int     `json:"spawnEnemyHp,omitempty"`
}

// Death is one mouse lost. Turn is the first game state without it.
type Death struct {
	Turn   int     `json:"turn"`
	Mouse  string  `json:"mouse"`
	Cause  string  `json:"cause"`
	Radius float64 `json:"radius"`
}

// Counter computes a round's dense numbers from its recording lines,
// fed in order with Add.
type Counter struct {
	logs  []Log
	next  int // first log line not yet consumed
	round Round
	prev  *game.State
	seen  map[[2]int]bool
	trip  *trip
	trips []*trip
	turns int
}

type trip struct {
	Trip
	prevBest float64 // the previous trip's BestAll, for Back
	coins    map[string]int
}

// NewCounter starts a round; logs is its team log, in any order, or nil.
func NewCounter(logs []Log) *Counter {
	logs = slices.Clone(logs)
	slices.SortStableFunc(logs, func(a, b Log) int {
		return a.Time.Compare(b.Time)
	})
	return &Counter{logs: logs, seen: map[[2]int]bool{}}
}

// Log adds team log lines in time order, none earlier than the game
// states already added: a simulated round's log, written as it plays.
func (c *Counter) Log(logs ...Log) {
	c.logs = append(c.logs, logs...)
}

// Add takes one recording line. Game states of a turn already taken (a
// restarted bot records some twice) are skipped.
func (c *Counter) Add(l contracts.Line) error {
	if h := l.Header; h != nil {
		c.round.Server, c.round.Round = h.Server, h.Round
		return nil
	}
	if l.Turn == nil {
		return nil
	}
	var s game.State
	if err := json.Unmarshal(l.Turn.State, &s); err != nil {
		return err
	}
	if c.prev != nil && s.TurnNo <= c.prev.TurnNo {
		return nil
	}
	// Distances need a position; the server always sends one.
	s.Mice = slices.DeleteFunc(s.Mice, func(m game.DtoMouse) bool {
		return len(m.Position) != 2
	})
	if c.round.Round == "" {
		c.round.Round = s.RoundId
	}
	c.turns++
	var window []Log
	for c.next < len(c.logs) && !c.logs[c.next].Time.After(l.Turn.Received) {
		window = append(window, c.logs[c.next])
		c.next++
	}
	c.step(&s, window)
	c.prev = &s
	return nil
}

func (c *Counter) step(s *game.State, window []Log) {
	respawned := false
	for _, l := range window {
		if strings.Contains(l.Message, "respawned") &&
			strings.Contains(l.Message, "respawn room") {
			respawned = true
		}
	}
	if t := c.trip; t != nil && c.prev != nil {
		c.transition(t, c.prev, s, window, respawned)
	}
	if len(s.Mice) == 0 {
		return
	}
	if c.trip == nil || len(c.prev.Mice) == 0 || respawned {
		t := &trip{coins: map[string]int{}}
		t.Start, t.Best, t.HPLost = s.TurnNo, map[string]float64{}, map[string]int{}
		t.BestAll = math.Inf(1)
		t.prevBest = math.NaN()
		if c.trip != nil {
			t.prevBest = c.trip.BestAll
		}
		c.trip = t
		c.trips = append(c.trips, t)
	}
	c.observe(c.trip, s)
}

// transition counts what happened to trip t's mice between prev and s.
func (c *Counter) transition(t *trip, prev, s *game.State, window []Log,
	respawned bool) {
	now := map[string]game.DtoMouse{}
	if !respawned {
		for _, m := range s.Mice {
			now[m.Id] = m
		}
	}
	results := map[string]game.DtoMoveResult{}
	for _, r := range s.Moves {
		results[r.MouseId] = r
	}
	byMouse := map[string][]string{}
	for _, l := range window {
		if id := mouseOf(l.Message); id != "" {
			byMouse[id] = append(byMouse[id], l.Message)
		}
	}
	g := geometryOf(prev)
	for _, m := range prev.Mice {
		lines := byMouse[m.Id]
		for _, msg := range lines {
			if strings.Contains(msg, "killed enemy") {
				t.Kills++
				if g.inSpawnBand(m.Position) {
					t.SpawnKills++
				}
			}
		}
		if cur, ok := now[m.Id]; ok {
			healed := 0
			if eaten := m.Pocket.Cheese - cur.Pocket.Cheese; eaten > 0 {
				healed = min(50*eaten, maxHP-m.Hp)
			}
			if lost := m.Hp + healed - cur.Hp; lost > 0 {
				why := cause(m.Id, lines, s, results[m.Id])
				t.HPLost[why] += lost
				// Hits land before the mouse walks, where it stood.
				if why == Enemy && g.inSpawnBand(m.Position) {
					t.SpawnEnemyHP += lost
				}
			}
			continue
		}
		r, ok := results[m.Id]
		switch {
		case ok && (r.Action == "recall" || r.Reason == "recalled"):
			t.Recalled++
			continue
		// OQ4: a surviving move result inside the exit is an evacuation.
		case ok && r.Alive && game.InExit(r.Position, s.Size...),
			evacuation(lines) >= 0:
			coins := m.Pocket.Coins
			if n := evacuation(lines); n >= 0 {
				coins = n
			}
			t.Evacuated++
			t.CoinsOut += coins
			if t.Exit == nil {
				t.Exit = ptr(s.TurnNo - t.Start)
			}
			continue
		}
		why := cause(m.Id, lines, s, r)
		t.HPLost[why] += m.Hp
		pos := m.Position
		if ok && len(r.Position) == 2 {
			pos = r.Position
		}
		t.Deaths = append(t.Deaths, Death{
			Turn: s.TurnNo, Mouse: m.Id, Cause: why, Radius: round1(g.radius(pos)),
		})
		if g.inSpawnBand(pos) {
			t.SpawnDeaths++
			if why == Enemy {
				t.SpawnEnemyHP += m.Hp
			}
		}
	}
}

// observe updates trip t with the game state s its mice see.
func (c *Counter) observe(t *trip, s *game.State) {
	t.End = s.TurnNo
	g := geometryOf(s)
	for _, layer := range [][][]int{s.Cells, s.Walls} {
		for _, p := range layer {
			if len(p) == 2 && !c.seen[[2]int(p)] {
				c.seen[[2]int(p)] = true
				t.NewCells++
			}
		}
	}
	since := ptr(s.TurnNo - t.Start)
	for _, m := range s.Mice {
		r := g.radius(m.Position)
		if b, ok := t.Best[m.Id]; !ok || r < b {
			t.Best[m.Id] = round1(r)
		}
		t.BestAll = min(t.BestAll, round1(r))
		if t.Ring1 == nil && r < g.outer-3 {
			t.Ring1 = since
		}
		if r < g.inner-3 {
			if t.Ring2 == nil {
				t.Ring2 = since
			}
			t.coins[m.Id] = max(t.coins[m.Id], m.Pocket.Coins)
		}
		if t.Back == nil && r <= t.prevBest {
			t.Back = since
		}
	}
	t.Mice = max(t.Mice, len(t.Best))
}

// Round returns the numbers of the lines added so far.
func (c *Counter) Round() Round {
	out := c.round
	out.Turns = c.turns
	out.Deaths, out.HPLost = map[string]int{}, map[string]int{}
	out.Trips = []Trip{}
	for _, t := range c.trips {
		tr := t.Trip
		tr.CoinsPast2 = 0
		for _, n := range t.coins {
			tr.CoinsPast2 += n
		}
		tr.HPPerCell = perCell(tr.HPLost, tr.NewCells)
		if tr.Deaths == nil {
			tr.Deaths = []Death{}
		}
		out.Evacuated += tr.Evacuated
		out.CoinsOut += tr.CoinsOut
		out.Kills += tr.Kills
		out.SpawnKills += tr.SpawnKills
		out.SpawnDeaths += tr.SpawnDeaths
		out.SpawnEnemyHP += tr.SpawnEnemyHP
		out.NewCells += tr.NewCells
		for k, v := range tr.HPLost {
			out.HPLost[k] += v
		}
		for _, d := range tr.Deaths {
			out.Deaths[d.Cause]++
		}
		out.Trips = append(out.Trips, tr)
	}
	out.HPPerCell = perCell(out.HPLost, out.NewCells)
	if len(c.logs) > 0 {
		s := score(c.logs)
		out.Score = &s
	}
	return out
}

// geometry is a map's centre and ring corridors, as the viewer draws them
// (viewer/src/map-geometry.ts): the outer ring 18 cells inside the middle
// of the shorter edge, the inner halfway to the centre.
type geometry struct {
	cx, cy, edge, outer, inner float64
}

func geometryOf(s *game.State) geometry {
	c := game.MapCenter(s.Size)
	edge := float64(min(c[0], c[1]))
	outer := edge - 18
	return geometry{float64(c[0]), float64(c[1]), edge, outer, (outer + 4) / 2}
}

func (g geometry) radius(p []int) float64 {
	if len(p) != 2 {
		return math.NaN()
	}
	return math.Hypot(float64(p[0])-g.cx, float64(p[1])-g.cy)
}

func (g geometry) inSpawnBand(p []int) bool {
	return g.radius(p) > g.edge-spawnBand
}

var (
	// A live mouse id is a UUID, a simulated one "<squad>-<slot>".
	mouseRe = regexp.MustCompile(`^mouse (\S+) `)
	amount  = regexp.MustCompile(`(?:damage|for|HP|took) (\d+)`)
	evacRe  = regexp.MustCompile(`evacuated from centre with (\d+) coin`)
	totalRe = regexp.MustCompile(`\(total (-?\d+)\)`)
	plusRe  = regexp.MustCompile(`\(\+(\d+)\)`)
	penRe   = regexp.MustCompile(`points penalty -(\d+)`)
)

func mouseOf(msg string) string {
	if m := mouseRe.FindStringSubmatch(msg); m != nil {
		return m[1]
	}
	return ""
}

// logWords are the team log's words for each cause of HP loss.
var logWords = []struct {
	why   string
	words []string
}{
	{Hatch, []string{"fell into a hatch"}},
	{Ball, []string{"hit by rolling ball", "crushed by a rolling ball"}},
	{Enemy, []string{"was hit in the", "was killed by a hit"}},
	{Spawn, []string{"spawn damage", "overstaying in the spawn"}},
}

// logCause names the cause of HP loss a team log line reports, and how
// much; a death without an amount counts as the most.
func logCause(msg string) (string, int) {
	for _, k := range logWords {
		for _, w := range k.words {
			if !strings.Contains(msg, w) {
				continue
			}
			m := amount.FindStringSubmatch(msg)
			if m == nil || strings.Contains(msg, "died") {
				return k.why, math.MaxInt
			}
			n, _ := strconv.Atoi(m[1])
			return k.why, n
		}
	}
	return "", 0
}

// cause attributes a mouse's HP loss in one transition: the team log line
// with the largest damage, else the state's trap event, else a "trap"
// move result, else unknown.
func cause(id string, lines []string, s *game.State,
	r game.DtoMoveResult) string {
	why, most := "", -1
	for _, msg := range lines {
		if w, n := logCause(msg); w != "" && n > most {
			why, most = w, n
		}
	}
	if why != "" {
		return why
	}
	for _, e := range s.TrapEvents {
		if e.MouseId == id && (e.Type == Hatch || e.Type == Ball) {
			return e.Type
		}
	}
	if r.MouseId == id && r.Reason == "trap" {
		return Trap
	}
	return Unknown
}

// evacuation returns the coins a log line says the mouse delivered, or -1.
func evacuation(lines []string) int {
	for _, msg := range lines {
		if m := evacRe.FindStringSubmatch(msg); m != nil {
			n, _ := strconv.Atoi(m[1])
			return n
		}
	}
	return -1
}

// score is the team log's running total: evacuations and penalties
// change it, and kill lines state it outright.
func score(logs []Log) int {
	s := 0
	for _, l := range logs {
		if m := totalRe.FindStringSubmatch(l.Message); m != nil {
			s, _ = strconv.Atoi(m[1])
		} else if m := plusRe.FindStringSubmatch(l.Message); m != nil &&
			strings.Contains(l.Message, "evacuated") {
			n, _ := strconv.Atoi(m[1])
			s += n
		} else if m := penRe.FindStringSubmatch(l.Message); m != nil {
			n, _ := strconv.Atoi(m[1])
			s -= n
		}
	}
	return s
}

func perCell(hp map[string]int, cells int) map[string]float64 {
	out := map[string]float64{}
	if cells == 0 {
		return out
	}
	for k, v := range hp {
		out[k] = math.Round(float64(v)/float64(cells)*1000) / 1000
	}
	return out
}

func ptr(n int) *int { return &n }

func round1(r float64) float64 { return math.Round(r*10) / 10 }
