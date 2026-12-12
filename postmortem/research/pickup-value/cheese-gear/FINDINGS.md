# Marginal value of cheese, gear and bags (62 logged rounds, 1,438 mouse-lives, 189,925 mouse-turns)

Directory: `postmortem/research/pickup-value/cheese-gear/`.
Code: `analyze/main.go` (reads the panel `../out/mt.tsv`, `../out/events.tsv`; writes `q*.tsv|txt` here) and
`steps/main.go` (reads recordings via `rec`; writes `steps.tsv`, `bags_seen.tsv`). Shell one-liners are quoted inline.
Bands: per round, O/M/I = outer/middle/inner third of the ring between outer-ring radius and inner-ring radius
(from the panel's zone labels), C = inside the inner ring. Robustness grades: A = within-trip (same squad, same turn),
B = pooled with controls, C = guess/heavily confounded.

Score reminder (docs/RULES.md l.39): evacuation = 1 point per mouse + 15 per delivered coin; death penalty =
ceil(S x 0.5% x L), negligible. All 62 rounds delivered 88 coins by 14 evacuees = 1,334 points
(`awk` on lives.tsv). So "deaths prevented" buys points only through the depth -> evacuation chain
(other agent's part); here I report deaths prevented, HP restored and P(evac) differences.

## 1. Cheese

### 1a. Counterfactual deaths (q1a_counterfactual.tsv, q1a_deaths_detail.tsv; lives-based death counts 372 hatch / 273 ball / 379 hit; deaths.tsv has 340/225/368 because it needs a previous frame)

| cause | deaths | cheese=0 | cheese=0 and one cheese eaten in time would survive the killing blow      | ..of which "burst" (>=50 HP lost in the 2 frames before: little time to eat) | died WITH cheese | ..would have survived if eaten (bot gap)               | ..cheese could not help |
| ----- | ------ | -------- | ------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ---------------- | ------------------------------------------------------ | ----------------------- |
| hatch | 372    | 370      | 370 (100%)                                                                | 31                                                                           | 2                | 2                                                      | 0                       |
| ball  | 273    | 242      | 152 (63%; the 90 others were at HP<=25: 25+50=75 still dies to a 75 ball) | 10                                                                           | 31               | 13 (HP 70/75 with cheese; bot's eat threshold is <=50) | 18 (HP 25 or 5)         |
| hit   | 379    | 379      | 379 vs the single killing hit (any hit <=50)                              | 63                                                                           | 0                | 0                                                      | 0                       |

- Implementation gap, separate from item value: 15 deaths with cheese in pocket that eating would have prevented
  (13 ball at HP 70-75 e.g. 18524-5ae1a4 t142 two mice with 2 and 4 cheese; 1 hatch at HP 50 with 3 cheese,
  18523-410818 t766; 1 hatch at HP 100 double-damage same turn, 18561-68a7eb t14). Lives that died with cheese: 36 (62 units).
  Own-drop logs show 0.10 cheese per bag (q6_bag_drops_summary.txt).
- How long were cheese-less victims at low HP? (q8_extras.txt, "LOW-HP WINDOW"): hatch deaths median 20 turns at HP<=50
  before dying (275/370 >= 5 turns, 187/370 >= 20 turns); ball 14 turns (171/242 >= 5); hit 6 turns (219/379 >= 5).
  During that window a cheese was visible within 10 cells in only 72/370 hatch, 69/242 ball, 38/379 hit cases (19-29%).
  The binding constraint is cheese scarcity where the squad is, not eating logic. A cheese handed to a mouse at HP<=50 is
  worth close to one averted death (it is eaten within 1 turn 97% of the time, see 1c).
- Hit deaths are a spawn-area phenomenon: 337/379 in band O, 223/379 at trip age <= 60 (q3_armor.txt).

### 1b. Survival by HP x cheese (rows sampled every 10 turns; q1b_surv_pooled_hp_cheese.tsv, pooled, grade B-; by band x turn in q1b_surv_pooled.tsv)

| HP    | cheese | rows | lives | P(surv100) | P(surv200) | P(reach ring 2) | P(evac) |
| ----- | ------ | ---- | ----- | ---------- | ---------- | --------------- | ------- |
| <=50  | 0      | 4344 | 938   | .398       | .311       | .112            | .002    |
| <=50  | 1      | 75   | 66    | .613       | .533       | .253            | .013    |
| 51-75 | 0      | 810  | 229   | .485       | .406       | .211            | .004    |
| 51-75 | 1      | 194  | 30    | .722       | .526       | .041            | .000    |
| 100   | 0      | 7591 | 1374  | .613       | .461       | .140            | .011    |
| 100   | 1      | 2215 | 283   | .851       | .672       | .344            | .076    |
| 100   | 2+     | 1376 | 113   | .894       | .767       | .384            | .120    |

Within-squad matched (same round/trip/turn, same HP bucket, same band; q1b_surv_matched.tsv; grade A for direction; sizes are squad-turns and distinct trips):

| comparison     | stratum           | squad-turns | trips | surv100 lo -> hi | diff surv100 | diff reachIring | diff surv200 | diff evac |
| -------------- | ----------------- | ----------- | ----- | ---------------- | ------------ | --------------- | ------------ | --------- |
| cheese 0 vs 1+ | ALL               | 1624        | 115   | .723 -> .806     | +.082        | +.030           | +.067        | +.040     |
| cheese 0 vs 1+ | HP<=50, all bands | 52          | 40    | .482 -> .635     | +.152        | +.106           | +.178        | +.019     |
| cheese 0 vs 1+ | HP<=50, band O    | 22          | 19    | .447 -> .455     | +.008        | +.030           | +.038        | 0         |
| cheese 0 vs 1+ | HP<=50, band M    | 17          | 15    | .456 -> .765     | +.309        | +.137           | +.289        | 0         |
| cheese 0 vs 1+ | HP 100, band O    | 680         | 83    | .651 -> .752     | +.101        | +.012           | +.059        | +.017     |
| cheese 0 vs 1+ | HP 100, band M    | 411         | 60    | .721 -> .838     | +.117        | +.094           | +.114        | +.051     |
| cheese 0 vs 1+ | HP 100, band I    | 457         | 35    | .875 -> .895     | +.020        | -.011           | +.016        | +.068     |
| cheese 1 vs 2+ | ALL               | 703         | 39    | .890 -> .887     | -.003        | -.047           | -.074        | -.104     |
| cheese 1 vs 2+ | HP 100, band I    | 371         | 25    | .939 -> .917     | -.022        | -.006           | -.112        | -.110     |

Reading: a first cheese adds ~+8 pp survival over 100 turns overall, +15 pp when the carrier is at HP<=50 (small n), ~+10-12 pp
for full-HP mice in bands O/M and ~+2 pp in band I. A second cheese shows no survival gain and a negative evac association
(grade C: 39 trips, and 2+-cheese carriers cluster in rounds that did not evacuate). Mechanism: inside the ring cheese is
re-collected faster than hatches consume it (hazard table in q8_extras.txt: band C picks 1.96 cheese and takes 1.71+0.49 trap hits
per 100 mouse-turns; band O picks 0.47 vs 0.64 hatch + 0.79 hits), so a spare slot rarely matters there.

### 1c. Eating behaviour (q1c_cheese_lifecycle.txt, q9_eat_value.txt, q1c_ate_hp_cheese.tsv)

- 1,713 cheese units picked, 1,452 eaten (84.8%). Delay pickup -> eat: median 21 turns, q25 = 1, q75 = 76; 558 (38%) eaten within 5 turns.
- Unused: 62 died in pocket, 41 carried out at evacuation, 32 recall, 126 round end.
- P(eaten) by slot (number held after pickup, FIFO): slot1 993/1071 = 93%, slot2 229/278 = 82%, slot3 104/150 = 69%, slot4 125/212 = 59%.
  Belt slots 3-4 were consumed 229 times (287 eats happened while holding >=3), mostly by long-lived inner mice (101 lives ate 5-24 cheese).
- HP before eating: 50 -> 898 eats, 25 -> 286, 75 -> 144, 70 -> 41, 20 -> 31, 80/90 -> 28. 215 eats (15%) overheal (HP>50 before).
- Pickup by state (q9, "CHEESE PICKUP"): HP<=50 holding 0: 391 picks, 97% eaten, median delay 1 turn. HP 100 holding 0: 543, 89%, median 33.
  HP 100 holding 1: 263, 85%, median 57. HP 100 holding 2+: 349, 63%, median 93.
- Did the eat avert a death? For each eat, take the next damage event before the next eat; if HP-before-eat <= that damage the mouse would
  have died on the same path (grade B, assumes same path): 991/1452 = 68% overall; 89% of eats at HP 50, 42% at HP 25, 25% at HP 75,
  12% at HP 70, 0% at 80/90. Same 68% whether it was the only cheese held (647/950) or not (344/502).
  => deaths averted per cheese PICKED ~= 0.85 x 0.68 ~= 0.58 (B); for a pickup at HP<=50 ~= 0.97 x 0.89 ~= 0.86 (B); at HP 100 holding 2+ ~= 0.63 x 0.68 ~= 0.43 (C).
- Reaching ring 2 with cheese in pocket: 46/109 lives (42%) had >=1 (22 one, 13 two, 4 three, 7 four). 13 of the 14 evacuees had >=1 at
  first ring-2 frame (mean 1.93): [2 2 2 1 2 1 3 4 1 1 0 4 2 2].

## 2. Cap (q2_cap.txt, q8_extras.txt "CAP SAVES", q2_cap_units.tsv)

- 294 acquisitions (284 ground + bag), 270 consumed = P(consumed) 0.92; delay acquisition -> consumed median 16 turns (q25 6, q75 36, mean 27).
  Unconsumed: 10 round end, 8 recall, 3 evac, 3 killed by hits. By acquisition band P(consumed): O 79/88, M 59/65, I 65/69, C 67/72.
- Saves: 210 hatch + 60 ball. Immediate death prevented (HP before <= damage): hatch 15/210, ball 10/60 = 25/270 (9.3%) => 0.085 deaths per acquisition.
  By band: O 10/57, M 10/67, I 4/72, C 1/74 (deep mice are at full HP when a trap fires: 229/270 saves were at HP 100).
  Mean HP preserved per save 54.5 (hatch 49, ball 73) => ~50 HP per acquisition = one cheese not eaten; unlike cheese it also works at 100 HP against burst.
- Acquisition -> consumed median 16 turns means a trap every ~27 mouse-turns for a moving mouse (hazard table: 0.90 hatch + 0.26 ball per 100 mouse-turns overall; 2.2 per 100 in band C).
- Waste: 41 caps left on the ground with head slot taken vs 284 picked (12.6%, q6_left_vs_picked.txt).

## 3. Armor (q3_armor.txt)

- 296 acquisitions, 31 consumed = P(consumed) 0.105; delay median 82 turns. 166 died with armor unused (90 hatch, 76 ball), 48 round end, 37 recall, 12 evac.
- Why so few saves: attacks (825 hits on unarmored + 31 saves = 856) are 93% in band O (793) and 72% in the first 60 turns of a trip (397 at age<=20, 222 at 21-60),
  where armor share is 1.1% / 3.3% of mouse-turns. Where armor is common (band I: 45% share, band C: 83%) there were 31 and 2 attacks in total.
  In band I armored mice did absorb 7 of 26 attacks (save share .27 vs .025 in O).
- All 379 hit deaths were unarmored. 50% of armor encounters are wasted (165 left vs 164 picked).
- Value ~ 0.105 x ~35 HP ~= 4 HP expected per pickup, ~0 deaths; only worth a step if the squad will cross the spawn ring again. Grade B.

## 4. Boots (q4_boots.tsv, q4_steps_by_speed.txt, q8_extras.txt "HATCH+BALL")

- Steps actually used (steps.tsv from recordings, 152,581 mouse-turns): speed 5 mean 4.07 steps (76% of turns request full speed), speed 8 5.84 (61%), speed 7 5.09, speed 10 6.79 (62%).
  Matched same squad-turn, 12,178 squad-turns / 118 trips: boots 5.31 steps vs 4.66 (+0.65 of a +2 speed bonus); requested 6.02 vs 4.97. The planner leaves ~1.3 of the 2 extra steps unused (9,590 collision and 8,686 wall truncations overall).
- Depth gained (dist decrease over next 10 turns, teleport windows excluded), matched squad-turn & band, 1,949 squad-turns / 94 trips: boots 3.17 vs 3.12 (+0.05); band M +0.70, O +0.14, I -0.51. No measurable depth gain. Grade A.
- Outcomes matched (2,470 squad-turns, 107 trips): surv100 .646 boots vs .744 none; reachIring .333 vs .299; evac .050 vs .036.
  Trap exposure matched: hatches in next 10 turns .141 vs .064 (2.2x), balls .040 vs .015 (2.7x), in every band. Confounded by role (the mouse that goes to bags/loot gets boots and walks off the safe track), but the sign is bad.
- Life-level P(evac) 4-6% for boots lives vs 0.1% never-boots is survivor confounding (grade C), not boots value.

## 5. Belt (q5_belt.txt, q5_belt_fate.tsv)

- 290 belt lives; 117 (40%) ever held >=6 coins, 80 (28%) ever held >=3 cheese; 41% of belt mouse-turns at coins>=6.
- Fate of belt lives that filled slots 6-7: 10 evac, 65 died (33 ball, 29 hatch, 3 hit), 32 round end, 10 recall. 54 own bags dropped with 7 coins, 11 with 6.
- Evacuees: 10 of 12 belt evacuees delivered 7 coins (two delivered 5), the 2 belt-less delivered 4: belt slots = 20 coins = 300 of 1,334 points (22%).
- Without belt the 5-coin cap binds rarely: 36 lives, 2.8% of no-belt mouse-turns at coins=5; 9 coin pickups declined for full pocket (vs 37 declined with a belt: looters fill 7 too).
- Value = 30 points x P(evac | state) (grade B); ~0 outside the evacuation chain. 51% of belt encounters wasted (152 left vs 145 picked).

## 6. Unknown bag (q6_bag_drops_summary.txt, q6_bags_visibility.txt, q6_left_vs_picked.txt)

- Contents at drop (own 451 bags from "dropped a bag" lines; 616 other own deaths dropped nothing = 42% of deaths leave a bag):
  mean 2.44 coins (P>0 .79; 7 coins 12%, 0 coins 21%), 0.10 cheese, armor .37, boots .45, belt .43, cap .009.
- What our mice took from 605 bag pickups: mean 1.63 coins, 0.72 gear items, P(any gear) .56; 80 "left in the bag" events (slot full).
- Contents are not visible from afar (0 of 10,003 bag frames at Chebyshev >=1 had any non-zero field; 894/894 at distance 0 did; bags_seen.tsv). Standing-on contents are leftovers (mean 0.64 coins, 92% gear).
- Expected value of stepping on an unknown bag: ~2.4 coins (36 points x P(evac|state); ~0 otherwise) + ~0.4 chance of a gear item worth 0-4 HP (armor) or a belt (only via evacuation) + 1% cap.
  Cost: hatch under bag 14.4% (given) x 50 HP = 7.2 HP expected, and a 14.4% death if HP<=50 without cap; plus detour (section 7).
  Verdict: at HP<=50 and no cap, never; at HP 100 only if coins can still be delivered. Grade B for contents, C for the risk weighting.

## 7. Detour cost (q7_detour.tsv; progress = dist decrease over 10 turns; controls = squadmates without pickups in [t-10,t+10])

| pickup | events with control | self before/after | control before/after | diff before | diff after |
| ------ | ------------------- | ----------------- | -------------------- | ----------- | ---------- |
| cheese | 655                 | 6.46 / 6.86       | 6.89 / 5.75          | -0.43       | +1.12      |
| gear   | 310                 | 6.86 / 8.64       | 7.39 / 7.04          | -0.53       | +1.60      |
| coin   | 297                 | 7.60 / 7.28       | 6.93 / 7.15          | +0.67       | +0.13      |
| bag    | 270                 | 7.95 / 5.38       | 7.05 / 6.31          | +0.90       | -0.93      |

Typical progress is 5-7 dist units per 10 turns, so the approach to cheese/gear costs <= ~1 turn of depth, recovered after; bags cost ~1-1.5 turns after
(standing to loot). Grade B- (loot lies on the path; waiting squadmates bias controls).

## 8. Summary table

| item                  | state                          | value                                                                                                                          | n                            | grade               |
| --------------------- | ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------ | ---------------------------- | ------------------- |
| cheese                | mouse at HP<=50, holding 0     | eaten within 1 turn 97%; ~0.86 deaths averted per pickup; +15 pp surv100 vs squadmate (52 squad-turns)                         | 391 picks                    | B (A for direction) |
| cheese                | HP 100, holding 0, band O/M    | eaten 89% (median 33 turns later); ~0.6 deaths averted; +10-12 pp surv100, +9 pp reachIring (M), +2-5 pp evac                  | 543 picks, 1,091 squad-turns | A/B                 |
| cheese                | HP 100, holding 0, band I/C    | eaten 89%; +2 pp surv100, ~0 reachIring; cheese re-collected faster than traps consume it                                      | 457 squad-turns              | A                   |
| 2nd cheese            | HP 100, holding 1              | eaten 85% (median 57 turns), ~0.58 deaths averted (B) but matched survival diff 0 and evac -10 pp (confounded)                 | 263 picks, 703 squad-turns   | C                   |
| 3rd/4th cheese (belt) | holding 2+                     | eaten 63%; 229 belt-slot units eaten; no measurable survival gain                                                              | 349 picks                    | C                   |
| cap                   | any; most valuable in band O/M | consumed 92% within median 16 turns; ~50 HP preserved = 1 cheese; 0.085 deaths averted directly (O/M 0.15-0.18, I/C 0.01-0.06) | 294                          | B                   |
| armor                 | any                            | consumed 10.5%; ~4 HP expected; ~0 deaths averted; 93% of attacks are in band O at age<=60 where nobody has armor yet          | 296                          | B                   |
| boots                 | any                            | +0.65 steps/turn used, +0.05 depth per 10 turns (nil); 2.2x hatch exposure, -10 pp surv100 vs squadmates (role confounding)    | 2,470 squad-turns            | A (depth), C (risk) |
| belt                  | evacuation-bound squad         | +2 coins = +30 points if delivered (10/12 belt evacuees did); 0 otherwise; 107 of 117 full belts were lost                     | 290 lives                    | B                   |
| unknown bag           | HP 100                         | ~2.4 coins (36 points x P(evac)), ~0.4 gear item; -7 HP expected (hatch 14.4%)                                                 | 451 drops                    | B/C                 |
| unknown bag           | HP<=50, no cap                 | 14.4% death; do not step                                                                                                       | -                            | C (rule-based)      |
| detour                | any pickup                     | <= 1 turn before, recovered after; bags ~1-1.5 turns                                                                           | 1,532                        | B-                  |

Bot gaps found on the way: 15 deaths with cheese in pocket (eat threshold ignores the 75-damage ball at HP 70/75); 1.3 of 2 boot steps unused;
armor/belt/boots pickups wasted ~50% of the time on full slots.
