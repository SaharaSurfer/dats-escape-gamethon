# Test ideas after the finals

Ideas to try on the test server while it stays open (until about 2026-12-19). Nothing here is decided yet: we go over the list together first. Each idea records what the bot already does, what would change, and the number that judges it.

## How to judge

Score is too sparse to compare two changes: a kill is +1, and an evacuation pays about +15 per coin but happens rarely. Evacuations appear in the team logs of only 7 of 62 rounds: test-18538, -18542, -18547, -18559, -18560, -18565 and final-18569. Each idea is therefore judged on dense numbers taken from every round:

- **Depth:** each mouse's best ring or BFS distance to the centre, and the turns it took to pass rings 1, 2 and 3.
- **HP lost per new cell revealed,** split by cause: hatch, ball, enemy.
- **Coins carried past ring 2.**
- **Deaths by cause and turn,** and the turns from respawn back to the previous depth.
- **Kills and deaths in the spawn band,** counted on their own.

Evacuations are summed over many simulator maps, and in live rounds they serve to check that the dense numbers track points. Evacuating mice arrived in groups of 2–4, mostly with 7 coins each: in 18559 four mice left within 1.5 minutes with 7 coins apiece.

## Ideas

### 1. A geared group and scouts

**Today:** the "split 3+4" preset (09:19 to 13:15 UTC on 2026-12-12) sent two teams to separate frontiers, with no difference in gear between them. ModelZone found no evacuations in its rounds.

**Change:** gear about 3 mice and let the other 4 explore. The scouts reveal ground and loot. The geared group walks only over ground a mouse has already walked, and pushes deep once a route is known. One block of the maze holds too few items to gear all 7 mice.

**Judge by:** depth and coins of the geared group past ring 2, and HP the geared group loses per cell.

### 2. Joint one-turn kills

**Today:** a mouse dashes only when its own hit kills (D9, `bot/planner/fight.go`). Every able mouse strikes only at a "blocker" that stands still. The rule that sent mates onto the same enemy (D32) was removed at 16:45 UTC on 2026-12-12.

**Change:** add up the damage of every mouse that can reach a visible enemy this turn, by dash or by attack. Attack together when the total kills it. Dashes resolve before normal moves (organisers' rules, `game_docs/DatsEscape.md`, line 108), so the target cannot step away first.

**Judge by:** kills and deaths in the spawn band, and HP lost in fights.

### 3. Safe and unsafe cells in the viewer

**Today:** the model records the cells our mice walked (`model/walked.go`), and the planner prefers them. The viewer shows only trails that fade after a set number of turns.

**Change:** a permanent viewer layer that marks walked cells as safe and the rest as unsafe. Extra sources of safe cells:

- **Enemy routes.** The server sends each visible enemy's last 4 cells as `walked` (e.g. final-18569: `"walked":[[25,497],[26,497],[27,497],[28,497]]`), but `game.DtoEnemyMouse` lacks the field, so the bot drops it and `model/walked.go` marks only the enemy's current cell. Add the field to the generated types and mark every cell of `walked` as walked floor. A `walked` path ending 2–10 cells from the enemy's position also reveals a teleport at its last cell (65 teleports in 36 rounds).
- **Our dashes.** A hatch interrupts a dash and so reveals itself (line 144). This costs the dash and the mouse, so it is a side effect to record, not a way to scout.

**Judge by:** HP lost per new cell, once the planner uses the extra safe cells.

### 4. A "hold and look" preset

**Today:** turning in place is a command (line 330). A mouse's vision depends on its facing and grows along walls (line 57). A subagent's "turn to look" test at 02:32 UTC on 2026-12-12 found no gain, but it ran on the maze harness without traps, so the result says little.

**Change:** a preset that stops the squad. Each mouse turns every turn to reveal cells, watches visible enemies (which also feeds idea 3), and steps out of ball lanes.

**Judge by:** HP lost per new cell, and ball hits on first entering a cell, compared with and without the preset.

### 5. Finer control of each mouse in the viewer

**Today:** right-click waypoints can be sent to the whole squad, to a team, or to a single mouse (D33).

**Change:** per-mouse "hold here" and "look this way" orders, so our human can work idea 4 by hand on one mouse.

**Judge by:** whether our human uses it during a round.

### 6. Safe paths to cheese we cannot carry

**Today:** the bot remembers loot it has seen (D24). A mouse with a full cheese pocket passes cheese by. A hurt mouse later walks to cheese over whatever route is shortest.

**Change:** a healthy mate (full HP, or carrying cheese to heal) paves a walked path to cheese near the route, inside ring 2 above all. It can afford a hatch. Remembered cheese is marked safe once walked cells link it to the squad's ground. A hurt mouse prefers safe cheese. Its path cost includes the chance of a lethal hatch or ball, so at HP ≤ 50 unwalked cells cost a lot, but they are never banned. When no safe cheese is in reach, it still goes for unsafe cheese by the least risky route: waiting at low HP gains nothing and has its own risk. If a healthy mate is near, it paves that route first, and the hurt mouse follows it.

**Why** ([research/pickup-value/REPORT.md](../postmortem/research/pickup-value/REPORT.md)):

- A hatch takes 50 HP. Unwalked floor holds one on about 1–1.3% of cells, walked cells on none, so a 20-cell walk over new ground carries roughly a 1 in 5 chance of a hatch.
- Mice hit by a hatch with no cheese sat at HP ≤ 50 for a median of 20 turns, with cheese visible within 10 cells only 19–29% of the time.
- Inside ring 2 cheese stays at about 9 per 1,000 cells until turn 899, so remembered pieces wait for us.

**Counted (2026-12-14):** 63 of 951 deaths were hurt mice walking to cheese: 27 hatch, 17 ball, 19 enemy. A walked route to the cheese existed in only 1 of the 27 hatch deaths. In 10 of them a full-HP mate was within 10 cells (none had a full cheese pocket), so **any healthy mate paves**, not only a full-pocket one. Balls killed on walked cells too, so ball safety comes from the ball schedule. The bigger loss: 730 hurt mice died with no cheese in reach at all. See [cheese-deaths](../postmortem/research/pickup-value/REPORT.md#hurt-mice-that-died-walking-to-cheese).

**Judge by:** deaths of mice at HP ≤ 50 on the way to cheese, turns spent at HP ≤ 50, and turns spent paving.

## Suggested order

Revised after the recordings analysis ([postmortem/README.md](../postmortem/README.md)):

1. **Step off a ball's path instead of freezing.** A mouse stepping off a sweep is never hit (0 of 839); one standing still is (4 of 4). Replace D28's ban; test on 18548 turns 536–741, where the squad stood 200 turns before a period-3 lane.
2. **Stop and look one cell before an unseen corridor** (idea 4 in its first form). It would have avoided about 190 of the 294 hits from unseen balls.
3. **Round logic:** try to evacuate with every trip before turn ~450, abandon on the depth thresholds, hide more than 100 cells inside ring 1 after scoring.
4. **Teleport policy** and teleports inferred from enemy `walked` paths (idea 3).
5. **Geared group and scouts** (idea 1), with the target from the evacuating squads: on ring 2 by turn ~250 at full HP with 2 or more cheese, then reuse teleports inside radius 100.
6. **Joint one-turn kills** (idea 2) waits for a study of how high-scoring fighting teams play: some made 150–200 points a round from fighting, so fighting needs its own strategy.

The predicted map and the new planner (postmortem section 4) are engine work, not presets; they come with the offline bench.
