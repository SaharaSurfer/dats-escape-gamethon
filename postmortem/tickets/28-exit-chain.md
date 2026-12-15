# 28: Repeat a mate's teleport chain to the exit

**What to build:** After a mouse evacuates through a chain of teleport throws, the mice left head for the nearest entrance of that chain and retry on a wrong landing, instead of exploring outwards. A teleport entrance that threw a mouse counts as floor for the route search. A throw is priced by the entrance's share of landings on the ground that leads on, not as a certain step. The stuck rule does not restart its clock on a throw that lands farther out. What the planner learned about throws survives a bot restart.

**Blocked by:** None (can start immediately)

**Status:** done (uncommitted, 2026-12-16), on top of ticket 20: 20's throw prices, stall clock and queue order replaced 28's own; 28 added throws kept in the world, unseen entrances as floor, one sender per gate, the chain case and an 8-throw cap a stall.

**Area:** bot, model

**Source:** review of test rounds 18649–18654 (2026-12-14): in 18653, turns 349–898, two mice had no seen-floor way to the exit on any of 1,098 mouse-turns, while both evacuees got in by five throws

Still holds on fresh maps (2026-12-16): 11 of the 26 evacuees in rounds 18782–18793 had been thrown by a teleport within 40 turns before evacuating, against 148 of 256 on the 13–15 December map.

- [x] On round 18653 replayed from turn 349, the leader heads for the chain entrance [385,359]
- [x] The entrance [408,383], never seen as floor, is usable by the route search (unit test)
- [x] A restart at turn 335 of 18653 keeps the three throws learned before it
- [x] The stuck rule's clock is not restarted by a throw that lands farther from the exit (unit test), unless no known way leads back (ticket 20's rule, `TestThrowBackOnWalkedGroundKeepsTheClock`)
- [ ] On the bench, evacuations on maps with teleports do not fall, by the paired runner. Only 28 alone was benched: 241 → 242 over seeds 1–16, paired by hand. The port onto 20 was not benched; seed 2 gave 13 evacuated.

## Related, not part of this ticket: a carrier dawdles beside the exit

Reported by the human on 2026-12-14 as "mice do not go straight into the portal in sight; an enemy killed one". Checked in round 18655, turns 577–581, mouse `733e1111`: it was not killed, it evacuated through the centre exit with 7 coins on turn 581, at 20 HP. Nothing was decided about a fix.

- Turn 577: 11 cells from the exit [411,411] with 7 coins and three enemies in sight, it went for a bag on [400,411] (a cap) and was hit in the back for 50.
- Turn 578: it stood and ate one cheese.
- Turn 579: it stepped one cell to [400,412] for one cheese.
- Turn 580: it headed for the exit through [402,413], which was a wall; the move stopped after 2 of 3 steps on a hatch at [402,412] (the cap took it), and it was hit for 30.
- Turn 581: it was hit in the back for 50 and reached the exit.

The wall cell [402,413] on the turn-580 route was unseen until turn 581: the route search stepped on a cell the predicted map called open. The human also reports that the viewer shows predicted floor behind seen walls and suspects mice walk at walls because of it. This build prices unseen cells by belief (ticket 14).

Not determined: how often a route through an unseen cell ends on a wall and what it costs, whether the prediction ignores a seen wall between the mouse and the cell, and whether the bag and cheese detours follow from a rule or from prices.
