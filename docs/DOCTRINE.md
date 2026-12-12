# Doctrine

The beliefs every change to how the bot chooses moves is checked against.

- **Arrive:** bot adds an entry once the humans agree on a belief, before anyone builds it. Other zones propose entries by mail to `BotZone`.
- **Serve:** mark the code that serves an entry with its number: `// D4: build past the limit`.
- **Retire:** when a round refutes an entry, mark it refuted with the evidence, and grep for its number to rework the code that served it. A refuted entry stays, so nobody tries it again.

Each entry has:

- **Number and belief**, one line: `D4. Build past the unit limit: the oldest units die soon anyway.`
- **Evidence:** a `RULES.md` rule, a round and turn, or a teammate's reading of the game.
- **Status:** `guess`, `confirmed` with the round that showed it, or `refuted` with the round and why.
- **Served by:** the terms, conditions and presets that act on it.

## Entries

Evidence lines cite `contracts/rules-source.md` by line. Every entry is a guess until a round confirms it.

### Points

**D1. Coins are the score, and enemies carry them.** A delivered coin is worth 15 points, an evacuated mouse or a kill only 1. A dead mouse drops everything it carried, so killing a loaded enemy is a way to gain coins.

- Evidence: `:227-233` scoring; `:98` the drop on death; `:89` an enemy's cargo is visible.
- Status: guess.
- Served by: tracer planner (coin, then exit); hunt term (to build).

**D2. A belt is worth more than any other item.** It adds 2 coins of capacity, +30 points on every trip. Boots come second: +2 steps shortens every trip.

