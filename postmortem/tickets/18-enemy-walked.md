# 18: Enemy walked cells and inferred teleports

**What to build:** The bot reads the last 4 cells the server sends for each visible enemy. Every such cell is known walked floor. A path that ends 2–10 cells from the enemy's position means the enemy was thrown from the path's last cell, so that cell is recorded as a teleport.

**Blocked by:** None (can start immediately)

**Status:** done (kwqnvxpl); browser check left

**Area:** bot, model

**Source:** README 2, Teleports; TEST-IDEAS 3

- [x] The field is in the generated types
- [x] On the recordings the rule finds about 65 teleports in 36 rounds, with a command that counts them
- [ ] Inferred teleports show in the viewer, marked as inferred
- [x] Unit tests cover a walked path and a thrown path

Count: `RECORDINGS=<dir> go test -run TestEnemyTeleportsOnRecordings -v ./model/`. It finds the research's 65 teleports in its 36 rounds, and 68 in 39 with the rounds recorded since. The viewer draws them dashed (`viewer/src/world.ts` `thrownFrom`); a unit test covers the firing, but nobody has looked at it in a browser.
