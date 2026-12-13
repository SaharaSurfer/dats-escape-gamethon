# 12: Simulator realism

**What to build:** The simulator's maps come closer to the server's: the fitted maze generator from the research; a trap-free 5×5 square around every trap and no trap on or within 2 cells of a ball lane; teleport landings on a fresh random free cell within Euclidean radius 10, never on a hatch or teleport; ball lanes of length 7–72 with a median of 13; loot density by zone and no hatch under a coin or cheese.

**Blocked by:** 02 (Simulator deadline in simulated time)

**Status:** ready-for-agent

**Area:** simulator

**Source:** SIMULATOR 4; research/trap-spacing/REPORT.md; README 2

- [ ] Each rule has a test over generated maps
- [ ] A survey command prints the generated maps' statistics beside the measured ones
- [ ] The old generator stays selectable until ticket 26 has compared them
