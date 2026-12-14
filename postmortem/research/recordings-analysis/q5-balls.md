# Q5: Rolling balls, how they move and how much damage they cost us

Data: 64 rounds of state recordings, plus team logs for 62 of them (18510-1e793d and 18511-3736ab have no logs, so damage figures cover 18512..18571).
Code: `cmd/ball-*` with shared helpers in `bl/` (built on `rec`). Rerun everything with `./run-balls.sh`; outputs go to `out/balls/`.
Turn convention: frame N is the state at the start of turn N. A ball-hit log line attached to frame N happened while the server processed the command we sent on turn N-1.

## Headline findings

1. **Ball motion is fully deterministic, with no exceptions in the data.** A ball moves exactly 6 cells per turn on both map sizes: 4,078 of 4,078 straight transitions. It reflects with no lost cell: in all 3,823 reflections the displacement parity is even. Each ball has one fixed turnaround per lane side: none of 2,180 lanes showed two different ends. Once both ends are known, every later sighting is predicted exactly: 8,559 ok, 0 bad. Propagated backward and forward over the whole round, the prediction puts the ball on a visible cell in 9,162 frames, and it is listed at exactly that cell and facing in all 9,162 of them. The reverse also holds: `traps[]` never listed a ball off its predicted cell (0 cases), and every one of 16,984 sightings lies on a cell in that frame's `cells`.
2. **The real hit rule is narrower than "any intersection".** A mouse is hit when a cell it **enters** this turn (or its own cell, if it does not move) is one of the 7 cells the ball occupies this turn: its start cell plus the 6 cells it enters. Timing within the turn does not matter. A mouse that **starts on the sweep and steps off** is not hit.
   - From 18520-fa89b5 on, the rule held in 211 of 211 positives and 0 of 453 negatives.
   - Across all eras, 564 mouse-turns started on a swept cell and stepped off without entering one, with 0 hits.
   - This **contradicts D28's premise** ("a mouse that ends a turn where a ball rolls next is hit whatever it does then"). That only holds for a mouse that ends up not moving.
   - Evidence: `out/balls/rule.txt` (lines `X`, `Y`; program `cmd/ball-rule`).
3. **Balls caused 24.4% of all HP we lost and 25.8% of our deaths** (275 of 1,067). By era, the ball share of deaths was 41% (18512–21), 20% (18522–52), 19% (18553–67) and 31% in the finals (18569–71).
4. **What is left after the bot's fixes is mostly balls we never saw.** In rounds 18553–18571, 184 of 248 ball hits (74%) came from a ball never seen on that lane before the hit. Only 19 (8%) came from a visible or exactly predictable ball, and 7 of those 19 were on lanes where the ball turned before reaching a wall (OQ5).
5. **Crossing a lane blind is very dangerous.** On a lane where a ball had never been seen, 78 of 234 entries were hit (33%). With the ball listed in the previous frame, 58 of 3,694 entries were hit (1.6%). Averaged over 597 exactly known lanes, an interior lane cell is swept on 49% of turns.

---

## 1. Ball kinematics (`cmd/ball-tracks`, `cmd/ball-oracle`, `cmd/ball-oq5`)

I matched balls between consecutive frames within the same wall segment: the same row or column, bounded by walls known in the whole round. (`out/balls/tracks.txt`, `out/balls/tracks/transitions.tsv`)

| Transition N to N+1                                              | count                                  |
| ---------------------------------------------------------------- | -------------------------------------- |
| straight, same facing, displacement = 6                          | 4,078 (911 maps: 205; 823 maps: 3,873) |
| straight, any other displacement                                 | **0**                                  |
| reflected once (facing flipped, even displacement from -6 to +4) | 3,823 (odd parity: 0)                  |
| ball not visible in N+1                                          | 9,040                                  |

