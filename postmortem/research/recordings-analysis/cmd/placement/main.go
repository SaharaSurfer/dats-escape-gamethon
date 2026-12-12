// placement: where coins, cheese, bags, hatches and teleports are placed,
// and how cheese disappears over a round.
//
// go run ./cmd/placement <recordings dir>
package main

import (
	"fmt"
	"math"
	"os"
	"sort"

	"ra/an"
	"ra/rec"
)

type counter map[string]int

func (c counter) add(k string, n int) { c[k] += n }

func keys(m map[string]int) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// lattice class on 823/911 maps: room (both coords mod 4 in {0,3}),
// pillar (both in {1,2}), passage otherwise.
func lattice(c rec.Cell) string {
	a := c[0] % 4
	b := c[1] % 4
	ra := a == 0 || a == 3
	rb := b == 0 || b == 3
	switch {
	case ra && rb:
		return "room"
	case !ra && !rb:
		return "pillar"
	default:
		return "passage"
	}
}

func main() {
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	zoneCount := counter{}   // kind|zone -> distinct cells
	floorZone := counter{}   // zone -> observed floor
	wallNb := counter{}      // kind|nwalls -> count (only cells with all 4 neighbours known)
	latt := counter{}        // kind|class
	perRound := map[string]counter{}
	tpDist := counter{}      // landing distance bucket
	tpGain := []float64{}    // radial gain (positive = toward centre)
	tpUnseen, tpTotal := 0, 0
	// cheese dynamics
	cheeseFate := counter{}
	coinFate := counter{}
	cheeseLife := []int{}
	// density of cheese on newly seen floor by turn bucket
	newFloorByBucket := counter{}
	newCheeseByBucket := counter{}
	newCoinByBucket := counter{}
	newFloorByBucketZone := counter{}
	newCheeseByBucketZone := counter{}
	newCoinByBucketZone := counter{}
	visCheeseByBucket := counter{}
	visFloorByBucket := counter{}
	// enemy pickups
	type lootObs struct {
		first, lastPresent, gone int
		taker                    string
		reappear                 int
	}
	bucket := func(t int) string { return fmt.Sprintf("%03d-%03d", t/150*150, t/150*150+149) }

	for _, r := range rec.Sorted(rounds) {
		ix := an.NewIndex(r)
		pr := counter{}
		perRound[r.ID] = pr
		floor := map[rec.Cell]bool{}
		for c, s := range ix.Terrain {
			if s.Floor {
				floor[c] = true
				floorZone.add(r.Zone(c), 1)
			}
		}
		pr.add("floorSeen", len(floor))
		known := func(c rec.Cell) (int, bool) {
			n := 0
			for _, nb := range an.Neighbours(c) {
				s, ok := ix.Terrain[nb]
				if !ok {
					return 0, false
				}
				if !s.Floor {
					n++
				}
			}
			return n, true
		}
		// baseline wall-neighbour distribution for floor in mid/inner zones
		for c := range floor {
			z := r.Zone(c)
			if z == "mid" || z == "inner" || z == "iring" {
				if n, ok := known(c); ok {
					wallNb.add(fmt.Sprintf("floor|%d", n), 1)
				}
				if r.Size == 823 {
					latt.add("floor|"+lattice(c), 1)
				}
			}
		}
		// distinct loot cells
		seen := map[string]map[rec.Cell]bool{"coin": {}, "cheese": {}, "bag": {}}
		cheeseObs := map[rec.Cell]*lootObs{}
		coinObs := map[rec.Cell]*lootObs{}
		ourPick := map[rec.Cell]int{} // cell -> turn of our pickup (cheese)
		ourPickCoin := map[rec.Cell]int{}
		for _, fr := range r.Frames {
			for _, l := range fr.Logs {
				if l.Has("picked up") && l.Has("cheese (") && !l.Has("from a bag") {
					// "at [x y] picked up 1 cheese"
					if cs := l.Cells(); len(cs) > 0 && l.Has(" cheese (cheese") {
						ourPick[cs[0]] = fr.TurnNo - 1
					}
				}
				if l.Has("picked up 1 coin") && !l.Has("from a bag") {
					if cs := l.Cells(); len(cs) > 0 {
						ourPickCoin[cs[0]] = fr.TurnNo - 1
					}
				}
			}
			b := bucket(fr.TurnNo)
			fb := fmt.Sprintf("fine %03d", fr.TurnNo/30*30)
			vis := map[rec.Cell]bool{}
			for _, c := range fr.State.Cells {
				vis[c] = true
				if ix.Terrain[c].Turn == fr.TurnNo {
					newFloorByBucket.add(b, 1)
					newFloorByBucketZone.add(b+"|"+r.Zone(c), 1)
					if fr.TurnNo < 300 {
						newFloorByBucketZone.add(fb+"|"+r.Zone(c), 1)
					}
				}
			}
			visFloorByBucket.add(b, len(fr.State.Cells))
			visCheeseByBucket.add(b, len(fr.State.Cheese))
			record := func(kind string, c rec.Cell, obs map[rec.Cell]*lootObs, newByBucket, newByBucketZone counter) {
				if !seen[kind][c] {
					seen[kind][c] = true
					zoneCount.add(kind+"|"+r.Zone(c), 1)
					pr.add(kind, 1)
					if z := r.Zone(c); z == "mid" || z == "inner" || z == "iring" {
						if n, ok := known(c); ok {
							wallNb.add(fmt.Sprintf("%s|%d", kind, n), 1)
						}
						if r.Size == 823 {
							latt.add(kind+"|"+lattice(c), 1)
						}
					}
					if ix.Terrain[c].Turn == fr.TurnNo && newByBucket != nil {
						newByBucket.add(b, 1)
						newByBucketZone.add(b+"|"+r.Zone(c), 1)
						if fr.TurnNo < 300 {
							newByBucketZone.add(fmt.Sprintf("fine %03d", fr.TurnNo/30*30)+"|"+r.Zone(c), 1)
						}
					}
				}
				if obs != nil {
					o := obs[c]
					if o == nil {
						o = &lootObs{first: fr.TurnNo}
						obs[c] = o
					} else if o.gone > 0 && o.reappear == 0 {
						o.reappear = fr.TurnNo
					}
					o.lastPresent = fr.TurnNo
				}
			}
			for _, c := range fr.State.Coins {
				record("coin", c, coinObs, newCoinByBucket, newCoinByBucketZone)
			}
			for _, c := range fr.State.Cheese {
				record("cheese", c, cheeseObs, newCheeseByBucket, newCheeseByBucketZone)
			}
			for _, bg := range fr.State.Bags {
				record("bag", bg.Position, nil, nil, nil)
			}
			// disappearance: cell visible, loot absent, previously present and not yet gone
			enemyAt := map[rec.Cell]bool{}
			for _, e := range fr.State.Enemy {
				enemyAt[e.Position] = true
				for _, w := range e.Walked {
					enemyAt[w] = true
				}
			}
			ourAt := map[rec.Cell]bool{}
			for _, m := range fr.State.Mice {
				ourAt[m.Position] = true
			}
			present := map[rec.Cell]bool{}
			for _, c := range fr.State.Cheese {
				present[c] = true
			}
			for c, o := range cheeseObs {
				if o.gone > 0 || present[c] || !vis[c] || o.lastPresent >= fr.TurnNo {
					continue
				}
				o.gone = fr.TurnNo
				gap := fr.TurnNo - o.lastPresent
				switch {
				case ourPick[c] >= o.lastPresent && ourPick[c] < fr.TurnNo || ourAt[c]:
					o.taker = "us"
				case enemyAt[c]:
					o.taker = "enemy-seen-on-cell"
				case gap <= 1:
					o.taker = "vanished-in-sight(no mouse seen)"
				default:
					o.taker = fmt.Sprintf("out-of-sight(gap %s)", gapBucket(gap))
				}
			}
			present = map[rec.Cell]bool{}
			for _, c := range fr.State.Coins {
				present[c] = true
			}
			for c, o := range coinObs {
				if o.gone > 0 || present[c] || !vis[c] || o.lastPresent >= fr.TurnNo {
					continue
				}
				o.gone = fr.TurnNo
				gap := fr.TurnNo - o.lastPresent
				switch {
				case ourPickCoin[c] >= o.lastPresent && ourPickCoin[c] < fr.TurnNo || ourAt[c]:
					o.taker = "us"
				case enemyAt[c]:
					o.taker = "enemy-seen-on-cell"
				case gap <= 1:
					o.taker = "vanished-in-sight(no mouse seen)"
				default:
					o.taker = fmt.Sprintf("out-of-sight(gap %s)", gapBucket(gap))
				}
			}
		}
		for _, o := range cheeseObs {
			if o.gone == 0 {
				cheeseFate.add("still there at last sighting", 1)
			} else {
				cheeseFate.add(o.taker, 1)
				cheeseLife = append(cheeseLife, o.gone-o.first)
			}
			if o.reappear > 0 {
				cheeseFate.add("REAPPEARED after seen gone", 1)
			}
		}
		for _, o := range coinObs {
			if o.gone == 0 {
				coinFate.add("still there at last sighting", 1)
			} else {
				coinFate.add(o.taker, 1)
			}
			if o.reappear > 0 {
				coinFate.add("REAPPEARED after seen gone", 1)
			}
		}
		// hatches
		hs := map[rec.Cell]bool{}
		for _, h := range ix.Hatches() {
			if hs[h.Cell] {
				continue
			}
			hs[h.Cell] = true
			zoneCount.add("hatch|"+r.Zone(h.Cell), 1)
			pr.add("hatch", 1)
			if n, ok := known(h.Cell); ok {
				wallNb.add(fmt.Sprintf("hatch|%d", n), 1)
			}
			if r.Size == 823 {
				latt.add("hatch|"+lattice(h.Cell), 1)
			}
		}
		// teleports
		tps := map[rec.Cell]bool{}
		for _, t := range ix.Teleports() {
			tpTotal++
			d := math.Max(math.Abs(float64(t.Landing[0]-t.Entrance[0])), math.Abs(float64(t.Landing[1]-t.Entrance[1])))
			tpDist.add(fmt.Sprintf("cheb%02d", int(d)), 1)
			tpGain = append(tpGain, r.Dist(t.Entrance)-r.Dist(t.Landing))
			if s, ok := ix.Terrain[t.Landing]; !ok || s.Turn > t.Turn {
				tpUnseen++
			}
			if tps[t.Entrance] {
				continue
			}
			tps[t.Entrance] = true
			zoneCount.add("teleport|"+r.Zone(t.Entrance), 1)
			pr.add("teleport", 1)
			if n, ok := known(t.Entrance); ok {
				wallNb.add(fmt.Sprintf("teleport|%d", n), 1)
			}
			if r.Size == 823 {
				latt.add("teleport|"+lattice(t.Entrance), 1)
			}
		}
		// our cheese economy
		for _, l := range r.Logs {
			switch {
			case l.Has("picked up 1 cheese") || l.Has("picked up 2 cheese"):
				pr.add("cheesePicked", 1)
			case l.Has("ate "):
				pr.add("cheeseEaten", l.Ints()[0])
			case l.Has("evacuated from centre"):
				pr.add("evacuated", 1)
				pr.add("coinsDelivered", l.Ints()[0])
			case l.Has("died at") || l.Has("died from overstaying"):
				pr.add("deaths", 1)
			case l.Has("recalled "):
				pr.add("recalled", l.Ints()[0])
			}
		}
	}

	fmt.Println("## A. Distinct objects seen per zone (all rounds), and observed floor per zone")
	fmt.Println("kind\tzone\tcount\tper_1000_floor_seen")
	for _, k := range keys(zoneCount) {
		var kind, zone string
		fmt.Sscanf(k, "%s", &kind)
		for i := 0; i < len(k); i++ {
			if k[i] == '|' {
				kind, zone = k[:i], k[i+1:]
			}
		}
		fz := floorZone[zone]
		fmt.Printf("%s\t%s\t%d\t%.2f\n", kind, zone, zoneCount[k], 1000*float64(zoneCount[k])/math.Max(1, float64(fz)))
	}
	for _, z := range keys(floorZone) {
		fmt.Printf("floor\t%s\t%d\n", z, floorZone[z])
	}
	fmt.Println()
	fmt.Println("## B. Wall neighbours of the cell (0..4, only cells whose 4 neighbours are all known; zones mid/iring/inner). 3 = dead end, 0 = open room interior")
	fmt.Println("kind\tnwalls\tcount\tshare%")
	tot := counter{}
	for _, k := range keys(wallNb) {
		kind := k[:len(k)-2]
		tot.add(kind, wallNb[k])
	}
	for _, k := range keys(wallNb) {
		kind := k[:len(k)-2]
		fmt.Printf("%s\t%s\t%d\t%.1f\n", kind, k[len(k)-1:], wallNb[k], 100*float64(wallNb[k])/float64(tot[kind]))
	}
	fmt.Println()
	fmt.Println("## C. Lattice class (823 maps, zones mid/iring/inner): room = both coords mod 4 in {0,3}; pillar = both in {1,2}; passage otherwise")
	tot = counter{}
	for _, k := range keys(latt) {
		kind := k[:indexOf(k, '|')]
		tot.add(kind, latt[k])
	}
	for _, k := range keys(latt) {
		kind := k[:indexOf(k, '|')]
		fmt.Printf("%s\t%d\t%.1f%%\n", k, latt[k], 100*float64(latt[k])/float64(tot[kind]))
	}
	fmt.Println()
	fmt.Println("## D. Teleport throws: Chebyshev distance entrance->landing, radial gain, landing on unseen floor")
	for _, k := range keys(tpDist) {
		fmt.Printf("%s\t%d\n", k, tpDist[k])
	}
	sort.Float64s(tpGain)
	if len(tpGain) > 0 {
		sum := 0.0
		toward := 0
		for _, g := range tpGain {
			sum += g
			if g > 0 {
				toward++
			}
		}
		fmt.Printf("throws=%d mean radial gain=%.2f median=%.1f toward centre=%d (%.0f%%) landed on floor never seen before=%d (%.0f%%)\n", len(tpGain), sum/float64(len(tpGain)), tpGain[len(tpGain)/2], toward, 100*float64(toward)/float64(len(tpGain)), tpUnseen, 100*float64(tpUnseen)/float64(tpTotal))
	}
	fmt.Println()
	fmt.Println("## E. Fate of every distinct cheese cell we saw (what happened the first time its cell was seen without the cheese)")
	for _, k := range keys(cheeseFate) {
		fmt.Printf("%s\t%d\n", k, cheeseFate[k])
	}
	sort.Ints(cheeseLife)
	if len(cheeseLife) > 0 {
		fmt.Printf("turns from first sighting to seen gone: n=%d p25=%d median=%d p75=%d\n", len(cheeseLife), cheeseLife[len(cheeseLife)/4], cheeseLife[len(cheeseLife)/2], cheeseLife[3*len(cheeseLife)/4])
	}
	fmt.Println()
	fmt.Println("## E2. Same for coins")
	for _, k := range keys(coinFate) {
		fmt.Printf("%s\t%d\n", k, coinFate[k])
	}
	fmt.Println()
	fmt.Println("## F. Cheese/coin density on floor seen for the FIRST time, by turn bucket (does loot run out later in the round?)")
	fmt.Println("turns\tnewFloor\tnewCheese\tper1000\tnewCoin\tper1000\t|\tvisibleFloor(sum)\tvisibleCheese(sum)\tper1000")
	for _, b := range keys(newFloorByBucket) {
		nf := newFloorByBucket[b]
		fmt.Printf("%s\t%d\t%d\t%.2f\t%d\t%.2f\t|\t%d\t%d\t%.2f\n", b, nf, newCheeseByBucket[b], 1000*float64(newCheeseByBucket[b])/float64(nf), newCoinByBucket[b], 1000*float64(newCoinByBucket[b])/float64(nf), visFloorByBucket[b], visCheeseByBucket[b], 1000*float64(visCheeseByBucket[b])/math.Max(1, float64(visFloorByBucket[b])))
	}
	fmt.Println()
	fmt.Println("## F2. Same by turn bucket and zone (newly seen floor only)")
	fmt.Println("turns|zone\tnewFloor\tnewCheese\tper1000\tnewCoin\tper1000")
	for _, b := range keys(newFloorByBucketZone) {
		nf := newFloorByBucketZone[b]
		if nf < 200 {
			continue
		}
		fmt.Printf("%s\t%d\t%d\t%.2f\t%d\t%.2f\n", b, nf, newCheeseByBucketZone[b], 1000*float64(newCheeseByBucketZone[b])/float64(nf), newCoinByBucketZone[b], 1000*float64(newCoinByBucketZone[b])/float64(nf))
	}
	fmt.Println()
	fmt.Println("## G. Per round: floor seen, distinct coins/cheese/bags/hatches/teleports seen, our cheese picked/eaten, evacuations, coins delivered, deaths, recalled")
	fmt.Println("round\tfloorSeen\tcoin\tcheese\tbag\thatch\tteleport\tcheesePicked\tcheeseEaten\tevacuated\tcoinsDelivered\tdeaths\trecalled")
	for _, id := range keys(toInt(perRound)) {
		p := perRound[id]
		fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", id, p["floorSeen"], p["coin"], p["cheese"], p["bag"], p["hatch"], p["teleport"], p["cheesePicked"], p["cheeseEaten"], p["evacuated"], p["coinsDelivered"], p["deaths"], p["recalled"])
	}
}

func gapBucket(g int) string {
	switch {
	case g <= 5:
		return "2-5"
	case g <= 20:
		return "6-20"
	case g <= 100:
		return "21-100"
	default:
		return ">100"
	}
}

func indexOf(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return len(s)
}

func toInt(m map[string]counter) map[string]int {
	o := map[string]int{}
	for k := range m {
		o[k] = 1
	}
	return o
}
