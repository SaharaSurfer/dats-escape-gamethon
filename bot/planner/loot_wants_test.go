package planner

import (
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/game"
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
