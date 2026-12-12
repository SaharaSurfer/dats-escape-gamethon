// Package an holds per-round derived views shared by the lead analyst's tools:
// terrain union with first-seen turn, loot memory, our mice's traversals,
// and hatch/teleport events.
package an

import (
	"ra/rec"
)

type Loot uint8

const (
	Unseen Loot = iota // cell never seen
	Empty              // seen floor with nothing on it
	Coin
	Cheese
	Bag
)

func (l Loot) String() string {
	return [...]string{"unseen", "empty", "coin", "cheese", "bag"}[l]
}

// Terrain union over the round: cell -> (isFloor, turn first seen).
type Seen struct {
	Floor bool
	Turn  int
}

// Traversal is one mouse's actual walk on one turn (reconstructed from the
// command sent on turn T and the result in frame T+1).
type Traversal struct {
	Turn    int // decision turn T (command turn)
	MouseID string
	From    rec.Cell
	Cells   []rec.Cell // cells entered, in order (path[0:steps]); last = result position unless teleport
	Result  *rec.MoveResult
	Reason  string
}

// Hatch event: a hatch fired under one of our mice.
type HatchEvent struct {
	Turn     int // decision turn (processing turn); frame Turn+1 reports it
	MouseID  string
	Cell     rec.Cell
	Source   string // "move" (reason trap), "log" (log line only, e.g. standing on it), "both"
	Died     bool
	Absorbed bool // cap
	Standing bool // no move result with trap: mouse started the turn on it
}

type TeleportEvent struct {
	Turn     int
	MouseID  string
	Entrance rec.Cell
	Landing  rec.Cell
}

// Index gives O(1) frame lookup by turn.
type Index struct {
	R       *rec.Round
	ByTurn  map[int]*rec.Frame
	Terrain map[rec.Cell]Seen
}

func NewIndex(r *rec.Round) *Index {
	ix := &Index{R: r, ByTurn: map[int]*rec.Frame{}, Terrain: map[rec.Cell]Seen{}}
	for _, fr := range r.Frames {
		ix.ByTurn[fr.TurnNo] = fr
		for _, c := range fr.State.Cells {
			if _, ok := ix.Terrain[c]; !ok {
				ix.Terrain[c] = Seen{true, fr.TurnNo}
			}
		}
		for _, c := range fr.State.Walls {
			if _, ok := ix.Terrain[c]; !ok {
				ix.Terrain[c] = Seen{false, fr.TurnNo}
			}
		}
	}
	return ix
}

// Traversals reconstructs every executed walk. A result in frame N belongs to
// the command sent on turn N-1. Mice without a result but with a changed
// position (teleport while waiting, dropped command) are reported with
// Reason "nores" and Cells = nil.
func (ix *Index) Traversals() []Traversal {
	var out []Traversal
	for _, fr := range ix.R.Frames {
		prev := ix.ByTurn[fr.TurnNo-1]
		if prev == nil {
			continue
		}
		pos := map[string]rec.Cell{}
		for _, m := range prev.State.Mice {
			pos[m.ID] = m.Position
		}
		cmd := map[string]rec.CmdMouse{}
		for _, c := range prev.Command.Mice {
			cmd[c.ID] = c
		}
		done := map[string]bool{}
		for i := range fr.State.Moves {
			res := &fr.State.Moves[i]
			done[res.MouseID] = true
			from, ok := pos[res.MouseID]
			if !ok {
				continue
			}
			t := Traversal{Turn: prev.TurnNo, MouseID: res.MouseID, From: from, Result: res, Reason: res.Reason}
			c := cmd[res.MouseID]
			n := res.Steps
			if n > len(c.Path) {
				n = len(c.Path)
			}
			if res.Action == "move" || res.Action == "dash" || res.Action == "" {
				t.Cells = append(t.Cells, c.Path[:n]...)
			}
			out = append(out, t)
		}
		for _, m := range fr.State.Mice {
			if done[m.ID] {
				continue
			}
			from, ok := pos[m.ID]
			if ok && from != m.Position {
				out = append(out, Traversal{Turn: prev.TurnNo, MouseID: m.ID, From: from, Reason: "nores"})
			}
		}
	}
	return out
}

