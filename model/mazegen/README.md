# Headless solo rounds

Paths that start with `research/`, here, in the code and in the output of `-survey`, point at reports removed after the event. They are in the repository's history, under `postmortem/` at commit `f8a80397`.

Run the working copy's Go planner and preset through a full round with traps, from the repository root:

```sh
go run ./model/mazegen -play default -size 823 -turns 900 -seed 1
```

The command needs Go and a C++17 compiler. The final stdout line is the result as JSON; it does not depend on the machine's speed or load, so rounds may run in parallel. The measured planning times go to stderr as a JSON line. Compare builds on the same seeds, at the same size, with the same preset and turn limit; `-pair` (below) does so. A seed fixes the generated map, placement, and initial spawn. Later random draws may differ after the bots make different choices. Record the seed, revision, preset and deadline configuration with each result. A repeated seed checks run-to-run variation.

The CPU implementation and optional CUDA implementation share the arena rule source. To run the original Go planner with the arena on CUDA, compile the arena once, then add `-engine /tmp/mouse-arena` to the Go command.

```sh
nvcc -O2 -std=c++17 -gencode arch=compute_80,code=compute_80 \
  model/mazegen/native/round.cu -o /tmp/mouse-arena
MAZE_VERIFY_ARENA=/tmp/mouse-arena go test -count=1 ./model/mazegen
```

`-timing recording.jsonl` takes the decision deadlines from that recording. The default allowance is 1.5 seconds per turn, with a planner budget of 350 milliseconds. Deadlines run on a simulated clock: every decision takes exactly the planner budget, however long the planner really took, and a decision whose budget reaches the turn's deadline becomes a wait. A slow planner shows in the measured planning times, not in the result.

`-record recordings` writes the round into that directory as a recording in our format (`contracts/recording.go`), named `sim-<date>-<time>-<seed>-<size>-<preset>-<stamp>.jsonl`: per turn the state the squad received, the moves, the planner's debug output and the planning time, with arrival times on the simulated clock, then the final state with no moves. Its first turn carries every hatch, teleport and ball lane of the arena as the hidden layer. Beside it, `sim-<seed>-<size>-<preset>-<stamp>.logs.jsonl` is the round's team log, worded as the server words a live one's: damage by hatch, ball and spawn, evacuations with their points, and trip penalties. Each line arrives with the state it leads to. `go run ./model/scoreboard <dir>` scores the recording with the same numbers as the result's `Dense`. A bot serving that directory lists it for the viewer, which plays it like a live round and shows the hidden traps with "hidden":

```sh
go run ./model/mazegen -play default -size 401 -turns 300 -seed 1 -record recordings
go run ./bot -play=false -addr :8083 -recordings recordings
```

| Output                                       | Meaning                                                                                                                                                                |
| -------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Evacuated, Delivered                         | Mice through the exit, coins deposited                                                                                                                                 |
| Deaths, HatchDeaths, BallDeaths, SpawnDeaths | Deaths during the whole round by cause                                                                                                                                 |
| EnemyDeaths, Kills                           | Our mice killed by opponents and opponents we killed; absent when zero, so a round without opponents prints the same line as before they existed                       |
| HatchHits, BallHits, CapBlocks               | Trap contacts, including hits absorbed by a cap                                                                                                                        |
| FirstExit, LastExit                          | Decision number of the first and last evacuation, if any                                                                                                               |
| ClosestSteps                                 | Best distance to the exit on the generated terrain with walls known, ignoring traps                                                                                    |
| Parties, Recalls, Score, Penalties           | Expeditions deployed, individual mice recalled, points and deductions                                                                                                  |
| MissedDeadlines                              | Decisions whose planner budget reached the turn's deadline, played as waits                                                                                            |
| Dense                                        | The dense numbers (`model/dense`) of the lines the round records, with or without `-record`, as a live round's; its `round` is empty, as the id carries the wall clock |

`Dense.deaths` by cause equals HatchDeaths, BallDeaths, SpawnDeaths and EnemyDeaths, `Dense.kills` equals Kills, and `Dense.score` equals Score. `Dense.spawnDeaths` is another number: deaths of any cause inside the spawn band; `Dense.spawnEnemyHp` is the HP lost to enemy hits there. `Dense.turns` counts the final state as well.

On stderr, PlanP50ms, PlanP95ms and PlanMaxms are the measured update plus planning time per decision, and Seconds the round's wall time.

The map is a fixed frame (rim, outer ring corridor at radius 393, inner ring corridor at 198.5 on an 823 map, exit, 16 spawn rooms; the exit square walled but for a mouth on each side, open 9 times in 10, from which a straight arm of a measured length runs out, D42) around a maze of 2×2 rooms on a 4-cell lattice joined by 2-cell passages. `-maze` picks the maze generator:

