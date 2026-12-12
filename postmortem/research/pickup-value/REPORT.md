# Pickup and teleport value by state

Question (our human, 2026-12-14): what is a coin, a piece of cheese, a bag or a teleport worth, depending on the mouse's HP, gear, inventory, position and the round's time? Analysis by a Fable agent with helpers over the 62 logged rounds. Grades: **A** within-trip or counterfactual, **B** pooled with controls, **C** guess or n < 15.

## Running it

The recordings come from the GitHub release, unpacked into `recordings/` at the repository root. Large intermediate files (the panel's `mt.tsv` and `events.tsv`, `cheese-gear/steps.tsv`, `cheese-gear/bags_seen.tsv`) were not copied; rebuild them:

```sh
cd panel && go run . ../../../../recordings ../out                 # mt.tsv, lives.tsv, deaths.tsv, events.tsv
cd ../cheese-gear/steps && go run . ../../../../../recordings ..    # steps.tsv
cd ../analyze && go run . ../../out ..                              # q1–q9 tables
cd ../../teleport/tpvalue && go run . ../../out/mt.tsv ../throwstate.tsv ..
cd ../../chain && awk -f tables.awk ... ; awk -f cross.awk ...      # see chain/NOTES.md for inputs
```

Details per part: [chain/NOTES.md](chain/NOTES.md) (value chain, coins), [cheese-gear/FINDINGS.md](cheese-gear/FINDINGS.md), [teleport/tpvalue.out](teleport/tpvalue.out).

## Value model

Points come from delivered coins: 88 coins, 1,320 of about 1,500 points, carried out by 14 evacuees in 62 rounds. A mouse's value is `V = P(evac | state) × 6.3 coins × 15`.

Life-weighted P(evac) at the first crossing of a band (`chain/cross_agg.tsv`):

| First crossing   | n   | P(evac) |
| ---------------- | --- | ------- |
| d ≤ 300          | 471 | 3.0%    |
| d ≤ 205 (ring 2) | 171 | 8.2%    |
| d ≤ 100          | 54  | 26%     |
| d ≤ 30           | 32  | 44%     |

At the ring-2 crossing:

- **HP:** 100 → 15.9% (88); below 100 → 0 of 83.
- **Cheese carried:** 0 / 1 / 2+ → 0.9% / 14.8% / 28%.
- **Squad of 1–2:** 0 of 26.
- **Turn:** before 300 → 14%; 300–599 → 6%; 600+ → 2%.

From ring 2 to the exit took a median of about 290 turns (91–601).

**Correction (lead session):** "HP below 100 at a crossing never evacuated" holds at d ≤ 300 (0 of 212) and at ring 2 (0 of 83). It does not hold at d ≤ 100, where 3 of 7 mice at HP ≤ 50 evacuated (`cross_agg.tsv`, `thr100 hp<=50`).

**Turn cost.** At fixed depth, P(evac) halves every 120–300 turns, so **λ ≈ 0.4% of current V per turn** (range 0.25–0.55; grade B). This is an upper bound, since slow squads are selected into later turns. On top of that comes a cliff: no mouse that crossed ring 2 after turn 628, and no trip that started after turn 450, evacuated.

The detour budget is ΔV / (λV). Detour cells also cost hatches: 0.98% per newly seen cell, 1.34% per unseen cell, 0 on walked cells and about 0.15% on a loot cell. Route detours over walked cells.

## Planner table

The table gives how many turns of detour over walked cells each item is worth.

| Item                                  | State                                          | ΔV                                                                                                                            | Budget                                                    | Grade |
| ------------------------------------- | ---------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------- | ----- |
| Coin                                  | Outside ring 2 (d > 205)                       | ≤ 0.1–0.7 pt. 70–90% get displaced later: 12 of 14 evacuees were full with spare coins nearby                                 | 0–8 on-path at d > 300; 0 there after turn 300 (0 of 104) | B/C   |
| Coin                                  | d ≤ 200, slots free, HP 100, turn < 600        | 15 × P(evac) = 3–7 pt                                                                                                         | **30–40**                                                 | B     |
| Coin                                  | Pocket full, or HP < 100 with no cheese        | 0                                                                                                                             | 0                                                         | B     |
| Cheese, 1st                           | HP ≤ 50                                        | Survival over 100 turns +15–31 pp; 0.86 deaths averted                                                                        | Anything in sight (≥ 40)                                  | A/B   |
| Cheese, 1st                           | HP 100, ring 1 or mid                          | Survival over 100 turns +10–12 pp; evac +2–5 pp                                                                               | 15–25                                                     | A     |
| Cheese, 1st                           | HP 100, inside ring 2                          | Survival over 100 turns +2 pp; evac +7 pp                                                                                     | 10–15                                                     | A/B   |
| Cheese, 2nd–4th (3rd–4th need a belt) | Outside ring 2, slots free                     | 85% of 2nd pieces eaten, about 0.58 deaths averted each (same as the 1st); 63% of 3rd–4th eaten. Supply there is below damage | Take every one in sight (≥ 30); revised, see below        | B     |
| Cap                                   | None worn                                      | 92% consumed, median after 16 turns; saves 50 HP (about 1 cheese); averts 0.085 deaths                                        | 15–20                                                     | B     |
| Belt                                  | None worn, turn < 450, trip likely to evacuate | +2 coins = +30 pt × P(evac). 10 of 12 belt evacuees delivered 7                                                               | 40–60                                                     | B     |
| Armor                                 | Any                                            | 10.5% ever consumed; about 4 HP expected                                                                                      | ≤ 2, on-path                                              | B     |
| Boots                                 | Any                                            | +0.65 of the +2 steps used; no depth gain; 2.2× hatch exposure                                                                | ≤ 2, on-path                                              | A     |
| Unknown bag                           | Inside ring 2, slots free, HP > 50 or cap      | 0.6–2.4 coins × 15 × P(evac), plus gear. A hatch sits under 14.4% of bags (−7 HP expected)                                    | about 10                                                  | B/C   |
| Unknown bag                           | HP ≤ 50, no cap                                | 14% death                                                                                                                     | Never                                                     | B     |
| Teleport                              | Stalled < 20 turns                             | +3 cells (no gain); death +0.05–0.11                                                                                          | Never detour                                              | B     |
| Teleport                              | Stalled 20+ turns, d 100–391                   | +10–13 cells, about 20–25 walking turns. P(reach ring 2) from 205–300 rises 0.36 → 0.54                                       | Detour ≤ 15                                               | B     |
| Teleport                              | d 30–100                                       | +12 cells; death +0.02                                                                                                        | Always                                                    | B     |
| Teleport                              | d ≤ 30                                         | Stand on it and re-throw (9 of 14 evacuations)                                                                                | Always                                                    | C     |
| Teleport                              | HP ≤ 50, stalled 60+                           | −3.5 cells; death +0.26                                                                                                       | Never                                                     | B     |

## Strategy conclusions

**Revised 2026-12-14 (our human, checked against this data): every cheese up to capacity is worth taking, outside ring 2 above all.** The agent first concluded that a second cheese is worth little. That rested on one confounded comparison (39 trips; 2+-cheese carriers cluster in rounds that did not evacuate). The rest of its own data points the other way:

- the 2nd cheese is eaten 85% of the time and averts about 0.58 deaths per pickup, as the 1st does (`cheese-gear/FINDINGS.md`);
- in the outer band mice find 0.47 cheese per 100 mouse-turns but take 0.64 hatches + 0.79 hits (`q8_extras.txt`); only inside ring 2 does supply exceed damage;
- at the ring-2 crossing, 2+ cheese → 28% evacuated (9 of 32), 1 → 15% (4 of 27); at d ≤ 100, 13 of 35 against 0 of 5; evacuees carried 2.3 per mouse;
- a 300–400-cell crossing at about 1.2% hatches per new cell costs a squad 4–5 hatches (50 HP each), and no mouse below full HP at ring 2 evacuated;
- cheese never respawns (ring 1 is empty by turn 30, the middle loses two thirds over the round), and enemies take what we leave.
- **Outer-ring cheese is the ticket to ring 2.** Inside ring 2, cheese is found faster than traps use it up, so the cheese carried from the outer ring and the middle is what pays for the crossing into the zone where resupply is easy. It is worth the most per piece, and it is gone by turn ~30 in ring 1.
- **Denial is accepted from the rules, not measured:** cheese never respawns and every team needs it to progress, so each piece we take is one a rival cannot use.

Cheese is the resource that limits progress: it is the only way to turn HP lost to traps back into depth. The planner should treat each free cheese slot as worth a large detour outside ring 2 and route belts to cheese carriers.

1. **Coins outside ring 2 are worth about 0.** Recycling 988 coins from ring-1 bags was wasted motion. Fill up inside radius 200 instead: coin density there is 2–5× higher, and every coin is delivered.
2. **The first cheese is the most valuable pickup for a cheese-less mouse at any HP.** Scarcity is what binds. Cheese-less hatch victims sat at HP ≤ 50 for a median of 20 turns, with cheese visible within 10 cells only 19–29% of the time. Take every cheese while slots are free (revised below).
3. **A bot gap, not item value: 15 deaths came with unused cheese.** 13 of them were balls hitting at HP 70 or 75; the eat threshold ignores the ball's 75 damage.
4. **Caps are cheap cheese.** Belts are the only gear worth a real detour, and only before turn ~450. Take armor and boots only when on-path: armor usually arrives after the hits (93% of hits land in ring 1 within the first 60 turns of a trip).
5. **Teleports:**
   - never while walking still makes progress;
   - take one after 20 stalled turns;
   - always take one inside radius 100;
   - never at HP ≤ 50 after a long stall.
6. **HP below 100 at the ring-2 crossing has never led to an evacuation.** Price 50 HP as one lost cheese when the mouse carries one, and as most of V when it doesn't. Deeper (d ≤ 100) this no longer holds; see the correction above.

## Evidence

### 1. Value chain

Tables: `chain/crossings.tsv`, `chain/cross_agg.tsv` (life-weighted), and `chain/band_*.tsv` and `iring_*.tsv` (mouse-turn weighted; the `lives` column is the effective n).

Decay at fixed band, for mouse-turns at HP 100 with at least one cheese:

| Band    | Turn < 150 | 150–299 | 300–449 | 450–599 | 600+ | Half-life |
| ------- | ---------- | ------- | ------- | ------- | ---- | --------- |
| 205–300 | .24        | .20     | .085    | .092    | .003 | ~120      |
| 100–205 | .285       | .29     | .195    | .11     |      | ~300      |
| 30–100  | .50        | .43     | .275    | .11     |      | ~200      |

Life-weighted P(evac) by the turn of the first ring-2 crossing:

| Turn    | n   | P(evac) |
| ------- | --- | ------- |
| 150–299 | 30  | 0.30    |
| 300–449 | 18  | 0.11    |
| 450–599 | 22  | 0.09    |
| 600+    | 38  | 0.026   |

State at the crossing:

- **At d ≤ 205 (n 171):**
  - gear 0 → 0 of 57; 1–2 items → 15.1%; 3+ → 7.3%;
  - coins 0 / 1–2 / 3–4 / 5+ → 4.1 / 8.8 / 6.7 / 14.3%.
- **At d ≤ 300 (n 471):**
  - HP 100 → 14 of 259; below 100 → 0 of 212;
  - cheese 0 → 4 of 380; 1 → 7 of 73; 2+ → 3 of 18.

### 2. Coins

- **Sources:** 727 coins picked up from the ground and 988 from bags. 910 coins were in pockets at death: 335 at d > 300, 348 at 205–300, 227 inside. 27 of the 88 delivered coins came from bags.
- **Where evacuees picked them up:** of 60 logged pickups, 17 at d > 300, 17 at 205–300, 16 at 100–205 and 9 at d < 100.
- **Full pockets near spare coins:**
  - Each of the 10 evacuees that filled up inside ring 2 spent 5–33 turns full with an unclaimed coin within 10 cells (18547 mouse 6646: 33 turns; 18559 mouse 5294: 31).
  - The two 4-coin evacuees of 18569 left at turns 280 and 319, after 6 and 20 turns with a coin within 10 cells.
  - Over all mouse-turns inside ring 2 with a full pocket, 1,423 of 11,928 had a coin within 10 cells.
- **P(evac) after a coin pickup** (`chain/coin_pickups.tsv`):

  | Where and when             | Evacuated |
  | -------------------------- | --------- |
  | d 300–391, before turn 150 | 14 of 183 |
  | d 205–300, before turn 150 | 9 of 67   |
  | d 100–205, turns 150–449   | 16 of 52  |
  | Outside ring 2, turn ≥ 450 | 0 of 104  |

- **Coin budget:** `(1 − displaced) / (λ × 6.3)`, about 40 × (1 − displaced) turns, independent of P(evac).
- **The trip-end penalty** `ceil(S × 0.005 × L)` makes later losses cost about 1 point per mouse once S ≈ 100. That is minor.

### 3. Cheese, gear and bags

Source: `cheese-gear/FINDINGS.md`.

- **Counterfactual** (`q1a_counterfactual.tsv`). One cheese eaten in time would have survived the killing blow in:
  - 370 of 370 hatch deaths without cheese;
  - 152 of 242 ball deaths (the other 90 were at HP ≤ 25 and die anyway);
  - 379 of 379 enemy-hit deaths (63 of them were 2-frame bursts).

  15 deaths happened with unused cheese that would have saved the mouse. Examples: 18524-5ae1a4 turn 142, a ball at HP 75; 18523-410818 turn 766, a hatch at HP 50 while carrying 3 cheese.

- **Matched comparison** within the same squad and turn, same HP and band (`q1b_surv_matched.tsv`):
  - the first cheese adds +8.2 pp survival over 100 turns overall (1,624 squad-turns, 115 trips);
  - +15 pp at HP ≤ 50 (52 squad-turns);
  - +10–12 pp at HP 100 in ring 1 and mid, +2 pp inside;
  - evac +4.0 pp overall, +6.7 pp inside;
  - the second cheese: −0.3 pp survival, −10 pp evac (39 trips; grade C).
- **Cheese lifecycle** (`q1c_*`, `q9_eat_value.txt`):
  - 1,713 pieces picked up; 85% eaten, after a median of 21 turns;
  - P(eaten) by slot: 93 / 82 / 69 / 59%;
  - an eat averted the next death 68% of the time, so about 0.58 deaths averted per cheese picked up, 0.86 at HP ≤ 50;
  - 13 of 14 evacuees carried cheese (mean 1.93); inside ring 2, cheese is picked up faster than traps use it up.
- **Cap** (`q2_cap.txt`): 294 acquisitions, 92% consumed after a median of 16 turns. 25 of 270 saves prevented an immediate death; 229 of 270 were at HP 100, where the cap preserves 50 HP. 12.6% of cap encounters were wasted because the slot was full.
- **Armor** (`q3_armor.txt`): 296 acquisitions, 10.5% consumed. 93% of the 856 attacks come in ring 1, and 72% within 60 turns of the trip's start, when only 1–3% of mice wear armor. 50% of armor encounters were wasted because the slot was full.
- **Boots** (`q4_*`). In a matched comparison within the same squad and turn, mice with boots used 5.31 steps per turn against 4.66, for +0.05 distance per 10 turns, which is nil (1,949 squad-turns; grade A). They had 2.2× the hatch events and 2.7× the ball events in the next 10 turns, likely because looters wear boots. Hypothesis (C): with the redesigned pathfinder wasting fewer steps on walls, boots could deliver more of their +2.
- **Belt** (`q5_belt.txt`): of 290 lives with a belt, 117 ever held 6 or more coins; 10 of those evacuated and 107 lost them. 10 of 12 belt evacuees delivered 7 coins, 20 extra coins or 300 points. 51% of belt encounters were wasted because the slot was full.
- **Bags** (`q6_*`):

  |              | Our own drops (451)                      | Bags our mice stood on (625) |
  | ------------ | ---------------------------------------- | ---------------------------- |
  | Mean coins   | 2.44                                     | 0.64                         |
  | P(coins > 0) | 0.79                                     | 0.19                         |
  | Gear         | armor .37, boots .45, belt .43, cap .009 | 0.93 items                   |

  An unknown bag therefore holds 0.6–2.4 coins. Its contents are invisible from any distance (0 of 10,003 distant frames). A hatch sits under 14.4% of bags.

- **Observed detour cost** (`q7_detour.tsv`): approaching cheese or gear cost at most 1 turn of progress against squadmates; bags about 1 turn (grade B−).

### 4. Teleports

Source: `teleport/tpvalue.out`. 2,283 throws, matched against walkers by band × 150-turn bucket × HP × stall length; ranges come from resampling rounds.

- **The throw itself** is depth-neutral: +0.4 cells.
- **Gain over walkers:** +3.1 cells after 30 turns, +7.2 after 60, +15.3 after 100.

  | Stall before the throw | Gain after 60 turns         |
  | ---------------------- | --------------------------- |
  | 0–9 turns              | +2.3 (no gain)              |
  | 10–39                  | +10.0                       |
  | 40–99                  | +13.0 (+30 after 100 turns) |
  | 100+                   | +6.1                        |

  | Band    | Gain after 60 turns |
  | ------- | ------------------- |
  | > 300   | +6.3                |
  | 205–300 | +7.1                |
  | 100–205 | +7.3 (wide)         |
  | 30–100  | +11.5               |
  | ≤ 30    | about 0             |

- **Risk:** death within 60 turns rises by 0.06 overall (0.29 against 0.23), by 0.10 at d > 300 and by 0.14 at HP ≤ 50 (0.61 against 0.47). After landing, mice lose 0.33 more HP per turn (unseen floor). Throws landed in a walled-off pocket 12% of the time, against walkers stalling 24% of the time.
- **Reaching ring 2:** from 205–300, a throw raises P(reach ring 2) from 0.36 to 0.54 (+0.19, range 0.09–0.26); from > 300 it gives nothing. P(evac) rises 0.05 overall and 0.18–0.28 inside 205 (grade C).
- **Repeated throws:**
  - P(≥ 5 new cells within 30 turns) is 0.60 for the 1st throw (n 1,728), 0.46 for the 2nd (220), 0.43 for the 3rd and 0.39 for the 6th or later.
  - Of the stalls of 40+ turns that mice tried to break with throws, 182 broke and 114 never did. 70 broke after one throw, after a median of 11 turns; 84% broke within 5 throws.
  - Examples: 18542 mouse b885b277 at turn 794 had stalled 312 turns, gained 115 cells and evacuated at turn 869. In 18547, turns 321–331, three mice at r 225 gained 49–72 cells, and two evacuated.
- **Decision table:**

  | Band         | Stall | Decision                  |
  | ------------ | ----- | ------------------------- |
  | > 300        | < 20  | Never (death +0.11)       |
  | > 300        | 20–59 | Take                      |
  | > 300        | 60+   | HP 100 only (death +0.23) |
  | 205–300      | < 20  | Only if on the path       |
  | 205–300      | 20+   | Take (+7–10 cells)        |
  | 100–205      | 20+   | Take                      |
  | 30–100       | Any   | Always                    |
  | ≤ 30         | Any   | Stand on it and re-throw  |
  | Any, HP ≤ 50 | 60+   | Never                     |

### 5. Confounding and robustness

All tables are observational. The bot chose the routes, the eats and the throws, and cheese, HP and gear at a crossing correlate with trip quality.

- The A-grade numbers (cheese survival, boots, counterfactual deaths) use pairs from the same squad on the same turn, or the recorded killing blow itself.
- λ mixes the round's deadline with slow squads being selected into later turns, so it is an upper bound.
- Every point figure rests on 14 evacuations in 7 rounds; the depth and survival figures rest on hundreds of lives.
- The teleport effects are matched associations, not experiments.
- The share of coins displaced (70–90%) is inferred from the behaviour of 14 evacuees (grade C).

## Hurt mice that died walking to cheese

Source: [cheese-deaths/](cheese-deaths/) (`cd/main.go`, `go run . <recordings> <out>`; `agg/attempts.awk`). An Opus agent ran it on 2026-12-14 for test idea 6.

**Definitions.**

- A hurt mouse carries no cheese at HP ≤ 50; HP ≤ 75 is also reported, since a ball does 75.
- "Walking to cheese" means either the planner's debug note targeted cheese on the frame before death, or the mouse's BFS distance over known floor to a remembered cheese within 20 cells fell over its last 2 moves.

63 deaths fit, 60 of them at HP ≤ 50, out of 951 deaths in all. Each one, with round, turn and mouse, is in `out/walkdeaths.tsv`.

| Cause | Deaths | Killing cell                                                                                                  | Walked route to the cheese existed          | Full-HP mate within 10 cells |
| ----- | ------ | ------------------------------------------------------------------------------------------------------------- | ------------------------------------------- | ---------------------------- |
| Hatch | 27     | 22 seen but never walked (median 3 turns after first seen), 3 never seen, 1 walked, 1 where a hatch had fired | 1                                           | 10                           |
| Ball  | 17     | 8 walked, 7 seen, 1 never seen                                                                                | 5, but 4 of those mice died on walked cells | 4                            |
| Enemy | 19     | No movement; 18 in ring 1 at turns 10–52                                                                      | 1                                           | 13                           |

Median cells left to the cheese: 4 for hatch deaths, 7 for ball deaths.

**All hurt mice, HP ≤ 50** (`out/attempts.txt`). There were 1,559 spells: unbroken runs of turns at HP ≤ 50 with no cheese.

- 391 reached cheese and survived.
- 864 died:
  - 60 on the way to cheese;
  - 74 after giving up an attempt;
  - **730 without ever trying.** Mostly no cheese was in reach.

Death rate per attempt, by route:

| Route        | Attempts | Reached cheese | Death rate | Hatch death rate |
| ------------ | -------- | -------------- | ---------- | ---------------- |
| New floor    | 604      | 58%            | 7.8%       | 4.3%             |
| Walked cells | 330      | 9%             | 2.7%       | 0.3%             |

**What it means for idea 6:**

1. **Preferring existing walked routes saves about 0.** Walked routes are safe from hatches, but they almost never end at cheese. A walked route existed in only 1 of the 27 hatch deaths.
2. **The lever is paving, and any healthy mate can pave.** In 10 of the 27 hatch deaths, a full-HP mate was within 10 cells, a median of 4 cells from the cheese. Not one of those mates had a full cheese pocket, so the rule must not wait for a full-pocket mouse.
3. **Balls need the ball schedule, not walked cells.** Ball deaths happened on walked cells too.
4. **The bigger loss is not having cheese in reach.** 730 hurt mice died without any cheese to try for, against 60 on the way to one. This backs taking every cheese up to capacity (revised conclusions above).
5. **Hatches under cheese are rare, not impossible.** Two mice (18560-230905 turn 469, 18546-b6c7c6 turn 793) picked up the cheese and fell into a hatch on the same step. This matches the earlier rate of 4 in 1,778 cheese cells.

**Caveats:**

- The sample is small: 27 hatch and 17 ball deaths.
- "Heading to cheese" rests mostly on the planner note, which targeted 15 pieces more than 20 cells away and 10 unreachable over known floor.
- One walked cell still held a hatch: 18557 turn 20, walked earlier by a mouse with spawn immunity. A walked cell is not proof of safety.
