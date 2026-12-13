# 28: Repeat a mate's teleport chain to the exit

**What to build:** After a mouse evacuates through a chain of teleport throws, the mice left head for the nearest entrance of that chain and retry on a wrong landing, instead of exploring outwards. A teleport entrance that threw a mouse counts as floor for the route search. A throw is priced by the entrance's share of landings on the ground that leads on, not as a certain step. The stuck rule does not restart its clock on a throw that lands farther out. What the planner learned about throws survives a bot restart.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** bot, model

**Source:** review of test rounds 18649–18654 (2026-12-14): in 18653, turns 349–898, two mice had no seen-floor way to the exit on any of 1,098 mouse-turns, while both evacuees got in by five throws

- [ ] On round 18653 replayed from turn 349, the leader heads for the chain entrance [385,359]
- [ ] The entrance [408,383], never seen as floor, is usable by the route search (unit test)
- [ ] A restart at turn 335 of 18653 keeps the three throws learned before it
- [ ] The stuck rule's clock is not restarted by a throw that lands farther from the exit (unit test)
- [ ] On the bench, evacuations on maps with teleports do not fall, by the paired runner

## To check first

Reported by the human on 2026-12-14, not yet investigated: a mouse with a teleport in line of sight does not walk straight onto it. In the latest test recording at that time (round 18654 or 18655) an enemy killed a mouse that delayed this way. Find the turn in the recording and the rule that held the mouse back before changing the route search.
