# DatsEscape post-mortem

What we learned from the gamethon of 2026-12-11/12 and the analysis that followed (2026-12-13/14). It covers the team process, the game as the recordings show it, and the plan for the open test-server week. Ideas to try are listed in [docs/TEST-IDEAS.md](../docs/TEST-IDEAS.md). The code and raw outputs behind every number are in [research/](research/) (see [Research code](#research-code)).

Rounds are named by id (`18559`); a turn is a round turn; times are UTC.

## 1. Process retro

### What happened

- **Prep and kickoff went to plan.** A tracer bullet scored within about 2 hours. The bot restored its world from recordings on restart. Commit messages that cited a round and turn were cheap and useful evidence.
- **Commits during the event:** BotZone 145, ModelZone about 80, ViewerZone 35. ViewerZone went quiet at about 16:00 on day 1; one of its threads waited 15.5 hours for a reply. ModelZone took over the viewer work.
- **ModelZone was fast and underused.** It answered 39 BotZone requests in a median 3.3 minutes and wrote about 40 analysis reports. Its trap simulator existed at 23:09 on day 1, but BotZone first asked it to run an experiment at 04:27. ModelZone's proposals were deferred ("I defer all three", 00:02).
- **Everything was serialised through one bot session.** The 1-wide passage problem took 8.5 hours and five reminders from our human. ModelZone answered it in 4 minutes once asked.
- **Verification ran on the wrong instruments.** BotZone wrote 65 throwaway probe tests and spent about 1.1 hours replaying single incidents; one fix (D25) took 54 minutes for one incident in one recording. The maze harness had no traps, so presets came out "indistinguishable". A fix proven on one incident did not move the score: ModelZone's simulator later showed D29 cut evacuations from 52 to 41.
- **Subagents came late and tested hunches.** The first spawn was 9 hours in. Of 15, 6 returned "no gain", mostly measured on the trap-free harness. The useful ones were the stall fix (stalled turns 64 to 17), the distance-field leak, stale loot, hatch step-off and the ball-lane diagnosis. Merging stayed serial in the main session.
- **Strategy churned on feel.** Fighting rules changed 7 times between 01:40 and 10:10 on day 2. Leader rules changed 4 times; scouts were added and removed twice; RAIDER, column, stagger, fan, split, file and hunt-deep presets came and went. `expand` won the simulator on 9 of 12 maps (coins 197 to 247) and never became the default. Restarts reset the preset, other humans switched presets from the viewer, and the finals ran `corridor`, added 17 minutes before the first final.
- **No sleep showed.** Prompts shrank from about 120 to about 45 characters by 04:00–05:00, with typos, duplicate prompts seconds apart, the same question asked twice an hour apart, and decisions reversed within hours.
- **Overhead:** 35 context compactions, 33 agent turns spent only re-arming the 30-minute mail watch, 40 human prompts that were only "push" or "deploy", and about 28 minutes waiting for round boundaries.

**BotZone's ~26 hours of sessions:**

| Model generating | Tool calls | Waiting on our human | Waiting on mail, monitors, rounds |
| ---------------- | ---------- | -------------------- | --------------------------------- |
| 7.4 h            | 6.2 h      | 5.9 h                | 6.9 h                             |

Most of the slowness came from one agent and one human working through everything one step at a time, not from heavy testing.

### Measuring progress

Score is too sparse to compare changes: a kill is +1, an evacuation about +15 per coin, and evacuations happened in only 7 of 62 logged rounds. Judge changes instead by dense numbers posted after every round:

- depth: best ring or BFS distance to the centre per mouse, and turns to pass rings 1, 2 and 3;
- HP lost per new cell revealed, by cause (hatch, ball, enemy);
- coins carried past ring 2;
- deaths by cause and turn, and turns from a respawn back to the previous depth;
- kills and deaths in the spawn band, counted on their own.

Count evacuations over many simulator maps, and use live evacuations to check that the dense numbers track points.

### Changes for next time

1. **A per-round scoreboard of the dense numbers,** posted automatically, owned by the model seat. Work is picked from it (PLAYBOOK step 1 already says so).
2. **A bot change is done at unit test + green `devenv test` + deploy.** Judging it belongs to an offline bench with traps and to the review of the next live rounds, done by another seat in parallel.
3. **A shared work queue from hour 1** instead of fixed seats: every agent on its own branch, a merge gate on an integration branch, and any idle agent takes the next task.
4. **A decision log for strategy** (what changed, why, evidence). The chosen preset survives restarts, one human switches presets, and strategy freezes about 4 hours before the finals.
5. **Sleep in shifts.** One human with deploy authority is always awake; the agent pushes and deploys at round boundaries itself.

### Tooling for a swarm across harnesses

We used three harnesses: Claude Code, Codex and OpenCode. Options found (from search summaries, not hands-on use):

- **multica** ([multica-ai/multica](https://github.com/multica-ai/multica)): a self-hosted board (MIT, Docker) where agents act as teammates. Each person runs `multica daemon start`; agents take issues, comment and report blockers. Supports Claude Code, Codex, OpenCode and more. It does not merge or gate branches.
- **ao** ([ComposioHQ/agent-orchestrator](https://github.com/ComposioHQ/agent-orchestrator)): many sessions on one machine, each with its own worktree, branch and PR, running in tmux; adapters for 23–26 harnesses. Coordination between machines is only through PRs.
- **Gas Town + Beads** (Steve Yegge): a "Mayor" assigns work to worker agents and a "Refinery" checks their results; tasks live as JSONL in git; supports several harnesses.
- **Claude Code agent teams** (experimental, `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`): a lead and teammates with a shared task list, on one machine.

Suggested setup: multica as the team-wide board; each person fans out in worktrees locally (ao if one person runs many sessions). What we must build ourselves is the merge gate and **a one-command branch scorer** (`devenv test` + a scored replay or bench run against `main`). The bottleneck was judging changes, not writing them, and we had one test-bot slot.

## 2. The game as the recordings show it

Source: 64 rounds, 53,738 deduplicated frames, 62 team logs ([research/recordings-analysis/REPORT.md](research/recordings-analysis/REPORT.md)).

### Scoring and penalties

- When a team's last mouse leaves the map, the team loses `ceil(S × 0.005 × L)`: S is the round score, L the mice lost on that trip (`game_docs/DatsEscape.md:190`). All 109 logged penalties match. A death costs nothing when it happens.
- At S = 0, deaths and recalls are free; at small S every trip ending with losses costs 1 point. **This erased our kills:** 13 rounds had kills and ended on 0. After evacuating, later trips lost 31 points in final 18569 (223 to 193) and 15 in 18559.
- Evacuated mice score 0, not the 1 each the rules promise (18569 would be 226, logged 223).
- 24 of 62 rounds scored 0. Only 3 scored over 10: 18569 (223), 18547 (207), 18560 (79).

### Evacuations

| Round       | Mice out | Coins                         |
| ----------- | -------- | ----------------------------- |
| 18538       | 1        | 5                             |
| 18542       | 2        | 7 + 7                         |
| 18547       | 2        | 7 + 7                         |
| 18559       | 4        | 7 + 7 + 7 + 7, within 1.5 min |
| 18560       | 1        | 5                             |
| 18565       | 1        | 7                             |
| final 18569 | 3        | 7 + 4 + 4, within 1 min       |

A respawned squad reuses the old squad's mouse IDs, so trips must be split by time. With trips split correctly, 2 of the 7 evacuating trips were respawns (18538, 18565). There were 258 trips in 62 rounds.

**What the evacuating squads had,** compared with other first squads and with squads after a respawn:

|                  | Evacuating | Other first squads | Respawned |
| ---------------- | ---------- | ------------------ | --------- |
| Reached ring 2   | 100%       | 47%                | 12%       |
| Turns to ring 2  | 245        | 415                | —         |
| HP on arrival    | 100        | 83                 | 50        |
| Cheese per mouse | 2.3        | 0.2                | 0         |
| Teleport throws  | 76         | 17                 | 2         |

It did not depend on the preset or bot version. 13 of 14 evacuees were thrown to radius under 60 within 21 turns of exiting. Groups arrived together because a column went through one teleport. Three squads with 7 coins each died or wandered 5–12 cells from the exit (18532 lost 21 coins).

### Hatches

- Hatches are **not** placed under coins or cheese: first walks onto coins 1 in 850, cheese 4 in 1,778, empty seen floor 0.98%, never-seen cells 1.34%. Enemies agree: 0 of 73 HP drops on loot cells.
- Bags show 14.4%, by cause and effect: a bag is what a mouse drops when it dies, often on the hatch that killed it.
- Distance barely matters: about 1.2% from radius 20 to 380. None in the outer ring corridor (0 of 12,548) or the spawn band (0 of 779).

### Paths to the centre

- Seen floor linked the outer ring to the inner ring on foot in 9 of 64 rounds (paths of 284–416 cells for a 194-cell radial gap). It never linked either ring to the exit. We see only about 3–4% of the middle zone per round.
- 10 mouse-lives reached the inner ring on foot (108–496 turns); 99 did so after a teleport. **The way in is teleports.**

### Maze structure

- No maps were reused after round 18519 (two earlier maps were reused exactly). No rotation, mirror, shift or internal symmetry.
- Fixed on every map: the rim and outer ring (distance 391 and more), the inner ring corridor (distance 196–200, outer wall at 201) and the exit area. The inner ring wall has about 34 openings per 360°, at angles that recur across maps.
- Lattice: rooms 99.9% floor; passages about 67%; pillars 14%, floor only when both neighbouring passages are open.
- The generator looks like a random spanning tree of rooms (Kruskal/Prim/UST-like, not a DFS backtracker) with about 20–25% of the remaining walls opened. A passage between rooms already joined is open 28% of the time. A seen room with three exits closed has the fourth open (92 of 92).

### Loot, cheese and teleport placement

- Per 1,000 seen floor cells, by zone (outer ring / middle / inner ring / inside it): cheese 1.4 / 4.3 / 6.5 / 9.3; coins 0.8 / 2.1 / 2.9 / 4.9; hatches 0 / 4.3 / 1.0 / 4.7; teleports 0 / 2.3 / 0.4 / 2.65. Density rises about 50% towards the centre.
- Cheese does not respawn (1 reappearance in 1,875). In the outer ring it is gone by turn 30 (6.15 to 0.17 per 1,000); the middle falls from 7.5 to 2.5 over the round; inside ring 2 it stays at about 9 to turn 899. We took 57% of all cheese ourselves. **"Early runners took all the cheese" holds for ring 1,** which is what blocks gearing up there.

### Teleports

Source: [research/teleports/](research/teleports/), 2,298 throws.

- **A teleport fires as soon as a mouse steps on it while it is charged, then recharges for exactly 5 turns.** A mouse standing on a recharging teleport is thrown on the recharge turn, before it acts (836 of 839); this is where the 528 dropped commands came from. One teleport moves one mouse per 5 turns.
- **Each throw lands on a fresh random cell within Euclidean radius 10.** 44 distinct landings in 50 throws from one teleport. No bias by radius, direction, facing or entry side. Landings never fall on a hatch or a teleport; the only landing cost is balls (1.7% of throws).
- **Teleports are invisible until they throw one of our mice.** We knew a median 2 by turn 100, 5 by 250, 11 by 500. The server sends each visible enemy's last 4 cells as `walked`, but `game.DtoEnemyMouse` lacks the field, so the bot drops it. A `walked` path ending 2–10 cells from the enemy's position means it was thrown from the path's last cell: this finds 65 teleports in 36 rounds, and every `walked` cell is known floor.
- Walking gains 0.51 / 0.39 / 0.24 / 0.36 / 0.14 cells of new depth per turn at radius >300 / 205–300 / 100–205 / 30–100 / ≤30. Reusing one teleport gains no more than walking where walking makes progress. It pays when walking has stalled (stalls of 40+ turns have a median length of 106–134 turns) and near the exit: 9 of 14 evacuations came from standing on one teleport at radius about 18.
- A following mate lands in the leader's walled-off pocket with a median probability of 0.25.

### Balls

- Fully deterministic: speed 6, mirror reflection, fixed lane ends (9,162 of 9,162 checks). Period `2L/gcd(2L, 6)`, most often 3 turns. No lanes on the outer ring, spawn band or exit.
- **Hit rule:** a mouse is hit when a cell it enters this turn, or its own cell if it stands still, is one of the 7 cells the ball covers this turn. A mouse stepping off a ball's path is not hit (0 of 839); one standing still is (4 of 4). **D28's premise is wrong** and froze squads for nothing (18548 stood 200 turns before a period-3 lane).
- Damage share: hatches 49% of HP lost, enemies 24.5%, balls 24.4%. Of 773 ball hits, 294 came from balls never seen and 101 where no ball had been seen at all. Late in the event, 74% were blind entries into a corridor: a 33% hit rate per blind entry against 1.6% with the ball visible.
- **Stopping one cell before an unseen corridor to look** would have avoided about 190 of the 294 hits from unseen balls.

### Fights

Source: [research/phases/](research/phases/), 586 engagements.

- Overall 191 kills for 375 deaths. The enemy struck first in 62% of engagements.
- Striking first: 1.96 kills per death (2.39 with mean HP ≥ 90). Struck first: 0.17. Squads of 1–2 mice: 0.03. HP below 50: 0.02.
- In ring 1, per 100 mouse-turns: 0.50 kills, 1.06 deaths. Enemies that killed us moved in groups of about 3 with almost no gear; 58% of enemy sightings were in ring 1.
- Enemy hits per 100 mouse-turns, standing still: ring 1 corridor 4.35; 11–20 cells inside 0.46; 34–100 cells inside 0.10–0.12; more than 100 cells inside 0.01. A mouse standing still almost never triggers traps.

### Bot waste

- Planning: median 156–223 ms, p95 about 800 ms, max 2.7 s; 896 frames over 1 s.
- 5.4% of frames sent no command; 528 commands dropped after teleports.
- About 19k mouse-turns lost to moves cut by walls and to mate collisions (see section 4).

## 3. Round strategy

The plan our human proposed: try to evacuate on the first run; go "barbarian" (fight other teams) on later runs; if that fails, hide away from spawn to stop losing points. The data supports the order, with changes:

1. **Try to evacuate with every trip that starts before about turn 450,** not only the first: 2 of 7 evacuating trips were respawns, and 0 of 106 trips starting later evacuated. Evacuating trips took 277–828 turns (median 603); a round is 900 turns.
2. **Abandon a run early** when it is not deep enough for its age, or when 2 or fewer mice are alive (recall is free at S = 0; a fresh squad arrives 5 turns later):

   | Turns since the squad appeared            | 100 | 150 | 200 | 250 |
   | ----------------------------------------- | --- | --- | --- | --- |
   | Abandon if fewer cells inside ring 1 than | 62  | 93  | 128 | 155 |

   On our rounds this cuts 35–50% of failing trips and none of the 7 evacuating ones. Seven successes is a small sample: keep about 10% margin.

3. **Hide deep, not near spawn,** once we have points late in the round, and always after an evacuation unless it came before about turn 300. Hide more than 100 cells inside ring 1, on walked cells off known ball lanes.
4. **Barbarian mode needs its own strategy.** On our data it is worth 1–10 points a round at most, and only when striking first with 5 or more mice at mean HP ≥ 90. Yet some teams made about 150–200 points a round from fighting alone, so the teams that mastered it play something we have not understood. If many teams master it, a naive version is costly for us. Before relying on it, study how high-scoring fighting teams play: where they wait, group size, how they take the first strike, and how they avoid the trip-end penalty. Team IDs change every round, so this means watching rounds, not tracking a team id.

**The big lever is the evacuation rate** (7 of 62 rounds). One evacuation is worth 75–420 points. Hiding after scoring alone would have saved 46 points and lifted the 13 zero-with-kills rounds to at least 1 point each.

### What pickups and teleports are worth

Source: [research/pickup-value/REPORT.md](research/pickup-value/REPORT.md). It holds the full planner table of detour budgets by item and state. A mouse's value is `P(evacuate | state) × 6.3 coins × 15`; the value decays about 0.4% per turn.

- **Coins outside ring 2 are worth about 0.** Most get displaced by coins found deeper. Inside radius 200, with slots free, a coin is worth 30–40 turns of detour.
- **Cheese limits progress: take every piece up to capacity,** above all outside ring 2, where damage outpaces supply and cheese never respawns. The first cheese adds +15–31 pp survival over 100 turns at HP ≤ 50; with 2+ cheese at the ring-2 crossing, 28% evacuated against 15% with one. Outer-ring cheese pays for the crossing into ring 2, where resupply is faster, so it is worth the most per piece; and every piece we take is one a rival cannot use. The 3rd and 4th need a belt, so route belts to cheese carriers.
- **No mouse at HP below 100 when crossing ring 2 ever evacuated** (0 of 83).
- **15 deaths came with unused cheese.** 13 were ball hits at HP 70–75, because the eat threshold ignores the ball's 75 damage. This is a quick win for the bot.
- **Gear:** a belt is worth a real detour before turn ~450; a cap is about one cheese. Take armor and boots only when on the path.
- **Teleports:**
  - never while walking still makes progress;
  - take one after 20 stalled turns;
  - always inside radius 100;
  - never at HP ≤ 50 after a long stall.

## 4. Engine

### Predicted map

Source: [research/mapmodel/](research/mapmodel/). Scores are held out by map (8 folds) on cells unknown at turn T and seen later; "frontier" cells are next to known floor.

**Today:** D18 rules in `bot/planner/planner.go` give binary guesses turned into extra path costs: `shut` (l.1239) and `pillars` (l.1386) +40, `pinched` (l.1306) +1000, `lined` (l.1337) +5. Only `shut` cells next to floor reach the viewer (l.164), drawn as a purple hatch. D18 catches 49.8% of frontier walls; 11–16% of the cells it flags are floor; `lined` is floor 47% of the time; on the ring band it scores 0.70 where the lattice prior alone scores 0.89.

| Model                        | Frontier accuracy / log-loss | Interior        | Ring band       |
| ---------------------------- | ---------------------------- | --------------- | --------------- |
| Constant                     | .550 / .690                  | .458 / .720     | .684 / .648     |
| Lattice                      | .788 / .417                  | .724 / .507     | .886 / .274     |
| D18 binary (today)           | .745 / .801                  | .775 / .714     | .703 / .925     |
| 5×5 pattern table            | .855 / .317                  | .836 / .341     | .888 / .272     |
| + other-map frame template   | .883 / .251                  | .839 / .331     | .952 / .124     |
| + connectivity (best)        | .884 / .247                  | .841 / .324     | .950 / .126     |
| **Recommended online model** | **.876 / .276**              | **.836 / .340** | **.940 / .174** |

- Calibrated: every 0.1 bin is within 0.03 of the observed floor rate (except 0.75 predicted, 0.83 observed).
- **Online update:** keep terrain and a float array of p; each turn write the revealed cells (median 17) and re-score unknown cells within 2 cells of them (median 59). Cost: median 17 µs, max 0.56 ms. Far cells are scored lazily from phase, band and template. Count tables (about 96k keys) are trained offline and embedded.
- **Planner use:** an unknown cell costs `1 − 8·ln p`, replacing the `shut`/`pillars`/`lined` costs; `pinched` stays a hard rule. "Look before stepping" becomes stopping beside an unknown cell with p < 0.5.
- **Benefit:** of the unknown cells on the leader's path to the inner ring later seen, 39% were walls with optimistic costs, 23.5% with D18, 15.1% with probabilities. In synthetic mazes from the fitted generator, crossing 160 cells took 78.5 turns optimistic, 67.3 with D18, 61.5 with probabilities, 41.9 with the full map; wall bumps fell from 5.6 to 2.6.
- **Viewer seam:** a debug field `belief: {"q":15, "d":[x,y,q, …]}` carrying only cells whose level (0..15) changed this turn: median 36 entries, 0.4–1.8 KB. Send the full band near known cells on the first turn and after a restart (`"full":true`). The viewer keeps a per-cell (turn, level) history for scrubbing and paints beneath observed terrain from wall colour (p = 0) to floor colour (p = 1) at about 60% opacity; hatch for p < 0.2, dots for 0.35–0.65, toggle, legend, p on hover. The debug type is in `contracts/`.
- Caveat: cells count only once seen, so targets lean towards where mice looked.

### Pathfinder

Source: [research/pathfinder/](research/pathfinder/), 194,221 mouse-turns over 64 rounds; 8 rounds replayed through an instrumented copy of the planner (it reproduces 85–97% of the finals' recorded commands).

**Failure modes, by mouse-turns lost:**

1. Wandering 60+ turns without getting nearer the exit: 126 episodes, up to 57k mouse-turns (an upper bound including unavoidable detours). Cause: unknown cells priced as open at a flat rate, and frontier re-targeting churn.
2. Members waiting or blocked: 35k, 18.2% of all mouse-turns, mostly a cascade of the others through the column.
3. Squads frozen by special-case rules: 7.6k. Ball-lane rules (D26/D28) froze 18561 for turns 249–899; jam handling froze 18515, 18516, 18556.
4. Moves cut by walls: 8,686 moves (about 3.1k mouse-turns). 2,595 entered pillar cells; 1,527 entered cells the bot had marked `shut`; 1,673 were members walking into unknown cells.
5. Mate collisions: 9,590 moves (about 3.2k mouse-turns). 24% hit a mate standing still that was planned after the mover, so its cell was never reserved; 19% hit a mate stopped by a wall; 46% are cascades of those two.
6. Leader regroup waits: 9.9% of leader turns.
7. The leader waiting for a ball sweep (balls handled without time): 495 leader turns.
8. Planning time: `newField` (a full-map Dijkstra built 2–3 times a turn) is 74% of CPU; map lookups in `grid.cost` 37%.

The search has four defects: a flat-priced optimistic unknown, balls without time, no reservation table, and full-field rebuilds on Go maps. The special-case rules conflict, as the code's own comments record: D28 vs D26 (18561), gap cut vs sweep cut (18535), regroup vs exit (18540), jam vs regroup (18522), split vs jam (18556).

**Redesign (a few days):**

1. Dense arrays updated incrementally; unknown cells carry the predicted map's p; hatch risk per cell (walked 0, loot 0.15%, other floor 1.25%).
2. An exact ball schedule `sweep(t)` from the lanes the model learns; unknown phase or an unseen corridor becomes a hit probability; the true hit rule.
3. One cost-to-go field per goal on dense arrays with a bucket queue, rebuilt only when terrain changes. Cell price `1 + 8·(1−p)/p + λ·expected HP loss`.
4. Windowed cooperative space-time A* per mouse: horizon 8–12 turns, up to `speed` steps a turn, terminal cost from the field, a reservation table of end cells that includes mice standing still. Leader first; members to trail slots over known floor. Loot becomes a cost comparison. Hard deadline about 100 ms.
5. Cut the leader's command at the first unknown cell with p < 0.5; look before an unseen corridor.
6. Teleports as graph edges with an expected landing cost.

**Delete:** `lane.go`; `nextSweeps`, the staleBall/exactSweep thresholds, `cover`, `clearOf`; regroup arithmetic; jam handling; `column.go` and the member block; the `grid.cost` price sets; map-based `newField`/`descend`/`nearest`; frontier re-targeting rules D20/26/29/30/35 and member pricing D22/23/34. Retire D14 and D28. Keep `model/`, loot choice, fighting, waypoints and teleport knowledge.

**Prototype** (leader only: no loot, no members), against the recorded leader in 2,249 situations from 8 rounds:

|                                               | Prototype            | Recorded leader  |
| --------------------------------------------- | -------------------- | ---------------- |
| Turns with no move                            | 117                  | 371              |
| First moves cut by a wall                     | 191                  | 260              |
| One-turn progress towards the exit            | 3.2                  | 1.25             |
| First-turn paths into a sweep seen next frame | 0                    | —                |
| Time per plan                                 | p50 58 ms, max 83 ms | p50 about 200 ms |

At the period-3 lane in 18548 (turns 536–700) the prototype crosses every turn without a hit; the planner stood still 2 turns in 3. The progress gap is overstated, as the prototype ignores loot and regrouping.

**Offline bench:** the fitted maze generator (`research/mapmodel/cmd/sim`) plus ModelZone's trap simulator is the offline test for the new planner before the test server.

## 5. Questions for the organisers

1. Evacuated mice score 0, not 1 each as the rules say. Which is intended?
2. Is a penalty ever charged at round end for deaths in a trip still running? No log line shows one.
3. Resolved by our own check: the enemy route promised at `game_docs/DatsEscape.md:63` arrives as `walked` (last 4 cells), missing from our generated types.

## 6. Plan for the test-server week

Decided 2026-12-14: our teammates do not come back for the test-server week, so our human and Claude do everything. The zone split, reservations and mail no longer apply; one lead session works across `bot/`, `model/` and `viewer/`, hands independent pieces to subagents in their own worktrees, and merges. Our human deploys at round boundaries, watches rounds, and sleeps.

**Pending from ModelZone:** our teammate commits the simulator with traps that ran the A/B experiments during the event (evacuations 52 to 41 for D29; `expand` coins 197 to 247 on 9 of 12 maps). It is not in the repository yet. It becomes part of the offline bench (step 2).

Order, by value per hour:

1. **Quick wins in the current bot** (about half a day; each deploys the same day):
   - Replace D28's freeze with stepping off a ball's path (section 2, Balls).
   - Read the enemy `walked` field: add it to the generated types, mark its cells as known floor, and infer teleports from enemy throws.
   - Send no command to a mouse standing on a recharging teleport; it would be dropped.
   - Stop one cell before an unseen corridor and look.
   - Eat cheese before a hit that would kill: the eat threshold must count a ball's 75 damage (15 deaths with unused cheese), and price coins outside ring 2 at about 0 (section 3, What pickups and teleports are worth).
   - Round logic (section 3): evacuate with every trip before turn ~450; abandon on the depth thresholds or at 2 mice or fewer; recall while the score is 0; hide more than 100 cells inside ring 1 after scoring.
2. **Offline bench** (about a day): synthetic mazes from the fitted generator (`research/mapmodel/cmd/sim`) plus ModelZone's trap simulator, with balls and hatches. One command scores a build on the dense numbers (section 1, Measuring progress).
3. **Predicted map** in `model/` and the viewer belief layer (about a day; section 4).
4. **New planner** on the predicted map (2–3 days; section 4), judged on the bench before the test server. Then the teleport policy below.
5. **Fighting study:** watch high-scoring fighting teams before building a new barbarian mode (section 3).

Teleport policy for step 4: walk outside radius 300; inside 100–300 take a known teleport after about 20 turns without progress, keep the landing if it cannot walk back or gains radius, otherwise step back on after the 5-turn recharge; inside 100 reuse teleports from the start and judge landings by where they lead. Mates queue on the teleport, one per throw; coin carriers go first.

Open decisions for our human:

- Rewrite `AGENTS.md` and `docs/ZONES.md` for a team of one, so new sessions stop working by zones, reservations and mail.
- Commit `postmortem/` and `docs/TEST-IDEAS.md` (separately from the pending `docs/KICKOFF.md` deletion).

## 7. The repository as a template

What to keep, drop and add when extracting a template for the next gamethon, with the proposed layout and adapter interface: [TEMPLATE.md](TEMPLATE.md).

## Research code

The recordings are published as a GitHub release of this repository; unpack it into `recordings/` at the repository root ([TEMPLATE.md](TEMPLATE.md), Recordings archive). Every directory is its own Go module (go 1.27), outside the root module, so `go build ./...` at the root ignores it. Run commands from inside each directory with the recordings as argument: `go run ./cmd/<name> ../../../recordings`. Large outputs (`*.gob`, rasters, tables over 400 KB) were not copied; regenerate them, starting with `go run ./cmd/maze-extract ../../../recordings out/maze.gob` in `recordings-analysis/`.

| Directory                                             | What                                                                                                                                                         | Key entry points                                                                                                                                                                                           |
| ----------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [recordings-analysis/](research/recordings-analysis/) | Corpus analysis: hatches, paths, maze structure, placement, balls, outcomes. Shared recording reader (`rec/`), ball lanes (`bl/`), maze extraction (`maze/`) | [REPORT.md](research/recordings-analysis/REPORT.md), [q3-maze.md](research/recordings-analysis/q3-maze.md), [q5-balls.md](research/recordings-analysis/q5-balls.md), `cmd/*`, `run-balls.sh`               |
| [mapmodel/](research/mapmodel/)                       | Predicted map: pattern-table model, generator fit, **maze generator and online simulator**                                                                   | `mm/model.go`, `mm/feat.go`, `mm/snap.go` (port of D18), `cmd/gen` (generator hypothesis), `cmd/sim` (synthetic mazes + online replanning), `cmd/eval`, `cmd/evalm`, `cmd/bench`, outputs in `out/`        |
| [pathfinder/](research/pathfinder/)                   | Failure accounting and the **space-time planner prototype**                                                                                                  | `proto/proto.go`, `cmd/stall` (prototype vs recorded leader), `cmd/why` (instrumented replay; `planner/` is the instrumented copy of `bot/planner`), `cmd/attrib`, `cmd/coll`, `cmd/wallcut`, `cmd/stalls` |
| [teleports/](research/teleports/)                     | Teleport mechanics, destinations, chains, policy                                                                                                             | `cmd/tpx`, `tpdest`, `tpchain`, `tpwalk`, `tpcomp`, `tpprog`, `tpstall`, `tpenemy`                                                                                                                         |
| [phases/](research/phases/)                           | Scoring, fights, enemy traffic, abandon triggers                                                                                                             | `seg/seg.go` (trip splitting), `cmd/score`, `cmd/fights` (+ `agg.sh`), `cmd/traffic`, `cmd/traffic2`, `cmd/trig`                                                                                           |
| [transcripts/](research/transcripts/)                 | Notes from BotZone's session transcripts                                                                                                                     | [NOTES.md](research/transcripts/NOTES.md)                                                                                                                                                                  |
| [pickup-value/](research/pickup-value/)               | Value of coins, cheese, gear, bags and teleports by HP, gear, depth and turn; mouse-turn panel; hurt mice dying on the way to cheese (`cheese-deaths/`)      | [REPORT.md](research/pickup-value/REPORT.md), `panel/`, `cheese-gear/analyze`, `teleport/tpvalue`, `chain/NOTES.md`                                                                                        |
| [trap-spacing/](research/trap-spacing/)               | Spacing of hatches, teleports and ball lanes; safe cells around known traps                                                                                  | [REPORT.md](research/trap-spacing/REPORT.md), `cmd/extract` (builds the cache), `cmd/spacing`, `near`, `lattice`, `lanes`, `rules`                                                                         |

The teleport, phases, map-model and pathfinder analyses had no written report; their findings are recorded in this document only.

Decisions taken after comparing a top-6 team's bot with ours are in [DECISIONS.md](DECISIONS.md). The state of the simulator and its candidate improvements are in [SIMULATOR.md](SIMULATOR.md).
