# Exit-first presets in round 18513-cb8b3a

The first five mice on `default` finished their expedition with no deliveries. Four died in hatches (result frames 36, 70, 86 and 124). The remaining mouse carried no coins and was recalled at plan 124. The next five started on `portal` at turn 130. The team switched presets while two of those mice were still alive. This expedition contributes to the window totals, but cannot estimate deliveries per exclusively `portal` squad.

## Consecutive live windows

| Plan turns | Preset and build                 | Estimated coins delivered | Deaths (hatch / ball / hit) | Planner omitted a live mouse's command | Ordinary move results with zero steps |
| ---------- | -------------------------------- | ------------------------: | --------------------------- | -------------------------------------: | ------------------------------------: |
| 1–125      | default, 952649b                 |                         0 | 4 / 0 / 0                   |                                3 / 436 |                               3 / 423 |
| 126–283    | portal, 952649b                  |                         0 | 1 / 2 / 0                   |                              154 / 631 |                               3 / 470 |
| 284–286    | default before redeploy, 952649b |                         0 | 0 / 0 / 0                   |                                  0 / 6 |                                 0 / 6 |
| 287–406    | default after redeploy, 680e390  |                         0 | 0 / 1 / 0                   |                                0 / 124 |                               0 / 121 |

The last row is the first three minutes of the new build, closed using result frame 407. The fixed build inherited two mice and had only one left from frame 291, so this live window gave it no opportunity to form a second column with followers. A single-preset delivery rate for an entire `portal` squad is still unmeasured.

## Where the column stopped

On the first `default` window the notes logged two blocked actions and one wait. The later `default` windows logged neither. On `portal`, 154 of 631 active mouse-turns had no command (24.4%). The debug notes said `squad toward` even for a stationary mouse. Across 470 ordinary move results requesting at least one step, the server stopped only three at zero steps, all due to collisions. No active turn omitted the whole squad. On turns 160 and 170 four of five mice received no command.

The first mouse in the portal planner's note changed 63 times across 154 active turns. On those turns, 128 of 278 mouse-turns lacked a command (46.0%). During the remaining turns, 26 of 353 lacked a command (7.4%). Changes of leader coincide with waits; this recording cannot isolate their cause. Trial retaining the current scout while healthy and reachable. Log the reason each mouse holds position, then compare waits, progress towards evacuation and deliveries on the next window.

Two rolling balls killed carriers in the portal window (result 235, one coin; result 275, four). A hatch killed a third mouse in result 203. Those deaths cost five carried coins.

## When a teleport splits the squad

On turn 35 under the original `default`, leader `298c` was at [553,836] and `6be7` at [614,847]. All four followers independently chose `exit`. Replaying that same observation with revision `680e390` puts `6be7` at the head of the separated four: it plans to finish at [615,849] and all three followers target that waypoint. In the turn 20 replay, two of its three followers move toward its waypoint, with the third blocked. These are replayed commands against the actual observed state.

## Measurement

Read the preset per submitted turn, using the following consecutive arena frame for the move result. Count live mice with positions as mouse-turns. Count an omitted action only when the server accepted the command batch and the bot did not request a recall. Check fatal causes by mouse ID against the server log. Count an evacuation when a disappearing mouse's surviving move result ends in the 5×5 exit, using its preceding pocket as the estimate of delivered coins. The window totals contained no inferred evacuations. A mixed expedition is excluded from single-preset expedition rates.

[Original recording](http://100.111.254.116:8081/recordings/test-20261211-170730-18513-cb8b3a.jsonl) · [Recording after deployment](http://100.111.254.116:8081/recordings/test-20261211-171441-18513-cb8b3a.jsonl) · [Server log](http://100.111.254.116:8081/recordings/test-18513-cb8b3a.logs.jsonl)