// Hatches lists hatch firings from move results (reason trap, no ball
// trapEvent for that mouse) merged with team-log lines.
func (ix *Index) Hatches() []HatchEvent {
	var out []HatchEvent
	hasLogs := len(ix.R.Logs) > 0
	for _, fr := range ix.R.Frames {
		seen := map[string]int{} // mouseID -> index in out for this frame
		ballMouse := map[string]bool{}
		for _, e := range fr.State.TrapEvents {
			ballMouse[e.MouseID] = true
		}
		for _, l := range fr.Logs {
			if l.Has("rolling ball") {
				ballMouse[l.MouseID()] = true
			}
		}
		for _, res := range fr.State.Moves {
			if res.Reason != "trap" {
				continue
			}
			if ballMouse[res.MouseID] {
				continue
			}
			if hasLogs {
				// with logs, only accept a trap result the log confirms as a hatch
				ok := false
				for _, l := range fr.Logs {
					if l.MouseID() == res.MouseID && (l.Has("fell into a hatch") || l.Has("absorbing hatch trap")) {
						ok = true
					}
				}
				if !ok {
					continue
				}
			}
			seen[res.MouseID] = len(out)
			out = append(out, HatchEvent{Turn: fr.TurnNo - 1, MouseID: res.MouseID, Cell: res.Position, Source: "move", Died: !res.Alive})
		}
		for _, l := range fr.Logs {
			hatch := l.Has("fell into a hatch") || l.Has("absorbing hatch trap")
			if !hatch {
				continue
			}
			cs := l.Cells()
			if len(cs) == 0 {
				continue
			}
			id := l.MouseID()
			if i, ok := seen[id]; ok && out[i].Cell == cs[0] {
				out[i].Source = "both"
				out[i].Absorbed = l.Has("absorbing")
				out[i].Died = out[i].Died || l.Has("and died")
				continue
			}
			out = append(out, HatchEvent{Turn: fr.TurnNo - 1, MouseID: id, Cell: cs[0], Source: "log", Died: l.Has("and died"), Absorbed: l.Has("absorbing"), Standing: true})
		}
	}
	return out
}

// Teleports from the team log ("teleported [a] -> [b]").
func (ix *Index) Teleports() []TeleportEvent {
	var out []TeleportEvent
	for _, fr := range ix.R.Frames {
		for _, l := range fr.Logs {
			if !l.Has("teleported") {
				continue
			}
			cs := l.Cells()
			if len(cs) != 2 {
				continue
			}
			out = append(out, TeleportEvent{Turn: fr.TurnNo - 1, MouseID: l.MouseID(), Entrance: cs[0], Landing: cs[1]})
		}
	}
	return out
}

// LootAt returns a per-turn loot memory: call Step(frame) in order, then
// Status(cell) gives what was last seen on the cell (Unseen if never seen).
type LootMemory struct {
	status map[rec.Cell]Loot
	turn   map[rec.Cell]int
}

func NewLootMemory() *LootMemory {
	return &LootMemory{status: map[rec.Cell]Loot{}, turn: map[rec.Cell]int{}}
}

func (m *LootMemory) Step(fr *rec.Frame) {
	st := &fr.State
	for _, c := range st.Cells {
		m.status[c] = Empty
		m.turn[c] = fr.TurnNo
	}
	for _, c := range st.Coins {
		m.status[c] = Coin
	}
	for _, c := range st.Cheese {
		m.status[c] = Cheese
	}
	for _, b := range st.Bags {
		m.status[b.Position] = Bag
	}
}

func (m *LootMemory) Status(c rec.Cell) (Loot, int) { return m.status[c], m.turn[c] }

func Neighbours(c rec.Cell) [4]rec.Cell {
	return [4]rec.Cell{{c[0] + 1, c[1]}, {c[0] - 1, c[1]}, {c[0], c[1] + 1}, {c[0], c[1] - 1}}
}
