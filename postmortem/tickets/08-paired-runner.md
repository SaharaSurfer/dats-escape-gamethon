# 08: Paired runner

**What to build:** One command plays two builds (or two presets) on the same list of seeds and prints, per number, the mean difference per map with a 95% interval and the count of maps won and lost. The two builds are two revisions built side by side without git worktrees.

**Blocked by:** 02 (Simulator deadline in simulated time); 07 (Simulator reports the same dense numbers)

**Status:** done (pvrlwnqz)

**Area:** simulator

**Source:** SIMULATOR 2

- [x] One command takes two revisions or two presets and a number of maps
- [x] Running a build against itself gives a difference of exactly 0 on every map
- [x] Rounds run in parallel up to a chosen number of workers
- [x] The run steps are documented for jj
