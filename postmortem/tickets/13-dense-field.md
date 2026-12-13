# 13: Dense distance field (prefactor)

**What to build:** The planner's distance fields and cell costs move from Go maps to dense arrays with a bucket queue, rebuilt only when terrain changes. No behaviour changes: this makes the later planner tickets possible within the time budget.

**Blocked by:** None (can start immediately)

**Status:** done (oootpltv)

**Area:** bot

**Source:** README 4, Pathfinder (failure 8, redesign 1 and 3)

- [ ] On replayed recordings the planner sends the same commands as before on at least 99% of turns, and every difference is explained
- [ ] Median planning time on a replayed final falls by at least half
- [ ] All existing planner tests pass
