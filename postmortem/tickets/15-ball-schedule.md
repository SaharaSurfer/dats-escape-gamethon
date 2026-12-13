# 15: Ball schedule in time

**What to build:** The planner uses each known ball's schedule turn by turn, with the true hit rule: a mouse is hit when a cell it enters this turn, or its own cell if it stands, is covered by the ball this turn. A mouse on a ball's path steps off it and is never frozen in front of a lane. One mouse crosses a line per turn while the schedule is uncertain; the whole column crosses when it is certain. A mouse stops one cell before an unseen corridor to look, and after a hit by an unseen ball the next mouse stops beside the line and watches. A mouse crosses at most one unseen line per turn. The freeze rule (D28) and the 6-turn forgetting of balls (D14) are retired.

**Blocked by:** 05 (Ball lines kept all round, with a lane layer); 13 (Dense distance field (prefactor))

**Status:** dropped (2026-12-14)

**Area:** bot

**Source:** README 2, Balls; DECISIONS, Balls; TEST-IDEAS suggested order 1–2

- [ ] On round 18548, turns 536–741, the replayed squad crosses the period-3 lane without standing still for more than a few turns and without a hit
- [ ] A unit test covers the hit rule for a moving and a standing mouse
- [ ] On the bench, ball deaths fall against the previous build, and the turns spent looking are reported
- [ ] The retired rules and their code are deleted, and the doctrine entries are updated

## Dropped

Built once and abandoned by the human's decision on 2026-12-14; the code was not kept (commit f607a6af, recoverable from the jj operation log for a while).

- On the paired runner (8 maps) it lost: Score −352 (−491 to −213), Evacuated −9.9, Walked −6,549. The simulator counts a hit on the cell a moving mouse starts from (`roll` in `model/mazegen/native/round.cu`), the opposite of this ticket's hit rule.
- With the simulator patched to the ticket's rule: ball hits −4 (−8.3 to +0.3), Score −97 (−275 to +80), Walked −3,035 (−3,801 to −2,268). The stop-and-look rule before a corridor fired about 350 times a round against about 9 expected.
- The hit rule itself is unsettled: 0 hits in 839 step-offs in the event recordings, against 5 start-cell hits cited by D28 for rounds 18522–18533.

Ticket 16 named this ticket as a blocker; it now depends on 14 only.
