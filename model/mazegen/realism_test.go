package main

import (
	"math"
	"slices"
	"testing"
)

// surveyed is the census of three full-size maps from each generator.
func surveyed(t *testing.T, fitted bool) census {
	t.Helper()
	c := census{trapGap: 7, laneGap: 7}
	for seed := int64(1); seed <= 3; seed++ {
		c.add(populate(generate(823, seed, fitted), seed, true))
	}
	return c
}

func near(t *testing.T, name string, got, want, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance*want {
		t.Errorf("%s = %.3f, want %.3f ± %.0f%%", name, got, want, 100*tolerance)
	}
}

// Rule 1: the fitted generator reproduces the research's lattice: a pillar
// cell is floor only beside two open passages, a third of the time there,
// and rooms have a mean degree near the observed 2.43.
func TestFittedMaze(t *testing.T) {
	c := surveyed(t, true)
	near(t, "pillar floor beside open passages",
		float64(c.pillarOpen[0])/float64(c.pillarOpen[1]), pillarFloor, 0.05)
	if c.floors[2] != c.pillarOpen[0] {
		t.Errorf("%d pillar cells are floor, %d of them beside open passages",
			c.floors[2], c.pillarOpen[0])
	}
	rooms, sum := 0, 0
	for k, n := range c.degrees {
		rooms += n
		sum += k * n
	}
	near(t, "mean room degree", float64(sum)/float64(rooms), 2.43, 0.03)
	if c.degrees[0] != 0 {
		t.Errorf("%d interior rooms are closed on all sides", c.degrees[0])
	}
}

// Rule 2: a trap-free 5×5 square around every hatch and teleport, none within
// 2 of a ball lane, and lanes at least 5 apart.
func TestTrapSpacing(t *testing.T) {
	for _, fitted := range []bool{true, false} {
		c := surveyed(t, fitted)
		if c.trapGap < 3 || c.nearLane != 0 || c.laneGap < 5 {
			t.Errorf("fitted %v: closest traps %d, traps by a lane %d, closest lanes %d",
				fitted, c.trapGap, c.nearLane, c.laneGap)
		}
		total := 0
		for _, n := range c.hatches {
			total += n
		}
		if total == 0 || c.hatches[zoneOuter]+c.teleports[zoneOuter] != 0 {
			t.Errorf("fitted %v: %d hatches, %d traps in the outer zone", fitted,
				total, c.hatches[zoneOuter]+c.teleports[zoneOuter])
		}
	}
}

// Rule 3 (teleport landings) is an engine rule: teleportLandings in
// native/round_test.cpp, run by TestRoundRules.

// Rule 4: ball lanes of length 7–72 with a median of 13, as many as wanted.
func TestLaneLengths(t *testing.T) {
	for _, fitted := range []bool{true, false} {
		c := surveyed(t, fitted)
		slices.Sort(c.lanes)
		n := len(c.lanes)
		if n != c.balls || c.balls != c.target || n == 0 {
			t.Fatalf("fitted %v: %d lanes for %d balls, %d wanted", fitted, n,
				c.balls, c.target)
		}
		if c.lanes[0] < 7 || c.lanes[n-1] > 72 || c.lanes[n/2] != 13 {
			t.Errorf("fitted %v: lane lengths %d / %d / %d", fitted, c.lanes[0],
				c.lanes[n/2], c.lanes[n-1])
		}
	}
}

// Rule 5: cheese and coins at the measured density by zone, no hatch under
// either.
func TestLootByZone(t *testing.T) {
	c := surveyed(t, true)
	// The inner ring holds about 7,000 floor cells a map, the others far more.
	tolerance := [zones]float64{zoneInner: 0.1, zoneInnerRing: 0.3,
		zoneMiddle: 0.05, zoneOuter: 0.15}
	for z := zoneInner; z <= zoneOuter; z++ {
		floor := float64(c.zoneFloor[z]) / 1000
		near(t, zoneNames[z]+" cheese", float64(c.cheese[z])/floor,
			lootDensity[z][0], tolerance[z])
		near(t, zoneNames[z]+" coins", float64(c.coins[z])/floor,
			lootDensity[z][1], tolerance[z])
	}
	if c.hatchOnLoot != 0 {
		t.Errorf("%d hatches under a coin or cheese", c.hatchOnLoot)
	}
}
