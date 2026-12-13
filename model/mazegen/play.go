package main

import (
	"bufio"
	"cmp"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
	"github.com/saharasurfer/dats-escape-gamethon/model/dense"
)

//go:embed native/round.cu
var engineSource []byte

const squadSize = 7

// planBudget is the planner's time per decision.
const planBudget = 350 * time.Millisecond

// The binary records match native/round.cu, with no platform-sized fields.
type counters struct {
	Parties, Evacuated, Deaths, Recalls, Delivered, Score, Penalties       int32
	FirstExit, LastExit, LostCoins, Walked, HatchHits, BallHits, Teleports int32
	CapBlocks, GearPicked, SpawnDeaths, HatchDeaths, BallDeaths            int32
	SuccessfulParties, FirstPartyExits                                     int32
}

type frame struct {
	Turn, Party, Cells, Balls, Events, Notes int32
	Mice                                     [squadSize][10]int32
	Moves                                    [squadSize][8]int32
	Stats                                    counters
}

var items = []string{"coin", "cheese", "boots", "belt", "armor", "cap"}
var reasons = []string{"", "invalid", "wall", "spawn", "collision",
	"trap", "teleport", "dead", "recalled", "border"}
var actions = []string{"wait", "move", "turn", "heal", "recall"}
var traps = []string{"", "hatch", "teleport", "ball"}

// A note is a line of the team log; its kinds match native/round.cu.
type note struct{ Kind, Mouse, Pos, Amount, HP, Points int32 }

const (
	spawnDamage = iota
	hatchDamage
	ballDamage
	evacuation
	penalty
)

// message words a note as the server's team log does, so that model/dense
// reads a simulated round's as it reads a live one's.
func (n note) message(id string, p []int) string {
	died := n.HP <= 0
	switch {
	case n.Kind == hatchDamage && died:
		return fmt.Sprintf("mouse %s fell into a hatch at %v and died", id, p)
	case n.Kind == hatchDamage:
		return fmt.Sprintf(
			"mouse %s fell into a hatch at %v and took damage %d (HP %d)",
			id, p, n.Amount, n.HP)
	case n.Kind == ballDamage && died:
		return fmt.Sprintf("mouse %s was crushed by a rolling ball at %v (damage %d)",
			id, p, n.Amount)
	case n.Kind == ballDamage:
		return fmt.Sprintf("mouse %s hit by rolling ball at %v, damage %d (HP %d)",
			id, p, n.Amount, n.HP)
	case n.Kind == spawnDamage && died:
		return fmt.Sprintf("mouse %s died from overstaying in the spawn", id)
	case n.Kind == spawnDamage:
		return fmt.Sprintf("mouse %s took %d spawn damage for overstaying (HP %d)",
			id, n.Amount, n.HP)
	case n.Kind == evacuation:
		return fmt.Sprintf("mouse %s evacuated from centre with %d coin(s) (+%d)",
			id, n.Amount, n.Points)
	}
	return fmt.Sprintf("trip lost %d mice — points penalty %d", n.Amount, n.Points)
}

func encode(out *bufio.Writer, values ...any) error {
	for _, v := range values {
		if err := binary.Write(out, binary.LittleEndian, v); err != nil {
			return err
		}
	}
	return out.Flush()
}
func decode(in io.Reader, values ...any) error {
	for _, v := range values {
		if err := binary.Read(in, binary.LittleEndian, v); err != nil {
			return err
		}
	}
	return nil
}
func (a *arena) initialize(out *bufio.Writer, seed int64, limit int) error {
	h := [7]int32{0x4d5a5232, int32(a.Stride), int32(limit), int32(seed),
		int32(len(a.starts)), int32(len(a.balls))}
	sites, loot := make([]byte, len(a.Pix)), make([]byte, len(a.Pix))
	for p, t := range a.sites {
		sites[p[1]*a.Stride+p[0]] = byte(slices.Index(traps, t))
	}
	for p, k := range a.food {
		loot[p[1]*a.Stride+p[0]] = byte(1 + slices.Index(items, k))
	}
	var starts []int32
	for _, p := range a.starts {
		starts = append(starts, int32(p.Y*a.Stride+p.X))
	}
	var balls [][2]int32
	for _, b := range a.balls {
		balls = append(balls, [2]int32{int32(b.pos[1]*a.Stride + b.pos[0]),
			int32(slices.Index(axes[:], b.dir))})
	}
	return encode(out, h, a.Pix, sites, loot, starts, balls)
}

