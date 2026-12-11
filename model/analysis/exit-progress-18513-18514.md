# Exit progress in rounds 18513 and 18514

On build `d97f07f`, the main loss was waiting for a separated follower. The leader held for regrouping on 183 of 242 measured leader transitions in 18513. On `9a3aa0c` in the next arena, `18514-3dbb93`, the leader gained 1.38 cells per turn and the median member distance fell by 1.50, versus 0.74 and 0.50 on the older build. The squad retread 14/637 executed edges (2.2%), versus 145/2049 (7.1%). Different maps, starts and squad sizes limit the comparison. Two distinct arena IDs shared number 18514. The recording server exposed turns through 53 in the first and through 15 in the second at the 17:33 UTC snapshot; neither file shows a completed expedition.

## Isolated mouse and recall

- **Regrouping.** In result frame 548, the server teleported leader `d593` from [712,623] to [707,623]. By plan 551 the furthest follower was 21 cells away and both followers were targeting the leader. From 551 through 689 the leader planned to stay at [705,616] on all 121 recorded turns; frames 568–585 are missing. At 566 a replay found paths of 61 and 62 steps to the leader with the 40,000-node search. The followers could still be assigned to its column. At 628 a hatch killed follower `c065`, dropping five coins. The server still reported both `6be7` and `d593` alive at 741.
- **Earlier solo carrier.** One expedition earlier, a rolling ball killed `c065` in result 291. Mouse `8411` was alone at [752,496] with one coin. Build `680e390` issued recall only for a lone mouse carrying zero coins. At 484 the server reported the carrier's death to a ball and a bag containing five coins. Build `d97f07f` subsequently changed the default preset to recall a lone mouse unless it carries coins and is within 50 Manhattan steps of the exit centre.

## What slowed the route

- On 18513 turns 305–307 the solo carrier crossed the same corridor forward, back and forward, five executed steps each time. In the 291–490 slice, its `exit` commands included 146 steps along the previous turn's edges in reverse. An offline calculation on `680e390` reproduced the three endpoints. Removing only modelled balls changed the endpoints on 305 and 307. The alternative's survival was not observed.
- At the end of 18513, `9a3aa0c` recorded 97 consecutive `wait` decisions at [684,609], turns 803–899. On frame 804 west [683,609] and north [684,608] both cost 388 in the steady exit field. It chose west, then trimmed the movement to zero because that step was in a ball sweep. The west step was dangerous and north was clear in the reconstructed model on all 97 frames. Build `8bbec40` changes the step selection; these recordings predate a live test of that fix.
- In `18514-3dbb93`, regrouping accounts for 17 of 50 observed leader transitions. Five stalled while targeting loot, one while healing. The longest confirmed hold took 12 turns (41–52). Here the gap fell from 57 to 28 cells while the head waited. The five-turn limit restarts when the narrowest gap improves. Preserve this distinction when tuning it: the long hold in 18513 failed to bring the remaining mice together.
- In the second arena `18514-4d0d4b`, all 15 observed transitions had a leader command. Three flat or regressive transitions began with all geometrically closer adjacent cells already known to be walls. One happened while targeting loot. This small sample does not establish a new balance for loot or healing.

## Measurements

[Per-turn distances, executed retreads and stall evidence](exit-progress-18513-18514.tsv). Distances are Manhattan steps to the nearest cell of the 5×5 exit. Head distance is measured at the position of the principal leader in that plan. Signed gain compares that same mouse across consecutive frames. Median gain compares the median before and after the move using the same surviving members, including an observed successful evacuation at zero. Positive means closer. Head replacements and casualties can change the raw endpoints without the group walking that distance. The TSV leaves unobservable outcomes blank.

