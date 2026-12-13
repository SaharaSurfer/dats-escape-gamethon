# 09: "Hold and look" button

**What to build:** One control in the viewer, for a single mouse or the whole squad: the mice stop where they are and look around. Standing mice take different facings so that all four directions are covered, and a lone mouse alternates. They still eat, step out of a ball's path and follow the fight rules. A second click releases them. The same facing rule applies to any mouse the planner leaves standing.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** bot, viewer

**Source:** TEST-IDEAS 4 and 5; DECISIONS, Navigation (looking around)

- [ ] The viewer has one button; it works on the selected mice or on all
- [ ] Held mice send turn commands that cover four directions between them
- [ ] A held mouse on a ball's path steps off it
- [ ] The order survives until released or until the round ends, and carries the sender's name
