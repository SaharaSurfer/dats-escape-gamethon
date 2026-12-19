# Spokes: the first squad between the rings (rounds 18978–19041)

The study behind D50 (dropped 2026-12-20, never played: the spoke rule), 2026-12-19. 64 test rounds on build `9100a0a7`, preset `default`.

## Files

- `main.go`: replays a recording open-loop (the recorded moves drive the world) with a preset and prints, per turn: turn, live mice, least radius, planning ms, the planner's `spoke:` note line, its first mouse line, and the recorded bot's first mouse line.
- `stays.ts`: reads a folder of those outputs (`<round>.tsv`) and counts the leader's stays in each component between the rings, by how the component ended, and where the rule heads out.
- `stays-18978-19041.txt`: its output for these rounds, each first squad replayed to 15 turns past ring 2 (600 turns when it never got there), with `spokeBet` 60 and a door of 16 settled rooms; the last lines replay other doors from the counts.
- `cmd/notes`: prints the planner's note lines of a turn range, and the planning time.
- `cmd/patch`: prints the known terrain of a box at a turn (`o` marks radius 391.5–394.5, ring 1's middle).
- `score/main.go` and `scorecard.tsv`: the scorecard of rounds 18891–19041 by set: `P0` 18891–18916 (build `768482a1`), `P1` 18927–18950 (`190c2087`), `P2` 18952–18977 and `D` 18978–19041 (`9100a0a7`).

## Run

```sh
cd postmortem/research/spokes
nice go build -o /tmp/spokerun . && nice go build -o /tmp/patch ./cmd/patch
cd ../../..
nice /tmp/spokerun bot/presets.json default recordings/<file>.jsonl 1 320 > /tmp/out/<round>.tsv
bun postmortem/research/spokes/stays.ts /tmp/out
```

Run at most 3 replays at a time while a live bot plays: with 10 at once and a simulator batch beside them the live bot's planning time rose from about 70 ms to 1,100 ms a turn (round 19043, turns 600–687).

## Findings

- Before ring 2 the first leader stood 16,466 turns in 261 labyrinths (30 rooms or more, ending at odds below −10): 257 a round, 28 a stay at the median, 77 at the third quartile, 487 at most.
- All 261 fell below odds −6, 3 turns after the leader came in at the median. The rule heads for a cheaper frontier in 180 of them, 5 turns in at the median: 131 times a fresh opening, 49 times ring 1's corridor.
- 44 first squads reached ring 2 over floor that joined it, 14 by a throw, 5 never, 1 unclear.
- Components that joined ring 2 mostly end at odds +4 to +30 with 10–20% junctions. Branchy ones that still joined it: `18999` (339 rooms, 114 junctions), `19005` (76 and 25), and three reached by a throw 2–10 turns before (`19015`, `19036`, `19040`).
- A stay is counted by the leader's own cell, so a lead that passes to a mouse in a neighbouring component splits or mixes stays (18986, turns 33–41; 18991, turns 150–160).
