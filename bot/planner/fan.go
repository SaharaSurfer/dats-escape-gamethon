package planner

import (
	"cmp"
	"maps"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// The squad fans out (our human, 2026-12-12; D19 tried again): offline,
// one mouse alone found the exit as fast as a column of four, since only
// the leader explores. With the preset's "fan" set, the squad splits
// where the leader's exploring meets a fork: each group's scout takes a
// different frontier. A scout shallower than another, by the exit field,
// by more than "fan", walks the known way to the deeper one and joins
// its group; so does a scout with no frontier near it. With "fanpair"
// set, groups keep two mice while four or more are alive.

// fanApart is how near, in cells, two unseen cells lie for two scouts to
// see the same ground from them: a scout takes no frontier this close to
// another scout's.
const fanApart = 10

// fanClose is the price of the way to the exit within which the scouts
// close up, so the squad goes in together.
const fanClose = 40

// fanning holds the squad's groups for one round.
var fanning struct {
	round string
	group map[string]int  // each mouse's group
	head  map[int]string  // each group's scout
	going map[string]bool // mice walking to a group they joined
	next  int             // the next group's number
}

// squad is how the squad fans out this turn.
type squad struct {
	group   map[string]int
	head    map[int]string
	going   map[string]bool
	claimed []cell      // unseen cells the scouts planned so far take
	rank    map[int]int // members of each group planned so far
	at      map[string]cell
}

// front is a frontier: next, the unseen cell beyond seen floor, the price
// d of the way there over seen floor, and of the whole way to the exit.
type front struct {
	next  cell
	d     int
	price int
}

// fronts lists the frontiers reachable over seen floor from from, cheapest
// whole way first, by the notion of frontierPath, apart from the unseen
// cells in taken.
func fronts(g grid, f field, from cell, taken []cell) []front {
	dist := map[cell]int{from: 0}
	buckets := [][]cell{{from}}
	best := map[cell]front{}
	for d := 0; d < len(buckets) && len(dist) < frontierSearchNodes; d++ {
		for _, c := range buckets[d] {
			if dist[c] != d {
				continue
			}
			if next, h := beyond(g, f, c); h >= 0 && !near(next, taken) {
				if b, ok := best[next]; !ok || d+h < b.price {
					best[next] = front{next: next, d: d + 1, price: d + h}
				}
			}
			for _, n := range neighbours(c) {
				nd := d + g.cost(n)
				if old, seen := dist[n]; seen && old <= nd ||
					g.terrain[n] != model.Floor || g.hazard[n] {
					continue
				}
				dist[n] = nd
				for len(buckets) <= nd {
					buckets = append(buckets, nil)
				}
				buckets[nd] = append(buckets[nd], n)
			}
		}
	}
	out := slices.Collect(maps.Values(best))
	slices.SortFunc(out, func(a, b front) int {
		return cmp.Or(a.price-b.price, a.next[0]-b.next[0], a.next[1]-b.next[1])
	})
	return out
}

func near(c cell, taken []cell) bool {
	return slices.ContainsFunc(taken, func(t cell) bool {
		return manhattan(c, t) <= fanApart
	})
}

// fanOut sorts the squad into groups, each behind its own scout, and
// returns the squad with every scout ahead of the members, the deepest
// first. g is the grid scouts explore on, f the exit field, known the
// grid of seen floor.
func fanOut(
	p Preset,
	turn int,
	round string,
	live []game.DtoMouse,
	g grid,
	f field,
	known grid,
) (*squad, []game.DtoMouse) {
	margin := int(p["fan"])
	if margin <= 0 || len(live) == 0 {
		return nil, live
	}
	if fanning.round != round {
		fanning.round, fanning.next = round, 0
		fanning.group, fanning.head = map[string]int{}, map[int]string{}
		fanning.going = map[string]bool{}
	}
	sq := &squad{group: fanning.group, head: fanning.head,
		going: fanning.going, rank: map[int]int{}, at: map[string]cell{}}
	byID := map[string]game.DtoMouse{}
	for _, mo := range live {
		byID[mo.Id] = mo
		sq.at[mo.Id] = cell(mo.Position)
	}
	// The dead and the evacuated leave their groups.
	for id := range sq.group {
		if _, ok := byID[id]; !ok {
			delete(sq.group, id)
			delete(sq.going, id)
		}
	}
	for k, id := range sq.head {
		if _, ok := byID[id]; !ok {
			delete(sq.head, k)
		}
	}
	members := func(k int) []game.DtoMouse {
		var out []game.DtoMouse
		for _, mo := range live { // in the order of the lead (D17)
			if g, ok := sq.group[mo.Id]; ok && g == k {
				out = append(out, mo)
			}
		}
		return out
	}
	// A mouse new to the squad joins the nearest scout.
	for _, mo := range live {
		if _, ok := sq.group[mo.Id]; ok {
			continue
		}
		k, best := -1, 0
		for gk, id := range sq.head {
			d := manhattan(cell(mo.Position), sq.at[id])
			if k < 0 || d < best || d == best && gk < k {
				k, best = gk, d
			}
		}
		if k < 0 {
			k = fanning.next
			fanning.next++
			sq.head[k] = mo.Id
		}
		sq.group[mo.Id] = k
	}
	// A group without a scout takes the first of its members; D17: a
	// fitter member close by takes the lead.
	for _, mo := range live {
		k := sq.group[mo.Id]
		id, ok := sq.head[k]
		if !ok {
			sq.head[k] = mo.Id
			continue
		}
		if mo.Id != id && !sq.going[mo.Id] && fitter(mo, byID[id]) > 0 &&
			manhattan(cell(mo.Position), sq.at[id]) <= regroupSpread {
			sq.head[k] = mo.Id // and the frontier it headed for
			if a, ok := aims.of[id]; ok && a.goal == "frontier" {
				aims.of[mo.Id] = a
				delete(aims.of, id)
			}
		}
	}
	for id := range sq.going {
		if manhattan(sq.at[id], sq.at[sq.head[sq.group[id]]]) <= formationSpread {
			delete(sq.going, id)
		}
	}
	depth := func(k int) int {
		if d := f.distance(sq.at[sq.head[k]]); d >= 0 {
			return d
		}
		return 1 << 30
	}
	groups := func() []int {
		ks := slices.Sorted(maps.Keys(sq.head))
		slices.SortStableFunc(ks, func(a, b int) int {
			return depth(a) - depth(b)
		})
		return ks
	}
	aimOf := func(k int) []cell {
		if a, ok := keeping(sq.head[k], "frontier", turn); ok {
			return []cell{a.at}
		}
		return nil
	}
	// The unseen cells the other scouts head for.
	others := func(k int) []cell {
		var out []cell
		for o := range sq.head {
			if o != k {
				out = append(out, aimOf(o)...)
			}
		}
		return out
	}
	merge := func(from, to int) {
		for _, mo := range members(from) {
			sq.group[mo.Id] = to
			if manhattan(cell(mo.Position), sq.at[sq.head[to]]) > formationSpread {
				sq.going[mo.Id] = true
			}
		}
		delete(aims.of, sq.head[from])
		delete(sq.head, from)
	}
	reaches := func(a, b int) bool {
		to := map[cell]bool{sq.at[sq.head[b]]: true}
		return nearest(known, sq.at[sq.head[a]], to, regroupSearchNodes) != nil
	}
	// Retreat: shallowest first, each scout joins the deepest it reaches
	// that is deeper by more than the margin, or any it reaches when it
	// has no frontier near it or the squad closes up near the exit. A
	// scout alone that should not be, frail or carrying coins, joins the
	// nearest it reaches.
	order := groups()
	slices.Reverse(order)
	for _, k := range order {
		if len(sq.head) < 2 {
			break
		}
		h := sq.head[k]
		exhausted := !slices.ContainsFunc(fronts(g, f, sq.at[h], others(k)),
			func(x front) bool { return x.d <= frontierLocal })
		to := slices.DeleteFunc(groups(), func(o int) bool { return o == k })
		closing := depth(to[0]) <= fanClose
		i := slices.IndexFunc(to, func(o int) bool {
			return (exhausted || closing || depth(k)-depth(o) > margin) &&
				reaches(k, o)
		})
		if i < 0 && len(members(k)) == 1 && !mayScout(byID[h]) {
			slices.SortStableFunc(to, func(a, b int) int {
				return manhattan(sq.at[h], sq.at[sq.head[a]]) -
					manhattan(sq.at[h], sq.at[sq.head[b]])
			})
			i = slices.IndexFunc(to, func(o int) bool { return reaches(k, o) })
		}
		if i >= 0 {
			merge(k, to[i])
		}
	}
	// Split: where a scout meets a fork, a mate near it that may scout
	// takes the next frontier worth trying, one apart from the others.
	per := 1
	if p["fanpair"] > 0 && len(live) >= 4 {
		per = 2
	}
	for _, k := range groups() {
		if depth(k) <= fanClose {
			continue
		}
		head := sq.head[k]
		all := members(k)
		var spare []game.DtoMouse
		for _, mo := range all {
			if mo.Id != head && !sq.going[mo.Id] && mayScout(mo) &&
				manhattan(cell(mo.Position), sq.at[head]) <= formationSpread {
				spare = append(spare, mo)
			}
		}
		if len(all) < 2*per || len(spare) == 0 {
			continue
		}
		taken := others(k)
		fs := fronts(g, f, sq.at[head], taken)
		if len(fs) < 2 {
			continue
		}
		own := aimOf(k)
		if own == nil {
			own = []cell{fs[0].next}
		}
		taken = append(taken, own...)
		i := slices.IndexFunc(fs, func(x front) bool {
			return x.d <= frontierLocal && x.price <= fs[0].price+margin &&
				!near(x.next, taken)
		})
		if i < 0 {
			continue
		}
		k2 := fanning.next
		fanning.next++
		scoutID := spare[0].Id
		sq.group[scoutID], sq.head[k2] = k2, scoutID
		for _, mo := range all {
			if len(members(k2)) >= per {
				break
			}
			if mo.Id != head && mo.Id != scoutID && !sq.going[mo.Id] {
				sq.group[mo.Id] = k2
			}
		}
		commit(scoutID, "frontier", fs[i].next, turn, fs[i].d, baseSpeed)
	}
	// The scouts plan first, the deepest first, then the members.
	rank := map[string]int{}
	for i, k := range groups() {
		rank[sq.head[k]] = i - len(sq.head)
	}
	out := slices.Clone(live)
	slices.SortStableFunc(out, func(a, b game.DtoMouse) int {
		return rank[a.Id] - rank[b.Id]
	})
	return sq, out
}

// mayScout reports whether a mouse may scout on its own: not frail, and
// carrying no coins.
func mayScout(mo game.DtoMouse) bool {
	return !frail(mo) && mo.Pocket.Coins == 0
}

// lead is whether the mouse scouts for its group, and where its scout
// ends this turn: the end of the scout's move planned so far, or where it
// stands.
func (sq *squad) lead(id string, moves game.Moves) (bool, cell) {
	h := sq.head[sq.group[id]]
	if h == id {
		return true, sq.at[id]
	}
	for _, m := range moves.Mice {
		if m.Id == h && len(m.Path) > 0 {
			e := m.Path[len(m.Path)-1]
			return false, cell{e[0], e[1]}
		}
	}
	return false, sq.at[h]
}

// apart reports that the mouse does not walk in the scout b's group, or
// is still on its way to it: b does not wait for it.
func (sq *squad) apart(id, b string) bool {
	return sq != nil && (sq.group[id] != sq.group[b] || sq.going[id])
}

// straggle is how far the scout's last member is behind it.
func (sq *squad) straggle(id string) int {
	far := 0
	for m, k := range sq.group {
		if k == sq.group[id] && !sq.going[m] {
			far = max(far, manhattan(sq.at[m], sq.at[id]))
		}
	}
	return far
}

// place counts the member planned now in its group: its place behind the
// scout.
func (sq *squad) place(id string) int {
	k := sq.group[id]
	sq.rank[k]++
	return sq.rank[k]
}

// unclaimed is the hazards of g with the unseen ground near the cells the
// scouts planned so far take: a scout leaves those to its mate.
func (sq *squad) unclaimed(
	hazard map[cell]bool,
	terrain map[cell]model.Terrain,
) map[cell]bool {
	if sq == nil || len(sq.claimed) == 0 {
		return hazard
	}
	out := make(map[cell]bool, len(hazard))
	for c := range hazard {
		out[c] = true
	}
	for _, t := range sq.claimed {
		for dx := -fanApart; dx <= fanApart; dx++ {
			for dy := abs(dx) - fanApart; dy <= fanApart-abs(dx); dy++ {
				if c := (cell{t[0] + dx, t[1] + dy}); terrain[c] == model.Unknown {
					out[c] = true
				}
			}
		}
	}
	return out
}
