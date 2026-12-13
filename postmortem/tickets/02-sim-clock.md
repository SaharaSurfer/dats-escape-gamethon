# 02: Simulator deadline in simulated time

**What to build:** The simulator decides whether a planner decision is late from a simulated clock, not from the wall clock. A round gives the same result whether it runs alone or beside 20 others.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** simulator

**Source:** SIMULATOR 1

- [ ] The same seed and preset give the same output JSON when run alone and when 16 rounds run at once
- [ ] A planner that exceeds its budget still loses the turn, and a test shows it
- [ ] The measured planning time is still reported
