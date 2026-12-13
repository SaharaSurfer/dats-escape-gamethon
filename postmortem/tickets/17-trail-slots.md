# 17: Members on trail slots

**What to build:** Members follow the leader over walked floor by taking slots on its trail, planned with the same reservation table, so they do not collide with mates or wait in a cascade. The column stays: only the leader steps on unproven ground. The leader does not wait for mates behind it, except at a teleport. The regroup arithmetic, the jam handling and the old member rules are deleted.

**Blocked by:** 16 (Space-time leader search with reservations)

**Status:** ready-for-agent

**Area:** bot

**Source:** DECISIONS, Squad shape; README 4, Pathfinder (failures 2, 5, 6)

- [ ] On the bench, moves lost to mate collisions and member waiting turns fall against the previous build
- [ ] Hatch hits on members do not rise
- [ ] No rule makes the leader wait for a mate outside a teleport queue
- [ ] The deleted rules' doctrine entries are updated
