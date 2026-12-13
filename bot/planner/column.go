package planner

// columnStep is the order of the preceding mouse in this column this turn.
type columnStep struct {
	from cell
	path []cell
}

func (p columnStep) end() cell {
	if len(p.path) == 0 {
		return p.from
	}
	return p.path[len(p.path)-1]
}

func (p columnStep) follow(g grid, still, walked, fresh map[cell]bool,
	from cell, spacing, speed int) []cell {
	// Anchor the slot along the predecessor's route, including around corners.
	target := p.from
	for _, c := range p.path[:max(0, len(p.path)-spacing)] {
		if !walked[c] {
			break
		}
		target = c
	}
	if target == from {
		return []cell{}
	}
	goals := map[cell]bool{target: true}
	g.triedOnly, g.seenOnly, g.walked, g.mates = true, true, walked, nil
	hazard := g.hazard
	for _, triedOnly := range []bool{true, false} {
		g.triedOnly = triedOnly
		for _, obstacles := range []map[cell]bool{hazard, still} {
			g.hazard = obstacles
			path := nearest(g, from, goals, regroupSearchNodes)
			if path == nil {
				continue
			}
			path = path[:max(0, len(path)-max(0, spacing-len(p.path)))]
			if !triedOnly {
				// Rejoin a disconnected trail (spawn or displacement) at most
				// one fresh cell at a time; never share the scout's unproven steps.
				for i, c := range path {
					if !walked[c] {
						if fresh[c] {
							path = path[:i]
						} else {
							path = path[:i+1]
						}
						break
					}
				}
			}
			return clearOf(path, hazard, speed)
		}
	}
	return []cell{} // waiting for the scout is an intentional order
}