func mouseID(party int32, slot int) string {
	return fmt.Sprintf("%d-%d", party, slot)
}

// observation reads the game state of frame f and the team log of the
// transition into it.
func (f *frame) observation(in io.Reader, w int, round string,
	prev int32) (game.State, []string, error) {
	s := game.State{TurnNo: int(f.Turn), RoundId: round, Size: []int{w, w}}
	pos := func(p int32) []int { return []int{int(p) % w, int(p) / w} }
	for i, m := range f.Mice {
		if m[1] > 0 {
			s.Mice = append(s.Mice, game.DtoMouse{Id: mouseID(f.Party, i),
				Position: pos(m[0]), Hp: int(m[1]), Facing: faces[m[2]],
				ImmunityTurns: int(m[3]), Speed: 5 + 2*int(m[6]),
				Pocket: game.DtoMousePocket{Coins: int(m[4]), Cheese: int(m[5])},
				Equipment: game.DtoMouseEquipment{Boots: int(m[6]), Belt: int(m[7]),
					Armor: int(m[8]), Cap: int(m[9])}})
		}
		r := f.Moves[i]
		if r[7] != 0 {
			s.Moves = append(s.Moves, game.DtoMoveResult{MouseId: mouseID(prev, i),
				Action: actions[r[0]], Reason: reasons[r[1]], Requested: int(r[2]),
				Steps: int(r[3]), Position: pos(r[4]), Facing: faces[r[5]],
				Alive: r[6] != 0, Completed: r[1] == 0})
		}
	}
	cells := make([][10]int32, f.Cells)
	balls := make([][2]int32, f.Balls)
	events := make([][3]int32, f.Events)
	notes := make([]note, f.Notes)
	if err := decode(in, cells, balls, events, notes); err != nil {
		return s, nil, err
	}
	// A parallel device emits observations in arbitrary scheduling order.
	slices.SortFunc(cells, func(a, b [10]int32) int {
		return cmp.Compare(a[0], b[0])
	})
	slices.SortFunc(balls, func(a, b [2]int32) int {
		return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1]))
	})
	for _, c := range cells {
		p := pos(c[0])
		if c[1] == wall {
			s.Walls = append(s.Walls, p)
			continue
		}
		s.Cells = append(s.Cells, p)
		switch c[2] {
		case 1:
			s.Coins = append(s.Coins, p)
		case 2:
			s.Cheese = append(s.Cheese, p)
		}
		if c[9] != 0 {
			s.Bags = append(s.Bags, game.DtoLootBag{Position: p, Coins: int(c[3]),
				Cheese: int(c[4]), Boots: int(c[5]), Belt: int(c[6]),
				Armor: int(c[7]), Cap: int(c[8])})
		}
	}
	for _, b := range balls {
		s.Traps = append(s.Traps, game.DtoVisibleTrap{
			Type: "ball", Position: pos(b[0]),
			Facing: faces[b[1]], Active: true})
	}
	for _, e := range events {
		s.TrapEvents = append(s.TrapEvents, game.DtoTrapEvent{Type: traps[e[0]],
			Position: pos(e[1]), MouseId: mouseID(prev, int(e[2]))})
	}
	var log []string
	for _, n := range notes {
		log = append(log, n.message(mouseID(prev, int(n.Mouse)), pos(n.Pos)))
	}
	return s, log, nil
}

func sendOrders(out *bufio.Writer, w int, f *frame, cmd game.Moves) error {
	var orders [squadSize][13]int32
	for i := range orders {
		o := &orders[i]
		o[2] = -1
		for _, c := range cmd.Mice {
			if c.Id != mouseID(f.Party, i) {
				continue
			}
			o[0] = 1
			o[1] = int32(c.Heal)
			o[2] = int32(slices.Index(faces[:], c.Facing))
			if c.Target != "" || c.Boost || (c.Facing != "" && o[2] < 0) {
				o[3] = 1
			}
			for _, k := range c.Equip {
				if j := slices.Index(items, k); j >= 2 {
					o[4] |= 1 << j
				}
			}
			o[5] = int32(len(c.Path))
			previous := cell{int(f.Mice[i][0]) % w, int(f.Mice[i][0]) / w}
			for j, p := range c.Path {
				if j >= 7 || len(p) != 2 ||
					abs(p[0]-previous[0])+abs(p[1]-previous[1]) != 1 {
					o[3] = 1
					break
				}
				previous = cell(p)
				o[6+j] = -1
				if p[0] >= 0 && p[0] < w && p[1] >= 0 && p[1] < w {
					o[6+j] = int32(p[1]*w + p[0])
				}
			}
		}
	}
	var recall int32
	if cmd.Recall {
		recall = 1
	}
	return encode(out, recall, orders)
}

