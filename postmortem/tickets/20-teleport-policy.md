# 20: Teleport policy

**What to build:** Teleports become edges in the planner's search with an expected landing cost. Outside radius 300 the squad walks. Between 100 and 300 it takes a known teleport after about 20 turns without progress; it keeps the landing if it cannot walk back or gained radius, otherwise it steps back on after the 5-turn recharge. Inside radius 100 it reuses teleports from the start and judges landings by where they lead. Mates queue one per throw, coin carriers first. Never at 50 HP or less after a long stall.

**Blocked by:** 17 (Members on trail slots); 18 (Enemy walked cells and inferred teleports); 19 (No command on a recharging teleport)

**Status:** ready-for-agent

**Area:** bot

**Source:** README 3 and 6 (teleport policy); DECISIONS, Squad shape

- [ ] Every threshold is a preset value
- [ ] On the bench: more mice inside radius 100 and more evacuations than the previous build
- [ ] The queue order puts coin carriers first (unit test)
- [ ] The 40-turn stall rule (D27) is replaced and its doctrine entry updated
