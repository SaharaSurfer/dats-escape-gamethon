package planner

import (
	"fmt"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func TestPortalFiveFromSpawn(t *testing.T) {
	w := model.NewWorld()
	w.State.RoundId = t.Name()
	w.State.Coins = [][]int{{100, 449, 1}, {106, 450, 1}}
	for i := 0; i < 5; i++ {
		w.State.Mice = append(w.State.Mice, game.DtoMouse{
			Id: fmt.Sprint(i), Hp: 100, Speed: 5, Position: []int{100, 450},
		})
	}
	presets, err := LoadPresets("../presets.json")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for turn := 1; turn <= 4; turn++ {
		w.State.TurnNo = turn
		moves, _ := Plan(w, presets["default"], time.Second)
		ends := map[cell]bool{}
		for _, cmd := range moves.Mice {
			if len(cmd.Path) == 0 || len(cmd.Path) > 5 || cmd.Target != "" {
				t.Fatalf("turn %d: unexpected command %+v", turn, cmd)
			}
			end := cell(cmd.Path[len(cmd.Path)-1])
			if end[1] != 450 || ends[end] {
				t.Fatalf("turn %d: split squad or contested stop %v", turn, end)
			}
			ends[end] = true
			for i, m := range w.State.Mice {
				if m.Id != cmd.Id {
					continue
				}
				w.State.Mice[i].Position = []int{end[0], end[1]}
				if end == (cell{106, 450}) && !found {
					found = true
					w.State.Mice[i].Pocket.Coins++
					w.State.Coins = w.State.Coins[:1]
				}
			}
		}
		minX, maxX := 1000, 0
		for _, m := range w.State.Mice {
			minX = min(minX, m.Position[0])
			maxX = max(maxX, m.Position[0])
		}
		if len(ends) != 5 || maxX-minX > 4 || minX <= 100+(turn-1)*3 {
			t.Fatalf("turn %d: endpoints %v, range %d..%d", turn, ends, minX, maxX)
		}
	}
	if !found {
		t.Fatal("squad passed the coin without picking it up")
	}
}

func TestPortalRegroupsAfterTeleport(t *testing.T) {
	w := model.NewWorld()
	w.State.RoundId = t.Name()
	for i, x := range []int{120, 119, 118, 117, 105} {
		w.State.Mice = append(w.State.Mice, game.DtoMouse{
			Id: fmt.Sprint(i), Hp: 100, Speed: 5, Position: []int{x, 450},
		})
	}
	moves, _ := planPortal(w, nil)
	for _, cmd := range moves.Mice {
		if cmd.Id == "0" && len(cmd.Path) > 0 {
			t.Fatal("leader left the tail")
		}
		if cmd.Id == "4" && len(cmd.Path) == 5 &&
			cell(cmd.Path[4]) == (cell{110, 450}) {
			return
		}
	}
	t.Fatalf("tail did not close the gap: %+v", moves)
}

func TestPortalStopsOnSoloLoot(t *testing.T) {
	w := model.NewWorld()
	w.State.RoundId = t.Name()
	w.State.Mice = []game.DtoMouse{{Id: "m", Hp: 100, Position: []int{100, 450}}}
	w.State.Boots = [][]int{{103, 450}}
	moves, _ := planPortal(w, nil)
	if moves.Recall || len(moves.Mice) != 1 || len(moves.Mice[0].Path) != 3 {
		t.Fatalf("want to finish on the boots: %+v", moves)
	}
}

func TestPortalDash(t *testing.T) {
	m := game.DtoMouse{Id: "m", Hp: 40, Speed: 5, Facing: "right",
		Position: []int{440, 450}}
	e := game.DtoEnemyMouse{Id: "e", Hp: 100, Position: []int{449, 450},
		SeenBy: []string{"m"}}
	for _, tc := range []struct {
		name                         string
		x, cheese, cooldown, targetX int
		seen, dash, boost            bool
	}{
		{"eight", 440, 0, 0, 449, true, true, false},
		{"eleven", 437, 1, 0, 449, true, true, true},
		{"no cheese", 437, 0, 0, 449, true, false, false},
		{"cooldown", 440, 1, 1, 449, true, false, false},
		{"ally sight", 440, 1, 0, 449, false, false, false},
		{"one walk from exit", 438, 0, 0, 446, true, true, false},
		{"ordinary exit first", 444, 1, 0, 447, true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m.Position[0], m.Pocket.Cheese, m.DashCooldown = tc.x, tc.cheese, tc.cooldown
			e.Position[0] = tc.targetX
			e.SeenBy = []string{"m"}
			if !tc.seen {
				e.SeenBy = []string{"ally"}
			}
			cmd, end := portalEntry(grid{}, m, []game.DtoEnemyMouse{e}, nil)
			dash := cmd != nil && cmd.Target != ""
			if dash != tc.dash {
				t.Fatalf("unexpected command %+v", cmd)
			}
			if dash && (cmd.Boost != tc.boost || end[0]+1 != tc.targetX ||
				cell(cmd.Path[len(cmd.Path)-1]) != cell(e.Position) ||
				cell(cmd.Path[len(cmd.Path)-2]) != end) {
				t.Fatalf("invalid dash %+v with landing %v", cmd, end)
			}
			if tc.name == "ordinary exit first" && (cmd == nil || !game.InExit(end[:])) {
				t.Fatal("missed immediate evacuation on foot")
			}
		})
	}
}

func TestPortalSeparateEntries(t *testing.T) {
	w := model.NewWorld()
	w.State.RoundId = t.Name()
	for i := 0; i < 5; i++ {
		w.State.Mice = append(w.State.Mice, game.DtoMouse{
			Id: fmt.Sprint(i), Hp: 45, Position: []int{446, 450},
			Pocket: game.DtoMousePocket{Cheese: 1},
		})
	}
	moves, _ := planPortal(w, nil)
	ends := map[cell]bool{}
	for _, cmd := range moves.Mice {
		if len(cmd.Path) == 0 {
			t.Fatalf("expected evacuation, got %+v", cmd)
		}
		end := cell(cmd.Path[len(cmd.Path)-1])
		if !game.InExit(end[:]) || ends[end] {
			t.Fatalf("invalid stop %v", end)
		}
		ends[end] = true
	}
	if len(ends) != 5 {
		t.Fatalf("evacuated %d/5", len(ends))
	}
}
