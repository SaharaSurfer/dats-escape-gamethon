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
	// A mouse with no coin takes the bag while its way is unseen; once it
	// is known it walks it out too, and the bag, off the floor we know, is
	// not beside it (D44).
	for i, tc := range []struct {
		coins  int
		walked bool
		goal   string
	}{
		{1, false, "bag"},
		{1, true, "out"}, // D44: it walks out over the known way
		{0, false, "bag"},
		{0, true, "out"},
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
	// leader, with no coin, stands 40 cells north; its mate with coins
	// walks out instead of following it, and so does
	// a mate with no coin.
	for i, tc := range []struct {
		coins int
		goal  string
	}{
		{3, "out"},
		{0, "out"},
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

func TestAMouseWithRoomTakesACoinBesideItsKnownWayOut(t *testing.T) {
	// D44. The exit lies due south of [450,165] over walked floor, and a
	// passage we know leads east off it along row 170. The field takes the
	// unseen cells for open, so by it no coin there lies on the way. A
	// mouse with room, with coins or none, takes a coin 10 steps off the
	// known way, walked or only seen, but not one 14 off; one the next
	// hatch kills takes it only over walked floor. A full mouse walks
	// straight out.
	for i, tc := range []struct {
		coins, off, hp int
		walked         bool
		goal           string
	}{
		{3, 10, 100, true, "coin"},
		{0, 10, 100, true, "coin"},
		{3, 10, 100, false, "coin"},
		{3, 14, 100, true, "out"},
		{3, 10, 50, true, "coin"},
		{3, 10, 50, false, "out"},
		{5, 10, 100, true, "out"},
	} {
		state := fmt.Sprintf(`{"roundId":"d44-loot-%d","turnNo":1,
			"mice":[{"id":"a","position":[450,165],"hp":%d,"speed":5,
			"pocket":{"cheese":2,"coins":%d}}],
			"coins":[[%d,170,1]]}`, i, tc.hp, tc.coins, 450+tc.off)
		w := model.NewWorld()
		if err := w.Update(json.RawMessage(state)); err != nil {
			t.Fatal(err)
		}
		for y := 150; y < 450; y++ {
			w.Terrain[cell{450, y}] = model.Floor
			w.Walked[cell{450, y}] = true
		}
		for x := 451; x <= 450+tc.off; x++ {
			w.Terrain[cell{x, 170}] = model.Floor
			w.Walked[cell{x, 170}] = tc.walked
		}
		_, d := Plan(w, nil, 100*time.Millisecond)
		if !strings.HasPrefix(d.Note, "a: "+tc.goal+" ") {
			t.Errorf("%d coins, %d HP, coin %d off, walked %v: note %q, "+
				"want goal %s", tc.coins, tc.hp, tc.off, tc.walked, d.Note,
				tc.goal)
		}
	}
}