// A recorded nextTurnIn is measured at receipt. Reserve the recorded send time.
func deadlines(file string) (map[int]time.Duration, time.Duration, error) {
	cut := map[int]time.Duration{}
	if file == "" {
		return cut, 1500 * time.Millisecond, nil
	}
	_, turns, err := contracts.ReadRecording(file)
	if err != nil {
		return nil, 0, err
	}
	var samples []time.Duration
	for _, t := range turns {
		var s game.State
		if err = json.Unmarshal(t.State, &s); err != nil {
			return nil, 0, err
		}
		if s.NextTurnIn <= 0 {
			continue
		}
		d := time.Duration(float64(s.NextTurnIn)*float64(time.Second) -
			t.SendMs*float64(time.Millisecond))
		cut[s.TurnNo] = d
		samples = append(samples, d)
	}
	if len(samples) == 0 {
		return nil, 0, fmt.Errorf("no deadlines in %s", file)
	}
	slices.Sort(samples)
	return cut, samples[len(samples)/2], nil
}

// result is the outcome of a round. It depends only on the build, preset,
// map, turn limit and deadlines, never on the machine's speed or load.
type result struct {
	Seed                                        int64
	Preset                                      string
	Turns, Alive, ClosestSteps, MissedDeadlines int
	counters
	// Dense is the dense numbers model/dense counts from the round's
	// recording and team log, as for a live round.
	Dense dense.Round
}

