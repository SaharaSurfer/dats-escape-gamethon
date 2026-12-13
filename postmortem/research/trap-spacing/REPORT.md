# Trap spacing

Question (our human, 2026-12-14): how are traps spaced, and how much safe space is there around a known trap?

**Answer: every known trap has a trap-free 5×5 square around it.** No hatch or teleport was ever seen within Chebyshev distance 2 of another hatch, of a teleport, or of a ball lane with an observed end. From distance 3 on, traps are close to independent, with a small excess at exactly 3.

Analysis by an Opus agent, 2026-12-14; the lead session checked the headline counts against `out/`.

## Data

- 62 rounds with team logs (18510 and 18511 have none).
- 167,687 first entries in the middle and inner zones ("eligible": the outer ring and spawn band hold no traps and are left out). A first entry is the first time one of our mice enters a cell in a round.
- 2,038 known hatches (2,004 fired on a first entry), 1,142 teleports, 1,869 ball lanes.
- Base rate: a hatch on 1.20% of first entries.
- Distances are Chebyshev (a square: diagonals count as 1) unless stated. Rates carry 95% bounds in the output files.

## 1. Spacing between traps

`out/spacing.out`. Observed pairs against 1,000 random placements of the same number of traps on the cells our mice walked in that round.

| Pair              | Observed at distance 1–2 | Expected at random | Observed at 3 | Expected at 3 |
| ----------------- | ------------------------ | ------------------ | ------------- | ------------- |
| Hatch–hatch       | 0                        | 89                 | 88            | 64.5          |
| Hatch–teleport    | 0                        | 100                | 86            | 72.2          |
| Teleport–teleport | 0                        | 29                 | 26            | 20.7          |

- The empty zone is a square, not a diamond or a circle: offset (2,2) has 0 hatches in 1,566 entries, and the closest pairs are at offset (3,0) (`out/lattice.out`, offset table).
- From distance 4 on, counts sit inside the random band.
- No cell is both a hatch and a teleport.

## 2. Hatch rate near a known trap

`out/near.out`, variant A: only traps already known when the mouse entered the cell.

| Distance to the nearest known… | 1          | 2          | 3              | 4     | 5 and more |
| ------------------------------ | ---------- | ---------- | -------------- | ----- | ---------- |
| fired hatch                    | 0 of 3,953 | 0 of 3,306 | 85 of 4,550    | 1.17% | 1.1–1.5%   |
| fired teleport                 | 0 of 2,106 | 0 of 1,821 | 48 of 2,756    | 1.53% | 1.0–1.5%   |
| any trap or lane               | 0 of 21,600 | 3 of 9,976 | 292 of 14,846 | 1.58% | 1.3–1.8%   |

- Within 2 of a fired hatch: 0 of 7,259. Within 2 of a fired teleport: 0 of 3,927.
- Exactly 3 from any known trap: 2.0%, the most dangerous place on the map. Traps sit as close as the spacing allows slightly more often than chance.
- The 3 hatches at distance 2 in the "any trap" row are beside lanes with no observed end (section 4).
- Teleports follow the same rule: 2 teleports in 31,576 entries within 2 of any known trap, both beside such lanes.

## 3. Position in the lattice

`out/lattice.out`.

- Cell type barely matters: rooms 1.18%, passages 1.21%, pillars 1.15%.
- No pattern by coordinate parity or by position mod 4.
- Zone: middle 1.18%, inner ring 0.83% (28 of 3,360), inside it 1.33%.
- Dead-end rooms are a little worse: 1.80% (56 of 3,107), against 1.07% for rooms open on four sides.
- A 4×4 lattice block can hold two traps: 33 cases in 3,148 blocks, every one exactly 3 cells apart.

## 4. Ball lanes

`out/lanes.out`.

- Lanes with both ends observed: 0 hatches on them (3,322 entries) and 0 within 2 cells (10,678 entries).
- All tracked lanes: 2 hatches on a lane (8,000 entries), 0 at distance 1 (20,309), 8 at distance 2 (7,711).
- All 12 known traps within 2 of a lane are on lanes with no observed end, where the estimated lane runs past walls we never saw. Example: 18544, column 547, the ball was seen once at y=120 and the hatches are at y=148 and y=163.
- Two lanes with both ends observed were never closer than 5 cells to each other.
- So the organisers' statement quoted in the competitor's code ("no other trap lies on a ball's path") holds on our data, and extends 2 cells to each side.

## 5. Rules for the planner

`out/rules.out`, using only what was known at each entry.

| Rule                                                               | First entries | Hatches | Rate   | Upper 95% |
| ------------------------------------------------------------------ | ------------- | ------- | ------ | --------- |
| S1: within 2 of a fired hatch or teleport                          | 11,092        | 0       | 0%     | 0.027%    |
| S2: on or within 2 of a lane with at least one observed end        | 21,039        | 0       | 0%     | 0.014%    |
| S3: a coin or cheese lies on the cell                              | 2,441         | 5       | 0.205% | 0.43%     |
| **Safe = S1 or S2 or S3**                                          | **33,866**    | **5**   | 0.015% | 0.031%    |
| On or within 2 of a lane with no observed end (not safe)           | 5,854         | 5       | 0.085% | 0.18%     |
| Exactly 3 from a known trap or lane, outside the above             | 14,587        | 291     | 2.0%   | 2.2%      |
| Everything else                                                    | 113,568       | 1,704   | 1.5%   | 1.56%     |

- The safe rules cover 20.2% of first entries (median 19.8% per round). At the end of a round they mark about 650 (S1) and 1,040 (S2) of roughly 7,900 seen floor cells.
- Hatch odds for the cell price: 0 in the safe zones, 2.0% at distance 3 from a known trap, 1.5% on other unwalked floor.
- A mouse that just fell in a hatch, or was just thrown by a teleport, stands in a safe 5×5 square around that trap.
- Cells on a lane keep the ball risk. Lanes run in passages 2 cells wide, so the cell beside the ball's line is hatch-free and off the ball's path.
- Lanes are short (median 13 cells, `../recordings-analysis/q5-balls.md`) and run along rows and columns equally, so they are not worth seeking out. Pricing them correctly is enough (decided 2026-12-14).

## Caveats

- Traps are known only where our mice walked; a trap nobody stepped on is invisible to this analysis. The 0 counts are for first entries, which is the quantity the planner needs.
- Lane extents were computed from the whole round's walls. The live bot must apply S2 only from lane ends or walls it has seen.
- A walked cell is not proof either: one hatch fired on a cell walked earlier by an immune mouse (18557 turn 20, `../pickup-value/REPORT.md`).

## Reproduce

From this directory, with the recordings unpacked at the repository root. The cache is about 47 MB; keep it outside the repository.

```
G=/tmp/traps.gob
go run ./cmd/extract ../../../recordings $G > out/extract.tsv
go run ./cmd/spacing $G > out/spacing.out
go run ./cmd/near    $G > out/near.out
go run ./cmd/lattice $G > out/lattice.out
go run ./cmd/lanes   $G > out/lanes.out
go run ./cmd/rules   $G > out/rules.out
```

`rec/`, `an/` and `bl/` are copies from `../recordings-analysis/`; `td/` holds the trap extraction shared by the commands.
