# 11: Predicted map with a belief layer

**What to build:** The model keeps, for every unknown cell near known ones, the probability that it is floor, using the pattern-table model from the research (trained offline, tables embedded) and updating only around cells revealed this turn. The viewer paints the belief under observed terrain with a toggle, a legend and the value on hover. The planner does not use it yet.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** model, viewer

**Source:** README 4, Predicted map; research/mapmodel

- [ ] Held-out frontier accuracy is at least 0.87 on the recordings, measured by a command
- [ ] The per-turn update costs under 1 ms at the median
- [ ] The debug output carries only cells whose level changed, and the viewer keeps a history for scrubbing
- [ ] The planner's behaviour is unchanged by this ticket