- **Speed is exactly 6** on both map sizes. A ball at an end cell facing outward rolls 6 cells back on the next turn.
- **Reflection** is a mirror with no lost cell. The ball steps k cells to the end, then 6-k back, and its facing becomes the direction of its last step. For example, in 18545-dea1d8 the ball was at [639,105] facing up in frame 13 and at [639,109] facing down in frame 14: one cell to y=104, then five cells back.
- **Determinism and periodicity.**
  - 603 lanes had both ends seen reflecting and held a single ball (no lane ever showed two balls at once). Predicting every later sighting from the first one gives 8,559 correct and 0 wrong (`tracks.txt`).
  - Propagated across all frames of the round (`out/balls/oracle.txt`): the predicted cell was visible in 9,162 frames and the ball was listed there with the right facing every time. It was never listed when the predicted cell was hidden.
  - So a ball exists and moves from turn 1, unseen or not. Its state at turn 0 is uniformly spread along the cycle, so there is no global phase.
- **Period.** Position repeats after 2L/gcd(2L,6) turns, where L = hi - lo. Over the 597 exact lanes in rounds with logs, the most common periods are 3 turns (186 lanes, all with L=9), 13 (103), 17 (77), 7 (44), 14 (36) and 10 (32) (`exposure.txt`).
- **Where a ball turns.** Of 3,823 reflections, 3,668 turned at a known wall, 100 before a cell never seen, and **55 before seen open floor**. Those 55 are 32 distinct lane ends in 26 rounds, listed in `out/balls/oq5.txt`. Of the 1,206 ends of the 603 exact lanes, 1,153 are walls (95.6%), 25 lie before unseen cells and 28 before seen floor.
  - The early turnarounds are fixed properties of a lane, not transient blocking. The same cell turned the ball every time: 18535-fe9445 column 784 at y=337, six times between turns 379 and 516; 18553-cf4bde row 72 at x=592, seven times.
  - The cell beyond was never a hatch or teleport entrance in our logs (0 of 32). It was occupied by a mouse or enemy in only 5 of the 55 events.
  - All 32 cells beyond have 1 or 2 open side cells. That does not discriminate, because 8,010 of 8,022 interior lane cells also have an open side cell: lanes run in 2-wide passages.
  - **Cause unknown. Treat each unobserved end as possibly short.** The wall-bounded segment gives the right end 95.6% of the time; predicting sightings from wall-bounded segments alone gives 13,701 correct and 1,103 wrong.
  - Examples: 18545-dea1d8 column 639 ends at y=104 with [639,103] seen floor (the original OQ5 case). 18561-68a7eb column 459 ends at y=34 with [459,33] floor. 18570-a50e09 column 615 ends at y=727 with [615,728] floor.

## 2. Where balls live (`cmd/ball-lanegeo`, `out/balls/tracks/lanes.tsv`)

- **Lanes seen:** 2,180, one ball each (1,147 on rows, 1,033 on columns). That is 4 to 59 per round, median 34. Only lanes we saw are counted.
- **Radial band:** 1,727 lanes in the mid band, 307 inner, 146 on the inner ring, and **none** in the exit zone, on the outer ring or in the spawn band.
- **Lattice:**
  - Relative to the centre, the lane's fixed coordinate is 0 or 1 mod 4 in 2,096 of 2,180 lanes. Lanes run along the 2-cell bands of the 4-cell lattice.
  - On the 603 exact lanes, lo is 0 mod 4 in 506 lanes and hi is 1 mod 4 in 505.
  - L = hi - lo is 1 mod 4 in 442 lanes (L = 9, 13, 17, 21, 25), 2 mod 4 in 98, 3 mod 4 in 37 and 0 mod 4 in 26.
  - L ranges from 7 to 72, median 13. L=9 (10 cells, period 3) is the most common, at 189 lanes.
- **Lane length by band:** mid median 13 (n=511), inner median 13 (n=60), inner ring median 11 (n=32, maximum 72).

## 3. How far ahead a ball is visible

A lane is in view only while one of our mice faces along it. For the 773 hits, turns between the lane's last sighting and the decision frame N-1 (`hits.txt`):

