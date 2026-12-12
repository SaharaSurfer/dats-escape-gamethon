// Package seg splits a round into trips (squads). Mouse IDs are reused by
// respawned squads, so a trip starts at the first frame with mice after a
// frame with none, or at a frame whose log says the squad respawned.
package seg

import "ra/rec"

// Trips returns, for each frame index, the trip number (0 = no mice).
func Trips(r *rec.Round) []int {
	out := make([]int, len(r.Frames))
	trip := 0
	empty := true
	for i, fr := range r.Frames {
		resp := false
		for _, l := range fr.Logs {
			if l.Has("respawned") && l.Has("respawn room") {
				resp = true
			}
		}
		if len(fr.State.Mice) == 0 {
			empty = true
			continue
		}
		if empty || resp {
			trip++
		}
		empty = false
		out[i] = trip
	}
	return out
}
