# Decisions after the top-6 comparison

Decided by our human on 2026-12-14, after comparing the final bot of a top-6 team (Polymath, by "Shrimp Storm"; its source is not kept in this repository) against the plan in [README.md](README.md) (section 6) and [docs/TEST-IDEAS.md](../docs/TEST-IDEAS.md). These are decisions on what to build; none is built yet, and none is in [docs/DOCTRINE.md](../docs/DOCTRINE.md) yet. "Polymath" is the competitor's bot.

Where a decision changes the plan or a doctrine entry, the entry is named.

## Squad shape

- **The column stays** (D17). The planner redesign may change how members follow (trail slots over walked floor), but not that they follow. This replaces "delete `column.go` and the member block" in README section 4. A bench comparison of the column, trail slots and two groups is a confirmation, not a gate.
  - Why: unwalked floor holds a hatch on about 1.5% of cells and foot paths to the inner ring are 284–416 cells, so a mouse walking alone meets 4–6 hatches. In a column only the leader pays. Polymath's independent mice delivered no coins in the finals.
- **The leader does not wait for mates behind it.** They follow the walked trail. Regroup waits cost 9.9% of leader turns. The one exception is a teleport, where mates queue one per throw.
- **Mice waiting at a teleport are not idle.** They react to enemies under the fight rules below and keep looking around.
- **A mate's cells of the same turn count as walked** when the mate reaches them at an earlier step: a hatch there has fired under the mate and is off for 5 turns. To check first: that our member pricing does not charge these cells as unwalked.

## Spawn and the rim

