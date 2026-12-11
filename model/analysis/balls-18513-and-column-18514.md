# Hidden ball lanes in 18513 and the column in 18514

## Which ball hits could a mouse anticipate?

In round `18513-cb8b3a`, BotZone identified six nonlethal hits with no ball visible close to a mouse in the two preceding turns. Two of the six impact cells lay on a previously observed ball lane. Replaying all four recordings in order, the original `BallDanger` flagged none of the six mice's commanded routes. Turn numbers below identify the decision; the server reports its result one turn later.

| Plan | Impact cell | Last aligned sighting before plan | Why the route escaped the warning                                                     |
| ---- | ----------- | --------------------------------- | ------------------------------------------------------------------------------------- |
| 33   | [611,847]   | 20, [611,855], up                 | Unknown cells at y=849–851 separated the impact from the last known stretch of floor. |
| 56   | [599,820]   | None                              | No earlier horizontal or vertical ball sighting through the impact cell.              |
| 59   | [592,831]   | None                              | Same.                                                                                 |
| 229  | [826,519]   | None                              | Same.                                                                                 |
| 351  | [768,499]   | None                              | Same.                                                                                 |
| 495  | [820,657]   | 493, [820,654], up                | The impact cell itself was the first unknown beyond the south end of the known floor. |

The server supplies no ball IDs. For the two matching lanes, the projected sweep missed the mouse and the fallback stopped at the first unknown cell. A soft penalty could cover the possible continuation through unknown terrain until the first known wall, limited to six cells per turn since last seen including the upcoming turn. Apply it only when the ball is unseen and an unknown cell makes the bounce uncertain.

To estimate exposure, compare consecutive recorded frames and take every ordinary move with at least one executed step. Check the starting cell and the executed prefix of the command against the danger area known **before** the move. With round memory retained, the original model flags 38 of 1,756 routes. The proposed extension flags **nine additional routes**. Two received a ball event, on plans 33 and 495, and seven did not. Extending every unseen lane flags 73 additional routes for the same two hits. These counts measure warning coverage on the recorded routes. A replay with a planner penalty would be needed to measure changes in routing and evacuation.

## Validation of the lane extension

Replaying the implemented `BallDanger` over the same 1,756 routes flagged 47, including the hits on plans 33 and 495. BotZone's planner excludes the returned cells. This replay measures the coverage of the exclusion on recorded moves. It does not show whether an alternative move would survive.

Across seven recorded arenas, 11 of 45 ball events had no plausible aligned sighting before or in the result frame. For none of those 11 did known walls at the crossing rule out one axis. A mouse can cross a ball's lane from either direction. In 18513 result 60, the mouse's last step was horizontal and the observed ball faced up at [592,831]. In result 230, the mouse again moved horizontally and the observed ball faced left on row 519. The model starts a track when the ball is seen with a facing; a hit alone gives neither its final position nor its direction.

## Healthy leader and bag pickups in 18514-4d0d4b

Build `41be60f` first appears at plan 576 on preset `default`. The recording for `8bbec40` still owns plan 575. Two examples show that the changes reached the live bot:

- On plan 609, leader `50d8` had 100 HP. At 610 it had 50 HP and healed while `685c` led at 100 HP. At 611, `50d8` had recovered and led again.
- On plan 617, `50d8` targeted a bag at [808,535]. All six inventory fields on the distant bag read zero. In result 618, the bag disappeared and the mouse's armor increased from zero to one. The team log confirms the pickup.

### Outcomes through the arena change

There were 262 accepted decisions (576–837), each paired with the next result frame. The response to plan 838 named the new round `18515-c97240` in its errors array, despite a zero response code. No mouse evacuated or was recalled. The two survivors still carried two and three coins at frame 838. The lead mouse started 500 Manhattan steps from the nearest exit cell and got as close as 422 on turn 603. Long waits alone cannot explain the missed evacuation.

| Result frame | Mouse  | Fatal event from the team log                                                           | Coins dropped |
| ------------ | ------ | --------------------------------------------------------------------------------------- | ------------- |
| 677          | `6e02` | Hatch at [786,555] at 50 HP, after a teleport separated it from the column in frame 661 | 0             |
| 766          | `685c` | Frontal hit for 20 at [837,607]                                                         | 1             |
| 823          | `50d8` | Rear hit for 50 at [884,532]                                                            | 1             |

The main leader received no command on 14 of 262 turns. The runs were 626–627, 630, 633, **663–667**, 745–746, 754, 758 and 834. The longest lasted five turns after the teleport. Only turn 834 was labelled `wait` (no route); the other 13 were labelled `blocked`. Across all mice, 64 of 1,062 active mouse-turns had no command. On every accepted turn at least one mouse acted.

[18513 recording index](http://100.111.254.116:8081/recordings/) · [18514 recording for this build](http://100.111.254.116:8081/recordings/test-20261211-174556-18514-4d0d4b.jsonl) · [18514 team log](http://100.111.254.116:8081/recordings/test-18514-4d0d4b.logs.jsonl)
