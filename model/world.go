// Package model tracks observed terrain and predicts ordinary squad movement.
package model

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model/belief"
)

type Cell [2]int

type Terrain uint8

const (
	Unknown Terrain = iota
	Floor
	Wall
)

type StationaryTrap struct {
	Type      string
	FiredTurn int
	// crush: a fatal trap stop with no trap event, the only sign of this
	// hatch. A ball crush looks the same; dropBallCrushes tells them apart.
	crush bool
	// enemy: a teleport known only from an enemy's walked path (thrownFrom).
	enemy bool
}

func (t StationaryTrap) Active(turn int) bool {
	// Round 18510-1e793d: hatches fired five turns apart.
	return turn >= t.FiredTurn+5
}

// State is the latest arena. Terrain also retains cells outside current vision.
type World struct {
	State   game.State
	Terrain map[Cell]Terrain
	Walked  map[Cell]bool
	Traps   map[Cell]StationaryTrap
	// Throws holds, by teleport entrance, every cell it has thrown a mouse
	// of ours to this round. A restart replays the round's recordings into
	// a new World, so it keeps them (ticket 28: in round 18653 the bot
	// restarted on turn 335).
	Throws map[Cell][]Cell
	Balls  []BallTrack
	// Belief is the predicted map, nil while the state gives no size.
	Belief *belief.Belief
	// lanes keeps every ball line seen this round (lanes.go).
	lanes []laneRecord
	// Items holds the coin, cheese or bag last seen on each cell.
	Items   map[Cell]string
	command game.Moves
	// FirstSeen stores the first observed position in each current mouse life.
	FirstSeen map[string]Cell
}

func NewWorld() *World { return &World{} }

// Update replaces the observation and shares unchanged terrain with snapshots.
func (w *World) Update(raw json.RawMessage) error {
	var state game.State
	if err := json.Unmarshal(raw, &state); err != nil {
		return err
	}
	if state.RoundId == "" {
		return fmt.Errorf("arena is missing roundId")
	}
	terrain := w.Terrain
	reset := terrain == nil || state.RoundId != w.State.RoundId ||
		state.TurnNo < w.State.TurnNo
	private := reset
	if reset {
		terrain = make(map[Cell]Terrain)
	}
	for _, layer := range []struct {
		kind   Terrain
		points [][]int
	}{{Floor, state.Cells}, {Wall, state.Walls}} {
		kind := layer.kind
		for _, point := range layer.points {
			if len(point) != 2 {
				return fmt.Errorf("terrain cell must have two coordinates")
			}
			p := Cell(point)
			if terrain[p] != kind {
				if !private {
					terrain = maps.Clone(terrain)
					private = true
				}
				terrain[p] = kind
			}
		}
	}
	first := make(map[string]Cell, len(state.Mice))
	for _, mouse := range state.Mice {
		if len(mouse.Position) != 2 {
			return fmt.Errorf("mouse %s must have two coordinates", mouse.Id)
		}
		p, seen := w.FirstSeen[mouse.Id]
		if reset || !seen {
			p = Cell(mouse.Position)
		}
		first[mouse.Id] = p
	}
	next := World{State: state, Terrain: terrain, FirstSeen: first}
	if !reset {
		next.Walked = w.Walked
		next.Traps = w.Traps
		next.Throws = w.Throws
		next.Balls = w.Balls
		next.Belief = w.Belief
		next.lanes = w.lanes
		next.Items = w.Items
		next.command = w.command
	}
	if err := next.observeTraps(w); err != nil {
		return err
	}
	if err := next.observeWalked(private); err != nil {
		return err
	}
	next.updateBalls(w)
	if next.Belief == nil && len(state.Size) == 2 {
		next.Belief = belief.New(state.Size[0], belief.Embedded())
	}
	if next.Belief != nil {
		next.Belief.Observe(state.Cells, state.Walls)
	}
	next.keepLanes()
	next.dropBallCrushes()
	var seen map[Cell]Terrain // the terrain known before this turn
	if !reset {
		seen = w.Terrain
	}
	next.observeItems(seen)
	*w = next
	return nil
}

// RecordMoves retains the submitted path for the next arena's teleport result.
func (w *World) RecordMoves(cmd game.Moves) {
	if cmd.RoundId == w.State.RoundId && cmd.TurnNo == w.State.TurnNo {
		w.command = cmd
	}
}

// Round 18547: a mouse waiting on a teleport can be thrown with no move
// result. Check the same mouse on consecutive frames at an armed entrance;
// the cell it landed on comes with the answer.
func (w *World) waitingMouseThrown(mouse game.DtoMouse) (Cell, bool) {
	for _, r := range w.State.Moves {
		if r.MouseId == mouse.Id && (r.Action == "move" || r.Action == "dash" ||
			r.Steps > 0 || r.Reason == "teleport") {
			return Cell{}, false
		}
	}
	if w.command.TurnNo+1 == w.State.TurnNo {
		for _, cmd := range w.command.Mice {
			if cmd.Id == mouse.Id && (len(cmd.Path) > 0 || cmd.Target != "") {
				return Cell{}, false
			}
		}
	}
	for _, now := range w.State.Mice {
		if now.Id == mouse.Id {
			to := Cell(now.Position)
			return to, withinThrow(Cell(mouse.Position), to)
		}
	}
	return Cell{}, false
}

