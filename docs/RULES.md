# DatsEscape

This is the mouse-maze event. The original PDF contains the sight diagrams, examples and tournament table. The static OpenAPI is available independently of a running round. These notes describe published rules; the first real recording will be our first server check. [PDF](../game_docs/DatsEscape.pdf) · [Extracted text](../contracts/rules-source.md) · [Wire schema](../contracts/openapi.yml)

## Round and commands

- A new round has a new maze and zero score. The first arena request spawns the squad. Read `roundId`, `turnNo` and `nextTurnIn` (seconds) from `GET /api/arena`. Queue all mouse commands in one `POST /api/move` with that exact round and turn. An omitted mouse waits. HTTP 200 confirms receipt; check the next arena's `moves[]` for actual positions, steps and truncation reasons.
- All requests share a limit of three per second per team token. Test and competition hosts are listed in the specification. The PDF also documents `GET /api/rounds`, although the OpenAPI omits it. `GET /api/logs` gives event details.
- The organisers quote a planned 1.5 s per turn, 900 turns per round and around 20 minutes per round. Those figures are approximate and do not multiply to the same duration. Use the actual schedule and turn timing.

## Map and movement

- Ten mice start together with 100 HP each. The maze is circular, with peripheral spawns, two ring corridors and an exit in the centre. Mice cannot enter a spawn from outside. Remaining there from turn 11 costs 10% of max HP each turn. Leaving grants five turns of protection from other mice, ending on the mouse's first attack.
- Sight covers the forward 180°, including both sides. Walls and mice occlude what lies behind. A mouse facing along a wall edge also sees from the next cell forward. Only the resulting observation reveals terrain; intermediate positions on a route reveal nothing. `enemy[].seenBy` identifies the individual mice that can target each opponent.
- A normal route has at most `speed` side-adjacent steps, base five. A gap, diagonal or excess length invalidates the entire route. A legal route stops before a wall, border or forbidden spawn. Mice can cross one another's intermediate cells. The final executed step sets facing; waiting keeps facing.
- Resolve contested destinations simultaneously. Only a unique shortest remaining route keeps its endpoint. The others lose one step, or all contenders lose one on a tie for shortest. Repeat until stable. A stationary mouse keeps its cell. Resolve dashes separately from ordinary movement.

## Turn phases

1. Trigger active stationary traps under mice, then apply spawn delay damage.
2. Apply turns in place and healing. Cheese restores 50 HP per piece up to max HP. At full HP no cheese is spent.
3. Resolve all dashes and their traps, then all hits simultaneously. A dash targets an enemy personally visible at the start. Its path ends with the original enemy cell, directly ahead of the attacker's preserved facing. Only steps to the stopping cell count toward range: eight normally, eleven for one cheese. Hits from front, side and rear deal 20, 30 and 50 HP. The next dash is available on N+4.
4. Recall surviving mice if requested (PDF: at most three active at the start). Resolve ordinary movement and traps, then damage from rolling balls.
5. Survivors collect loot on their final cell, deposit coins on evacuation and leave the map. Finish expeditions, apply penalties, update timers and resources.

Hatches interrupt movement and inflict 50% of max HP. Teleports interrupt and move the mouse to a free cell within radius ten. A triggered stationary trap rearms at N+6. Balls move four cells per turn; any intersection of the paths deals 75% of max HP. A cap absorbs one trap's damage, armor one enemy hit; boots add two steps, a belt adds two slots each for coins and cheese. Basic capacity is five coins and two cheese. A dead mouse drops its inventory in a bag. When no own mice remain, the squad waits five turns before attempting to respawn together.

## Scoring and offline checks

- Evacuation earns one point per mouse plus fifteen per delivered coin. Combat grants one point to the sole team with greatest post-armor damage in the lethal hit phase. On expedition end subtract `ceil(S × 0.005 × L)`, where S includes this turn's gains and L counts deaths and recalls. At round end, carried coins burn and surviving mice still on the map do not add to L.
- Rank by round points, then enemy kills, fewer losses and shorter total distance. Final standings sum tournament points from final rounds. Zero game points earns zero tournament points. The placement table, active-participant threshold and special achievements are in the PDF, pp. 6–7.
- The checker reads local JSONL files. It reports observed turn range, skipped turns, move-result reasons, coins still carried, inferred evacuations and their previously observed cargo, observed deaths and recalls, and unclassified disappearances. An observation gap cannot establish what happened in between. The API has no published score field. The wall fixture covers turns 125–126 from the rules' example, reconstructed offline. [Fixture](../model/testdata/wall.jsonl)
- The first model projects ordinary movement and turns, known walls, and friendly destination conflicts. It retains discovered terrain per round and the first observed cell of each active mouse. Unseen terrain is unknown. A predicted path can end early on the real server because of a spawn, opponent or hidden trap. Dash combat, trap effects, loot and scoring await separate model increments.

## Open questions

- **OQ1 — Round availability.** Which HTTP response/code identifies an inactive arena? BotZone provisionally treats a non-200 arena reply or a missing `roundId` as no playable round; transport, authentication and rate-limit failures can produce similar symptoms. Affects `bot/game.go`. Check with the first test round.
- **OQ2 — Exit and spawn coordinates.** How does the API identify the exit and the limits of each spawn? The schema exposes no exit, origin or map bounds. The planner provisionally assumes a map spanning [0, 2R] on each axis and estimates centre (R,R) from a spawn observation. Affects `bot/planner`; a first sighting after joining mid-round may already be away from spawn.
- **OQ3 — Vertical direction.** Does a step toward smaller Y face up? The examples establish increasing X as right. `model.Step` assumes smaller Y is up pending a recorded vertical move.
- **OQ4 — Evacuation attribution.** What move result and cargo does the API report for a mouse that evacuates, including loot picked up on its final step? The checker provisionally counts a disappearing mouse with a surviving non-recall outcome as evacuated. Its previous pocket is an estimate of coins delivered. A missing outcome stays unclassified.
- **OQ5 — Ball motion.** Does a ball use a movement step to reverse at a wall, and does it move while disarmed? `model.World.BallPath` and `model.Step` assume immediate reflection, unknown terrain is passable, and a disarmed ball stays still until a new arena observation reports it active. The sweep includes the starting cell. Check against consecutive arena frames at a wall and after a ball hits a mouse.
