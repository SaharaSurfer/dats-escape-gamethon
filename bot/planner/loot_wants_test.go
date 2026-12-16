package planner

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func TestAMouseWithEverythingPassesAnUnknownBag(t *testing.T) {
	var full game.DtoMouse
	full.Equipment.Armor, full.Equipment.Belt = 1, 1
	full.Equipment.Boots, full.Equipment.Cap = 1, 1
	full.Pocket.Coins = coinCapacity + beltBonus
	full.Pocket.Cheese = cheeseCapacity + beltBonus
	if wants(full, game.DtoLootBag{}) {
		t.Fatal("a mouse that can carry no more wants an unknown bag")
	}
	lacks := full
	lacks.Equipment.Cap = 0
	if !wants(lacks, game.DtoLootBag{}) {
		t.Fatal("a mouse without a cap passes a bag that may hold one")
	}
	if wants(lacks, game.DtoLootBag{Coins: 3}) {
		t.Fatal("a mouse with full pockets wants a bag of coins")
	}
}

func TestOnlyABagOnTheWayForAFullCarrierOrInsideRing2(t *testing.T) {
	// D41. The exit lies due south. [450,150] is outside ring 2,
	// [450,250] inside it. Off the way lies 8 cells north, behind the
	// mouse; on the way, 8 cells south. A mouse with no gear can use any
	// bag, and with room for a second piece any cheese. Cheese is taken
	// off the way in every case.
	for i, tc := range []struct {
		at, coins  int
		loot, goal string
	}{
		{150, 0, `"bags":[{"position":[450,142]}]`, "bag"},
		{150, 5, `"bags":[{"position":[450,142]}]`, "exit"},
		{150, 5, `"bags":[{"position":[452,158]}]`, "bag"},
		{250, 0, `"bags":[{"position":[450,242]}]`, "exit"},
		{250, 0, `"bags":[{"position":[452,258]}]`, "bag"},
		{150, 5, `"cheese":[[450,142]]`, "cheese"},
		{250, 0, `"cheese":[[450,242]]`, "cheese"},
	} {
		state := fmt.Sprintf(`{"roundId":"d41-%d","turnNo":1,
			"mice":[{"id":"a","position":[450,%d],"hp":100,"speed":5,
			"pocket":{"cheese":1,"coins":%d}}],%s}`,
			i, tc.at, tc.coins, tc.loot)
		w := model.NewWorld()
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		_, d := Plan(w, nil, 100*time.Millisecond)
		if !strings.HasPrefix(d.Note, "a: "+tc.goal+" ") {
			t.Errorf("at %d with %d coins, %s: note %q, want goal %s",
				tc.at, tc.coins, tc.loot, d.Note, tc.goal)
		}
	}
}

func TestACarrierWithAProvenWayHomeTakesNoBag(t *testing.T) {
	// D41. The exit lies due south of [450,150] and a bag lies on the
	// way, at [452,158]. A mouse with a coin takes it while its way home
	// is unseen; once the whole way is walked floor it goes for no bag.
	// A mouse with no coin takes the bag either way.
	for i, tc := range []struct {
		coins  int
		walked bool
		goal   string
	}{
		{1, false, "bag"},
		{1, true, "out"}, // D44: it walks out over the known way
		{0, true, "bag"},
	} {
		state := fmt.Sprintf(`{"roundId":"d41-home-%d","turnNo":1,
			"mice":[{"id":"a","position":[450,150],"hp":100,"speed":5,
			"pocket":{"cheese":2,"coins":%d}}],
			"bags":[{"position":[452,158]}]}`, i, tc.coins)
		w := model.NewWorld()
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		if tc.walked {
			for y := 150; y < 450; y++ {
				w.Terrain[cell{450, y}] = model.Floor
				w.Walked[cell{450, y}] = true
			}
		}
		_, d := Plan(w, nil, 100*time.Millisecond)
		if !strings.HasPrefix(d.Note, "a: "+tc.goal+" ") {
			t.Errorf("%d coins, way walked %v: note %q, want goal %s",
				tc.coins, tc.walked, d.Note, tc.goal)
		}
	}
}

func TestACarrierWithAKnownWayOutLeavesItsLeader(t *testing.T) {
	// D44. The exit lies due south of [450,150] over walked floor. The
	// leader, with no coin, stands 40 cells north and leads on by frontiers;
	// its mate with coins walks out instead of following it. A mate with
	// no coin follows.
	for i, tc := range []struct {
		coins int
		goal  string
	}{
		{3, "out"},
		{0, "follow"},
	} {
		state := fmt.Sprintf(`{"roundId":"d44-%d","turnNo":1,
			"mice":[{"id":"a","position":[450,110],"hp":100,"speed":5,
			"pocket":{"cheese":2,"coins":0}},
			{"id":"b","position":[450,150],"hp":100,"speed":5,
			"pocket":{"cheese":2,"coins":%d}}]}`, i, tc.coins)
		w := model.NewWorld()
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		for y := 110; y < 450; y++ {
			w.Terrain[cell{450, y}] = model.Floor
			w.Walked[cell{450, y}] = true
		}
		_, d := Plan(w, nil, 100*time.Millisecond)
		if !strings.Contains(d.Note, "b: "+tc.goal+" ") {
			t.Errorf("%d coins: note %q, want b to %s", tc.coins, d.Note, tc.goal)
		}
	}
}
