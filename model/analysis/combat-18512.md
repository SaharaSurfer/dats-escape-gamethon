# Combat in test round 18512-a857d0, arena frames 1–262

**Use incoming threat geometry before a dash.** The log identifies incoming hit side, damage and attack cell; it identifies our outgoing attacker and target by ID. Arena `enemy[].seenBy` lists our mice seeing that enemy. Enemy vision of us is not transmitted. A forward-half-plane and ready-dash-range count is a proxy that still needs occlusion and competing targets accounted for. At plan 8, `bf99` was the sole visible ready geometrical threat to the attacker's starting position under that proxy, so a rule that waits only for two threats would still have taken that trade (20 dealt, 50 suffered). At plan 3 two such threats were visible and the attack missed. These examples do not establish an optimal threshold.

Source files are `test-20261211-164503-18512-a857d0.jsonl` (1–30), `test-20261211-164548-18512-a857d0.jsonl` (31–214) and `test-20261211-165024-18512-a857d0.jsonl` (215–262). Match an event timestamp to its planning frame T and the result at T+1. The team log used here is the 348-entry snapshot of `test-18512-a857d0.logs.jsonl` through 16:51:15 UTC. The final frames contained no additional dash or death. The server counts kills separately from delivered coins.

## Every outgoing dash in the sample

For a logged rear hit, the attack-time facing matched the dash direction. In all rear-hit rows the target already faced that way at the decision, so an effective turn before contact is ruled out. On misses, the log reports no contact; where noted, changes of target facing cannot be resolved from the result alone.

| Plan | Mouse → target | Logged hit and outcome           | Turn or movement evidence                                                                                                                   |
| ---: | -------------- | -------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
|    3 | 27fd → 545a    | Miss, 0; spawn boundary          | Target stayed facing up. Our immunity 3→0.                                                                                                  |
|    7 | 4765 → e8e1    | Rear 50, target 50 HP            | Moved after hits, retained facing.                                                                                                          |
|    8 | 05aa → e8e1    | Front 20, target 30 HP           | Turned left→right at (884,388), no walked path or target dash. Our attacker took rear 50 from (886,388); bf99 is plausible, ID unconfirmed. |
|    9 | 27fd → 3834    | Rear 50, logged kill             | Facing at hit matched initial facing.                                                                                                       |
|   14 | 27fd → a2e0    | Rear 50, target 50 HP            | Target dashed; its cooldown went 0→3.                                                                                                       |
|   46 | 27fd → 2344    | Rear 50, target 50 HP            | Faced up at hit, then ordinary movement ended facing left.                                                                                  |
|   49 | 7dc1 → 2344    | Rear 50, logged kill             | Facing at hit matched initial facing.                                                                                                       |
|   52 | 19f5 → e810    | Miss, 0, despite completed route | Target shifted from (438,20) to (442,18) before the hit. No hit side; no proof of a turn in place.                                          |
|   56 | 27fd → bf5b    | Miss, 0; spawn boundary          | Target stayed facing up.                                                                                                                    |
|   75 | 27fd → 7213    | Rear 50, target 30 HP            | Contact confirmed even though target vanished from next view.                                                                               |
|   78 | 7dc1 → 58c7    | Miss, 0; collision               | Target facing remained right and it moved after hits. Our attacker took a side hit for 30.                                                  |
|   83 | 27fd → 7213    | Rear 50, logged kill             | Facing at hit matched initial facing.                                                                                                       |
|   97 | 05aa → 1aff    | Rear 50, target 50 HP            | Our immunity 4→0. Target moved after hits.                                                                                                  |
|   99 | 780f → 1aff    | Rear 50, logged kill             | Our immunity 2→0.                                                                                                                           |
|  111 | 05aa → 6d3a    | Rear 50, target 25 HP            | Facing at hit matched initial facing.                                                                                                       |
|  114 | 780f → 6d3a    | Miss, 0; collision               | Target moved afterwards, facing right.                                                                                                      |
|  118 | e70b → 6d3a    | Miss, 0; collision               | Target moved afterwards, facing left.                                                                                                       |
|  128 | 780f → 0734    | Rear 50, logged kill             | Facing at hit matched initial facing.                                                                                                       |
|  175 | 780f → 6c6f    | Rear 50, target 20 HP            | Faced down at hit, then moved and ended facing left.                                                                                        |

The log explicitly reports relinquishing immunity on plans 3, 97 and 99. All other dashers started with zero immunity. On plan 3 the four non-dashing allies' counters decreased by one normally.

## Own deaths

Attacker IDs below are inferred by matching the logged attack cell and direction against enemy position, facing and cooldown. A source cell alone does not identify a hidden mouse.

| Result | Victim | Server event; attacker when identifiable                                                                                                                                                 |
| -----: | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
|     11 | 19f5   | Rear 50 from (881,365). Strong match to 4d77 there, facing up, cooldown 0→3.                                                                                                             |
|     13 | 05aa   | Rear 50 from (880,384). Likely bf99: ready and facing left before the strike, hidden at 13, cooldown 2 and a path consistent with leaving (880,384) at 14.                               |
|     17 | 27fd   | Front 20 from (883,371). Strong match to 4d77 there, facing down, cooldown 0→3.                                                                                                          |
|     20 | 7dc1   | Rear 50 from (882,368), side 30 from (883,367), front 20 from (882,366). Rear attacker unknown. Visible candidates for the side are 545a or 8e12; a2e0 fits the front. No confirmed IDs. |
|     78 | 19f5   | Hatch at (447,44), entered with 25 HP.                                                                                                                                                   |
|     84 | 05aa   | Ball at (451,64), 75 damage.                                                                                                                                                             |
|     86 | 7dc1   | Rear 50 from (475,17), attacker ID unavailable.                                                                                                                                          |
|     90 | 780f   | Side 30 from (459,18) and side 30 from (461,18). Candidates a791 and 58c7 respectively; neither is visible in the result.                                                                |
|    134 | 05aa   | Rear 50 from (677,832); 58c7 is a visible candidate, unconfirmed.                                                                                                                        |
|    138 | 19f5   | Rear 50 from (678,830); attacker ID unavailable.                                                                                                                                         |
|    208 | 780f   | Ball at (695,764), 75 damage.                                                                                                                                                            |
|    231 | 7dc1   | Hatch at (691,719), entered with 25 HP.                                                                                                                                                  |

The departures on 21 and 91 were recalls. The eight enemy-hit deaths in this sample are distinct from the four lethal traps.
