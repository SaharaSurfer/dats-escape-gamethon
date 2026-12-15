# 24: Loot value

**What to build:** Loot becomes a cost comparison in the leader's frontier search (`bot/planner/frontier.go`). Coins outside ring 2 are worth about 0; inside radius 200 with slots free a coin is worth 30–40 turns of detour. Cheese is taken up to capacity. A carrier takes no coins that lead away from the exit; cheese is exempt unless the homebound clock says there is no time. A healthy mate walks the path to remembered cheese first, and a hurt mouse prefers cheese reachable over walked cells.

**Blocked by:** none

**Status:** ready-for-agent

**Area:** bot

**Source:** README 3, What pickups are worth; DECISIONS, Navigation; TEST-IDEAS 6

- [ ] Values are preset entries taken from the pickup-value table
- [ ] On the bench: cheese per mouse at ring 2 rises and deaths of mice at 50 HP or less walking to cheese fall
- [ ] A carrier does not turn outward for a coin (unit test)
