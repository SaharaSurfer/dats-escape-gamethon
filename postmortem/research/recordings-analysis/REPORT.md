# DatsEscape post-mortem: what the recordings say

Analyst: lead post-mortem agent, 2026-12-13. All scripts and outputs live in
`postmortem/research/recordings-analysis/` (this directory; copied from the job scratch dir on 2026-12-14).

## 0. Data, method, visibility caveats

**Corpus.** 164 state recordings (`recordings/*.jsonl`) and 62 team logs (`*.logs.jsonl`) covering **64 distinct rounds** (18510–18571; 7 rounds on 911×911 maps, 57 on 823×823; 3 final rounds). Restarts of the same round are merged by `turnNo` (`rec.LoadAll`), giving 53,738 unique frames. `summary.tsv` lists frames, gaps and log counts per round. Rounds 18510 and 18511 have no team log.

**Frame semantics (verified).** Frame N = arena at the start of turn N; its `moves[]` are the results of the command sent on turn N−1. A team-log line at time t belongs to the first frame received after t: for 2,048 of 2,081 hatch log lines the same frame holds a `reason:"trap"` move result for that mouse at the logged cell (98.4%); the 33 others are mice that began a turn standing on a re-armed hatch (no move result). `reason:"trap"` is also used by the server for ball crushes, so hatch counting uses the log text (`fell into a hatch`, `cap shattered absorbing hatch trap`) and the `trapEvents`/log ball lines to exclude balls.

**Geometry.** Centre (411,411) on 823 maps, (455,455) on 911. Outer ring corridor ≈ radius 393 (437 on 911), inner ring ≈ 199 (220). Zones used below: `spawn` (> outer+3), `oring` (outer ±3), `mid`, `iring` (inner ±3), `inner`, `exit` (≤ 3).

**What is observed vs hidden.** Terrain, loot, bags and balls are only recorded where a mouse of ours was looking (180° forward, unlimited range, occluded). Over 64 rounds the squad saw 667k distinct floor cells, ~3–4% of the mid zone per round. Hatches and teleports are _never_ visible: a hatch is known only when a mouse of ours (or a visible enemy, inferred from HP) steps on it, so every hatch statistic is conditional on _our routes_; a teleport is known only when it threw one of our mice. Loot statistics are biased toward cells near our routes and toward the first ~150 turns near spawn.

Scripts (all `go run ./cmd/<name> ../../../recordings`, outputs saved as `<name>.out`/`.tsv`):

| script              | purpose                                                                                         | output                   |
| ------------------- | ----------------------------------------------------------------------------------------------- | ------------------------ |
| `cmd/summary`       | inventory, log↔frame alignment check                                                            | `summary.tsv`            |
| `cmd/hatches`       | Q1 hatch vs loot, radial profile                                                                | `hatches.out`            |
| `cmd/paths`         | Q2 observed-floor connectivity, on-foot arrivals, evacuee teleport history                      | `paths.out`, `paths.err` |
| `cmd/placement`     | Q4 placement by zone/lattice/wall-neighbours, teleport throws, cheese & coin fate and depletion | `placement.out`          |
| `cmd/outcomes`      | Q6 deaths/damage/evacuations per round                                                          | `outcomes.out`           |
| `cmd/trips`         | Q7 one row per squad; group medians                                                             | `trips.tsv`              |
| `cmd/ballcheck`     | lead's independent check of the ball hit rule (visible straight-rolling balls only)             | stdout                   |
| `cmd/ballcheck`     | independent check of the ball hit rule (visible straight-rolling balls only)                    | stdout                   |
| `cmd/raster`        | ASCII map of a window (`<round> <cx> <cy> <half> [maxTurn]`)                                    | `raster-centre.txt`      |
| `cmd/maze-*`        | Q3 (helper agent)                                                                               | `q3-maze.md`             |
| `cmd/ball-*`        | Q5 (helper agent)                                                                               | `q5-balls.md`            |
| `timing.jsonl` + jq | planning/fetch timing                                                                           | see §6                   |
| `scores.txt`        | running score `(total N)` and kills per round from logs                                         | —                        |

