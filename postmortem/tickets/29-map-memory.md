# 29: Map memory as a test preset

**What to build:** An experiment behind its own preset, off in every other preset: every map of the final rounds was different, so memory would not have helped there, and the human also judged it close to cheating. The default bot keeps starting each round from nothing, and the strategy must win on a map it has never seen. Under that preset, when a round starts on a map we have played before, the bot begins with everything earlier rounds learned about it: walls and floor, fired hatches, teleport entrances, ball lanes and the walked cells that proved safe. Mice then route to the exit over remembered floor and around remembered hatches from the first turn. The bot recognises the map by comparing the terrain it sees with the remembered terrain and drops the memory on the first contradiction. The viewer shows remembered cells apart from cells seen this round.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** bot, model, viewer

**Source:** check of test rounds 18649–18656 (2026-12-14). The test server replays one map:

- Terrain agrees on every cell two rounds both saw: 18654 with 18655 on 3,663 cells, 18649 with 18651 on 8,752, 18650 with 18652 on 11,465, 18655 with 18656 on 2,229. Against 18567, a round of the event, 4 of 96 common cells differ.
- Hatches fire on the same cells: 24 shared between 18651 and 18654, 20 between 18649 and 18654, 15 between 18651 and 18655. Among the 62 rounds of the event the most any two rounds share is 3.
- Spawns differ from round to round: 18650 and 18651 saw only 2 cells in common.
- A team on the scoreboard triggers about 4 traps a round and evacuates 12 mice quickly, in every round. Remembering the map would explain it; we cannot see that team to confirm.

Not checked: whether teleport entrances, ball lanes and their schedules, loot and the exit's position repeat; whether the map changes between days.

- [ ] With any other preset the bot reads and uses no memory of earlier rounds (test)
- [ ] Before coding, the recordings show which of teleports, ball lanes, loot and the exit repeat between rounds 18649–18656, and the ticket text is corrected to match
- [ ] A round replayed after another on the same map starts with the earlier round's terrain and hatches (test on two recordings)
- [ ] A remembered map that contradicts a seen cell is dropped that turn (unit test)
- [ ] Memory survives a bot restart and a new round, and a round on a new map starts empty
- [ ] On 18655 replayed with the memory of 18649–18654, the first squad's route to the exit crosses no remembered hatch
- [ ] The viewer draws remembered terrain and hatches differently from this round's
