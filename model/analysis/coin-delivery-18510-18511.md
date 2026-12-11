# First coin delivery: test rounds 18510 and 18511

**Give a nearby healthy, empty mouse the first move into untested terrain when a fragile carrier would enter the same corridor.** This is a small trial of D13. In both recordings mice collected coins and planned moves to the exit. The closest recorded carrier still needed at least 248 cardinal steps to reach the evacuation zone.

## Where the coins went

| Test round     | Recorded frames used | Visible pocket gains |        Cargo at deaths | In living pockets at last frame | Inferred deliveries |
| -------------- | -------------------- | -------------------: | ---------------------: | ------------------------------: | ------------------: |
| `18510-1e793d` | 121–898              |                   26 |  25 (22 hatch, 3 ball) |                               1 |                   0 |
| `18511-3736ab` | 1–600                |                   31 | 24 (11 hatch, 13 ball) |                               7 |                   0 |

Counts use positive changes in each mouse's pocket between consecutive frames, including a new mouse's first pocket. A coin can be picked up again from a bag. Cargo at death is the last observed pocket of a mouse whose result is fatal; hatches are inferred from trap stops without a matching ball event. The zone is x and y 448–452 inclusive. There were no unexplained disappearances on adjacent frames in these samples. The arena has no official score field. Round 18510 starts mid-round. Round 18511 is a snapshot with frames 250–268 missing; the same two carriers held 5 and 3 coins on each side of the gap.

File keys below are the six-digit time in `test-20261211-<key>-<round>.jsonl`. A result in frame T describes the move planned at T−1.

## Why carriers fell short

- **They already choose the exit.** Of 874 decisions by loaded mice with a consecutive result in 18511, 796 targeted the exit, 35 a coin, 20 healing, 19 cheese and 4 waiting (files 162230–163719). Chasing fewer coins alone changes few decisions. The lower bound to the nearest exit cell is the Manhattan distance to the 5×5 square; walls can make the actual route longer.
- **A long life can still end far from the centre.** In 18511, mouse `bcdd08` picked up its first coin at frame 73 (162337). At 410 it held five, had 25 HP and was at (583,331), 248 steps from the zone. It died at (583,335) the following frame with no ally left (162801/410–411). A different five-coin mouse died to a ball at (708,123) in 162801/275. Two more ball hits cost five and three coins at 163332/540 and /544. In 18510 the best loaded position was 335 steps away (161847/898).
- **Seen floor is an incomplete safety signal.** In 18511, all seven carrier deaths through frame 600 occurred on cells without an earlier recorded successful crossing or surviving own-mouse sighting there. Replaying the current hazard model using only prior observations yielded no warning on those seven fatal cells (162337/54, 162526/183, 162801/275 and /411, 163332/467, /540 and /544). Previously traversed cells still need the ball and rearmed-trap checks.
- **A scout sometimes already has the right route.** At 18510 frame 641, a carrier with 2 coins and 50 HP was first in a corridor. Three empty mice with 100 HP behind it were all ordered across (455,872) that very turn. The carrier died on that cell at 642 (161421). At frames 865–866 (161847), an empty 100-HP mouse also had a path across (275,663), where a 50-HP carrier with 1 coin died. In 18511/475 (163332), a 5-coin mouse at 25 HP had an empty 100-HP teammate one cell away, but the pair later separated. Scout availability must be checked before holding a carrier.

## Proposed experiment for BotZone

1. Keep the existing exit, heal, recall and known-hazard rules. When a loaded mouse at 50 HP or less would be first onto an untested cell, look for a nearby empty mouse with a cap or enough HP to survive a hatch. Start with the narrow case where its legal path already enters the same cell. Send that scout. End the carrier's move on the last previously traversed cell before entry, or wait one turn. Use the actual result next turn to decide whether to follow. Preserve distinct endpoints.
2. ModelZone can supply successful traversal history if BotZone accepts the seam. Derive cells only from consecutive arena results and matched commands: include confirmed path prefixes, exclude lethal or unconfirmed final cells and teleport landings as evidence of a safe walk. Keep history scoped to the round. Without an available scout or new evidence on the next turn, continue the existing exit policy; a lone carrier must keep advancing.
3. In replay, inspect 18510/641 and /865: the carrier should stop before the fatal cell and the empty scout should still have a legal command to enter it. In a live test, measure delivered coins first, then cargo lost on first entries and the closest a loaded mouse gets to the zone. Track turns spent waiting for a scout as a cost. Recordings prove the original moves and outcomes; they cannot establish the altered squad's eventual score.

The seven coins at 18511/600 were still carried by `59e457` at (552,208) (163719). Their final outcome lies outside this snapshot.
