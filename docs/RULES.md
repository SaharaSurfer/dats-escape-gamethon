# DatsEscape

This is the mouse-maze event. The original PDF contains the sight diagrams, examples and tournament table. The static OpenAPI is available independently of a running round. These notes use the organisers’ rules revision of 11 December 2026 and observations from test rounds. [PDF](../game_docs/DatsEscape.pdf) · [Updated rules text](../contracts/rules-source.md) · [Wire schema](../contracts/openapi.yml)

## Round and commands

- A new round has a new maze and zero score. The first arena request spawns the squad. Read `roundId`, `turnNo` and `nextTurnIn` (seconds) from `GET /api/arena`. Queue all mouse commands in one `POST /api/move` with that exact round and turn. An omitted mouse waits. HTTP 200 confirms receipt; check the next arena's `moves[]` for actual positions, steps and truncation reasons.
- All requests share a limit of three per second per team token. Test and competition hosts are listed in the specification. The PDF also documents `GET /api/rounds`, although the OpenAPI omits it. `GET /api/logs` gives event details.
- The organisers quote a planned 1.5 s per turn, 900 turns per round and around 20 minutes per round. Those figures are approximate and do not multiply to the same duration. Use the actual schedule and turn timing.

## Map and movement

- Five mice start together with 100 HP each. The maze is circular, with peripheral spawns, two ring corridors and an exit in the centre. Mice cannot enter a spawn from outside. Remaining there from turn 11 costs 10% of max HP each turn. Leaving grants five turns of protection from other mice, ending on the mouse's first attack.
- Sight covers the forward 180°, including both sides. Walls and mice occlude what lies behind. A mouse facing along a wall edge also sees from the next cell forward. Only the resulting observation reveals terrain; intermediate positions on a route reveal nothing. `enemy[].seenBy` identifies the individual mice that can target each opponent.
- In test round `18521-02c86e`, frames 269–272 show a squad moving north beside a wall. In frame 271 the lead mouse was at [20,432]. The team saw floor through [20,424], eight cells ahead, while the visible wall beside it reached only [21,431], one cell ahead. Closer wall cells can hide the continuation of the same wall. A visible stretch of floor does not establish that its unseen neighbours are passable. [Arena recording, frames 269–272](http://100.111.254.116:8081/recordings/test-20261211-201057-18521-02c86e.jsonl)
- A normal route has at most `speed` side-adjacent steps, base five. A gap, diagonal or excess length invalidates the entire route. A legal route stops before a wall, border or forbidden spawn. Mice can cross one another's intermediate cells. The final executed step sets facing; waiting keeps facing.
- Resolve contested destinations simultaneously. Only a unique shortest remaining route keeps its endpoint. The others lose one step, or all contenders lose one on a tie for shortest. Repeat until stable. A stationary mouse keeps its cell. Resolve dashes separately from ordinary movement.

## Turn phases

1. Trigger active stationary traps under mice, then apply spawn delay damage.
2. Apply turns in place and healing. Cheese restores 50 HP per piece up to max HP. At full HP no cheese is spent.
3. Resolve all dashes and their traps, then all hits simultaneously. A dash targets an enemy personally visible at the start. Its path ends with the original enemy cell, directly ahead of the attacker's preserved facing. Only steps to the stopping cell count toward range: eight normally, eleven for one cheese. Hits from front, side and rear deal 20, 30 and 50 HP. The next dash is available on N+4.
4. Recall surviving mice if requested. Recall requires at most two of our mice on the map at the start of the turn. Resolve ordinary movement and traps, then damage from rolling balls.
5. Survivors collect loot on their final cell, deposit coins on evacuation and leave the map. Finish expeditions, apply penalties, update timers and resources.

Hatches interrupt movement and inflict 50% of max HP. Teleports interrupt and move the mouse to a free cell within radius ten. The PDF gives N+6 for rearming. Balls move six cells per turn in both the current rules and the first test round below. That round also supersedes the PDF hatch cooldown for the model. For balls, any intersection of the paths deals 75% of max HP. A cap absorbs one trap's damage, armor one enemy hit; boots add two steps, a belt adds two slots each for coins and cheese. Basic capacity is five coins and two cheese. A dead mouse drops its inventory in a bag. When no own mice remain, the squad waits five turns before attempting to respawn together.

## Arena observations

- Each `coins` or `cheese` entry is one item at `[x, y]`. Ground equipment, including a single item, appears in `bags`. The current rules reveal a bag’s position from a distance and its remaining contents when one of our mice stands on it. Round `18513-cb8b3a` included zero-valued inventory fields on distant bags. Treat their contents as unknown until a mouse stands there.
- Across 881 distinct recorded frames in that round, all 165 coin entries and 321 cheese entries had two coordinates. No frame included a top-level `boots`, `belts`, `armors` or `caps` field.
- The server still sends `trapEvents` for traps triggered on the preceding move. For example, result frames 34, 57 and 60 of the same round carry ball events. Continue consuming the field when present and treat an omitted field as empty.

## Scoring and offline checks

- Evacuation earns one point per mouse plus fifteen per delivered coin. Combat grants one point to the sole team with greatest post-armor damage in the lethal hit phase. On expedition end subtract `ceil(S × 0.005 × L)`, where S includes this turn's gains and L counts deaths and recalls. At round end, carried coins burn and surviving mice still on the map do not add to L.
- Rank by round points, then enemy kills, fewer losses and shorter total distance. Final standings sum tournament points from final rounds. Zero game points earns zero tournament points. The placement table, active-participant threshold and special achievements are in the PDF, pp. 6–7.
- The checker reads local JSONL files. It reports observed turn range, skipped turns, move-result reasons, coins still carried, inferred evacuations and their previously observed cargo, observed deaths and recalls, and unclassified disappearances. An observation gap cannot establish what happened in between. The API has no published score field. The wall fixture covers turns 125–126 from the rules' example, reconstructed offline. [Fixture](../model/testdata/wall.jsonl)
- The first model projects ordinary movement and turns, known walls, and friendly destination conflicts. It retains discovered terrain per round and the first observed cell of each active mouse. Unseen terrain is unknown. A predicted path can end early on the real server because of a spawn, opponent or hidden trap. Dash combat, trap effects, loot and scoring await separate model increments.

## Observed on test round 18510-1e793d

- Arena numbers here are **result frames**; the triggering move was on the preceding turn. In frames 162, 167 and 218 `reason: trap` ended on hatch [671,785] with no ball event for that mouse. [585,819] repeated in 253 and 258. Treat the hatch as dangerous again **by N+5**. This is also the provisional conservative cooldown for teleports. Explicit stationary events take precedence when supplied.
- In frames 144 and 197 the same path entrance [670,819] produced different landing cells with `reason: teleport`. Recover the entrance from the matching submitted path at `steps-1`, or from the previous mouse position for zero steps (frame 253). A landing without sufficient path history does not locate a trap.
- A ball moved six cells between frames 148 and 149 and between 241 and 242. The wall at [666,772] reflected a ball immediately: [667,772] facing left in 177 became [673,772] facing right in 178. The disarmed ball on row 824 changed position and facing between 194 and 197.
- Ball-hit deaths appear in frames 180 at [671,764], 208 at [663,804] and 223 at [671,772]. The first two lanes had visible balls in the preceding frame. The third did not: row 772 was last observed in frame 178. The last known lane still matters when a ball disappears from `traps`.

## Visible balls from round 18520-fa89b5

Earlier arenas through `18520-f50846` reported `traps[].active`. From `18520-fa89b5` the field was absent on observed balls. Treat a visible ball with the field missing as armed; an explicit `false` still marks a disarmed ball in older recordings. In `18521-02c86e`, frame 357 showed an upward-facing ball at [316,85] without `active`. The team log recorded a 75-damage hit there, and frame 358 showed mouse `ad89cc57` at 25 HP, down from 100. [Arena recording](http://100.111.254.116:8081/recordings/test-20261211-201057-18521-02c86e.jsonl) · [Team log](http://100.111.254.116:8081/recordings/test-18521-02c86e.logs.jsonl)

## Recorded identity and combat evidence

- An enemy ID can reappear after a visibility gap. In round `18511-3736ab`, file `163719`, enemy `46ed243d` is visible in frames 729 and 731 and absent in 730. Nearby sightings can belong to different teams: `939497b0` at (381,22) in 723 and `3c006a27` at (383,21) in 724 have different team IDs. Use the actual IDs for visible targets and exact-ID reconnection. Position alone does not establish identity.
- In `18512-a857d0`, plan 3 lost spawn immunity even though the dash stopped at a spawn boundary and missed (own counter 3→0). At plan 8 the enemy at (884,388) turned in place before the hit: the team log records a front hit for 20. The log gives incoming hit side, damage and source cell; identify the attacker separately when visible. [Combat ledger](../model/analysis/combat-18512.md)

### Crossing an occupied cell

In `18510-1e793d` plan 496, mouse `141052f9` crossed [296,46] on its fourth step and finished at [295,46]. Result 497 confirms all five steps; enemy `6c1bca6a` occupied [296,46] in both frames. A visible enemy on an intermediate cell does not always block walking. In `18516-6b9e20`, plans 134–138 sent `f49f` through two teammates at [60,259] and [60,258] and an enemy at [59,258] toward [58,257]. Results 135–139 each reported a collision at zero of five steps. The team log shows that a wall at [58,258] first shortened the walk to three steps. The enemy cell was then the proposed endpoint, and the fallback endpoints were occupied; the log names [60,259] in its final collision. The mouse never reached the requested fifth step. [Completed crossing, 18510](http://100.111.254.116:8081/recordings/test-20261211-161159-18510-1e793d.jsonl) · [Server collision log, 18516](http://100.111.254.116:8081/recordings/test-18516-6b9e20.logs.jsonl)

## Open questions

- **OQ1 — Round availability.** Which HTTP response/code identifies an inactive arena? BotZone provisionally treats a non-200 arena reply or a missing `roundId` as no playable round; transport, authentication and rate-limit failures can produce similar symptoms. Affects `bot/game.go`. Check with the first test round.
- **OQ2 — Exit and spawn coordinates (resolved).** The exit covers the 5×5 square around the integer centre `((width-1)/2, (height-1)/2)` from `size`. On the 823×823 map in round `18538-1751b2`, turn 684 exposed all 25 exit cells, x and y both 409–413 around (411,411). The optional `evacuationCells` lists only exit cells in current team vision. Turn 679 exposed ten and turn 685 omitted the field. For older recordings without dimensions the checker uses the historical estimate (450,450). Spawns lie inside the rim. A `spawn` move result identifies a refused re-entry and the team log names the spawn room. [Arena recording, turns 679–685](http://100.111.254.116:8081/recordings/test-20261212-023000-18538-1751b2.jsonl)
- **OQ3 — Vertical direction.** Resolved: smaller Y is up. All 130 checked vertical moves agreed. Increasing X is right. `model.Step` uses these axes.
- **OQ4 — Evacuation attribution (resolved).** On turn 684 of `18538-1751b2`, mouse `158969ae` carried five coins at (412,408). In turn 685 its move to (412,409) had `completed: true`, `alive: true` and one executed step. The mouse disappeared from `mice`. The team log confirmed evacuation with five coins (+75 for the coins). Use the surviving move result inside the exit to attribute the disappearance. The move result carries no cargo total. For exact delivery use the log, since the last visible pocket can miss loot collected on the final step. Without a result the checker uses a last sighting inside the exit as an estimate. Explicit deaths and recalls take precedence. [Arena recording](http://100.111.254.116:8081/recordings/test-20261212-023000-18538-1751b2.jsonl) · [Team log at 02:47:08 UTC](http://100.111.254.116:8081/recordings/test-18538-1751b2.logs.jsonl)
- **OQ5 — Ball motion (partly resolved).** Round `18510-1e793d` confirms immediate reflection and movement while disarmed. The server gives no ball ID or rearm timer. While unseen, the model treats its sweep as dangerous and also protects its last known corridor when an unseen wall could change the reflection. The exact turn on which an inactive ball can hurt a mouse again remains open.