| Last seen                | hits                                                                                |
| ------------------------ | ----------------------------------------------------------------------------------- |
| visible at N-1           | 175                                                                                 |
| 1–3 turns before         | 15                                                                                  |
| 4–10                     | 68                                                                                  |
| 11–50                    | 77                                                                                  |
| more than 50             | 32                                                                                  |
| **never before the hit** | **406** (301 on a lane identified later, 105 on a line where no ball was ever seen) |

For 197 of the 294 hits on lanes identified later (category U1 below), the first sighting is the result frame of the hit itself.

When a mouse steps onto an exactly known lane from off it (`exposure.txt`, 5,789 entries):

| Ball status at decision time | entries | hit | hit rate |
| ---------------------------- | ------- | --- | -------- |
| listed in frame N-1          | 3,694   | 58  | 1.6%     |
| seen earlier, not in N-1     | 1,861   | 75  | 4.0%     |
| never seen on the lane       | 234     | 78  | **33%**  |

How often the ball is listed while one of our mice stands on its lane or on the parallel row beside it (mouse-frames, `exposure.txt`):

| Position and facing                              | listed               |
| ------------------------------------------------ | -------------------- |
| on the lane, facing across it                    | 1,137 of 1,154 (99%) |
| on the lane, facing toward the ball              | 785 of 805 (98%)     |
| on the lane, facing away                         | 299 of 747 (40%)     |
| one cell beside the lane, facing across it       | 3,875 of 5,141 (75%) |
| one cell beside the lane, facing toward the ball | 4,102 of 4,368 (94%) |

## 4. Damage accounting (`cmd/ball-damage`, `out/balls/damage.txt`, 62 rounds with logs)

| Cause          | damage events | absorbed or blocked | HP lost | share of HP | deaths                                   | share of deaths |
| -------------- | ------------- | ------------------- | ------- | ----------- | ---------------------------------------- | --------------- |
| ball           | 775           | 60 (cap)            | 45,410  | 24.4%       | 275                                      | 25.8%           |
| hatch          | 2,082         | 210                 | 90,995  | 48.9%       | 372                                      | 34.9%           |
| enemy hit      | 1,262         | 62                  | 45,520  | 24.5%       | 380                                      | 35.6%           |
| spawn overstay | 402           | 0                   | 4,020   | 2.2%        | 40                                       | 3.7%            |
| total          |               |                     | 185,945 |             | 1,067 (equals the 1,067 "died at" lines) |                 |

HP lost is the logged damage. For a fatal ball crush it is the HP the mouse had in the previous frame. For a fatal enemy hit it is the logged nominal damage, so it may overstate. Ball damage is always 75; all 428 hit lines with a cell say "damage 75".

| Era                | ball events | ball deaths / all deaths | ball HP / all HP |
| ------------------ | ----------- | ------------------------ | ---------------- |
| 18512–18521        | 208         | 106 / 258 (41%)          | 32%              |
| 18522–18552        | 318         | 81 / 409 (20%)           | 24%              |
| 18553–18567        | 183         | 60 / 310 (19%)           | 20%              |
| finals 18569–18571 | 66          | 28 / 90 (31%)            | 28%              |

Per-round figures are at the bottom of `damage.txt`.

## 5. Classification of the 773 ball hits (`cmd/ball-hits`, `out/balls/hits.tsv`)

For each hit I took the mouse's start cell from frame N-1, the command it sent on turn N-1, and the steps it executed from frame N's moves. Teleport landings come from the log. The lane was identified when the oracle sweep covered the hit cell, which happened for 610 hits. The oracle uses reflection-observed ends, falling back to the wall-bounded segment ends, and every sighting has to agree with it. For those 610 hits the entered-cells rule matched every one.