---

## 1. Hatches under loot

**Method.** Denominator = _first traversals_: the first time one of our mice enters a cell in a round (path[0:steps] of the executed command, 190,250 cell-entries). The loot category is what the squad had last seen on that cell at the start of that turn. Numerator = a hatch fired under that mouse on that cell that turn. (A hatch fired by someone else within the previous 5 turns is silent, so all rates are slight under-estimates, equally for all categories.) `hatches.out` §A–C, §I.

| category last seen on cell | first traversals | hatch fired | rate       |
| -------------------------- | ---------------- | ----------- | ---------- |
| **coin**                   | 850              | **1**       | **0.12 %** |
| **cheese**                 | 1,778            | **4**       | **0.22 %** |
| empty seen floor           | 171,293          | 1,678       | 0.98 %     |
| never seen before entering | 14,845           | 199         | 1.34 %     |
| bag                        | 1,484            | 214         | 14.4 %     |

_Confidence._ At the empty-floor rate the coin cells would be expected to hold 8.3 hatches (observed 1, Poisson P(≤1) ≈ 0.002) and the cheese cells 17.4 (observed 4, P(≤4) ≈ 1e-4). **Hatches are (almost) never placed under coins or cheese.** The five exceptions are listed in `hatches.out` §F and were each checked in the raw frames: 18523 t670 [707,331] (cheese visible at 670, hatch + pickup at 671), 18524 t633 [633,629] (cheese seen on arrival, cap absorbed), 18546 t793 [500,408], 18553 t685 [583,127] (coin), 18560 t469 [431,313]. Three further apparent exceptions were ball crushes tagged `reason:"trap"` by the server and are excluded.

_Bags are the opposite_ (14.4 %), but this is causal, not placement: a bag is what a mouse drops when it dies, and 372 of our 1,067 deaths were hatch deaths (enemy mice die the same way). A bag marks a hatch (DOCTRINE D21 already uses this); it does not mean loot attracts hatches.

_Independent cross-check with enemies_ (`hatches.out` §E): visible enemies that moved and whose HP fell by exactly 50 with no attacker or ball nearby: 45 of 8,565 end cells on empty floor (0.53 %), **0 of 73 on coin/cheese cells**. Same direction, small sample.

**Distance dependence** (`hatches.out` §B, §I; 823 maps, seen cells, all categories):

| radius band                       | first traversals | hatches | rate                                               |
| --------------------------------- | ---------------- | ------- | -------------------------------------------------- |
| 0–189 (inside inner ring)         | 21,960           | 281     | 1.28 %                                             |
| 190–199 (inner ring corridor ±3)  | 3,296            | 27      | 0.82 %                                             |
| 200–379 (between rings)           | ~125,000         | ~1,540  | 1.2 % (every 10-cell band between 1.04 and 1.54 %) |
| 380–389                           | 10,277           | 47      | 0.46 %                                             |
| **390–399 (outer ring corridor)** | **12,548**       | **0**   | **0 %**                                            |
| ≥ 400 (spawn band)                | 779              | 0       | 0 %                                                |

Hatch density is flat (~1.2 % of cells entered) from the exit out to radius ~380, drops in the 10 cells just inside the outer ring and is **zero in the outer ring corridor and spawn band** (0 of 14,555 entries). Per 1,000 _observed floor cells_ the distinct-hatch density is 4.3 (mid) and 4.7 (inner) vs 1.0 in the inner ring corridor and 0 in the outer ring. There is no trend with ring index beyond the two corridors being (nearly) hatch-free. Combined with the main result: **a visible coin or cheese is a safe stepping stone; the outer ring is a hatch-free highway.**

---

## 2. Direct paths from spawn / 1st ring to the 2nd ring and the centre

`paths.out`, `paths.err`. Floor union per round, 4-neighbour BFS from the outer ring corridor; "on foot" = the mouse had never been teleported in that life (teleport = log line or `reason:"teleport"`).

