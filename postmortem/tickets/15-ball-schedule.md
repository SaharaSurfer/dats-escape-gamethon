# 15: Ball schedule in time

**What to build:** The planner uses each known ball's schedule turn by turn, with the true hit rule: a mouse is hit when a cell it enters this turn, or its own cell if it stands, is covered by the ball this turn. A mouse on a ball's path steps off it and is never frozen in front of a lane. One mouse crosses a line per turn while the schedule is uncertain; the whole column crosses when it is certain. A mouse stops one cell before an unseen corridor to look, and after a hit by an unseen ball the next mouse stops beside the line and watches. A mouse crosses at most one unseen line per turn. The freeze rule (D28) and the 6-turn forgetting of balls (D14) are retired.

**Blocked by:** 05 (Ball lines kept all round, with a lane layer); 13 (Dense distance field (prefactor))

**Status:** ready-for-agent

**Area:** bot

**Source:** README 2, Balls; DECISIONS, Balls; TEST-IDEAS suggested order 1–2

- [ ] On round 18548, turns 536–741, the replayed squad crosses the period-3 lane without standing still for more than a few turns and without a hit
- [ ] A unit test covers the hit rule for a moving and a standing mouse
- [ ] On the bench, ball deaths fall against the previous build, and the turns spent looking are reported
- [ ] The retired rules and their code are deleted, and the doctrine entries are updated