- `fitted` (default) is the generator fitted in the research (`research/mapmodel/cmd/sim`): a Kruskal spanning tree of rooms braided with q = 0.2 (mean room degree 2.39 against 2.43 observed, `research/mapmodel/out/gen.txt:3,11`), passages fully open or closed, and a pillar cell floor with probability 0.338 when both of its passage neighbours are floor (`research/recordings-analysis/q3-maze.md:112–113`). It was fitted on 64 rounds. That is the maze between the rings. Inside ring 2 (`inner.go`) it builds what the server's maps show (map A, 100 rounds on one map, and the fresh maps since round 18782; evidence and tools in `/tmp/amc-spine`):
  - **Spines.** From each open mouth, continuing its arm, one sealed corridor of rooms winds out to the ring and opens onto its corridor: a main line steered by a lateral wave (amplitude 8–22 cells, wavelength 80–130, a slight tilt; in 1 map of 10 one spine runs diagonally to an opening 60–120 cells off its axis), never stepping back towards the exit, redrawn until it is about 270–330 cells long (275–330 measured), plus about 5 side stubs of 1–3 rooms and 4 bays of 2×2 rooms. A spine is ~100 rooms with ~14% junctions (measured: ~100 rooms, degrees 1/2/3/4 at 4/80/14/1.5%) and joins nothing else.
  - **Pockets.** All other rooms inside fall into ~55 regions grown from rooms on the ring at uneven rates and ~6 islands grown from inside to at most 100 rooms. Each region is a Kruskal tree braided with q = 0.2 inside its border, with no passage across it (a pillar is floor only between two passages of its own room, so it joins no regions). Each region on the ring opens onto the corridor once, a third twice a few rooms apart, through a passage two cells wide: ~70 openings a map (measured ~75), pockets of tens to ~3,000 floor cells (measured 40–2,800, median ~1,400), junction share ~38% (measured 41%: degrees 13/46/33/8%).
  - **The ring's inner edge.** Rooms reach to radius 195; from there to 196.5 is wall but for the openings, and 196.5–197 is corridor floor.

  `TestInsideRing2` checks these numbers on seeds 1–10; `MAZE_GRID_DIR=dir go test -run TestWriteGrids ./model/mazegen` writes the maps of seeds 1 and 2 in `/tmp/amc-spine`'s grid format.

- `regions` is the old generator, fitted to rounds 18523–24: rooms grouped into regions of up to 12, partly open gates, pillar shapes from a table. It stays until ticket 26 has compared the two.

Placement, for both generators (sources in `arena.go`):

