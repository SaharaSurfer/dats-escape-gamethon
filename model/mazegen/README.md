# Headless solo rounds

Run the selected revision's Go planner and preset through a full round with traps. From the repository root, create a fresh checkout for each build. Set `BOT_REV` to a commit or branch.

```sh
git fetch origin model/trap-sim
sim=$(git rev-parse FETCH_HEAD)
run_dir=$(mktemp -d)
git worktree add --detach "$run_dir/bot" "$BOT_REV"
git -C "$run_dir/bot" restore --source="$sim" --worktree -- model/mazegen
cd "$run_dir/bot"
go run ./model/mazegen -play frontier -size 823 -turns 900 -seed 1
```

The command needs Go and a C++17 compiler. The final stdout line is the result as JSON; it does not depend on the machine's speed or load, so rounds may run in parallel. The measured planning times go to stderr as a JSON line. Compare builds on the same seeds, at the same size, with the same preset and turn limit. A seed fixes the generated map, placement, and initial spawn. Later random draws may differ after the bots make different choices. Record the seed, revision, preset and deadline configuration with each result. A repeated seed checks run-to-run variation.

The CPU implementation and optional CUDA implementation share the arena rule source. To run the original Go planner with the arena on CUDA, compile the arena once, then add `-engine /tmp/mouse-arena` to the Go command.

```sh
nvcc -O2 -std=c++17 -gencode arch=compute_80,code=compute_80 \
  model/mazegen/native/round.cu -o /tmp/mouse-arena
MAZE_VERIFY_ARENA=/tmp/mouse-arena go test -count=1 ./model/mazegen
```

`-timing recording.jsonl` takes the decision deadlines from that recording. The default allowance is 1.5 seconds per turn, with a planner budget of 350 milliseconds. Deadlines run on a simulated clock: every decision takes exactly the planner budget, however long the planner really took, and a decision whose budget reaches the turn's deadline becomes a wait. A slow planner shows in the measured planning times, not in the result.

`-record recordings` writes the round into that directory as a recording in our format (`contracts/recording.go`), named `sim-<date>-<time>-<seed>-<size>-<preset>-<stamp>.jsonl`: per turn the state the squad received, the moves, the planner's debug output and the planning time, with arrival times on the simulated clock. Its first turn carries every hatch, teleport and ball lane of the arena as the hidden layer. A bot serving that directory lists it for the viewer, which plays it like a live round and shows the hidden traps with "Скрытые ловушки":

```sh
go run ./model/mazegen -play frontier -size 401 -turns 300 -seed 1 -record recordings
go run ./bot -play=false -addr :8083 -recordings recordings
```

| Output                                       | Meaning                                                                             |
| -------------------------------------------- | ----------------------------------------------------------------------------------- |
| Evacuated, Delivered                         | Mice through the exit, coins deposited                                              |
| Deaths, HatchDeaths, BallDeaths, SpawnDeaths | Deaths during the whole round by cause                                              |
| HatchHits, BallHits, CapBlocks               | Trap contacts, including hits absorbed by a cap                                     |
| FirstExit, LastExit                          | Decision number of the first and last evacuation, if any                            |
| ClosestSteps                                 | Best distance to the exit on the generated terrain with walls known, ignoring traps |
| Parties, Recalls, Score, Penalties           | Expeditions deployed, individual mice recalled, points and deductions               |
| MissedDeadlines                              | Decisions whose planner budget reached the turn's deadline, played as waits         |

On stderr, PlanP50ms, PlanP95ms and PlanMaxms are the measured update plus planning time per decision, and Seconds the round's wall time.

The generated maze has two ring corridors, rooms, blocked passages and single-entry regions. The arena includes directional vision, hatches, rolling balls, teleports, loot and equipment, healing, movement collisions within the team, recall, respawn, and exit settlement. There are no opponents. Supply replenishment, unobserved terrain, trap placement, teleport destinations and ring access are approximations. Replay can establish whether a patch changes an order at a recorded state. The live outcome after an alternative order requires a fresh game.
