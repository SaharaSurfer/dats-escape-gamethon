# 19: No command on a recharging teleport

**What to build:** A mouse standing on a teleport that recharges this turn is thrown before it acts, so the bot sends it no move. Mice waiting their turn at a teleport are not idle: they look around and follow the fight rules.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** bot

**Source:** README 2, Teleports; DECISIONS, Squad shape

- [x] On a replayed round with teleport use, no command is sent to a mouse that is thrown that turn
- [x] A waiting mouse turns to look and reacts to a visible enemy (unit test)
