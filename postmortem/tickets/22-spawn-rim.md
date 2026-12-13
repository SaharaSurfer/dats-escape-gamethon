# 22: Spawn and rim rules

**What to build:** An immune mouse never dashes. While immune, a mouse takes loot only if it can still get past the outer ring corridor before immunity ends. After immunity, each cell in the outer 60 cells costs extra steps, cheese trips included, so routes leave the rim.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** bot

**Source:** DECISIONS, Spawn and the rim

- [ ] Unit tests: no dash while our own immunity lasts; loot refused when the detour would outlast immunity
- [ ] The rim tax and its width are preset values
- [ ] On replayed rounds, the mouse-turns spent in the outer 60 cells after immunity fall
