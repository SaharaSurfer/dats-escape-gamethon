# 16: Space-time leader search with reservations

**What to build:** The leader plans in space and time over a window of about 8–12 turns, with up to its speed in steps per turn, a terminal cost from the distance field, and a table of reserved end cells that includes mice standing still. It keeps its frontier unless a new one is about 8 cells better; when vision reveals the target before arrival, the commitment passes to the best frontier near it. Cells of a back-and-forth loop are banned for a while. Its command is cut at the first unknown cell that is probably a wall. The committed frontier and the reason for each change show as marks in the viewer. Members still follow as today.

**Blocked by:** 14 (Cell prices from the predicted map and hatch zones)

**Status:** dropped on 2026-12-16

**Area:** bot

**Source:** README 4, Pathfinder (redesign 4–5); DECISIONS, Navigation; research/pathfinder (prototype)

- [ ] Planning stays within a hard budget of about 100 ms per turn
- [ ] On the bench: fewer turns with no move, fewer moves cut by walls, and fewer turns to ring 2 than the previous build
- [ ] The commit margin and loop ban are preset values
- [ ] The frontier re-targeting rules this replaces are deleted

## Why dropped (2026-12-16)

Measured on test rounds 18794–18801, which carry tickets 13 and 14, against the Dec 12 rounds the redesign was drawn from:

- Leader moves cut by a wall fell from 22.1% to 10.3% of leader turns; the prototype reached 8.5%.
- Mate collisions fell from about 4.9% to 2.3% of mouse-turns; leader turns with no move are 1.7%.
- Back-and-forth loops are rare: the leader is back on a cell from 3–20 turns before on 3–8% of its turns.
- Planning: p50 115 ms, p95 522 ms; 5 of 8,693 turns overran the turn.

What stays is wandering: 23 episodes of 60+ turns with no new closest approach, 43% of mouse-turns. In 18795, turns 385–717, the leader swung between frontiers at x≈355 and x≈419, up to 93 steps apart, and stayed about 200 from the centre. Replayed on the recorded maze, 246 of 252 frontier switches came when the kept unseen cell was seen, mostly once the leader got there; the margin never fired.

So only the handoff was built: once the kept cell is seen, the commitment passes to the best frontier within `handoffNear` cells of it. Paired simulator runs against the previous build (`model/mazegen -pair`, preset `frontier`, size 823, 900 turns, 40 maps each):

| handoffNear | Score B − A per map, 95% interval | Maps worse | Evacuated B − A | Coins delivered B − A |
| ----------- | --------------------------------- | ---------- | --------------- | --------------------- |
| 6           | −114 [−194, −35]                  | 28 of 40   | −1.65           | −7.75                 |
| 20          | −54 [−139, +32]                   | 25 of 40   | 0 and −0.85     | −2.4 and −5.0         |

At radius 20 the two batches of 20 maps were run apart, so evacuations and coins are given per batch; the score is pooled over 40 maps.

On the generated 40-room mazes of `TestMazeRuns` the handoff looked like a gain (365 → 206 turns at radius 6), and on the recorded mazes of `TestRecordedMaze` a loss; the full simulator settled it. Live, 18804 (radius 6) and 18806 (radius 20) scored 519 each, inside the previous build's spread of 0–765.

The wandering in 18795 looked like a search for the way through the inner ring: see ticket 30. The reservation table moved to ticket 17.
