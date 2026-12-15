# 22: Spawn and rim rules

**What to build:** An immune mouse never dashes. While immune, a mouse takes loot only if it can still get past the outer ring corridor before immunity ends. After immunity, each cell in the outer 60 cells costs extra steps, cheese trips included, so routes leave the rim.

**Blocked by:** None (can start immediately)

**Status:** done (uncommitted, 2026-12-16)

**Area:** bot

**Source:** DECISIONS, Spawn and the rim

Checked on the 12 fresh-map rounds 18782–18793 (2026-12-16), after the human reported that mice spend too long collecting loot at spawn:

- After immunity, 17% of our mouse-turns (8–28% by round) were within 60 cells of the rim, and 21% of the cheese and coins we picked up (447 of 2,155) came from there. These counts include mice sent back to the rim by hatch falls.
- The team logs show 18 hits of "spawn damage for overstaying" in those rounds.

- [x] Unit tests: no dash while our own immunity lasts; loot refused when the detour would outlast immunity
- [x] The rim tax and its width are preset values
- [x] On replayed rounds, the mouse-turns spent in the outer 60 cells after immunity fall: only in the simulator (replays cannot move mice), 21.6% → 20.1% over seeds 1–8, unpaired; down on 6 of 8 seeds
