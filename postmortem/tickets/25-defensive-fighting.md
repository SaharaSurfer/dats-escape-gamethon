# 25: Defensive fighting

**What to build:** A mouse hits back only as a guaranteed joint kill: the hits of every mouse that can reach the attacker this turn are summed, and they strike only when the sum kills at the target's best facing, and at its current facing plus 50 HP if it may hold cheese. Not in the spawn band, not while immune. A mouse turns to face an attacker only as part of hitting back. No dash goes along a line another mouse stands on. An enemy's dash reach counts as 14. A lone hurt mouse ends its move outside every visible ready enemy's dash line. The side we were hit from and the attacker's cell come from the team log.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** bot

**Source:** DECISIONS, Fighting; TEST-IDEAS 2

- [ ] Unit tests for the joint sum, the facing and cheese allowances, and the blocked dash line
- [ ] No dash is sent in the spawn band or while immune
- [ ] On live rounds: kills and deaths in the spawn band, counted before and after
