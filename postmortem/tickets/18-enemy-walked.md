# 18: Enemy walked cells and inferred teleports

**What to build:** The bot reads the last 4 cells the server sends for each visible enemy. Every such cell is known walked floor. A path that ends 2–10 cells from the enemy's position means the enemy was thrown from the path's last cell, so that cell is recorded as a teleport.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** bot, model

**Source:** README 2, Teleports; TEST-IDEAS 3

- [ ] The field is in the generated types
- [ ] On the recordings the rule finds about 65 teleports in 36 rounds, with a command that counts them
- [ ] Inferred teleports show in the viewer, marked as inferred
- [ ] Unit tests cover a walked path and a thrown path
