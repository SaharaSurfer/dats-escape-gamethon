# 31: Stay inside ring 2

**What to build:** A mouse that has walked inside ring 2 does not walk back out across it. When its route to the exit, its frontier or its leader leads out of ring 2, the planner looks for another way in from inside instead: unexplored floor inside ring 2 first, then the ring 2 corridor to another opening, as in ticket 30. Hatch falls and teleport throws that land outside do not count as leaving; after one, the mouse heads back in.

**Blocked by:** None (can start immediately)

**Status:** done (uncommitted, 2026-12-16)

**Area:** bot

**Source:** the human's report (2026-12-16) that mice reach the inner circle, go deeper, then turn back and leave it. Checked on the 12 fresh-map rounds 18782–18793:

- In 7 of 12 rounds at least one mouse walked back out of ring 2 after being inside: 16 walk-outs in all, 7 of them after the mouse had been within 30 cells of the exit. Four more exits were hatch falls back to the rim.
- Round 18790, mouse `9243167f`: 7 cells from the exit on turn 570, its debug note reads `exit [411,411] via ...` while it walks outward: 33 cells out on turn 600, 104 on turn 675, 170 on turn 795, out of ring 2 by turn 825. Between turns 600 and 660 it was `follow`ing its leader outward.
- In the same round 5 mice walked out of ring 2, 6 times in all on turns 564–826, after reaching 4–45 cells from the exit.

Not determined: why the route to the exit leads outward near the exit. The likely cause is a route over predicted floor around the exit area, see ticket 28's note on routes through unseen cells.

- [x] A mouse inside ring 2 is given no route that crosses ring 2 outward (unit test on a map where the only known way to the exit leaves ring 2)
- [x] A member does not follow its leader out of ring 2; the rule binds the whole squad
- [x] On 18790 replayed from turn 570, `9243167f` stays inside ring 2 (`TestRecordedSquadStaysInRing2`; it also stayed inside on the old code offline, but 3 other mice left)
- [x] On the bench, evacuations do not fall: 15.1 → 16.3 a map over seeds 1–16, paired by hand (+1.19, 95% interval −0.60 to +2.97)