| Tag                                                                                                               | count                                                                                             |
| ----------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| (a) hit cell seen as floor by N-1 / unseen at N-1                                                                 | 674 / 99                                                                                          |
| (a) first time any of our mice stood on the hit cell                                                              | 649                                                                                               |
| (b) lane seen before N-1 / never seen (lane identified later) / no ball ever seen on either line through the cell | 367 / 301 / 105                                                                                   |
| (c) ball visible in frame N-1                                                                                     | 175                                                                                               |
| (d) stationary                                                                                                    | 70: 44 no path sent, 12 path sent but 0 steps, 14 path sent with no move result (dropped or late) |
| (e) started the turn on the lane / start cell on this turn's sweep                                                | 114 / 98                                                                                          |
| (f) multi-mouse hits                                                                                              | 208 hits in 88 groups (63 of two mice, 18 of three, 7 of four); 120 "extra" mice                  |
| teleported this turn                                                                                              | 38                                                                                                |

Mutually exclusive categories:

| Category                                                     | hits    | of which deaths | 18512–21 | 18522–52 | 18553–67 | finals |
| ------------------------------------------------------------ | ------- | --------------- | -------- | -------- | -------- | ------ |
| V1 ball visible at N-1, mouse stationary                     | 40      | 22              | 19       | 16       | 4        | 1      |
| V2 visible, mouse moved along or off the lane into the sweep | 44      | 27              | 43       | 0        | 0        | 1      |
| V3 visible, mouse stepped onto the lane into the sweep       | 87      | 34              | 68       | 10       | 4        | 5      |
| S1 seen earlier, exactly predictable at N-1                  | 95      | 29              | 16       | 75       | 3        | 1      |
| S2 seen earlier, an end unknown, at least 2 sightings        | 28      | 6               | 1        | 22       | 5        | 0      |
| S3 seen earlier, an end unknown, 1 sighting or no oracle     | 46      | 19              | 5        | 25       | 7        | 9      |
| T teleport landed the mouse on the sweep                     | 38      | 12              | 3        | 11       | 19       | 5      |
| U1 never seen before the hit, lane identified later          | 294     | 60              | 39       | 124      | 104      | 27     |
| U2 no ball ever seen on either line through the hit cell     | 101     | 64              | 14       | 34       | 36       | 17     |
| **total**                                                    | **773** | **273**         | 208      | 317      | 182      | 66     |

"Exactly predictable at N-1" means a sighting at or before N-1, with each end either seen reflecting by N-1 or a wall known by N-1 that matches the true end.

The cross-tab in `hits.txt` also shows:

- **V1:** 34 of 40 started on a sweep that was exactly predictable at N-2.
- **U1:** the entry cell itself was swept in 228 hits; the entry cell was not swept in 29.

The bot's visible-ball avoidance and D28 worked. V and S1 hits fell from 146 of 208 in 18512–21, to 101 of 317, then 11 of 182, then 8 of 66.

### 35 hits fell on lanes with an early (OQ5) turnaround

These are V3 16, V2 6, S1 7, S2 2, U1 3, V1 1. They include **7 of the 9 V3 hits in 18553–18571**:

- **18561-68a7eb turn 106:** four mice hit at [459,35] and [459,39]. The lane on column 459 ends at y=34, but walls bound it at 31.
- **18570-a50e09 turn 485:** three mice hit at [615,726]. The lane ends at 727; walls bound it at 740.
- **18545-dea1d8 turn 14:** two mice hit at [639,108].

The prediction ran the ball on to the wall, and the mice walked into its return.

## 6. Counter-measures over the recorded rounds

Each line reads "would have avoided X of Y hits". These are upper bounds, assuming the rest of the plan still works.

- **(i) Never enter a cell of a predictable ball's 7-cell sweep, and step off one if standing on it.**
  - With the knowledge available at N-1, this covers V1 + V2 + V3 + S1: **266 of 773** hits, 112 of them deaths.
  - In 18553–18571 it covers only 19 of 248. Of those, 7 are OQ5 lanes, which this rule only saves if unobserved ends are treated as possibly short.
  - The V1 hits need the mouse to actually move. 14 of the 40 were dropped or late commands (planner latency), 7 were blocked moves with 0 steps, and 19 were mice the bot chose to leave in place.
  - Given the hit rule, D28's ban on resting where the ball rolls next matters only when the mouse might fail to move. Starting on the sweep and stepping off was safe 564 of 564 times.