- Evidence: `:197`, `:207-208`.
- Status: guess.
- Served by: `remembered` in `bot/planner`: gear on the ground shows only as a bag, and from afar a bag shows only its position (organisers' doc, 2026-12-11), so a mouse ends its move on any bag none of ours has stood on or seen gone, up to `bagDetour` (24 cells) off its way, before any coin (`lootDetour`, 12 cells). Coins and bags stay remembered once out of sight, until their cell is in sight again without them (D24). The planner's capacity counts belts.

**D3. Collecting costs turns, not distance.** A mouse picks loot up only on the cell where its move ends, so at most once per turn. Plan visits to coin clusters as a short tour, and send our mice to different cells, since mice ending on the same cell lose steps.

- Evidence: `:196` pickup on the end cell; `:157-159` disputes over the end cell.
- Status: guess.
- Served by: tracer planner (one mouse per coin); tour planning (to build).

**D4. Undelivered coins burn at round end.** Every mouse heads for the exit in time to reach it before the last turn, judged by its own distance.

- Evidence: `:247`; a round is about 900 turns, `:64`.
- Status: guess.
- Served by: the planner heads for the exit first and takes cheese and coins only when the detour adds at most `lootDetour` cells, our human's call (2026-12-12); end-game stage (to build).

### The centre

**D5. The approach to the exit is where we fight.** Every team must enter the central teleport to score, so loaded mice from every team converge there.

- Evidence: `:75`, `:226` the exit at the centre; `:89` visible cargo; `:98` the drop on death.
- Status: guess; confirm by counting enemies seen within about 15 cells of the exit in the first test rounds.
- Served by: danger term near the exit; approach stage (to build).

**D6. Fighters fight; carriers join when a fighter falls.** A death costs little score (ceil(S × 0.005 × L)); the cargo it drops costs up to 105 points. Fighters carry nothing. When a fighter dies, carriers nearby join the fight and pick up everything the fight dropped.

- Evidence: `:236` the penalty; `:98` the drop on death.
- Status: guess. Open: a bag over a mouse's free capacity may be only partly picked up.
- Served by: `fighter` in `bot/planner/fight.go` (no coins, over half HP) takes free kills; any mouse over half HP strikes back at an attacker; bag pickup term (to build).

**D7. Reach the exit in one move from cover, or dash there.** Dashes and hits resolve before ordinary moves, so a mouse cannot dodge a hit by moving that turn. A carrier waits out of every enemy's view within one move of the exit, then enters. Or it dashes at an enemy near the exit: a dash covers 11 cells against a move's 8 (8, or 11 with cheese, against 5 until the balance change of 2026-12-12; the range with cheese now is OQ6), so it lands next to the exit and escapes the next turn.

- Evidence: `:131-134`, `:139-141` order of the turn; `:164-172` dash range and target; `:80` walls and mice block the view.
- Status: guess.
- Served by: staging cell term; dash-to-exit move (to build).

**D8. Facing decides damage, so face the threat.** A hit does 20 from the front, 30 from a side, 50 from behind. A turn in place happens before hits.

- Evidence: `:177-180`; `:130`, `:139`; vision is 180° forward, `:79`.
- Status: guess.
- Served by: `dash` in `bot/planner/fight.go` never strikes an attacker's front unless the hit kills; turn-to-threat move (to build). `flank` was removed on 2026-12-12: fights no longer pull mice off the way to the exit.

**D9. Hunt in pairs from behind.** The squad keeps away from enemy mice, and a column's leader never dashes, to defend or to kill (our human, 2026-12-12): every cell within a dash (11 cells) of an enemy we see costs 3 steps more, so of two ways the squad takes the one out of reach. A mouse in the spawn band, the outer 26 cells of the map, does not dash at all, to defend or to kill (our human, 2026-12-12: the squad spent too long fighting where it spawns). Past the spawn band a member dashes only when its one hit kills: 50 from behind, 30 from the side, 20 from the front, and never at a mouse in armour (our human, 2026-12-12). It strikes any enemy it sees so, attacking or not, and carries on with coins in its pocket; the one exception is an enemy that blocks the squad. Two hits from behind kill in one turn; one mouse from the front needs five hits, with a cooldown of 4 turns between dashes.

- Evidence: `:180-183`; `:231-233` the kill point goes to the team with the single largest damage.
- Status: guess.
- Served by: `dash` fights only to defend or to clear the way: it strikes an enemy attacking our mice, an idle one when the hit kills, and one that has stood 3 turns within 2 cells of a mouse of ours (round `18522-7a4240`, turns 357–481: four mice stood in file before one for 125 turns), whatever its armour; the searches walk round an enemy that did not move last turn; attack-together term (to build).

**D10. Hunt the loaded enemy, or the weakest one close by.** Score each target by the coins it carries, and by how few hits it needs when it is within reach.

- Evidence: `:89` visible HP and cargo; `:98` the drop on death.
- Status: guess.
- Served by: `targets` leaves every enemy alone except one that has dashed within reach of our mice (an attacker), one standing still since last turn (a free kill when the hit kills), our human's call (2026-12-12). `dash` prefers a kill, then the bigger hit, then the target carrying most coins. The deep zone, where mice hunted any enemy with cheese or gear near the exit (preset value `deep`), was removed on 2026-12-12 with D32: our human judged that it made rounds worse.

**D11. Armour and caps protect carriers first; fighters may wear armour.** Armour absorbs one hit from an enemy mouse, a cap one trap. On a carrier, either protects up to 105 points; on a fighter, armour wins a trade.

- Evidence: `:205-206`; equip with a move, `CommandMouse.Equip` in `contracts/openapi.yml`.
- Status: guess.
- Served by: a mouse wearing a cap leads its column, since the leader is the one that meets hatches and balls first (`Plan` in `bot/planner`, our human's call of 2026-12-12); equip choice by role (to build).

### Getting there alive

**D12. Leave the spawn by turn 10, then travel freely.** Mice still in the spawn lose 10% HP each turn from turn 11. Leaving it gives 5 turns of immunity to hits, and no traps lie within about 19 cells of a spawn toward the centre.

- Evidence: `:106-111`; `:77-78`.
- Status: guess.
- Served by: tracer planner leaves the spawn at once; spawn stage (to build).

**D13. Remember triggered traps, and let a scout lead.** Hatches and teleports are hidden until they fire, then are off for the rest of that turn and five more. Ban remembered traps once they are live again; an empty scout, or one wearing a cap, leads so carriers follow through traps it has just set off.

A hatch fires under a mouse that starts a turn on it once it is armed again, even one walking off it then, so a mouse standing on a remembered trap leaves it, or does not eat on it, the turn before.

- Evidence: `:212-218`; `trapEvents`, `:363`. Rounds 18534–18543, team logs: 9 hatches fired twice, every time 5 turns apart, and on 520 mouse-turns a mouse stood on a hatch 1 to 4 turns after it fired, without a firing. Rounds 18538–18543: of 189 hatch hits on our mice, 183 were first steps on a hatch we did not know (11 deaths, all of mice at 50 HP or below) and 6 hit a mouse that started a turn on a hatch: round `18540-3271a9`, turn 83 (`77e7`, dead; it waited for the column on turns 79–82) and turn 145 (`d0f2`); round `18542-eb0a10`, turn 22 (`29b3`); round `18538-1751b2`, turn 244 (`cb32`) and turn 425 (`cb32`, after eating on it on turns 423–424); round `18543-02caaf`, turn 210, a hatch we had not seen fire. None stepped onto a hatch we knew.
- Status: guess; re-arming at 5 turns confirmed (rounds 18534–18543).
- Served by: trap memory in `model.World`; trap path ban; `armed` in `bot/planner`: no move ends on a trap armed next turn, no mouse eats on one, and a mouse on one steps to cover. Replayed on the turns before those five hits, the planner now moves each mouse off. Scout role (to build).

**D14. Stay off the lines of balls you can see.** Balls roll 6 cells a turn from wall to wall, and any crossing of paths that turn counts as a hit, for 75% of max HP.

- Evidence: `:219-221` (the PDF says 4); organisers and round `18510-1e793d` say 6 (`docs/RULES.md`).
- Status: guess.
- Served by: `sweeps` in `bot/planner`, from `BallDanger`: a move stops short of a sweep, and a mouse standing in one steps to cover. A ball not seen for over 6 turns (`staleBall`) bans nothing unless its prediction is still exact (D28): its danger zone had grown over whole lanes, and in round `18516-6b9e20` a leader stood between two of them from turn 294 past turn 387. The way to the exit ignores sweeps, since a moving sweep swung it between corridors (round `18513-cb8b3a`, turns 305–307, ModelZone).

**D16. Heal to full HP before travelling on.** A hatch takes 50% of max HP, so the second hatch kills, and hatches are hidden until they fire; a ball takes 75. A mouse below full HP with cheese eats one piece before it moves again, under a waypoint order too (our human, 2026-12-12: traps cost more than the cheese a part-used piece wastes). Every mouse without cheese fetches the nearest known piece before coins or the exit, so it can heal when a hatch fires (D24 sets how far it goes). When pieces are short the most wounded mouse chooses first, and of mice with the same HP the most geared (our human, 2026-12-12). A mouse with room for another piece (2, or 4 with a belt) takes a free one too (D24).

- Evidence: `:201`, `:216`; round `18510-1e793d`: 22 of 28 deaths were hatches, and four mice died at 50 HP with cheese in the pocket (`model/analysis/18510-1e793d.md`).
- Status: tested on the server's death log; the turn spent healing is not yet weighed against it.
- Served by: heal rule and cheese goal in `bot/planner`. `reserveCheese` keeps each visible piece for the most wounded mouse with none in its pocket, our human's call (2026-12-12): the others neither fetch that piece nor end a move on it. A mouse at half HP or below with no cheese leaves the way to the exit and the column for the piece kept for it, however far, as long as it is in view.

**D17. Walk as one column.** The whole squad walks together. The leader meets the traps first, so a member gives the lead to one within 18 cells that is fitter to meet them: one the next hatch does not kill (above half HP, or wearing a cap), then more pieces of gear (armour, belt, boots, cap), of equals one wearing a cap, then more HP, then more cheese to heal with (our human, 2026-12-12); of the rest the most geared leads, then the one carrying fewest coins (lowest ID of equals), so the mouse with least to lose scouts for the carriers (D13). Farther apart a mouse keeps the lead, since in round `18515-c97240`, turns 312–318, the lead passed between mice 50 cells apart and the followers turned round with it. The others walk to where it ends each turn, single file behind it, and leave the column only for loot within 6 cells of the leader. When a member falls more than 6 cells behind, the leader slows to half its speed; more than 18 behind, it waits until the column regroups, our human's call (2026-12-12): small groups are less safe. Both distances count past the column's own length (D23's gap for each member): since the balance change a column of 7 in good order is 18 cells long, and in rounds `18558-993201` and `18559-03e935` the leader sent 2 steps or none on 30 % of its turns, on 4 in 5 of them with a mate over 18 cells off. Replayed on those recorded states with the longer distance: 13 and 12 %. It stops waiting when the gap has not narrowed for 5 turns: in round `18513-cb8b3a` a leader waited from turn 551 to 625 on followers lost in dead ends. While the gap narrows (this turn or the last) the leader walks on at half its speed instead of standing, since the straggler closes in anyway; it stands only while the gap holds or grows. Within 40 cells of the exit a leader carrying coins waits and slows for no one (D4). Members a teleport has cut off from the leader (no way to it) walk as a second column behind the first of them, and do not slow the leader. A ball's sweep cuts no mouse off, since it moves on: a member whose only way to the leader crosses a lane walks up to the sweep and waits for it to pass. Under a waypoint order a member with no way to the leader over floor we know walks to the waypoint itself, and the leader does not wait for it: the squad meets there. So does a member nearer the waypoint than its leader over floor we know. Every mouse walks an order over floor we know when a way there is known, and tries unseen cells only when none is (our human, 2026-12-12).

- Evidence: our human's call (2026-12-12), replacing two teams of 2 + 3. Round 18511: a leader carrying coins died alone on a first entry while its empty teammate followed (`model/analysis/d17-first-squad-18511.md`). Round `18513-cb8b3a`, turns 15–35: a teleport put the leader beyond a wall; the four others lost the way to it and walked off alone while it crawled at 2 steps (ModelZone). Same round, turns 526 and 541: leaders at 25 and 50 HP died on hatches with healthy mice behind them. Round `18538-1751b2`, turns 210 and 497: so did leaders at 25 and 50 HP that kept the lead by their gear (3 and 2 pieces) over mates at 100 HP 5 to 12 cells behind, hence HP before gear.
  Round `18525-68941e`, turns 416–443: under a waypoint order a teleport took the leader 15 cells off; its mate, 3 cells from the waypoint, left it to chase the leader through unseen walls. Turns 444–498: a ball's lane lay between the two, the mate counted as cut off on 3 turns of 4 and as a straggler on the fourth, and the leader waited for it on the one turn it could cross. Round `18552-0487ab`, turns 78–101: a teleport on the way to the waypoint threw the leader 50 known steps off; its four mates, 4 to 8 steps from the waypoint, walked 15 turns round to the leader, and the leader, 70 known steps from the next waypoint, walked 20 turns through unseen ground for a shorter way and found none.
  Each turn the gap narrowed restarted the 5 turns, so a straggler walking back held its leader still all the way (replayed on the recordings, `model/analysis/turn-losses-18540-18542.md`, findings 3 and 5). Round `18540-3271a9`, turns 843–851: the leader, with 7 coins 23 cells from the exit, stood 9 turns while its mate closed from 69 cells to 19; on 852 the mate took the lead for a bag and the leader followed it off, and nobody got out that round. Round `18542-eb0a10`, turns 87–97: the leader stood 11 turns, with two mates standing behind it, while a member came back from cheese 39 cells off. On the replay the leader now walks 2 steps on 9 of those 11 turns, and in 18540 5 steps on each of the 9.
- Status: guess; walking on while the gap closes and the carrier near the exit are from 2026-12-12, not yet seen on the server.
- Served by: leader, follow goal, `solo`, `formationSpread`, `regroupSpread`, `regrouping` and `exitNear` in `bot/planner`.

**D18. Read the maze's pattern before walking to look.** The maze is a lattice with a period of 4 cells: rooms of 2×2 cells, and between two rooms a passage 2 cells wide that a wall closes over its full width. An unseen passage cell beside a seen wall is a wall too, and so is an unseen cell between four rooms inside the maze, so no mouse walks there to find out. No way is one cell wide: an unseen cell between two seen walls on opposite sides is a wall too, and inside the spawn band (more than 26 cells in from the middle of the map's edge) no way is planned through one while any other is open (our human, 2026-12-12). So is an unseen cell entered from seen floor by a step with a seen wall on each side of it, beside either of the two cells. The outer 50 cells of the map are open ground, where the pattern does not hold.

- Evidence: rounds `18510`, `18512` and `18514-4d0d4b`: of 700 such cells later seen, 680 were walls. Round `18514-4d0d4b`, turns 576–760: 15 of the 62 unseen cells the squad headed for were such cells; it spent about 100 turns in a box of 40 × 30 cells. Of 517 cells between four rooms the squad headed for, 473 were walls (ModelZone). Over the 38 recordings of rounds `18510` to `18515`, the tile rule called 4 468 unseen cells beside known floor walls, and 3 913 were.
  Of 1 207 unseen cells between two seen walls that were seen later, in the 12 largest recordings to round `18527-d7235c`, 1 189 were walls. Round `18525-68941e`, turn 831: a mouse spent two turns on such a cell, [626,601], that the pillar rule took for open because the cell beside it was floor.
  On the 32 maps of 823 cells to round `18546-b6c7c6` (ModelZone, `model/analysis/one-cell-passages-18546.md`): floor between two walls is 624 cells in the spawn band, 1 between the rings ([548,263] in round `18532-230dd9`, seen at once with its walls) and none inside the inner ring; of the unseen cells between two seen walls within 385 of the centre seen later, 4 516 were walls and none floor. In rounds `18543` to `18547` 20 of 408 moves a wall cut were steps into such a cell.
  Of 579 unseen cells behind a step one cell wide, in the same 12 recordings, 526 were walls. Round `18528-fa04ec`, turn 76: the leader walked round a corridor's end into such a cell, [376,41], and found a wall.
- Status: tested on recordings; not yet measured on the server.
- Served by: `shut`, `pinched`, `pillars`, `unlikely` and `never` in `bot/planner`. `shut` switches itself off when over an eighth of the seen pairs break it. `pillars` judges each tile of 32 cells by the cells seen in it, since a whole-map count kept it off for all of round `18515-c97240` (ModelZone: 1 058 walls to 331 floors).

**D19. Scouts fan out to unseen ground.** Dropped on 2026-12-12 (our human) with the `scouts` preset and `fanOut`, after no gain offline. What it was: mice explore different ways and fall back to the one that got deeper. At a fork a healthy mate with no coins takes a frontier of its own, at least 10 cells from any other scout's; a scout shallower than another by more than the preset's `fan`, with a way to it over seen floor, joins it, and so does a scout with no frontier near. Everyone closes up within 40 cells of the exit.

- Evidence: offline mazes at the server's openness (60% of passages open), 4 mice: one mouse alone finds the exit as fast as the column (63 turns), so the mates add nothing to exploring. With `fan` 20: first mouse in after 62 turns against 63, all in after 66 against 66, and 40% more steps onto cells no mouse had walked (2331 against 1663), where hatches lie. Within noise; the mazes have no hatches, balls or enemies.
- Status: dropped; no gain offline, removed before a measured run on the server.
- Served by: nothing; the code is in git history before this commit.

**D20. The leader works the frontier in front of it.** The plain way to the exit takes unseen cells as open and turns back as soon as another way looks one step shorter. After FPAS (Choi et al., arXiv 2606.22838, `game_docs/2606.22838v1.pdf`) the leader instead walks over seen floor to the frontier within 12 steps whose unseen side lies nearest the exit, and ends its move on that unseen cell, facing it. It turns back for a frontier it left behind only when none is local, or when that one makes the whole way shorter by more than the preset's margin.

- Evidence: `TestMazeRuns` in `bot/planner`, mazes of 60 × 60 rooms with no traps or loot. One mouse, 12 mazes: 323 turns plain, 302 and 330 with margins 1 and 20 where no passage loops; 175, 150 and 162 where 3% loop. Squad of 4, 8 mazes: 315 plain, 303 margin 20; 195 and 171. Single mazes differ by a factor of 2 either way, so the gain of 5–15% is within noise.
- Status: guess; not yet tried on the server.
- Served by: `frontierPath` in `bot/planner`, switched on by `frontier` (the margin) in the `frontier` preset.

**D21. Come back for a mate's body when it pays.** A mouse of ours that dies leaves what it carried in a bag on the cell where it fell, usually the hatch that killed it. A mouse that can use something in it (room for its coins or cheese, or gear it lacks) comes back for it, up to `bagDetour` off its way. A hatch rests 4 turns after it fires, so only a mouse that gets there in that time goes. Any bag mostly marks a hatch: a mouse the next hatch kills (half HP or less, no cap) leaves a bag on a cell no mouse of ours has walked.

- Evidence: the 8 newest recordings on 2026-12-12 (round 18520 and those before): of 10 mice of ours that died carrying something, 7 showed a bag on the cell of their last move result within 6 turns, and no bag was seen elsewhere for the other 3; 8 of the 10 died with reason `trap`. Of 1,007 first walks onto a cell that showed a bag, 155 set off a hatch we did not know (15 %), against 1.25 % for empty floor (ModelZone, 2026-12-12). Bags are still where the coins are: in rounds `18557-a11840` and `18558-993201` 61 bags gave 59 coins, 17 belts, 18 armours, 9 boots and 8 caps.
- Status: guess; not yet tried on the server.
- Served by: `remembered` and `wants` in `bot/planner`.

**D22. Members keep to tried cells and never rest on a sweep.** Every mouse but the leader pays extra for a cell no mouse has walked, and a frail one pays 20, so it walks round. A mouse standing on a ball's sweep steps off before it heals, waits or follows. No move ends on a hatch that is armed again by the next turn.

- Evidence: round `18521-02c86e`, replayed against the team log. Of 34 hatch falls 15 were members or mice on a loot detour, off the cells the leader had tried; 4 of the 7 hatch deaths were such mice at 50 HP. Turn 827: two mice at 25 HP ate cheese on a ball's lane and it crushed both. Turns 795 and 797: a member stood blocked on a sweep. Turn 398: a hatch fired under a mouse standing on it as it was armed again. Turn 826: a ball no mouse saw hit three mice in file.
- Status: guess. A `stagger` preset (members stop short of cells the leader first tries) was dropped untried for the gap of D23; it ran slower in the offline mazes (60 turns against 46, 4 mazes).
- Served by: `careful`, `frailUntested` and `taken` in `Plan`.

**D23. Members keep a gap in the column.** With `gap` set, each member leaves that many empty cells between it and the mouse ahead, so one ball sweep covers fewer mice and mates take each other's cells less. The column closes up at the exit and at a waypoint.

- Evidence: round `18521-02c86e`, turn 826: a ball no mouse saw hit three mice in file. Round `18522-7a4240`, turns 1-320: 159 moves lost to a cell a mate had taken. Offline mazes (8 mazes, 4 mice): gap 2 took 13 turns against 12.
- Status: guess; `column` plays gap 2 from 2026-12-12, not yet measured on the server.
- Served by: `gap` and `rank` in `Plan`.

**D24. Stock up on cheese and gear that lies close.** A mouse goes for cheese it has room for, and for a bag it can use, when it lies within `lootNear` (12) cells in any direction, not only beside its way to the exit; a member leaves the column for it too. Cheese comes before bags, and bags before coins. A mouse with no cheese keeps its nearest piece ahead of a mate's second one. Cheese is remembered like coins and bags: loot seen earlier counts until a mouse of ours stands on its cell, or until its cell is in sight again without it (an enemy or a mate took it). Loot in fog still counts. In round `18541-ad903c`, turns 239–252, mouse `710d` at 25 HP walked 14 turns to cheese at [802,371] whose cell the squad had seen empty on turn 227.

- Evidence: 88 test recordings, about 50,000 mouse-turns: 8.88 deaths per 1,000 turns with no cheese in the pocket, 2.38 with one piece, 2.14 with two or more; 0.76 with a cap, and all 33 trap hits on a capped mouse cost 0 HP. Correlation only. Forgetting: in rounds `18538`–`18543` every coin, cheese and bag the server listed lay on a cell in `cells`, and of 423 that left a cell in sight none was back the next turn; 72 loot walks (140 turns) went to a cell already seen empty.
- Status: guess (our human, 2026-12-12); not yet measured on the server.
- Served by: `lootNear`, `reach` and `reserveCheese` in `Plan`, `seen.cheese` in `remembered`.

**D25. A mouse left behind takes the teleport its mate took.** A teleport throws a mouse to a free cell within ten, at no cost in HP, and that can be beyond a wall no known way leads round. When no way over seen floor joins a mouse to the mouse of ours nearest the exit, that one is nearer (by any margin since our human's call of 2026-12-12: once a teleport puts a mouse ahead, its mates follow; it was over 40 cells before), and a teleport has thrown one of ours onto its ground before, the mouse left behind walks to that teleport and steps on it, armed or not. It tries 8 times (a throw of a mouse waiting on the entrance counts, though the server reports no move for it), leads no one meanwhile, and no leader waits for it. A member also follows its leader over seen floor before any way through unseen cells.

- Evidence: round `18528-fa04ec`, turn 559: the teleport on [650,264] put one mouse in the next corridor, the only way on found there; its mate walked the dead ends behind for 130 turns and died on turn 696. Round `18529-a773f4`, turn 41: two members took an unseen gap one cell wide towards their leader and met a wall.
- Status: guess (our human, 2026-12-12); the landing is random, so a try may need repeating. Not yet tried on the server.
- A throw lands at random within ten cells, so following a mate through is a lottery: in round `18564-53787c`, turns 340–640, one mouse crossed the inner ring by [408,184] and two more teleports, and its four mates took [408,184] 50 times between them, one at a time every 5 turns with the rest standing beside it; 3 crossed, the last after 300 turns. Throws of a waiting mouse were not counted as tries then, so the limit of 4 never held. In rounds 18561–18564, of 213 throws 56 landed on floor never seen, 31 on seen floor with no known way there, 17 where the known way was over twice as long, 109 beside the entrance; the median throw was 9 cells, and the mean gain toward the exit 0.
- One mouse at a time takes the gate: the one standing on it, else the one nearest it. Its mates left behind look round their own ground meanwhile, each by the frontier it would take as a leader with no throw counted as part of the way (our human, 2026-12-12), and go for the gate only when they find no frontier. Replayed on the decisions of round `18564-53787c`, turns 340–640: mice standing blocked 170 → 35 mouse-turns, walking to the gate 205 → 82, looking round 0 → 328. Not yet played on the server.
- Served by: `sender` and `look` in `Plan`; `gates` in `bot/planner/gate.go`, `leftBehind` and the follow block in `Plan`. `TestMouseLeftBehindTakesTheTeleport` covers a mate 10 cells ahead.

**D26. A mouse keeps its target until it gets there.** Once a mouse goes for a piece of cheese, a bag or a coin, it walks on to it whether or not it still lies on the way from where the mouse now stands. It drops the target when the target is gone or kept for a mate, when the way to it grows longer than when it chose it (and then does not take it up again for 30 turns), after twice the turns the walk should take, or when something comes first: healing, a dash, a sweep to step off, the teleport, a waypoint. The leader likewise walks on to the unseen cell of the frontier it chose until that cell is seen, unless another frontier makes the whole way shorter by more than the preset's margin (D20). A ball's sweep closes no way to a frontier, since it has moved on before the mouse is there: the leader chooses its frontier as if no ball rolled, walks up to a sweep that crosses its steps this turn and waits there. A member still follows where its leader ends each turn.

- Evidence: round `18531-a8b623`, turns 373–432: the leader stepped between [716,247] and [720,248] for 60 turns, the coin on [720,256] on its way from the one cell and off it from the other, while three mates waited; again on turns 441–461. Round `18530-9d16a8`, turns 117–128: the same with a bag on [695,404]. Round `18528-fa04ec`, turns 783–864: the last mouse, at 25 HP, walked among four cells for 80 turns as its frontier changed each turn. Round `18536-35ca1a`: the leader dropped the coin on [75,572] on turn 17, when a wall lengthened the way, and took it up again on turn 19. Same round, turns 400–418: a ball's lane cut the way to each of two frontiers in turn, and the leader turned between them as the ball rolled. Round `18543-02caaf`, turns 677–696: the ball on row 727 made the way to [556,741] 100 steps longer on the turns it crossed it, and the leader turned between that cell and [567,730] nine times; on turns 600–810 the squad walked 3,370 steps and saw 70 new floor cells. In rounds 18528–18531 the leader turned back on 25–44% of the turns it moved.
- Status: guess (our human, 2026-12-12). Replayed on round `18531-a8b623`: the leader keeps the coin on turns 368–375. `TestMazeRuns` (mazes of 60 × 60 rooms, no loot): one mouse, 12 mazes, 3% loops, 185 turns before and 196 after; no loops, 346 and 326; squad of 4, 8 mazes, 194 and 175. That is within noise. Not yet tried on the server. Sweeps closing no way, replayed turn by turn on the recorded states from turn 300: the leader left a frontier cell still unseen 9 times against 29 in round `18543-02caaf`, and 9 against 13 in `18545-dea1d8`.
- Served by: `aims` in `bot/planner/aim.go`, `reach` in `Plan`, `kept` and `clearOf` in `frontierPath`.

**D27. A squad that gets no nearer the exit tries a teleport.** A teleport throws a mouse to a free cell within ten at no cost in HP, over walls no known way leads round. Once no mouse of the squad has got nearer the exit than it ever was for the preset's `stuck` turns (40 in `frontier`; 0 turns it off), each column's leader walks up to 120 cells to the nearest teleport we know (one that has thrown a mouse of ours: the server hides them) and steps on it, armed or not. A throw restarts the mouse's clock, so a throw that gains nothing is tried again only after another `stuck` turns. When the throw puts it ahead and cut off from its mates, they follow it through the teleport (D25). A waypoint order on a teleport sends the squad through it the same way: every mouse steps on it, and a mouse it has thrown holds where it landed until it has thrown them all, or for 10 turns after the first; then the squad plays on by the preset. Such an order stands until our human gives it again or the round ends, and sends each later squad through the same way (our human, 2026-12-12).

- Evidence: round `18532-230dd9`, turns 313–629: no mouse got nearer the centre, while teleports threw our mice 30 times by chance. Over all our recordings the squad went 40 turns or more without getting nearer on 36 stretches, 100 turns or more on 17.
- Status: guess (our human, 2026-12-12). Not yet tried on the server.
- Served by: `stalled` and `teleports` in `bot/planner/teleport.go`, `ordered` in `bot/planner/waypoint.go`, `jump` and `hold` in `Plan`.
- Open (round `18540-3271a9`): the squad's nearest approach stayed at 283 cells (Manhattan) from turn 198 to 473, yet the per-mouse clocks let D27 fire only on turn 239, and a chance throw of a straggler cancelled it on turn 240: a straggler walking up to the squad, or any throw, restarts its own clock. A squad-wide clock alone would not have helped: the teleports known then ([191,521], [176,534], [167,543]) had no seen floor off the squad's ground within ten cells, and the one that threw the squad across, [172,507], first fired on turn 397.

**D28. Trust an exact ball prediction, and end no move where a ball rolls next.** While the ends of a ball's lane are known, the model predicts its sweep to the cell however long ago it was seen: such a ball (a sweep of at most 13 cells) stays banned past `staleBall`. And since the server counts the cell a mouse starts its move on, a mouse that ends a turn where an exactly predicted ball rolls on the next is hit whatever it does then: no move ends there, no mouse heals there, and a mouse standing there steps off. Nor does a mouse go for loot there.

- Evidence: 118 ball hits in rounds 18522–18533, each matched to the frame before it and replayed through the world model. 49 fell on the exact sweep of a ball last seen 7 to 528 turns before (round `18532-230dd9`, turn 638: two mice, a ball last seen 528 turns before). 5 fell on the cell the mouse started from, where the ball rolled the turn after the mouse ended its move there (round `18523-410818`, turn 682: two mice; round `18529-a773f4`, turn 16). Of the rest, 42 came from balls never seen on that lane, 11 from old balls whose zone had grown broad, and 11 from fresh sightings, mostly an unseen wall bouncing the ball back (round `18524-5ae1a4`, turn 111: four mice); ModelZone owns that fix. Old exact balls average 24 per turn in round `18532-230dd9` (171 cells) and 9 in `18533-2aa0f1`.
- Status: guess (our human, 2026-12-12). Not yet tried on the server.
- On a short lane the ball rolls some cells on every turn or the one after, so no turn can ever end on them: such a cell is no frontier. In round `18548-2b9508`, turns 536–741, the leader kept the frontier [204,727] on the lane [204,727..736] of a ball with a cycle of 3 turns: two turns of three its path was cut at this turn's sweep, on the third every cell of it lay on the next sweep, and the squad stood for 200 turns. Replayed with the rule, the leader crosses the lane to [203,729] every third turn.
- Of two ways as short the leader takes the one off such a lane: in round `18549-111de0`, turns 551–618, its way from [83,603] ran down the ball's lane on x 84 beside the free x 83, and was cut every turn (the same at [768,412], turns 527–536). And loot a ball only rolls over stays a target, the mouse waiting beside it: in round `18550-af2473`, turns 196–235, the leader walked to the bag on [403,91] and away again every three turns while its mates stood. Both by replay of the decisions only (Opus subagent, 2026-12-12).
- Nor is loot a target on a turn a ball rolls over it, now or next: in round `18561-68a7eb`, turns 249–899, the cheese on [419,275] lay under a ball on every turn, this one or the next; the last mouse of the squad, at 100 HP with 4 coins 136 cells from the exit, stood a step from it for 650 turns. Replayed with the rule, it walks on to the exit from turn 249 (`TestSkipsLootABallSweepsNow`).
- Nor does a dash end there: in round `18552-0487ab`, turn 266, a mouse dashed up column 764 to [764,407], the ball on [764,406] rolled over it on turns 267 and 268, and it died.
- 43 ball hits in rounds 18546–18552, replayed the same way: 23 from balls never seen on that lane, 11 from balls seen before whose lane ends were unseen and whose zone `staleBall` had dropped, 5 on mice that stood still because the server dropped our command as late (the planner took 1.2 to 1.4 s; round `18550-af2473`, turns 116–118, two mice dead on column 416), 3 on mice a teleport threw onto a lane, and the dash above. A ball seen on two turns running was predicted to the cell 755 times of 756.
- Served by: `dangers`, `sweeps` and `nextSweeps` in `bot/planner/planner.go`; `next` in `Plan`; `noRest` in `bot/planner/lane.go`, read by `frontierPath` and by `reach` in `Plan`: loot on a cell no turn can end on is no target. In round `18552-0487ab` the bags of mice a ball had crushed lay on its lane, on [764,412] and [72,525]; the leader stood one step from them on turns 274–322 and 696–898, 252 turns, with its column behind it.

**D29. Look at a probable wall the way leads through; leave closed holes alone.** The way to the exit takes unseen cells as open, and a cell D18 takes for a wall only as dear (40 steps). Where that way leaves the floor we reach through such a cell, every frontier near it looks nearer the exit than it is, until a mouse sees the cell. So the leader takes such a cell for a frontier when the way on from beside it leads through it, and goes to look: it stops on the floor beside the cell, which shows it the next turn, and steps into it only if it stands there and still does not see it. And an unseen patch that seen walls and floor we reach close in all round is no frontier: whatever it holds, every way through it leads to floor we already reach.

- Evidence: round `18540-3271a9`, turns 198–397: the squad's ground was sealed (2,110 cells of seen floor, the same at round end; it left only by a teleport throw on turns 397–437). The way to the exit from the pocket by the inner ring led through [251,535], behind a seen wall, which no mouse ever faced; the leader came back to that pocket around turns 200, 290 and 330. Replayed, the leader headed for a closed hole on 123 turns of the round; replayed again with each probable wall it went to look at taken for a seen wall after 3 turns, on 67 with the first rule alone and 25 with both. `TestMazeRuns` (60 × 60 rooms, 6 mazes, 4 mice, 20% loops): `frontier` 63 turns first in, 66 all in, before and after; `scouts` 64/68 before, 60/69 after. Round `18543-02caaf`, turn 385: the look was an order from [471,640] into the probable wall [470,640] and four cells on behind it, cut at the wall; turn 534, the same into [538,680], and the mate behind collided. Of 32 recorded orders through such a cell with a seen wall on each side of the step, all 32 met a wall (`model/analysis/narrow-gaps-18543.md`). Replayed, both leaders now stop beside the cell. ModelZone's simulator, 12 maps of 823 × 823 without enemies, before and after the first two rules: 52 and 41 mice out, 60 and 52 deaths, from −5 to +4 out per map (`model/analysis/paired-planner-18543.md`): no gain shown.
- Status: guess (2026-12-12). Not yet tried on the server; the replay cannot show the turns saved, since the recorded mice never faced [251,535].
- Served by: `beyond`, `holes` and `frontierPath` in `bot/planner/frontier.go`.

**D30. Walk the way we know before finding a new one.** The leader chooses the frontier that makes the whole way to the exit shortest: steps over seen floor to it, plus the way on through the unseen. A squad finding its way makes far less ground a turn than one walking floor it knows, so a step of the way on counts as several steps over seen floor (preset knob `ahead`). A squad that respawns on ground joined over seen floor to where the last one got then walks the known way to the deepest frontier left, and one that knows a whole way to the exit walks it, rather than start anew beside the spawn (our human, 2026-12-12).

- Evidence: round `18543-02caaf`, turns 6–152: the squad made 251 cells toward the exit in 146 turns, 1.7 a turn against 5 over floor it knows, so about 3. `TestMazeRuns` (60 × 60 rooms, 6 mazes, 4 mice, 20% loops), `ahead` 1, 2, 3, 4: 63, 61, 64, 61 turns first in: no difference, and it has no respawn.
- Status: guess (2026-12-12). Preset `expand` sets `ahead` to 3; `frontier` leaves it at 1. Not yet tried on the server or in ModelZone's simulator.
- Served by: `frontierPath` in `bot/planner/frontier.go`.

**D31. A teleport that threw us is part of the way we know.** The floor a teleport has thrown a mouse of ours onto counts as joined to its entrance, at the price of 20 steps a throw. The leader chooses its frontier, or the exit, over seen floor and such throws together (D30), walks to the entrance its way takes and steps on it, armed or not, and waits on it for the throw; its mates follow it through (D25). So a later squad takes the teleport that got an earlier one further, in the same order, instead of looking for a way round (our human, 2026-12-12). A throw of a mouse waiting on an entrance is remembered too: the server reports no move for it.

- Evidence: round `18547-8cac0d`: the first squad crossed the inner ring only by the teleport on [421,186] (turns 322, 327, 332; 3 of its 5 throws landed on floor joined to the ring), and 2 mice left with 14 coins. The second squad walked the known floor to [415,142] in 60 turns, passed within 3 steps of that entrance on turns 836 and 876, never stepped on it, and ended the round outside the ring (`model/analysis/round-18547.md`). Replayed on that recording, the leader of the second squad heads for [421,186] from its first turn, 659. Of 18 throws by [427,403] in that round, 14 were of a waiting mouse and had no move reported.
- Status: guess (2026-12-12). Not yet played on the server.
- Served by: `frontierPath` and `jumpCost` in `bot/planner/frontier.go`, `gates` in `bot/planner/gate.go`.

**D32. Past the spawn band, strike first and together.** We walk as a squad, so we have the numbers where we meet an enemy: a fighter (D6) past the spawn band strikes any enemy without armour there from its side or back before it strikes us, and every mate that can reach the same enemy joins on the same turn from any side, since the hits of one turn land together. In the spawn band the squad walks on: fighting there keeps it at the spawn, and a mouse still immune from the spawn attacks only to kill, since an attack ends its immunity. Carriers walk on (D6). This widens D9, which let an enemy take the first hit outside the deep zone.

- Evidence: the team logs of rounds `18548-2b9508`, `18549-111de0` and `18550-af2473`: enemy mice dealt 4,520 damage in 115 hits and killed 38 of the 52 mice we lost; balls dealt 1,425 and hatches 1,350. 58 hits were in the back, 48 in the side, 9 in the front. In 86 of the 115 an enemy without immunity stood in line within 8 cells of a mouse of ours the turn before (walls and facing not checked), and 96 fell on a squad of three or more. Our mice landed 59 hits.
- Status: retired (our human, 2026-12-12): after rounds played with it, our human judged that striking first made them worse. No round or count is recorded as evidence.
- Served by: nothing. `pastSpawn` and the preset value `strike` were removed; `dash` again fights only to defend, for a free kill or to clear a blocker (D9).

**D33. Split the squad at a fork: 3 mice one way, 4 the other.** One way does not hold loot for seven mice, and a ball's lane, a dead end or a teleport then holds one team, not both (our human, 2026-12-12). The first 3 mice by ID are one team, the rest the other; each walks as a column behind its own leader (D17), and the second leader takes a frontier more than 30 cells from the one the first heads for, where there is one. Where there is none the teams share the way. When one team has no mouse left, the other walks on as one squad. D19, scouts one by one, was dropped; this keeps each mouse in a column. A team whose mice all tie for a cell is jammed apart from the other, and one of its mice then moves alone: in round `18556-b24bc5`, turns 343–378, the first team tied 36 turns running while the second walked on (`model/analysis/first-split-18556.md`). Each team takes its own waypoint order, and an order names the mice that obey it (our human, 2026-12-12): under any preset, named mice that are neither a team nor the whole squad become the second team and the others the first, and with no split set they are one squad again once no order parts them.

- Evidence: rounds `18552`–`18554`: no mouse evacuated; the best expedition carried 13 coins for 35 slots; the one column stood before a ball's lane for 38, 30 and 19 % of its turns; the squad saw and left 25 coins and 29 cheese in two rounds (`model/analysis/lanes-and-split-18555.md`). Against it: 9 of 13 hatch deaths in rounds `18553`–`18554` were the first column's leader, and two teams have two leaders. Offline, 12 mazes of 60 rooms, 7 mice: the first mouse is in after 69 turns against 81, the last after 175 against 87, with 2.7 times the steps onto cells no mouse had walked (11,744 against 4,309). The mazes have no loot, traps or enemies.
- Status: guess (our human, 2026-12-12). Not yet played on the server. No preset sets `split` now: our human removed the `split` preset on 2026-12-12.
- Served by: `split`, `form`, `heading` and `headed` in `bot/planner/split.go`; `ordered` and `give` in `bot/planner/waypoint.go`; `apart` in `frontierPath`; preset value `split`, the size of the first team, in the preset `split`.

**D34. Members walk only where a mouse has walked.** With `scout` set, each member of a column follows the mouse ahead of it over cells some mouse of ours has stood on or crossed, `gap` + 1 cells behind it, so only the leader meets a hatch that has not fired; cut off from the trail (at the spawn, after a teleport) it rejoins one untried cell a turn. The leader walks on at full speed: its members reach the cells it tried on the turn after.

- Evidence: our human's call by way of ModelZone (2026-12-12). First 250 turns of round `18557-a11840`, replayed: follow orders through a cell no mouse had walked fell from 230 to 24 (ModelZone). Members are a small part of the hits: in round `18559-03e935` 5 of 40 hatch hits fell on a mouse following, 18 on the leader, 9 on mice after loot. On the ground 7 recorded squads saw (`TestRecordedMaze`, no traps or loot) the squad took 1.0 to 1.5 times the turns to get as deep as without it; with the leader held to 4 untried steps a turn, as first proposed, 1.1 to 2.0 times.
- Status: guess; not yet played on the server. No preset sets it now: our human removed the `file` preset on 2026-12-12.
- Served by: `columnStep.follow` in `bot/planner/column.go`, `formation` and `inFile` in `Plan`; preset value `scout`.

**D35. Of two frontiers, the one with room behind it.** With `room` set, an unseen cell with fewer than 20 unseen cells joined to it within 4 steps counts as up to that many steps farther from the exit: a small unseen patch is more often a dead end.

- Evidence: our human's call by way of ModelZone (2026-12-12). On the same 7 recorded grounds, `room` 8 against none: sooner on 3 (58 turns to 38 at best), later on 3 (74 to 84 at worst), the same on 1; with `scout` one ground took 133 turns for 68.
- Status: guess; not yet played on the server. The `corridor` preset sets `room` 8 with `ahead` 3 (D30), to be played on the test server (our human, 2026-12-12). Offline it shows nothing either way: on 6 mazes of the server's size the mean first arrival was 187 turns for `frontier`, 189 for `expand`, 193 for `room` 8 and 194 for `corridor`, single mazes differing by 30 turns and more; the ground recorded in round `18564-53787c` stops every variant at radius 300, where the recorded squad crossed by a teleport.
- Served by: `roomPenalty` in `bot/planner/frontier.go`; preset value `room`.

### Squad cycle

**D15. Recall stragglers so the next squad comes.** A new squad (5 mice since the organisers cut it) appears only when none of ours is left on the map. A recall brings it sooner at a small penalty, and burns the coins the recalled mice carry. Our human makes that call from the viewer's recall button (2026-12-12): the bot recalls only on that press, and plays the last mice on otherwise.

- Evidence: `:113` recall, allowed with 2 or fewer mice left since the organisers' doc of 2026-12-11; `:119-120`, `:229` the next squad; `:236` the penalty.
- Status: guess.
- Served by: the `recall` control in `bot/stream.go` and `bot/loop.go`.