| measure                                                                         | result                                                                                                         |
| ------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| rounds where observed floor connects outer ring → inner ring corridor           | **9 of 64** (18516, 18517, 18518, 18520-fa89b5, 18532, 18534, 18541, 18550, 18559)                             |
| length of that observed path                                                    | 284–416 cells (median 338) for a radial gap of 194                                                             |
| rounds where observed floor connects outer ring → exit, or inner ring → exit    | **0 of 64** (exit cells were seen in 7 rounds)                                                                 |
| mouse-lives that reached the inner ring (r ≤ 202) **on foot**                   | **10 lives in 7 rounds**, 108–496 turns after appearing (median 161)                                           |
| mouse-lives that reached it after ≥ 1 teleport                                  | 99                                                                                                             |
| evacuations                                                                     | 14, all first-squad mice; **0 reached the exit without a teleport**                                            |
| of the 14, last teleport landed at radius 9–59 and ≤ 21 turns before evacuating | 13 (e.g. 18559: four mice, last throws on turns 486/548/552/557 landing at r 15–21, evacuated 501/550/554/566) |
| the 14th                                                                        | 18569 `edcefce5`: last throw on turn 207 landed _on_ the inner ring (r 199); walked 71 turns to the exit       |

Spot checks: 18532 `2a1ca4c3` walked from r 367 (turn 25) to r 205 (turn 150) and its first teleport is logged at 00:19:08 (≈ turn 165): on foot confirmed. 18518 `7c9ff8d0` appeared turn 164, reached the ring at 272, first teleport 19:08:02 (≈ turn 320).

Openings ("gates", clusters of floor at ≥ 2.5° spacing where observed floor crosses a ring wall): 377 openings from the outer ring inward were seen over 64 rounds (≈ 6 per round _seen_), 88 entries from the mid zone into the inner ring (36 rounds), 114 openings from the inner ring toward the centre; only 30 of those 114 were connected over seen floor to the outer ring. §3 gives the angular analysis.

**Reading.** Direct spawn→centre walks exist (we reached the second ring on foot 10 times and saw complete floor connections in 9 maps), but we never saw a complete teleport-free route to the exit, and all 14 evacuations ended with a teleport throw into the central region. With our 3–4 % sampling of the mid zone we cannot count paths per map; the organisers' "~3 per map" is consistent with finding a complete outer→inner connection in only 9 of 64 rounds while seeing ~6 outer-ring exits per round. The practical conclusion is stronger than the claim: **the way in is teleports, not corridors** (§4 for throw statistics, §7).

---

## 3. Labyrinth predictability

Full write-up with tables, rasters and commands: `q3-maze.md` (helper agent; programs `cmd/maze-*`, helpers `maze/`, outputs `out/`). Summary:

**Reuse across rounds.** Only two maps were ever reused: the 911 map in rounds 18510–18515 (2,084 of 2,084 overlapping interior passage cells agree) and one 823 map in 18516–18518 (561/561). Every pair from 18519 onward is a fresh map: 783 pairs, agreement 0.56 on 270,849 cell pairs, median kappa −0.01. No map is a rotated, mirrored or lattice-shifted copy of another (8 symmetries × 25 shifts tried; best kappa 0.70 at n=40 is noise). Map memory would have helped only in 18511–18518, where earlier rounds already held 8–23 % of the cells seen after turn 100.

**The fixed frame.** Identical in every 823 map: everything at d ≥ 391 (outer ring corridor, its outer wall, spawn rim; kappa 0.91–1.00), the inner ring corridor (d 196–200), most of the inner ring's outer wall (d = 201, kappa 0.92) and the exit area. Between those parts the maze is at chance (kappa −0.05…+0.05). The disk ends at d ≈ 405.

**Symmetry.** None within a map: dihedral kappa −0.044…+0.049; no k-fold polar symmetry (the only peak, at 90°, is the lattice).

