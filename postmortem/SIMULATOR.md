# Simulator: state and candidate improvements

The trap simulator our teammate built during the event (`model/mazegen/`, from the branch `model/trap-sim`) is the base of the offline bench in [README.md](README.md), section 6, step 2. This file records what it does today, what we measured on 2026-12-14, and the improvements we may make. The improvements are candidates: none is decided or built.

How to run it and what its output fields mean: [model/mazegen/README.md](../model/mazegen/README.md). Its first experiment (D29 and hatch step-off over 12 paired maps): [model/analysis/paired-planner-18543.md](../model/analysis/paired-planner-18543.md).

## What it does today

One command plays a full solo round of the real Go planner and a preset on a generated map and prints one JSON line:

```sh
go run ./model/mazegen -play frontier -size 823 -turns 900 -seed 1
```

- **Simulated:** the fitted maze generator (`-maze regions` selects the old one); directional vision and unseen terrain; hatches, balls and teleports at 1.21%, 0.34% and 0.55% of eligible floor (none near a spawn, in the outer ring or the spawn band), spaced and placed as measured (candidate 4); teleport landings as measured; loot by zone and gear; healing; collisions between mates; recall, respawn and exit scoring with penalties; the server's decision deadlines on a simulated clock (each decision takes exactly the planner's 350 ms budget; one whose budget reaches the deadline becomes a wait).
- **Reported:** evacuations, coins delivered, deaths by cause (hatch, ball, spawn, enemy), kills, trap hits, closest approach to the exit, expeditions, score and penalties, planning time (measured, on stderr, outside the result), and the dense numbers (candidate 3).
- **Scripted, not played:** opponents, groups of three patrolling ring 1 that dash when they can (candidate 6).
- **Approximate, by its own readme:** ring access, supply, early ball turnarounds. `-survey N` prints the generated maps' statistics beside the measured ones.
- It builds against the current planner unchanged and its tests pass. It needs Go and a C++17 compiler; CUDA is optional and absent on our machine.

## Measured on 2026-12-14

- **Speed, one round alone:** 900 turns in 138 seconds on one core, about 0.15 seconds per turn. The server took about 1.8 seconds per turn in the finals (27.5 minutes per round), so one core plays about 10 times faster than the server.
- **Where the time goes:** mostly our planner (median 72 ms per turn, 95th percentile 170 ms).
- **In parallel:** each round uses one core. 16 rounds at once on 20 cores finished in 7.9 minutes, about 30 seconds per map. Each round slowed to 426 seconds and 43 decisions missed the real-time deadline, so the results were distorted. Since the deadline counts in simulated time (candidate 1, built), load no longer changes the result: seeds 1–16 at size 401 and 300 turns gave byte-identical result lines alone and 16 at once, and so did seed 1 at size 823 and 900 turns (163 s alone; 436–575 s per round beside 15 others, with decisions measured up to 2.4 s and none late). A full-size round peaks at 84 MB.
- **It is far easier than the server.** `frontier` on seeds 2–17 evacuated in 15 of 16 rounds (118 mice, 274 coins, 97 deaths: 18 hatch, 52 ball, 27 at spawn). Live we evacuated in 7 of 62 rounds. Only differences between builds mean anything, not absolute numbers. These figures include the 43 late decisions and are not a clean baseline; a rerun under the simulated clock would be.
- **It is noisy.** Our teammate's estimate: about 85 paired maps to resolve a mean difference of 2 coins.

## Candidate improvements, in order

1. **Count the deadline in simulated time.** Built: every decision takes exactly the planner budget on a simulated clock, so rounds in parallel give the same result as one. A slow planner no longer loses turns in the simulator; it shows only in the measured planning times.
2. **A paired runner.** Built (ticket 08): `go run ./model/mazegen -pair A,B -play frontier -maps 16` plays two jj revisions (or, with `-pair A -play P,Q`, two presets) on the same seeds, `-workers` rounds at a time, and prints per number the mean per-map difference with a 95% Student t interval and the maps where B is higher, lower and equal. The map is the unit of comparison. Without git worktrees, it exports each revision read-only (`jj file show`) into a temporary directory and replaces its `model/mazegen` with the working copy's, so both sides play the same simulator; revisions before ticket 07 do not build with it. A build against itself gives exactly 0 on every map. Run steps: [model/mazegen/README.md](../model/mazegen/README.md), "Paired runs".
3. **The dense numbers in the output** (README section 1, Measuring progress): turns to pass each ring, HP lost per new cell by cause, coins carried past ring 2, deaths by cause and turn, turns from a respawn back to the previous depth. Built (ticket 07): the result's `Dense` is what `model/dense` counts from the lines the round records, the same code that scores a live round. The arena writes the team log a live round gets from the server (damage by cause, evacuations with points, penalties), since a live round's score and causes of death come from there, and the recording ends with the final state, which shows the last turn's deaths. Deaths by cause and the score equal the arena's own counts, and `model/scoreboard` scores a `-record` recording with the same numbers.
4. **Realism,** to bring the evacuation rate down towards the server's. Built (ticket 12):
   - the fitted maze generator from [research/mapmodel/](research/mapmodel/) (`cmd/sim`), the default; the old one, fitted to two rounds, stays as `-maze regions` until ticket 26 compares them;
   - the measured trap spacing ([research/trap-spacing/REPORT.md](research/trap-spacing/REPORT.md)): a trap-free 5×5 square around every trap, no trap on or within 2 cells of a ball lane, lanes at least 5 apart. Balls are placed first;
   - teleport landings as measured ([README.md](README.md), section 2): a fresh random free cell within Euclidean radius 10, never on a hatch or teleport;
   - ball lanes as measured: L = hi − lo drawn from the 603 fully seen lanes (7–72, median 13), none in the outer ring, spawn band or exit zone;
   - loot placement by zone, with no hatches under coins or cheese.
   - Still off: the fitted maze's passages are 60% floor against 66.8% measured and its pillars 11.6% against 14.2%; 91% of lanes have L ≡ 1 mod 4 against 73%; the ball count has no measurement behind it.
5. **A check of the simulator against recordings.** Replay the planner on recorded rounds and compare the dense numbers per trip (hatch hits per new cell, turns to ring 2) with the simulator's, so we know which numbers it can be trusted on.
6. **Opponents.** Built in its cheap first form (ticket 27): `-opponents N` groups of three scripted mice (16 by default, 0 for none) patrol ring 1, close in on our mice they see and dash when a hit would land, under the arena's rules for dashes, hits, armour, immunity and kills; the bot receives them in `enemy[]` as live. Enemies caused 24.5% of our HP loss live, mostly in the spawn band; the simulated HP lost to them in the band falls within the live range, but the simulated squad mostly crosses the band while immune. Rules: [model/mazegen/README.md](../model/mazegen/README.md), "Opponents".

## Open points

- `model/mazegen/` is copied into the working copy from `model/trap-sim` and not yet committed.