- **(ii) Stop one cell before an unseen corridor, facing it, before crossing.**
  - Blind entries are hit 33% of the time (78 of 234); entries with the ball listed are hit 1.6%. From one cell beside the lane, facing across it, the ball was listed 75% of the time.
  - Applied to the 257 U1 hits that entered the lane from off it, that gives about **190 of 294 U1 hits** avoided (0.75 × 257 = 193), or 75 of 104 in 18553–67.
  - The same logic applies to some of the 101 U2 hits, which cannot be verified.
  - Stopping _on_ the first lane cell instead would see the ball 99% of the time, but it saves only 29 of 294: in 228 U1 hits the entry cell itself was swept that turn.
  - Cost: at least one stop per first entry into a lane. That is 559 first entries of exactly known lanes over 62 rounds, about 9 per round, and more in practice, because the bot cannot tell which corridors hold balls.
- **(iii) Infer the cycle from sightings.** Motion is exactly deterministic, and 95.6% of ends are the wall-bounded segment end, so one sighting plus known walls predicts most balls. The candidates are S2 + S3: **at most 74 of 773** (S2 alone, with at least 2 sightings: 28). In 18553–18571 the figure is 21 of 248.
- **(iv) Stagger the column so a ball hits at most one mouse per turn:** **at most 120 of 773** (120 extra mice in 88 multi-hit groups; 31 in 18553–18571). This overlaps with (i) and (ii).
- **(v) Other:**
  - Teleport landings onto a sweep: 38 hits, 24 in 18553–18571. Avoiding cells next to lanes when stepping on a known teleport would address these; the landing is random within 10 cells.
  - Learning a short end: after one observed reflection at a non-wall cell, the end is fixed for the rest of the round.

**What cannot be known:** 105 hits (U2) came from lines where no ball was ever seen, so their lane, ends and phase are unknown. Estimates for them rest on the U1 rates. For the 294 U1 hits, the ball's position before the hit is known only from later sightings, so the oracle gives it in hindsight.

## Spot checks (`out/balls/spot.txt`)

Frames N-2 to N are printed with ball positions, mouse positions, commands and results.

- **18553-cf4bde result 88 (U1).** Mouse 49965f82 walked [543,132] to [547,135]. No ball was listed in frames 86–87. Frame 88 shows a ball at [542,135] facing left: it started at [548,135] and swept through [547,135]. Log: "hit by rolling ball at [547 135]".
- **18555-f8f418 result 366 (V1).** Ball [361,88] facing left in frame 365. Mouse 95d3f95d stood on [356,88]; its command [[356,87]] executed 0 steps. The ball reached [355,88] and hit it.
- **18561-68a7eb result 106 (V3, OQ5).** Ball [459,34] facing up in frame 105, then [459,40] facing down in 106: it turned at y=34, before seen floor [459,33]. Four mice walking column 459 and 460 were hit at [459,35] and [459,39].
- **18560-230905 result 335 (S1).** Mouse 3b112f2d took a 10-step path through [423,277] on column 423, whose ball was last seen 7 turns earlier and was exactly predictable.
- **18545-dea1d8 result 14 (V3, OQ5).** Ball [639,105] facing up in frame 13 turned at 104 and came back to [639,109]. Mice 10c20042 and 705087f2 had entered [639,108] and were hit.

## Notes

- Rounds up to 18520-f50846 report `traps[].active`. Disarmed balls (`active:false`) satisfied the hit rule 57 times and hit only 3 times (`rule.txt`, rows starting `W`). After that round the field is absent, and the rule never failed.
- Only 4 intersections involved immune mice, and all 4 were hits.