**Lattice (interior, 64 rounds).** Room cells (both coords ≡ 0,3 mod 4) are floor except 207 of 188,652 (0.11 %), which sit in local patches where the lattice is offset by one cell (e.g. 18567 x 404–416, y 663–700). Pillar cells are floor 14.2 % of the time, but only when both neighbouring passage cells are floor (33.8 % then, ≤ 0.2 % otherwise). Passage cells are floor 66.8 %; the passage open rate is 54–75 % depending on how fully passages were observed; radial vs tangential orientation (0.557 vs 0.524) and radial band barely matter; floor density is flat at 0.63–0.65 per 20-cell band outside the rings.

**How much a prior would have helped** (predict cells first seen after turn T, held out by map):

| subset                                 | n (T=100 / 300) | constant    | lattice only  | + D18 cell rules  | + passage context | + frame template |
| -------------------------------------- | --------------- | ----------- | ------------- | ----------------- | ----------------- | ---------------- |
| all later-seen cells                   | 805k / 563k     | 0.68        | 0.823         | 0.824 / 0.826     | no gain           | 0.831 / 0.834    |
| interior frontier (beside known floor) | 3,132 / 6,412   | 0.45 / 0.48 | 0.725 / 0.733 | **0.836 / 0.836** | −33 / −21 cells   | no gain          |
| all frontier                           | 6,332 / 10,027  | 0.57 / 0.55 | 0.804 / 0.781 | 0.855 / 0.848     | –                 | 0.883 / 0.866    |

Dead-end avoidance and straight-corridor features add nothing on true hold-outs. They _look_ strong (0.54 → 0.78) when a known passage is held out of the final map, but that is a visibility artifact: 3,523 of 3,523 rooms with three known-closed sides had the fourth open, because that is the only way we could have looked in.

**Ring crossings.** The ring walls are porous: ≈ 34 openings per 360° on the inner ring's outer side, ≈ 53 on its inner side, ≈ 95 on the outer ring's inner side (upward-biased: squads look where they cross). Opening angles are not regular (mild clustering near the axes, k=4, R=0.31), but the same exact angles recur across maps (e.g. 349.4° in 18517, 18541, 18559, 18565), suggesting a fixed set of candidate gap sites. If "~3 direct paths per map" is true, the bottleneck is the maze between the rings, not the ring walls.

**Bottom line.** A probabilistic map prior buys three things only: the D18 cell rules the bot already had (+11 points on the interior frontier), a stored frame template for the rings and rim (+2–3 points), and map memory for the two reused maps. The interior is otherwise at base rate; exploring it is unavoidable, which is why teleports and speed matter more (§2, §7).

---

## 4. Placement patterns and cheese dynamics

`placement.out`. Distinct objects seen per round, per zone, per 1,000 observed floor cells (bias: the oring is seen in long sightlines and is depleted by other teams within 30 turns, see below; the inner zone is seen only late and only by us).

| per 1,000 floor seen      | oring   | mid     | iring  | inner    |
| ------------------------- | ------- | ------- | ------ | -------- |
| cheese                    | 1.42    | 4.31    | 6.52   | **9.34** |
| coins                     | 0.82    | 2.13    | 2.88   | **4.94** |
| bags                      | 1.00    | 4.18    | 3.86   | 5.39     |
| hatches (found by us)     | **0**   | 4.32    | 1.02   | 4.71     |
| teleports (that threw us) | **0**   | 2.31    | 0.36   | 2.65     |
| floor cells seen (sum)    | 146,964 | 407,985 | 27,472 | 72,201   |

Undepleted densities (first 30 turns, newly seen floor, `placement.out` §F2 `fine 000`): oring 6.15 cheese / 3.74 coins per 1,000; mid 7.2 / 4.9; inner (turns 150+, never depleted) 8.9–9.7 / 4.0–6.1. **Loot gets ~50 % denser toward the centre, and the inner area keeps it all round.** Both ring corridors are trap-poor (hatches 0 and 1.0; teleports 0 and 0.36 per 1,000).