- No hatch, teleport or ball lane in the outer ring ±3, the spawn band, the exit zone (radius 3) or within 19 steps of a spawn room.
- Balls first, at 0.34% of eligible floor (the earlier simulator's figure; the research gives no count). Each lane is a wall-to-wall straight run with L = hi − lo drawn from the 603 lanes with both ends seen (7 to 72, median 13), every lane at least 5 cells from another.
- Hatches (1.21%) and teleports (0.55%) of eligible floor, each with a trap-free 5×5 square around it and none within 2 cells of a lane. No hatch under a coin or cheese.
- Cheese and coins per 1,000 floor cells by zone (inner / inner ring / middle / outer): 9.34 / 6.52 / 7.2 / 6.15 and 4.94 / 2.88 / 4.9 / 3.74. Equipment on 0.27% of floor in every zone, unchanged.
- A teleport throws to a fresh random cell within Euclidean radius 10 that is floor, not a spawn, not a hatch or teleport, and not taken by a mate.

`-survey N` prints the statistics of N maps from `-seed` on beside the measured ones and their sources, without playing:

```sh
go run ./model/mazegen -survey 4
go run ./model/mazegen -survey 4 -maze regions
```

The arena includes directional vision, hatches, rolling balls, teleports, loot and equipment, healing, movement collisions within the team, recall, respawn, exit settlement and scripted opponents (below). Supply replenishment, unobserved terrain, early ball turnarounds (4% of lane ends live) and ring access are approximations. Replay can establish whether a patch changes an order at a recorded state. The live outcome after an alternative order requires a fresh game.

## Opponents

`-opponents N` puts N groups of three scripted enemy mice on the map, 16 by default; `-opponents 0` plays without them and prints the result line the simulator printed before they existed, byte for byte. Opponents follow the arena's rules (`native/round.cu`):

- They occupy cells: our walks stop short of them, they block sight, and no teleport throws onto them. They take the loot of the cell they end on, so ring 1 is stripped, and drop their bag when killed. They never eat or turn in place.
- Dashes resolve after turns and healing, before recall and walking. A dash's path is at most 11 steps (13 in boots) plus the target's cell, and the head keeps its facing. A hatch or teleport on the way ends it without a hit. It strikes if the target is then right in front of the head; the next dash is allowed 4 turns later. Hits land at once: 20 from the front, 30 from the side, 50 from behind; none on a mouse that is immune or on a spawn, and armour takes one hit. Attacking ends the attacker's immunity. A kill scores us a point.
- Our mice dash with `target` (an enemy's id) as live; `boost` stays invalid (OQ6). The state's `enemy[]` carries each enemy our mice see, with id, position, hp, facing, `dashCooldown`, `seenBy`, `walked` (its last cells), speed, pocket, equipment and team `sim`; our mice carry `dashCooldown`. The team log words hits, kills, deaths and immunity given up as the server does, so `model/dense` counts kills, deaths to enemies and HP lost to them.
- Approximations: our dashes resolve before the enemies', each stopping short of a taken cell, and enemies walk after our mice, instead of resolving all destinations at once.

The script: a group appears three in a row on a random cell of ring 1 and patrols the ring in a random direction at walking speed, on the outer zone only (ring 1 ±3 and the spawn band, where no trap lies). An enemy whose dash is ready dashes at one of our mice it sees that is not immune and not on a spawn, when the cell behind the target along its facing is within reach: the hardest hit first, then the weakest mouse. Otherwise it closes in on such a mouse within a dash's reach, stays beside it, or walks on round the ring (back to it first after a dash). A group with no mouse left returns 6 turns later elsewhere on the ring.

Calibration: `Dense.spawnEnemyHp`, the HP our mice lost to enemy hits while in the spawn band (`go run ./model/scoreboard recordings`). Live, over the 23 rounds of at least 850 turns since the balance change of 12 December (18553 on, finals included): 0 to 1,225 per round, median 100, middle half 30–410, mean 246. With 16 groups, `frontier`, size 823, 900 turns, seeds 1–6 lost 100, 0, 90, 410, 0 and 220 (median 95). The number of groups matters less than how long our squad stays in the band once its immunity ends, and the squad mostly crosses it immune: 4 and 8 groups on seeds 1–2, 6 on seeds 1–6, and 12 and 24 on seeds 1–4 gave 0 to 160.

## Paired runs

`-pair` plays two builds on the same maps and prints, per number, the mean difference B − A per map with its 95% interval and the maps where B is higher, lower and equal. Run it from the repository root (it needs `jj`, Go and a C++17 compiler):

```sh
# two revisions, one preset
go run ./model/mazegen -pair kstuqzqq,@ -play default -maps 16
# one revision, two presets
go run ./model/mazegen -pair @ -play default,fill -maps 16
```

`-pair` takes one or two jj revisions (A,B) and `-play` one or two presets; one serves both sides. Each side plays seeds `-seed` to `-seed` + `-maps` − 1 with the round flags `-size`, `-turns`, `-maze`, `-traps`, `-opponents` and `-timing`, `-workers` rounds at a time (default 4). The table goes to stdout; each finished round's score goes to stderr.

For each revision the runner, without git worktrees and with read-only jj commands only:

1. resolves the revision once with `jj log -r REV` (which snapshots the working copy, so `@` means the files on disk) and fails unless it is one commit;
2. writes each file of that commit into a temporary directory outside the repository with `jj file list --ignore-working-copy -r COMMIT` and `jj file show --ignore-working-copy -r COMMIT root-file:"PATH"`, under 10 s for the whole tree;
3. replaces the tree's `model/mazegen` with the working copy's, so that both sides play the same simulator and a pair compares bots, not simulators;
4. builds `model/mazegen` and its arena there, and removes the directory at the end.

The same revision on both sides is exported and built once. The working copy's simulator needs the `contracts` and `model/dense` of `lnxkzmru` (ticket 07) or later, so a revision older than that fails to build: compare bots of that age on their own simulators by hand.

Every number of the result line is compared, the dense numbers as `Dense.*`, except the map's identity, fixed settings and copies (`Seed`, `Turns`, `Dense.turns`, `Dense.score`, `Dense.deaths`). A number absent from a result, such as damage from a cause that dealt none, counts as 0. `FirstExit` and `LastExit` are 0 on a map without an evacuation.

The interval is Student's t over the n per-map differences d: mean(d) ± t(0.975, n − 1) · s / √n, with s the sample standard deviation (n − 1 in the denominator); t comes from a table up to 30 degrees of freedom and from the Cornish–Fisher expansion beyond. It treats maps as independent draws and needs at least 2 maps. A build against itself gives exactly 0 on every map, as the result does not depend on the machine's load (`TestSelfPairIsZero`).

A worker plays one round at a time. At size 823 and 900 turns a round takes about 85 s of one core and its Go process peaks at 170 MB; 4 workers peaked at 850 MB in total with their arenas, and 4 maps (8 rounds, two revisions exported) took 4 minutes.
