package model

import (
	"fmt"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// These are sparse, local crops of test-20261212-092035-18556-b24bc5.jsonl.
// Each includes the result of the throw, applied only AFTER querying risk.
func TestRecordedThrowRisk(t *testing.T) {
	for _, tc := range []struct {
		turn              int
		entrance, landing Cell
		mouse             string
		known             bool
		total, floor      int
		phases            [][3]int // current, following, union
	}{
		{696, Cell{315, 424}, Cell{322, 419}, "5c5607a5-9930-4e08-a29a-9326aa7a82e0",
			true, 212, 177, [][3]int{{10, 5, 10}, {5, 9, 13}, {9, 10, 13}, {10, 5, 10}}},
		{801, Cell{268, 411}, Cell{261, 416}, "3740731b-d83e-41b6-a902-e4eb8ebb6d70",
			false, 231, 148, [][3]int{{7, 7, 13}, {7, 9, 13}}},
	} {
		t.Run(fmt.Sprint(tc.turn), func(t *testing.T) {
			file := fmt.Sprintf("testdata/teleport-18556-%d.jsonl", tc.turn)
			_, frames, err := contracts.ReadRecording(file)
			if err != nil {
				t.Fatal(err)
			}
			w := NewWorld()
			checked := false
			for _, frame := range frames {
				if err := w.UpdateRecorded(frame); err != nil {
					t.Fatal(err)
				}
				if w.State.TurnNo != tc.turn {
					continue
				}
				for delay, want := range tc.phases {
					r, ok := w.TeleportLandingRisk(tc.entrance, tc.turn+delay, tc.mouse)
					if ok != tc.known {
						t.Fatalf("known armed entrance = %v", ok)
					}
					if !ok {
						// Diagnostics only: this cell first reveals itself on 802.
						r = w.throwRisk(tc.entrance, tc.turn+delay, tc.mouse)
					}
					got := [3]int{r.Swept, r.SweptNext, r.Either}
					hit := r.Cells[tc.landing]
					if got != want || len(r.Cells) != tc.total || r.KnownFloor != tc.floor ||
						r.KnownEither != r.Either || !hit.KnownFloor ||
						delay == 0 && !hit.Swept || delay == 1 && (hit.Swept || !hit.SweptNext) {
						t.Fatalf("delay %d: sweeps %v, cells %d, floor %d, landing %+v",
							delay, got, len(r.Cells), r.KnownFloor, hit)
					}
				}
				checked = true
			}
			if !checked || w.State.TurnNo != tc.turn+1 ||
				w.Traps[tc.entrance] !=
					(StationaryTrap{Type: "teleport", FiredTurn: tc.turn}) {
				t.Fatal("missing decision or result recording", w.State.TurnNo)
			}
			for _, m := range w.State.Moves {
				if m.MouseId == tc.mouse && m.Reason == "teleport" && !m.Alive &&
					Cell(m.Position) == tc.landing {
					return
				}
			}
			t.Fatal("missing recorded fatal landing")
		})
	}
}

func TestThrowCandidates(t *testing.T) {
	w := NewWorld()
	w.State.Size = []int{15, 15}
	w.State.TurnNo = 20
	at := Cell{4, 5}
	w.Traps = map[Cell]StationaryTrap{at: {Type: "teleport", FiredTurn: 16}}
	w.Terrain = map[Cell]Terrain{{5, 5}: Wall, {12, 11}: Floor}
	w.State.Mice = []game.DtoMouse{{Id: "m", Position: []int{3, 5}}}
	w.State.Enemy = []game.DtoEnemyMouse{{Position: []int{4, 6}}}
	if _, ok := w.TeleportLandingRisk(at, 20, "m"); ok {
		t.Fatal("cooldown")
	}
	r, ok := w.TeleportLandingRisk(at, 21, "m")
	if !ok || !r.Cells[Cell{12, 11}].KnownFloor {
		t.Fatal("inclusive radius")
	}
	for _, c := range []Cell{at, {5, 5}, {4, 6}, {-1, 5}, {4, 15}, {13, 11}} {
		if _, ok := r.Cells[c]; ok {
			t.Fatal("ineligible destination", c)
		}
	}
	for _, c := range []Cell{{6, 5}, {3, 5}} {
		if _, ok := r.Cells[c]; !ok {
			t.Fatal("missing possible landing", c)
		}
	}
}
