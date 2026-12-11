package planner

import (
	"math"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func raidWorld(mice ...game.DtoMouse) *model.World {
	w := model.NewWorld()
	w.State = game.State{RoundId: "raid", TurnNo: 1, Mice: mice}
	w.Terrain = map[cell]model.Terrain{}
	return w
}

func raidMouse(id string, x, y int) game.DtoMouse {
	return game.DtoMouse{Id: id, Position: []int{x, y},
		Hp: 100, Speed: 5, Facing: "right"}
}

func TestRaiderPatrolCompletesClockwiseLap(t *testing.T) {
	w := raidWorld(raidMouse("a", 892, 455), raidMouse("b", 892, 454),
		raidMouse("c", 892, 453))
	// The observed annulus, with a solid wall on either side.
	for x := 15; x <= 895; x++ {
		for y := 15; y <= 895; y++ {
			r := math.Hypot(float64(x-455), float64(y-455))
			switch {
			case r >= 435 && r < 440:
				w.Terrain[cell{x, y}] = model.Floor
			case r >= 433 && r < 442:
				w.Terrain[cell{x, y}] = model.Wall
			}
		}
	}
	presets, err := LoadPresets("../presets.json")
	if err != nil {
		t.Fatal(err)
	}
	angle := 0.0
	for turn := 1; turn <= 1100; turn++ {
		w.State.TurnNo = turn
		moves, _ := Plan(w, presets["RAIDER"], time.Second)
		occupied := map[cell]bool{}
		for i := range w.State.Mice {
			m := &w.State.Mice[i]
			at := cell(m.Position)
			for _, cmd := range moves.Mice {
				if cmd.Id == m.Id {
					if len(cmd.Path) > m.Speed {
						t.Fatalf("overspeed %+v", cmd)
					}
					for _, point := range cmd.Path {
						n := cell(point)
						if w.Terrain[n] != model.Floor || manhattan(at, n) != 1 {
							t.Fatalf("invalid patrol step %v -> %v", at, n)
						}
						at = n
					}
				}
			}
			if occupied[at] {
				t.Fatalf("duplicate destination %v", at)
			}
			occupied[at] = true
			if i == 0 {
				b := math.Atan2(float64(at[1]-455), float64(at[0]-455))
				a := math.Atan2(float64(m.Position[1]-455), float64(m.Position[0]-455))
				angle += math.Remainder(b-a, 2*math.Pi)
			}
			m.Position = []int{at[0], at[1]}
		}
		if angle >= 2*math.Pi {
			return
		}
	}
	t.Fatalf("leader only swept %.2f radians", angle)
}

func TestRaiderEngagesPassingEnemyAndRespectsPersonalSight(t *testing.T) {
	w := raidWorld(raidMouse("a", 880, 450), raidMouse("b", 880, 453),
		raidMouse("c", 880, 454))
	e := game.DtoEnemyMouse{Id: "foe", Position: []int{890, 450},
		Hp: 100, Facing: "right", SeenBy: []string{"a"}}
	w.State.Enemy = []game.DtoEnemyMouse{e}
	w.State.Mice[0].Pocket.Cheese = 1
	moves, _ := Plan(w, Preset{"raider": 1}, time.Second)
	var attackers int
	for _, m := range moves.Mice {
		if m.Target != "" {
			attackers++
			if m.Id != "a" || m.Target != "foe" || !m.Boost ||
				len(m.Path) != 10 || cell(m.Path[9]) != cell(e.Position) {
				t.Fatalf("bad dash %+v", m)
			}
		}
	}
	if attackers != 1 {
		t.Fatalf("expected one legal dash, got %+v", moves)
	}
	w.State.Mice[0].DashCooldown = 1
	moves, _ = Plan(w, Preset{"raider": 1}, time.Second)
	for _, m := range moves.Mice {
		if m.Target != "" {
			t.Fatal("cooldown or personal sight ignored")
		}
	}
}

func TestRaiderEvacuatesOneOrTwoSurvivors(t *testing.T) {
	for n := 1; n <= 2; n++ {
		mice := []game.DtoMouse{raidMouse("a", 455, 450), raidMouse("b", 455, 451)}
		w := raidWorld(mice[:n]...)
		w.State.Mice = append(w.State.Mice, game.DtoMouse{Id: "dead"})
		w.State.Enemy = []game.DtoEnemyMouse{{
			Id: "nearby", Position: []int{456, 450}, Hp: 1,
			Facing: "left", SeenBy: []string{"a"}}}
		moves, _ := Plan(w, Preset{"raider": 1}, time.Second)
		if moves.Recall || len(moves.Mice) != n {
			t.Fatal(moves)
		}
		for _, cmd := range moves.Mice {
			if cmd.Target != "" || len(cmd.Path) == 0 ||
				!game.InExit(cmd.Path[len(cmd.Path)-1]) {
				t.Fatalf("wrong evacuation %+v", cmd)
			}
		}
	}
}
