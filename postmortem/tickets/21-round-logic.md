# 21: Round logic

**What to build:** Every trip that starts before about turn 450 tries to evacuate. A trip that is not deep enough for its age is abandoned, by the depth table in the post-mortem with a 10% margin. After scoring late in the round, and after an evacuation unless it came before about turn 300, the squad hides more than 100 cells inside ring 1, on walked cells off known ball lanes. A mouse whose pockets are full, or with fewer turns left than its trip time plus a margin, takes no more loot or side frontiers. Open point to settle in this ticket: the server allows recall only with at most two mice on the map, so the abandon table cannot be executed by recall while 3 or more are alive.

**Blocked by:** 10 (Preset survives a restart; recall criteria in the preset)

**Status:** ready-for-agent

**Area:** bot

**Source:** README 3; DECISIONS, Navigation (homebound clock) and Recall

- [ ] Thresholds are preset values with switches
- [ ] The open point is answered in writing, with what the bot does instead
- [ ] On the recordings, a count shows which past trips each rule would have ended, and none of the 7 evacuating trips
- [ ] A squad with points late in the round ends it hidden, on the bench