**Local structure** (§B, §C; mid/iring/inner, cells with all 4 neighbours known): coins, cheese, hatches and teleports have the same wall-neighbour distribution as floor in general (0 walls ≈ 27–29 %, 1 wall ≈ 62–68 %, 2 walls ≈ 3–8 %); there are no 1-cell dead ends in a 2-wide lattice. Hatches and teleports slightly avoid pillar-class cells (2.8 % and 1.8 % vs 6.1 % of floor) and 2-wall cells (5.0 % / 3.0 % vs 7.3 %): essentially uniform over floor, independent of loot (§1) and of each other.

**Teleports** (§D; 2,298 throws we experienced): landing Chebyshev distance 1–10 (mode 8, 71 % at 5–9), mean radial gain −0.04 cells (median +0.1), 51 % toward the centre, **37 % land on floor we had never seen**. A throw is an unbiased random jump within radius 10; it never helps on average, but it crosses walls, which is why it is the only thing that ever got us into the central region (§2).

**Cheese: who took it, how fast** (§E, 2,875 distinct cheese cells seen):

| fate of the cheese cell                                            | n                     | share            |
| ------------------------------------------------------------------ | --------------------- | ---------------- |
| picked up by us                                                    | 1,642                 | 57 %             |
| enemy seen on the cell when it vanished                            | 93                    | 3 %              |
| vanished while out of sight (gap 2–5 / 6–20 / 21–100 / >100 turns) | 24 / 26 / 35 / 54     | 5 %              |
| still there at our last sighting                                   | 945                   | 33 %             |
| vanished in sight with no mouse on it                              | 1                     | —                |
| **reappeared after being seen gone**                               | **1** (of 1,875 gone) | no replenishment |

Coins behave the same (1,426 seen: 752 ours, 53 enemy, 69 out of sight, 552 still there, 0 reappeared).

Depletion by zone (density on _newly seen_ floor by turn, §F2):

| turns   | oring cheese /1000    | mid cheese /1000 | inner cheese /1000 |
| ------- | --------------------- | ---------------- | ------------------ |
| 0–29    | 6.15 (n=31,242 cells) | 7.2              | —                  |
| 30–59   | 0.17                  | 7.6              | —                  |
| 60–149  | 0.0–1.2               | 7.8 → 5.1        | —                  |
| 150–299 | 0.00 (n=20,092)       | 4.4 (3.1–6.3)    | 8.9                |
| 300–449 | 0.12                  | 3.5              | 9.6                |
| 450–899 | ≤ 0.12                | 2.3–2.8          | 7.5–9.7            |