// play runs a round. Decisions run on a simulated clock: each one takes
// exactly budget, so a turn is lost when budget reaches the turn's deadline,
// however long the planner really took. The measured planning times go to
// stderr. With record set, the round is written there as a recording of
// server "sim", its arena's traps on the first turn, and its team log.
func (a *arena) play(seed int64, name string, p planner.Preset, limit int,
	budget time.Duration, engine, timing, record string,
	dist []int) (r result, err error) {
	cuts, median, err := deadlines(timing)
	if err != nil {
		return r, err
	}
	start := time.Now()
	// A rerun of the same map is another round, not the same one resumed.
	id := fmt.Sprintf("%d-%d-%s-%d", seed, a.Stride, name, start.Unix())
	var rec, teamLog *json.Encoder
	if record != "" {
		if err = os.MkdirAll(record, 0o755); err != nil {
			return r, err
		}
		for _, file := range []struct {
			enc  **json.Encoder
			name string
		}{
			{&rec, contracts.RecordingName("sim", id, start)},
			{&teamLog, contracts.LogName("sim", id)},
		} {
			var f *os.File
			if f, err = os.Create(filepath.Join(record, file.name)); err != nil {
				return r, err
			}
			buf := bufio.NewWriter(f)
			defer func() {
				if ferr := cmp.Or(buf.Flush(), f.Close()); err == nil {
					err = ferr
				}
			}()
			*file.enc = json.NewEncoder(buf)
		}
	}
	// The dense numbers are counted from the lines the round would record,
	// with or without record.
	counter := dense.NewCounter(nil)
	add := func(l contracts.Line) error {
		if err := counter.Add(l); err != nil || rec == nil {
			return err
		}
		return rec.Encode(l)
	}
	err = add(contracts.Line{Header: &contracts.Header{
		Revision: contracts.Revision(), Server: "sim", Round: id,
		Started: start}})
	if err != nil {
		return r, err
	}
	if engine == "" {
		exe, err := os.Executable()
		if err != nil {
			return r, err
		}
		engine = exe + ".arena"
		if _, err = os.Stat(engine); os.IsNotExist(err) {
			tmp, err := os.MkdirTemp("", "maze-cpu-")
			if err != nil {
				return r, err
			}
			defer func() { _ = os.RemoveAll(tmp) }()
			src := filepath.Join(tmp, "round.cc")
			if err = os.WriteFile(src, engineSource, 0600); err != nil {
				return r, err
			}
			engine = filepath.Join(tmp, "round")
			cc := exec.Command("c++", "-std=c++17", "-O2", src, "-o", engine)
			cc.Stderr = os.Stderr
			if err = cc.Run(); err != nil {
				return r, err
			}
		}
	}
	proc := exec.Command(engine)
	proc.Stderr = os.Stderr
	pipe, err := proc.StdinPipe()
	if err != nil {
		return r, err
	}
	stdout, err := proc.StdoutPipe()
	if err != nil {
		return r, err
	}
	if err = proc.Start(); err != nil {
		return r, err
	}
	defer func() {
		_ = pipe.Close()
		if proc.ProcessState == nil {
			_ = proc.Process.Kill()
			_ = proc.Wait()
		}
	}()
	out := bufio.NewWriter(pipe)
	in := bufio.NewReader(stdout)
	if err = a.initialize(out, seed, limit); err != nil {
		return r, err
	}
	world := model.NewWorld()
	// The recording's arrival times follow the simulated clock.
	clock := start
	prev := int32(1)
	var planMS []float64
	late, active, closest := 0, 0, len(dist)
	var f frame
	for turn := 1; turn <= limit+1; turn++ {
		if err = decode(in, &f); err != nil {
			return r, err
		}
		if int(f.Turn) != turn || f.Cells < 0 || int(f.Cells) > len(dist) ||
			f.Balls < 0 || int(f.Balls) > len(a.balls) || f.Events < 0 ||
			int(f.Events) > squadSize*(len(a.balls)+2) || f.Notes < 0 ||
			int(f.Notes) > squadSize*(len(a.balls)+4)+1 {
			return r, fmt.Errorf("invalid arena frame %d", turn)
		}
		s, messages, err := f.observation(in, a.Stride, id, prev)
		if err != nil {
			return r, err
		}
		prev = f.Party
		// The transition's team log arrives with the state it leads to.
		for _, msg := range messages {
			l := dense.Log{Message: msg, Time: clock}
			counter.Log(l)
			if teamLog != nil {
				if err = teamLog.Encode(l); err != nil {
					return r, err
				}
			}
		}
		for _, m := range s.Mice {
			d := dist[m.Position[1]*a.Stride+m.Position[0]]
			if d >= 0 {
				closest = min(closest, d)
			}
		}
		if turn > limit {
			// The final state takes no moves; it shows the last turn's deaths.
			active = len(s.Mice)
			raw, err := json.Marshal(s)
			if err != nil {
				return r, err
			}
			last := contracts.Turn{Received: clock, State: raw}
			if err = add(contracts.Line{Turn: &last}); err != nil {
				return r, err
			}
			break
		}
		cut, ok := cuts[turn]
		if !ok {
			cut = median
		}
		s.NextTurnIn = float32(max(0, cut.Seconds()))
		tick := time.Now()
		raw, err := json.Marshal(s)
		if err != nil {
			return r, err
		}
		if err = world.Update(raw); err != nil {
			return r, err
		}
		moves, debug := planner.Plan(world, p, budget)
		planMS = append(planMS, float64(time.Since(tick))/float64(time.Millisecond))
		if budget >= cut {
			late++
			moves = game.Moves{RoundId: id, TurnNo: turn}
		}
		world.RecordMoves(moves)
		t := contracts.Turn{Received: clock, State: raw,
			PlanMs: planMS[len(planMS)-1], Preset: name}
		if turn == 1 {
			t.Hidden = a.hidden()
		}
		if t.Moves, err = json.Marshal(moves); err != nil {
			return r, err
		}
		if t.Debug, err = json.Marshal(debug); err != nil {
			return r, err
		}
		if err = add(contracts.Line{Turn: &t}); err != nil {
			return r, err
		}
		clock = clock.Add(cut)
		if err = sendOrders(out, a.Stride, &f, moves); err != nil {
			return r, err
		}
	}
	if err = proc.Wait(); err != nil {
		return r, err
	}
	slices.Sort(planMS)
	if f.Stats.Evacuated > 0 {
		closest = 0
	}
	err = json.NewEncoder(os.Stderr).Encode(struct {
		PlanP50ms, PlanP95ms, PlanMaxms, Seconds float64
	}{planMS[limit/2], planMS[(limit-1)*95/100], planMS[limit-1],
		time.Since(start).Seconds()})
	numbers := counter.Round()
	// The round id carries the wall clock; the result stays deterministic.
	numbers.Round = ""
	return result{seed, name, limit, active, closest, late, f.Stats, numbers}, err
}
