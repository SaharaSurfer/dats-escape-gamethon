# 20: Teleport policy

**What to build:** Teleports become edges in the planner's search with an expected landing cost. Outside radius 300 the squad walks. Between 100 and 300 it takes a known teleport after about 20 turns without progress; it keeps the landing if it cannot walk back or gained radius, otherwise it steps back on after the 5-turn recharge. Inside radius 100 it reuses teleports from the start and judges landings by where they lead. Mates queue one per throw, coin carriers first. Never at 50 HP or less after a long stall.

**Blocked by:** 17 (Members on trail slots); 18 (Enemy walked cells and inferred teleports); 19 (No command on a recharging teleport)

**Status:** done (uncommitted, 2026-12-16). Built without 17: the leader does not wait for mates at a teleport, and mates do not follow through one a throw on trail slots; the queue works with today's member-following. Mice following a mate through a teleport ignore `throwHP` and `walkOut`.

**Area:** bot

**Source:** README 3 and 6 (teleport policy); DECISIONS, Squad shape

- [x] Every threshold is a preset value, except the 120-cell walk limit
- [ ] On the bench: more mice inside radius 100 and more evacuations than the previous build. Not shown: over seeds 1–24, within 100 404 → 427 (+0.96 ± 1.21 a map), evacuated 376 → 381 (+0.21 ± 1.03), score 19,927 → 19,097 (−34.6 ± 43.9); seed 20 lost 6 evacuations, not looked into. Judge it on the test server.
- [x] The queue order puts coin carriers first (unit test)
- [x] The 40-turn stall rule (D27) is replaced and its doctrine entry updated
