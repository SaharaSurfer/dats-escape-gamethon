# 26: Simulator checked against recordings

**What to build:** A report compares the dense numbers of simulated rounds with those of recorded rounds per trip (hatch hits per new cell, turns to ring 2, deaths by cause), for the old and the new generator, and says which numbers the simulator can be trusted on.

**Blocked by:** 07 (Simulator reports the same dense numbers); 12 (Simulator realism)

**Status:** ready-for-agent

**Area:** simulator

**Source:** SIMULATOR 5

- [ ] One command produces the comparison table
- [ ] The report names the numbers that differ by more than their interval
- [ ] The generator that fits worse is deleted or kept with a stated reason