A retread repeats an undirected edge from that same mouse's previous turn. Count ordinary steps only where the accepted command prefix matches the server's reported endpoint. The hold count requires an omitted leader action, a successful batch and an observed non-progressing outcome; the last unpaired decision is listed but cannot add a confirmed hold. A gap breaks a run. Suffixes such as 3.2 identify observation segments after gaps where continuity of the expedition is uncertain. For a stalled median, the TSV lists the contributing non-progressing members' action types and counts. Route labels describe what happened: backtracking, walls or a move that did not bring the mouse geometrically closer. The latter alone cannot identify a maze dead end.

## 18513-cb8b3a

| Squad segment | Plan turns | Build and preset | Leader distance | Median distance | Leader pairs | Leader gain/turn | Median gain/turn | Retread / steps | Reversed | Holds | Longest hold |
| ------------- | ---------- | ---------------- | --------------- | --------------- | ------------ | ---------------- | ---------------- | --------------- | -------- | ----- | ------------ |
| 1             | 1–124      | 952649b default  | 573 → 524       | 575 → 524       | 123          | 0.77             | 0.65             | 86/1556         | 86       | 0     | 0            |
| 2             | 130–283    | 952649b portal   | 518 → 340       | 520 → 340.5     | 154          | 0.10             | 0.88             | 103/1943        | 103      | 20    | 7            |
| 2             | 284–286    | 952649b default  | 342 → 347       | 346 → 346.5     | 3            | 0.33             | 1.17             | 0/23            | 0        | 0     | 0            |
| 2             | 287–483    | 680e390 default  | 342 → 297       | 342.5 → 297     | 195          | 0.23             | 0.23             | 146/827         | 146      | 0     | 0            |
| 3             | 489–492    | 680e390 default  | 608 → 593       | 608 → 595       | 4            | 5.00             | 4.50             | 0/91            | 0        | 0     | 0            |
| 3             | 493–567    | d97f07f default  | 588 → 417       | 590 → 470       | 72           | 2.36             | 1.62             | 13/1234         | 13       | 16    | 16           |
| 3.2           | 586–755    | d97f07f default  | 417 → 407       | 470 → 437.5     | 170          | 0.06             | 0.01             | 132/815         | 131      | 167   | 104          |
| 3.2           | 756–899    | 9a3aa0c default  | 407 → 389       | 437.5 → 472     | 143          | 0.13             | -0.24            | 75/615          | 75       | 125   | 96           |

## 18514-3dbb93

| Squad segment | Plan turns | Build and preset | Leader distance | Median distance | Leader pairs | Leader gain/turn | Median gain/turn | Retread / steps | Reversed | Holds | Longest hold |
| ------------- | ---------- | ---------------- | --------------- | --------------- | ------------ | ---------------- | ---------------- | --------------- | -------- | ----- | ------------ |
| 1             | 1–1        | 9a3aa0c default  | 604 → 604       | 605 → 605       | 0            | —                | —                | 0/0             | 0        | 0     | 0            |
| 1.2           | 3–53       | 9a3aa0c default  | 599 → 524       | 601 → 526       | 50           | 1.38             | 1.50             | 14/637          | 14       | 17    | 12           |

## 18514-4d0d4b

| Squad segment | Plan turns | Build and preset | Leader distance | Median distance | Leader pairs | Leader gain/turn | Median gain/turn | Retread / steps | Reversed | Holds | Longest hold |
| ------------- | ---------- | ---------------- | --------------- | --------------- | ------------ | ---------------- | ---------------- | --------------- | -------- | ----- | ------------ |
| 1             | 0–15       | 9a3aa0c default  | 552 → 511       | 553 → 514       | 15           | 2.73             | 2.60             | 7/286           | 7        | 0     | 0            |

[Recording index](http://100.111.254.116:8081/recordings/) · [18513 server log](http://100.111.254.116:8081/recordings/test-18513-cb8b3a.logs.jsonl) · [First 18514 recording](http://100.111.254.116:8081/recordings/test-20261211-173003-18514-3dbb93.jsonl) · [Second 18514 recording](http://100.111.254.116:8081/recordings/test-20261211-173131-18514-4d0d4b.jsonl)
