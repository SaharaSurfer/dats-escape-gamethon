# Map reuse on the test server, and how the leaders avoid traps

Status: findings from 15 December, test round 237. The leaders' trap avoidance is **not yet investigated**; the open checks are at the end.

## The test server reuses one map for many rounds

Method: for every arena recording, label each coordinate by its first sighting (`cells` floor, `walls` wall), merge the recordings of one round, then count agreements and disagreements on the coordinates two rounds share. Two different maps disagree on 20–25% of all shared cells, and on about 38–40% of shared interior cells. The rim, both ring corridors, the exit and the lattice rooms are the same on every map, so identity is decided on the **interior** cells only: everything outside those fixed parts.

| Rounds (round ID)  | Test rounds | Dates                             | Map                                                                                                |
| ------------------ | ----------- | --------------------------------- | -------------------------------------------------------------------------------------------------- |
| 18510–18515        |             | 11 Dec                            | One map, mostly 911×911 ([earlier analysis](../../model/analysis/maze-generation-18510-18516.md))  |
| 18516–18567        |             | 11–12 Dec                         | 823×823; a new map nearly every round, two reused exactly ([README, Maze structure](../README.md)) |
| 18569–18571 finals |             | 12 Dec                            | Three final rounds, each different from the new map (38–40% interior disagreement)                 |
| 18648–18768        | … to 230    | 13 Dec 20:27 – 15 Dec 17:15 local | **One map for about 105 rounds**: 0 conflicts across 390,713 cells                                 |
| 18769–18777        | 231–237     | 15 Dec 17:37 local on             | **A new map**, size still 823×823                                                                  |

- `postmortem/README.md` (Maze structure) says no map was reused after round 18519. That held for 11–12 December only.
- `model/belief/train.go` (`reused`) does not group 18648–18768, so `MapKey` treats one map as about 105 maps. Anything that splits training from test data by map mixes the same map into both sides. It belongs to ModelZone.

### The new map

- Rounds 18769, 18771, 18773, 18775, 18776 and 18777 agree pairwise with zero conflicts, linked by large overlaps: 18769–18775 share 18,578 cells, 18773–18777 12,060, 18771–18776 7,912, 18773–18776 5,539.
- 18772 shares only 16 cells with the others (no conflicts): probably the same map, not confirmed.
- Against the 18648–18768 map, each new round disagrees on 38–39% of shared interior cells: for example 18776 on 6,650 of 17,435 and 18777 on 4,840 of 12,347.
- It matches no earlier test or final round we recorded. 18529 and 18533 first looked like matches, but their overlap was almost all fixed cells. 18529 disagrees on 7 of 13 shared interior cells; 18533 shares no interior cell, so it can neither confirm nor rule out a match.
- Only the terrain was compared. Whether traps also stay in place while a map is reused is unchecked.

### Test round numbers

Our recordings carry no test round number. Rounds start every 22.5 minutes, and we have a recording for every slot from 16:07 to 19:52 local on 15 December. Counting back from round 237 = 18777, test round 230 = 18768 is the last on the old map and 231 = 18769 the first on the new one. Round IDs cannot be used for counting: 18767, 18770 and 18774 were never test rounds of ours.

| Test round | 228   | 229   | 230   | 231   | 232   | 233   | 234   | 235   | 236   | 237   |
| ---------- | ----- | ----- | ----- | ----- | ----- | ----- | ----- | ----- | ----- | ----- |
| Round ID   | 18765 | 18766 | 18768 | 18769 | 18771 | 18772 | 18773 | 18775 | 18776 | 18777 |

[First round on the new map](http://100.111.254.116:8081/recordings/test-20261215-093730-18769-7aff8c.jsonl) · [Last round on the old map](http://100.111.254.116:8081/recordings/test-20261215-091500-18768-9151b9.jsonl)

## The leaders avoid traps on a map they have not seen

Leaderboard figures for test rounds 231 and 237:

| Team                  | Round | Points | Score | Lost | Walked | Coins | Evacuated | Traps |
| --------------------- | ----- | ------ | ----- | ---- | ------ | ----- | --------- | ----- |
| GoIT                  | 231   | 150    | 3,260 | 1    | 42,961 | 218   | 34        | 1     |
| GoIT                  | 237   | 150    | 3,204 | 1    | 43,654 | 214   | 34        | 3     |
| BeerJS Limassol       | 231   | 114    | 1,178 | 0    | 42,737 | 78    | 36        | 0     |
| BeerJS Limassol       | 237   | 114    | 1,381 | 1    | 43,071 | 92    | 35        | 3     |
| Allied Mastercomputer | 231   | 89     | 415   | 2    | 25,671 | 28    | 4         | 172   |
| eliasku games         | 231   | 69     | 297   | 7    | 36,654 | 20    | 16        | 86    |
| eliasku games         | 237   | 89     | 625   | 13   | 28,634 | 44    | 13        | 19    |
| CONNECTION_TIMEOUT    | 231   | 50     | 73    | 5    | 28,360 | 5     | 1         | 232   |
| CONNECTION_TIMEOUT    | 237   | 69     | 492   | 1    | 29,199 | 33    | 5         | 316   |

- The two leaders show no drop on round 231, the first round on the new map: 0–1 traps over about 43,000 cells walked. Map memory does not explain it.
- Our first entries into middle and inner-zone cells hit a trap about 1.2% of the time, with no pattern by cell type, parity or lattice position ([trap-spacing report](trap-spacing/REPORT.md), sections 2–3). Walking mostly new cells at that rate would cost hundreds of traps, as it does for us.
- Remaining gap: our recordings only cover rounds our bot played. A team could have seen the new map in a round without us. Unlikely: rounds 231–237 filled every slot from 17:37 on.

Working hypothesis: the game shows something that predicts traps, and our bot ignores it.

## Open checks

1. **Raw state fields.** List every key and value shape in `state` across all recordings, including keys `game/` does not parse, and diff the frames just before each of our 172 traps in round 231 against frames on safe cells.
2. **What our mice saw before a trap fired.** For each trap our mice triggered, compare what was visible on the preceding turns with visibility around safe first entries, and look for anything that predicts the trap.
3. **Traps under map reuse.** Check whether hatch and teleport positions repeat across rounds 18648–18768. If they do, a stored map would at least explain low trap counts on the old map.

## Reproduce

[`map-reuse/`](map-reuse/main.go) prints every comparison above except the test round numbers and the leaderboard. Run it from that directory:

```sh
go run . -dir ../../../recordings -old 18648-18768 -new 18769
```

The figures above come from the recordings as of test round 237. Rounds still being recorded grow between runs.