// throw records that the teleport on entrance threw a mouse of ours to to.
func (w *World) throw(entrance, to Cell) {
	w.Throws = maps.Clone(w.Throws) // shared with snapshots
	if w.Throws == nil {
		w.Throws = map[Cell][]Cell{}
	}
	w.Throws[entrance] = append(slices.Clip(w.Throws[entrance]), to)
}

func (w *World) observeTraps(prev *World) error {
	found := make(map[Cell]StationaryTrap)
	// Round 18542, decision 22: a hatch under the mouse fires before
	// movement, even when its subsequent walk completes without a trap event.
	if prev.State.RoundId == w.State.RoundId &&
		prev.State.TurnNo+1 == w.State.TurnNo {
		for _, mouse := range prev.State.Mice {
			p := Cell(mouse.Position)
			trap := w.Traps[p]
			if !trap.Active(prev.State.TurnNo) {
				continue
			}
			switch trap.Type {
			case "hatch":
				trap.FiredTurn = prev.State.TurnNo
				found[p] = trap
			case "teleport":
				if to, ok := w.waitingMouseThrown(mouse); ok {
					trap.FiredTurn = prev.State.TurnNo
					trap.enemy = false // it fired under our mouse
					found[p] = trap
					w.throw(p, to)
				}
			}
		}
	}
	balls := make(map[string]bool)
	thrower := make(map[string][]int) // the entrance, by the mouse thrown
	for _, e := range w.State.TrapEvents {
		switch e.Type {
		case "ball":
			balls[e.MouseId] = true
		case "hatch", "teleport":
			if len(e.Position) != 2 {
				return fmt.Errorf("trap event must have two coordinates")
			}
			found[Cell(e.Position)] = StationaryTrap{Type: e.Type,
				FiredTurn: w.State.TurnNo - 1}
			if e.Type == "teleport" {
				thrower[e.MouseId] = e.Position
			}
		}
	}
	for _, r := range w.State.Moves {
		var pos []int
		var kind string
		switch r.Reason {
		case "trap":
			// A ball stops only the mouse it kills: a survivor's trap is
			// a hatch. A death a ball may have dealt is a ball crush.
			if balls[r.MouseId] || !r.Alive && w.ballSwept(prev, r.Position) {
				continue
			}
			kind, pos = "hatch", r.Position
		case "teleport":
			kind, pos = "teleport", w.entrance(prev, r)
			if e, ok := thrower[r.MouseId]; ok {
				pos = e
			}
			if len(pos) == 2 && len(r.Position) == 2 {
				w.throw(Cell(pos), Cell(r.Position))
			}
		default:
			continue
		}
		if len(pos) == 2 {
			if _, explicit := found[Cell(pos)]; !explicit {
				found[Cell(pos)] = StationaryTrap{Type: kind,
					FiredTurn: w.State.TurnNo - 1,
					crush:     kind == "hatch" && !r.Alive}
			}
		}
	}
	for _, e := range w.State.Enemy {
		if len(e.Position) != 2 || slices.ContainsFunc(e.Walked,
			func(p []int) bool { return len(p) != 2 }) {
			return fmt.Errorf("enemy %s cells must have two coordinates", e.Id)
		}
		if c, ok := thrownFrom(e); ok {
			if _, explicit := found[c]; !explicit {
				found[c] = StationaryTrap{Type: "teleport",
					FiredTurn: w.State.TurnNo - 1, enemy: true}
			}
		}
	}
	if len(found) > 0 {
		for cell, trap := range w.Traps {
			if _, updated := found[cell]; !updated {
				found[cell] = trap
			}
		}
		w.Traps = found
	}
	return nil
}

func (w *World) entrance(prev *World, r game.DtoMoveResult) []int {
	if prev.State.RoundId != w.State.RoundId ||
		prev.State.TurnNo+1 != w.State.TurnNo {
		return nil
	}
	if r.Steps == 0 {
		for _, mouse := range prev.State.Mice {
			if mouse.Id == r.MouseId {
				return mouse.Position
			}
		}
	}
	cmd := w.command
	if cmd.RoundId == prev.State.RoundId && cmd.TurnNo == prev.State.TurnNo {
		for _, m := range cmd.Mice {
			if m.Id == r.MouseId && r.Steps > 0 && r.Steps <= len(m.Path) {
				return m.Path[r.Steps-1]
			}
		}
	}
	return nil
}

// UpdateRecorded replays the observed arena and retains its recorded command.
func (w *World) UpdateRecorded(t contracts.Turn) error {
	var cmd game.Moves
	if len(t.Moves) > 0 {
		if err := json.Unmarshal(t.Moves, &cmd); err != nil {
			return err
		}
	}
	if err := w.Update(t.State); err != nil {
		return err
	}
	w.RecordMoves(cmd)
	return nil
}