- **An immune mouse never dashes.** The 8 turns of spawn immunity are for getting into the maze; a dash ends immunity even on a miss. No exception for a kill. Today nothing checks our own immunity (`bot/planner/fight.go:125` checks only the enemy's).
- **While immune, a mouse takes loot only if it can still get past the outer ring corridor before immunity ends:** detour plus the remaining way in is at most the steps left (8 turns × 8 cells).
- **Rim tax.** After immunity, each cell in the outer 60 cells costs extra steps (Polymath: +3), cheese trips included, so routes leave the rim. Our human saw a lot of lingering on the outer ring; enemy hits are about 4 times as frequent there.

## Healing

- **Eat at ≤ 75 HP before stepping onto unproven ground or before crossing a ball line, or at ≤ 50 HP.** Replaces D16 (heal to full). A ball does 75 and a hatch 50; nothing from one trap does more.
- **Never eat on a ball's line.**
- **Cross at most one unseen ball line per turn.** Two lanes in one move are 150.
- To check: that eating takes the mouse's turn.

## Balls

- **Keep a seen ball's line for the whole round** as a schedule or a price, never as a ban. We drop a ball after 6 turns today (D14); D14's lesson stands (stale danger zones froze a leader in 18516).
- **One mouse crosses a line per turn while the ball's schedule is uncertain.** With a certain schedule the whole column crosses.
- **Cells a ball rolled over are proven floor.**
- **After a hit by an unseen ball, the next mouse stops beside the line and watches** until the schedule is known. This is the planned stop-and-look rule, triggered by a hit. Stop-and-look costs turns and saves lives; the bench counts the turns.
- Not taken as separate rules: closing a hit line for 3 turns, and end cells near a visible ball. D14 and D22 already cover them.

## Hatches and safe cells

From [research/trap-spacing/REPORT.md](research/trap-spacing/REPORT.md): every known trap has a trap-free 5×5 square around it.

- **Mark as safe from hatches:**
  - cells within 2 (Chebyshev) of a fired hatch or teleport: 0 of 11,092;
  - cells on or within 2 of a ball lane with an observed end: 0 of 21,039.
- **Price hatch risk by zone:** 0 in the safe zones, 0.2% under a coin or cheese, 2.0% at exactly 3 cells from a known trap, 1.5% on other unwalked floor.
- **No preference for ball-lane corridors.** They are short (median 13 cells) and do not point at the exit. Correct prices are enough; the cell beside a ball's line is hatch-free and off the ball's path.
- **A bag is a suspected hatch unless its source says otherwise:** it appeared where one of our mice died of something else, it lies on a known ball line, it lies on a walked cell, or we saw the owner die to a dash. Only a mouse that survives a hatch (above 50 HP, or wearing a cap) steps on a suspect bag. This limits D21 and D24. Contents cannot be known from afar.

## Navigation

- **Commit margin:** a mouse keeps its frontier unless a new one is at least about 8 cells better. When vision reveals the target cell before arrival, the commitment passes to the best frontier near it.
- **Loop detector:** cells of a back-and-forth loop are banned for a while.
- **Outward loot:** a carrier takes no coins that lead it away from the exit. Cheese is exempt unless the homebound clock says there is no time.
- **Homebound clock:** when a mouse's pockets are full, or the turns left fall below its trip time plus a margin, it takes no more loot or side frontiers.
- **Looking around:** a standing mouse alternates its facing. Several standing mice take different facings so that all four directions are covered, including behind.
- Held for the bench: the stall tax (it overlaps D27, and Polymath's notes show it sending carriers back out).
- Not taken: the 20-turn target ban (the reservation table removes its cause); "inner ring hold" (our planner seems to do it already; confirm by counting mice that walk back out).
- Low priority: find the exit door cells on our recordings. Polymath saw doors only in the middle of each side of the 5×5 exit.

## Recall

- **Recalling a remnant of 1–2 mice needs more than the count.** Recall only when all hold: it is before about turn 450; no mouse is inside ring 2; no mouse has HP plus 50 per cheese of at least 100; no mouse carries coins and is on schedule for its age.
- **Score term:** recall is free at score 0; otherwise compare the trip penalty.
- **The thresholds live in the preset,** switchable from the viewer, with an on/off switch. The manual button stays.
- **The score comes from the team log:** lines end with "(total N)". The bot already fetches `/api/logs` every 10 turns. No leaderboard parsing. To confirm when building: that penalty and evacuation lines carry the total too.
- Open: numbers for the criteria, from a count of evacuations by remnants of 1–2 on our recordings.
- Open: the depth-for-age abandon table (README section 3) cannot be executed by recall while 3 or more mice are alive; the server allows recall only with at most two on the map.

## Fighting

- **Hit back only as a guaranteed joint kill** (TEST-IDEAS idea 2): add up the hits of every mouse that can reach the attacker this turn, and strike only when the sum kills. The target can turn or eat before dashes land, so the sum must kill at its best facing, and at its current facing plus 50 HP if it may hold cheese.
- **Limits:** not in the spawn band, not while immune.
- **Face the attacker** only as part of hitting back: it costs a turn, and pays when the mouse can then strike.
- **A lone hurt mouse ends its move outside every visible ready enemy's dash line.** This depends on looking around.
- **No dash along a line another mouse stands on:** the server cuts the dash there and the dash is spent. To check: whether `bot/planner/fight.go` tests the line.
- **An enemy's dash reach counts as 14** (with cheese) for the distance D9 keeps. We do not spend cheese on dashes ourselves.
- **The team log is a combat input:** the side we were hit from and the attacker's cell. It is not a planner input; `trapEvents` in the state already gives ball and hatch events.
- Held for the fighting study: Polymath's offensive rules (kill when outnumbering, set-up moves, grabbing drops).

## Not adopted from Polymath

- Teleports priced out: their model of fixed exits is wrong on our 2,298 throws.
- Independent mice without a column.
- No loot at all near the rim: we keep taking cheese in the middle zone.
- Refusing cells that step off a ball's path: we measured 0 hits in 839.
- Hatch avoidance and "stronger mate goes first": D13, D22 and D17 already do these.

## Other gaps found

- **Nothing improves our beliefs about map generation between rounds.** The predicted map's tables are trained offline. Proposed, not yet decided: a retrain command over the recordings after each round, and a per-round calibration number on the scoreboard.