**Verdict on "early runners took all the cheese".** True for the outer ring: stripped to zero by turn ~30–60 (other teams' runners). Partly true between the rings: density falls by ~65 % over the round. **False inside the inner ring**: cheese density is constant at ~9/1,000 to the last turn, and we ourselves collected 57 % of all cheese we ever saw (1,642 pieces) and left 945 lying. Cheese scarcity was never our bottleneck; HP management on arrival was (§7).

---

## 5. Balls

Full write-up: `q5-balls.md` (helper agent; programs `cmd/ball-*`, helpers `bl/`, `./run-balls.sh` → `out/balls/`). Independent cross-check by the lead: `cmd/ballcheck`.

**Kinematics: fully deterministic.** Speed exactly 6 cells/turn on both map sizes (4,078 of 4,078 straight transitions). Reflection is an exact mirror with no lost cell (3,823 of 3,823). Each lane end is fixed for the round (0 of 2,180 lanes showed two ends). With both ends known, every later sighting is predicted exactly: 8,559 right, 0 wrong; propagated over the whole round the predicted cell, when visible, held the ball with the right facing in 9,162 of 9,162 frames, so balls exist and roll from turn 1 with a random phase. Period = 2L/gcd(2L,6); most common 3 turns (lanes of length 9: 186 of 597 exact lanes), then 13, 17, 7, 14, 10. Lane length 7–72, median 13; lanes follow the 4-cell lattice (fixed coordinate ≡ 0 or 1 mod 4 in 2,096 of 2,180 lanes; L ≡ 1 mod 4 in 442 of 603). **The OQ5 anomaly is systematic:** 32 distinct lane ends in 26 rounds turn the ball before seen open floor, always at the same cell (e.g. 18535 column 784 at y=337, six times; 18553 row 72 at x=592, seven times); 95.6 % of ends are walls. Cause unknown; treat any unobserved end as possibly short (`out/balls/oq5.txt`).

**Where.** 2,180 lanes seen (median 34 per round): 1,727 in the mid band, 307 inner, 146 on the inner ring, **none** on the outer ring, in the spawn band or the exit zone. An interior lane cell is swept on 49 % of turns (597 exact lanes).

**The real hit rule (contradicts D28's premise).** A mouse is hit iff a cell it _enters_ this turn (or its own cell, if it does not move) is one of the 7 cells the ball occupies this turn (start cell + 6 entered). From 18520-fa89b5 on: 211 of 211 predicted hits were hits, 0 of 453 predicted misses were. **A mouse that starts on the sweep and steps off is not hit**: 564 of 564 such mouse-turns were safe (helper), and the lead's independent check on visible straight-rolling balls only gives 275 step-offs with 0 hits vs 4 of 4 stationary mice hit (`cmd/ballcheck`). D28's "hit whatever it does then" is wrong unless the mouse fails to move (dropped/late command, collision).

**Damage.** Balls caused 24.4 % of all HP lost and 275 of 1,067 deaths (25.8 %); hatches 48.9 % / 34.9 %; enemy hits 24.5 % / 35.6 %; spawn overstay 2.2 % / 3.7 %. Ball share of deaths by era: 41 % (18512–21), 20 % (18522–52), 19 % (18553–67), 31 % (finals).

**Classification of the 773 logged hits:**

| category                                              | hits    |
| ----------------------------------------------------- | ------- |
| ball visible at N−1, mouse stationary                 | 40      |
| ball visible at N−1, mouse moved into the sweep       | 131     |
| seen earlier, exactly predictable                     | 95      |
| seen earlier, lane end unknown                        | 74      |
| teleport landed the mouse on the sweep                | 38      |
| ball never seen before the hit, lane identified later | **294** |
| no ball ever seen on either line through the hit cell | 101     |

88 hits took several mice at once (+120 victims); 70 hits were on stationary mice, 14 of them with a dropped or late command. The bot's fixes worked: visible-or-predictable hits fell from 146 of 208 (early rounds) to 19 of 248 in 18553–18571, and 7 of those 19 were on lanes with an early turnaround. **What remains is blind crossing:** 184 of 248 hits (74 %) in 18553–18571 came from a ball never seen on that lane. On lanes with no earlier sighting 78 of 234 entries were hit (33 %); with the ball listed the frame before, 58 of 3,694 (1.6 %).

**Counter-measures with upper-bound savings over the recorded rounds:**

1. Avoid a predictable ball's sweep and step off when standing on one: 266 of 773 overall, but only 19 of 248 in the last era; requires treating unobserved lane ends as possibly short.
2. **Stop one cell short of an unseen corridor, facing along it, for one turn:** ≈ 190 of the 294 never-seen hits. From the cell beside a lane the ball is listed 75 % of the time. Cost ≈ one stop per first lane entry (~9 per round). Stopping _on_ the first lane cell saves only 29, because the entry cell itself was swept in 228 of those hits.
3. Infer the cycle from two sightings plus known walls: at most 74 more.
4. Stagger the column so a sweep takes one mouse: at most 120 (overlaps with the above).
5. Unavoidable from our data: teleport landings (38) and the 101 hits where no ball was ever seen.

---

## 6. Other findings a future attempt should know

`outcomes.out`, `scores.txt`, `timing.jsonl`, template counts of the 62 team logs.

**Scoreboard.** 14 evacuations and 88 coins delivered in 62 logged rounds (≈ 1,330 points), 191 kills, 109 trip penalties totalling −168. Only 3 rounds scored more than 10 points (18569 final: 223; 18547: 207; 18560: 79); 47 rounds scored 1–10 points from kills only; 12 scored 0. Every evacuation was by the **first squad**: the 111 respawn squads reached the inner ring in 12 % of cases and never evacuated (median life 328 turns, median 2 deaths). Respawning is a cost, not a reset.

**Deaths and damage (62 rounds, 1,067 deaths).** Hatches 372 deaths / 93,600 HP; enemy hits 380 / 45,520 HP; balls 275 / 53,625 HP; spawn overstay **40 deaths / 402 damage ticks** (a bot bug: mice left in the spawn room). Deaths were 11 per first squad (median) — the squad is usually gone or crippled by the time it is deep.

**Wasted turns.** 10,405 moves truncated by a wall (walking into unknown cells) and 8,619 truncated because a mate held the target cell (column formation), i.e. ~19,000 of ~250,000 mouse-turns. 528 commands were dropped because a teleport moved the mouse before it acted. 2,887 of 53,738 frames (5.4 %) had mice but no command sent at all. Planning time p50 242 ms, p95 733 ms, max 2,462 ms; 896 frames took > 1 s and 89 > 1.5 s (turn length ≈ 1.4 s), which D28 already links to 5 ball deaths.

**Observed loot is the safe path.** §1: a coin or cheese cell is 5–8× less likely to be a hatch than empty floor; the outer ring has no hatches at all. A route planner should _prefer_ stepping on visible loot cells and the ring corridor, rather than treating loot as a detour.

**The exit region is ordinary maze.** `raster-centre.txt`: in 18559 and 18569 the 5×5 exit sits in a 2-wide E–W corridor (rows 411–412) with openings also from the south; walls `#EEEEE#` flank it N and S. In 18532 a 7-coin leader got to (427,407), 11 cells from the exit, at 50 HP and was crushed by a ball at [419,400] (turn 642); its three mates each carried 7 coins (21 coins = 315 points) and wandered at radius 100–200 with 25–75 HP and no cheese until the round ended. In 18562 the squad explored a sealed 25×25 pocket NW of the exit (x 387–409) for the last 200 turns.

---

## 7. What distinguished the rounds that evacuated

`trips.tsv` (one row per squad; group medians at the bottom). 7 evacuating squads (18538, 18542, 18547, 18559, 18560, 18565, 18569) vs 55 other first squads vs 111 respawn squads.

| median per squad                                     | evacuating (n=7)    | first squads, no evac (n=55) | respawn squads (n=111) |
| ---------------------------------------------------- | ------------------- | ---------------------------- | ---------------------- |
| reached inner ring (r ≤ 202)                         | 100 %               | 47 %                         | 12 %                   |
| turns to inner ring                                  | **245**             | 415                          | 174*                   |
| mice present on arrival                              | 3                   | 2                            | 1                      |
| mean HP on arrival                                   | **100**             | 83                           | 50                     |
| cheese per mouse on arrival                          | **2.3**             | 0.2                          | 0.0                    |
| gear pieces per mouse on arrival                     | 2.0                 | 1.6                          | 1.0                    |
| teleport throws before the ring / total              | 18 / **76**         | 14 / 17                      | 2 / 2                  |
| hatch hits / ball hits / enemy hits taken            | 44 / 9 / 9          | 24 / 7 / 16                  | 2 / 1 / 2              |
| frames with an enemy within 25 cells before the ring | **59**              | 121                          | 53                     |
| deepest radius reached                               | 4                   | 203                          | 280                    |
| deaths in the squad                                  | 9                   | 11                           | 2                      |
| min radius at squad turn 100 / 200 / 300             | 274 / 257 / **165** | 347 / 312 / 278              | 335 / 351 / 338        |

(*only 13 of 111 respawn squads reached the ring at all.)

What separates success:

1. **Speed to the second ring.** Evacuating squads were at r ≈ 165 by turn 300 and on the ring by ~245; non-evacuating first squads needed 415 turns, leaving no time for the inner maze. Of the 26 non-evacuating first squads that did reach the ring, 9 arrived after turn 550.
2. **Arriving healthy and stocked.** 100 HP, 2.3 cheese and 2 gear pieces per mouse vs 83 HP and 0.2 cheese. Inner-ring hatch density is the highest on the map (§1, §4); a squad arriving at 50 HP with no cheese dies on the first hatch (18561: ring at turn 209 with 1 mouse at 25 HP; dead at 249).
3. **Avoiding enemies on the way** (59 vs 121 enemy-near frames; 9 vs 16 hits taken). Enemy hits were the largest death cause (380), mostly in the spawn band and mid zone.
4. **Teleport luck in the inner region.** Evacuating squads took 76 throws (median); 13 of 14 evacuees were thrown to r 9–59 within 21 turns of evacuating. Non-evacuating deep squads either lacked the throw (18532, 18562 above) or died first (18527: deepest r 12 at turn 895; 18540: r 17 at turn 843 with 7 coins).
5. **Not** preset or bot revision: evacuations happened under `frontier` (4), `expand` (1), `corridor` (1) and both 5- and 7-mice balance; the three best rounds (18569, 18547, 18560) came from three different revisions.
6. **Arrival timing.** The evacuating mice arrived in bunches (18559: turns 501, 550, 554, 566; 18569: 278, 280, 319) because they moved as one column and were thrown by the same teleport; all 88 delivered coins came from mice that appeared on turn 1.

The failure mode of the other 55 first squads: never reached the ring (29 squads, median deepest r 203 — maze/time); reached it too late or too weak (median 11 deaths per squad; 9 arrived after turn 550); or reached deep and could not find the exit before dying or the clock ran out (18527, 18532, 18534, 18540, 18562, 18567 all got within 20 cells).

---

## 8. Most actionable experiments for the still-open test server

1. **Step off the sweep instead of freezing.** Replace D28's "hit whatever it does" ban with the real rule (§5): a mouse on a swept cell that moves to an unswept cell is safe (0 hits in 275 + 564 cases). Expected effect: the 40 stationary-ball hits and many column stalls disappear; test by replaying 18548 turns 536–741 (squad stood 200 turns before a period-3 lane).
2. **Look before crossing an unseen corridor.** Stop one cell short of a corridor the squad has never looked along, facing it, for one turn; the ball shows 75 % of the time. Upper bound ≈ 190 of 294 blind hits (§5). Measure hits per 1,000 lane entries vs the recorded 33 %.
3. **Treat visible coins/cheese and the outer ring as the safe path.** Prefer routes through loot cells (hatch rate 0.1–0.2 % vs 1.0 % on empty floor, §1) and the hatch-free outer ring corridor; drop the loot-is-a-detour cost. Measure hatch hits per 1,000 first traversals (recorded: 11).
4. **Race to the second ring by turn ~250 with full HP and ≥ 2 cheese per mouse, then hunt teleports inside.** Every evacuation came from a first squad that was on the ring by ~245 at 100 HP with 2.3 cheese and was then thrown within 60 cells of the exit (§2, §7). Inside the inner ring cheese is never depleted (9/1,000 all round, §4), so heal there. Deliberately stepping on known inner-area teleports (D27/D31) is the lever; a throw is a 10-cell random jump that crosses walls (§4).
5. **Stop respawning into the mid maze without a plan.** 111 respawn squads produced 0 evacuations and 12 % ring arrivals (§6). Either recall early to re-roll the spawn toward a known gate, or play respawn squads as outer-ring coin-and-cheese farmers (the outer ring has no hatches, no balls and no teleports, §1 §4 §5) feeding the first squad's known route.
6. **Fix the cheap losses:** 40 spawn-overstay deaths, 528 commands dropped after a teleport, 5.4 % of frames with no command, 896 frames over 1 s of planning (§6).

## Appendix: reproducing

```
cd postmortem/research/recordings-analysis
R=../../../recordings
go run ./cmd/summary   $R > summary.tsv
go run ./cmd/hatches   $R > hatches.out
go run ./cmd/paths     $R > paths.out 2> paths.err      # EVAC:/ON FOOT: lines in paths.err
go run ./cmd/placement $R > placement.out
go run ./cmd/outcomes  $R > outcomes.out
go run ./cmd/trips     $R > trips.tsv
go run ./cmd/raster    $R 18559-03e935 411 411 24       # centre of a round that evacuated
```
