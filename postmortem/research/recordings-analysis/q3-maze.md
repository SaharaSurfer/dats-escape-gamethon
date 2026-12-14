# Q3: Can the maze be modelled locally? How much would a map prior have helped?

Working dir: `postmortem/research/recordings-analysis`. Every number below
comes from a Go program under `cmd/maze-*`. Its output is saved in `out/`. Build the cache once:

```
go run ./cmd/maze-extract ../../../recordings out/maze.gob   # out/extract.txt
```

**Data.** There are 64 round IDs (7 at 911×911, 57 at 823×823). The observed terrain is the first-seen label of every cell
in `cells`/`walls`, taken over all frames; `maze.Round.Turn` keeps the turn of first sight. Within-round contradictions: **0 in
all 64 rounds** (`out/extract.txt`). A round observed 1,111–27,616 cells (median ≈14.5k). The disk holds ≈516k cells, so a round sees
about 3% of it. **Visibility bias.** We see only what the mice faced, mostly cells next to their routes. An open passage shows
all four of its cells; a closed one usually shows only its face. Every rate below is a rate _on observed cells_.

**Terms** (package `maze`). Cells are classed on the 4-lattice: **R** room (both coordinates ≡0,3 mod 4), **P** pillar (both ≡1,2),
**G** passage (mixed). Equivalently, cell x lies in block (x+1)/2, and the map is a grid maze upscaled 2×: blocks (even,even)
are rooms, (odd,odd) pillars, mixed blocks passages. **Interior** = 12 ≤ d < outer−9 and |d−inner| > 10 (d = distance from the
centre; on 823 maps inner = 198.5 and outer = 393). **Kappa** = (agreement − chance)/(1 − chance), with chance taken from both sides' marginals.

---

## 1. Cross-round reuse: two reused maps, then a fresh map every round

`go run ./cmd/maze-reuse out/maze.gob > out/reuse.tsv` compares every same-size round pair on interior passage cells.
Rooms and rings are excluded, because they agree trivially.

| group                                                        | pairs with overlap (interior G cells, all agree)                                                                                |
| ------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------- |
| **911 map**: 18510, 18511, 18512, 18513, 18514-4d0d4b, 18515 | 10-11 (11), 10-12 (73), **10-13 (804)**, 11-12 (302), 11-15 (261), 12-14 (274), 12-15 (207), 13-14 (152): **2,084/2,084 agree** |
| **823 map A**: 18516, 18517, 18518                           | **16-17 (485)**, 17-18 (71), 16-18 (5): 561/561 agree                                                                           |
| every other pair (18519 to 18571)                            | 783 pairs with ≥20 overlapping cells: pooled agreement **0.560 on 270,849 cell pairs**; chance ≈0.55; **median kappa −0.01**    |

- 18514-3dbb93 (52 frames) has no interior overlap with the 911 group. It shares 101 cells with 18515 (rim and ring), and all 101 agree.
- The best "other" pair, 18538-1751b2 vs 18542-eb0a10, agrees on 65/67 cells. All of these cells lie at d < 40 on the x≈411 axis, near the exit,
  and the two disagreements, at [411,445] and [412,445], show they are different maps (`go run ./cmd/maze-pair out/maze.gob 18538 18542`).
- **Value of memory on a reused map** (`go run ./cmd/maze-memory out/maze.gob`, `out/memory.txt`): of the cells first seen after turn 100,
  the earlier rounds of the same map already held 922/17,819 (18511), 1,689/13,526 (18512), 615/11,541 (18513),
  980/3,589 (18514-4d0d4b), 2,040/8,895 (18515), 2,834/18,561 (18517) and 1,784/22,093 (18518). **All of them agreed.** No map reuse
  after 18518, so memory helps nothing from 18519 to the final.

Spot check: the same window in two rounds of map A is identical, while an unrelated pair differs.
(`go run ./cmd/maze-raster out/maze.gob 18516 60 360 95 385`, the same with 18517, then 18519 and 18528 at 418 60 450 95.)

```
18516 x=60..95 y=369..381          18517 same window              18519 x=418..450 y=63..68   18528 same window
????????????????????????????###..#??  ??????????????????????????#####..#??  ????????#..............#?  #..........#?????
??????????????????????????#......???  ??????????????????????????#......#??  ????????#########..#???#?  #####????..#?????
??????????????????????????#......#??  ??????????????????????????#......#??  ????????????????#..#????  ##??###??..??????
??????????????????????????#......#??  ??????????????????????????#......#??  ????????#..........#????  .......#?..??????
```

**Transforms** (`go run ./cmd/maze-symmetry out/maze.gob > out/symmetry.txt`) work at passage-unit level: 98,910 interior passage
blocks with known state across 56 distinct maps, the reused groups merged. Each pair is tested under 8 dihedral elements about the
centre room × 25 lattice-preserving shifts (±4 cells, ±8 cells).

- Identity, pooled over 1,540 map pairs: 94,313 unit pairs, agreement 0.504, **kappa +0.002**.
- Best of 200 transforms per pair (1,422 pairs with n ≥ 30): the maximum kappa is 0.70 at n=40 (18533 vs 18560, rot90 with a shift), and
  1,415/1,422 pairs fall below 0.6. That is the spread expected from taking the best of 200 transforms at n≈35, so the test finds
  **no reuse under rotation, mirror or shift**. This includes the 911 map against every 823 map in centre-relative coordinates.

**The fixed part is the frame, not the maze.** We pooled cross-map agreement over pairs of _different_ maps by 1-cell distance
(`go run ./cmd/maze-reuseband out/maze.gob 1 > out/reuseband-1.txt`; unanimity in `go run ./cmd/maze-template out/maze.gob > out/template.txt`):

| d (823 maps)    | what                                         | cross-map kappa (G cells)                           | unanimous among cells seen by ≥2 maps |
| --------------- | -------------------------------------------- | --------------------------------------------------- | ------------------------------------- |
| ≤3              | exit                                         | –                                                   | 1.000                                 |
| 4–14            | around exit                                  | 0.69 (d 0–9, 470 pairs)                             | 0.58–0.81                             |
| 15–189, 210–389 | maze                                         | −0.05 … +0.05                                       | ≈0.60–0.67 (chance)                   |
| 195             | inner ring, inner wall                       | 0.23                                                | 0.70                                  |
| 196–200         | inner ring corridor                          | floor in every map                                  | 0.91 / 1.000 / 1.000 / 1.000 / 0.995  |
| 201             | inner ring, outer wall                       | 0.92                                                | 0.85                                  |
| 202             | –                                            | 0.02                                                | 0.67                                  |
| 390             | outer ring, inner wall                       | 0.12                                                | 0.62                                  |
| **391–405**     | outer ring corridor + outer wall + spawn rim | **0.91–1.00** (e.g. d=396: 14,583 pairs, all agree) | **0.976, then 1.000 for 392–405**     |

The 823 maps are a **disk**: no cell beyond d=405 was ever observed, all 141 observed cells at d=405 are walls, and the corners are void.
Each map is a freshly generated maze inside a fixed frame. The frame is the rim, the outer ring, the inner ring corridor and most of the
inner ring's outer wall.

## 2. Within-map symmetry: none

From `out/symmetry.txt` (unit level, pooled over 56 maps; a unit mapped onto itself is skipped):

| element (shift 0) | unit pairs    | agreement     | kappa           |
| ----------------- | ------------- | ------------- | --------------- |
| mirrorX           | 9,224         | 0.509         | +0.012          |
| mirrorY           | 8,364         | 0.494         | −0.025          |
| rot180            | 3,722         | 0.513         | +0.011          |
| rot90 / rot270    | 3,255         | 0.507         | +0.011          |
| diag / antidiag   | 6,990 / 6,118 | 0.510 / 0.496 | +0.009 / −0.018 |

Over all 199 element×shift combinations, kappa stays between −0.044 and +0.049. The positive values come from small shifts,
for example id(−2,−2) blocks at +0.040 on 68,849 pairs, which reflects correlation between neighbouring passages rather than symmetry.
**Polar k-fold** (cell level, rotation by 1–359°): agreement has a median of 0.540 over angles. At 30/45/60/72/120/180° it is
0.536/0.541/0.536/0.538/0.546/0.543. The only peak is at 90° and 270° (0.634), where the lattice classes line up. At the unit level
rot90 shows nothing (kappa +0.011). **No sector or rotational structure.**

## 3. Lattice structure

The per-round interior check (`go run ./cmd/maze-lattice-rounds out/maze.gob > out/lattice-rounds.tsv`), summed over all 64 rounds:

| class       | observed cells | exceptions                                                                |
| ----------- | -------------- | ------------------------------------------------------------------------- |
| room (R)    | 188,652        | **207 walls (0.11%)**, in 20 rounds                                       |
| pillar (P)  | 152,514        | **21,598 floor (14.2%)**; per round 12.0% (18524) to 17.4% (18556-379431) |
| passage (G) | 348,962        | 232,990 floor (66.8%)                                                     |

- **The room exceptions are local phase-shifted patches, not noise.** 53 of them sit in 18567 at x 404–416, y 663–700 (d 252–292, angle ≈90°),
  where the corridors run on rows ≡0,1 instead of ≡3,0. 37 sit in 18539 at x 310–325, y 605–625.
  Of the 207, 48 lie at 85–95° and 35 at 265–275°, along the vertical axis through the centre
  (`go run ./cmd/maze-roomwalls out/maze.gob 18567`; raster: `go run ./cmd/maze-raster out/maze.gob 18567 396 660 428 704`).
- **The pillar rule is exact in one direction.** A pillar cell is floor only when both of its passage neighbours (horizontal and vertical) are floor:
  19,032/56,287 (33.8%) are floor then. Otherwise the rate is 41/29,286, 46/29,670 and 9/7,986 (≤0.2%) (`go run ./cmd/maze-pillars out/maze.gob`, `out/pillars.txt`).
  Fully observed pillar blocks: 6,699 all wall, about 1,250 per single-corner pattern, about 1,000 per half, 550 all floor, and only 7 with three floor cells.
  These are rounded corners and merged halls.
- **Passage cells:** a cell whose partner in the same line is floor is floor in 187,647/203,117 cases (92.4%). When the partner is a wall, 15,442/50,483 (30.6%).
- **By band** (`go run ./cmd/maze-blocks out/maze.gob 823`, `out/blocks-823.txt`; fully observed blocks):

| band                 | room floor    | pillar all-wall / mixed / floor | passage all-floor (n)           | mixed passage  |
| -------------------- | ------------- | ------------------------------- | ------------------------------- | -------------- |
| inner (<190)         | 7,077/7,080   | 1,012 / 1,492 / 85              | 0.757 (10,022)                  | 0.121          |
| inner ring (190–208) | 0.856         | 143 / 640 / 1,180               | 0.744                           | 0.216          |
| mid (208–384)        | 34,729/34,789 | 5,700 / 7,580 / 465             | 0.752 (50,188)                  | 0.126          |
| outer ring (384–400) | 0.840         | 295 / 1,902 / 5,370             | 0.786                           | 0.196          |
| rim (≥400)           | 5/118         | –                               | 0.074, with 93% of blocks mixed | lattice absent |

- **Orientation:** mid band, fully observed passage blocks all-floor: radial 0.757, oblique 0.748, tangential 0.752; H 0.751, V 0.754.
  On the passable/closed state (`out/passage.txt`): radial 19,082/34,247 = 0.557, tangential 18,827/35,920 = 0.524. The bias is small.
- **The openness estimate depends on the observation filter.** 75% of _fully observed_ passage blocks are open, but only 54% (53,489/98,910) of passages with a _decidable_ state. Fully observed blocks are biased toward open ones, and the true rate lies somewhere between.
- **Floor density by 20-cell band** (`go run ./cmd/maze-lattice out/maze.gob 823 20`, `out/lattice-823.txt`) is flat at 0.634–0.652 from d=20 to 379.
  The exceptions are the ring bands, 180–199 (0.816) and 380–399 (0.818). Ring corridors (1-cell bins): 197–199 and 392–394 are 100% floor; the wall lines at
  d=195 / 202 / 390 / 396 have floor fractions 0.20 / 0.20 / 0.17 / 0.24.
- **911 map:** same lattice phase (mid band: room 3,885/3,891 floor, pillar 58 floor out of 1,613 full blocks, passage all-floor 0.742; `out/blocks-911.txt`). Its inner ring was barely observed.

## 4. Local predictability: a prior beyond the cell rules adds almost nothing

### 4a. Passage held out from its own map (`go run ./cmd/maze-passage out/maze.gob`, `out/passage.txt`)

There are 98,910 interior passages with known state. Each target is masked from its own features, and the weights come from 8 folds by map.

| model                                    | accuracy      | log-loss (nats) |
| ---------------------------------------- | ------------- | --------------- |
| global open rate / map's own LOO rate    | 0.541 / 0.541 | 0.690 / 0.690   |
| band, band+orientation                   | 0.541         | 0.690           |
| rooms' other passages (dead-end feature) | 0.732         | 0.524           |
| straight-across passages                 | 0.775         | 0.542           |
| rooms + straight + parallel              | 0.773         | 0.478           |
| + adjacent pillar floor                  | **0.779**     | **0.468**       |

**These gains are mostly visibility, not generator structure.** A room whose other three passages are known closed has its target
open in 3,523/3,523 cases: we could only see into the room through that passage. When the straight-across passage is _unknown_, the target is open
in only 5,249/33,484 cases (15.7%). Known states show no straight-corridor tendency: across-open gives 0.584 and across-closed 0.677.
**Room degree** (33,825 rooms with all 4 passages known): 0 / 3,528 / 15,694 / 11,341 / 3,262 rooms with 0–4 open passages, against
1,504 / 7,086 / 12,516 / 9,826 / 2,893 expected under an independent binomial (p=0.541). So there are half as many dead ends as expected, though dead ends are also the
rooms we are least likely to see fully.

### 4b. The real test: at turn T, predict the cells first seen later (`go run ./cmd/maze-prior out/maze.gob 100 300`, `out/prior.txt`)

The model is a cell-level logistic regression with 8 folds by map, so rounds of a reused map share a fold. The models are:

- **lattice**: class × radial band, with 1-cell bins near the rings.
- **tmpl**: the majority label of the cell in _other_ maps.
- **cell**: the label of the 4 neighbours, the block mates, the passage cell in line and a pillar's two passage neighbours. This is what D18's rules use.
- **local**: cell plus passage context (rooms' other passages, straight-across).
- **full**: all of the above.

| T   | subset                               | n       | const           | lattice         | lat+tmpl        | lat+cell          | lat+local     | full              |
| --- | ------------------------------------ | ------- | --------------- | --------------- | --------------- | ----------------- | ------------- | ----------------- |
| 100 | all later-seen cells                 | 805,391 | 551,014 (0.684) | 662,466 (0.823) | 669,833 (0.832) | 663,572           | 663,556       | 669,366 (0.831)   |
| 100 | frontier (4-adjacent to known floor) | 6,332   | 0.567           | 5,091 (0.804)   | 5,269 (0.832)   | 5,413 (0.855)     | 5,380         | **5,594 (0.883)** |
| 100 | interior frontier                    | 3,132   | 0.445           | 2,271 (0.725)   | 2,271           | **2,618 (0.836)** | 2,585 (0.825) | 2,606 (0.832)     |
| 100 | interior frontier passages           | 1,715   | 978 (0.570)     | 978 (0.570)     | 978             | **1,318 (0.769)** | 1,285         | 1,307             |
| 100 | interior passage cells, any          | 302,043 | 0.665           | 0.665           | 0.665           | 0.669             | 0.669         | 0.669             |
| 300 | all later-seen cells                 | 563,227 | 0.685           | 463,273 (0.823) | 468,552 (0.832) | 465,276           | 465,287       | 469,426 (0.834)   |
| 300 | frontier                             | 10,027  | 0.552           | 7,828 (0.781)   | 8,018 (0.800)   | 8,501 (0.848)     | 8,482         | **8,682 (0.866)** |
| 300 | interior frontier                    | 6,412   | 0.477           | 4,698 (0.733)   | 4,697           | **5,362 (0.836)** | 5,341         | 5,337             |
| 300 | interior frontier passages           | 3,474   | 0.591           | 2,054 (0.591)   | 2,053           | **2,714 (0.781)** | 2,693         | 2,685             |

Log-loss at T=300, interior frontier: lattice 0.511, lat+cell 0.346, lat+local 0.345, full 0.342.

**Reading.**

1. **Lattice-only** gets 82% of all later-seen cells right, against 68% for the constant "floor". Rooms are 99.9% floor and pillars 85% wall.
2. **Neighbour rules** (D18-type) add about 11 points on the interior frontier, the cells a planner actually has to guess: +347 of 3,132 at T=100 and +664 of 6,412 at T=300. On frontier passages they add about 19 points.
3. **Learned passage context** (dead ends, straight corridors) adds **nothing on top**: −33 and −21 cells. Neither does band or orientation. Away from the frontier, an interior passage cell is a coin flip at the base rate (0.665 → 0.669).
4. **The cross-map template** adds +7,367 (T=100) and +5,279 (T=300) correct cells overall, all of them in the ring and rim frame. On the frontier it adds +178 (T=100) and +190 (T=300), and +181 at both T on top of the cell rules (full vs lat+cell). It adds 0 in the interior.

So a probabilistic prior would have helped only through (a) the cell rules the bot already had (D18), (b) a stored frame
template for rings and rim (about 2–3% more of the frontier right), and (c) map memory for 18511–18518 only.

## 5. Ring crossings (`go run ./cmd/maze-rings out/maze.gob > out/rings.txt`)

An opening is a floor component in the 4-cell band beyond a wall line that touches the corridor and the far edge; the corridor is excluded so it cannot merge openings.
Coverage counts 1° sectors with any observed cell on the wall line.

| wall (823 line)                       | covered sector-degrees (summed over rounds) | openings | per 360° observed |
| ------------------------------------- | ------------------------------------------- | -------- | ----------------- |
| inner ring, inner side (d=195)        | 704                                         | 104      | **53**            |
| inner ring, outer side (d=202)        | 780                                         | 73       | **34**            |
| outer ring, inner side (d=390)        | 2,139                                       | 562      | **95**            |
| outer ring, outer side to rim (d=396) | 3,123                                       | 1,293    | 149               |

- These rates are biased upward, because squads look at a wall where they cross it, but the order of magnitude is clear. **The ring walls are porous:**
  the inner ring is entered from the inside about once every 7° of observed wall.
- Spot check, 18559 x 588–616, y 362–390: the corridor runs at x≈604–609, with gaps on the inner side at y 363–364 and 375–376 and on the outer side at y 375–376 and 389–390.
  Row 375–376 crosses both walls in a straight line (`go run ./cmd/maze-raster out/maze.gob 18559 588 362 616 390`).
- **Angles are not regular.** Rayleigh R of k·angle for k = 6, 8, 10, 12, 16, 24, 36 is at most 0.20 (inner walls, n=73–104) and 0.09 (outer walls, n=562 and 1,293), close to noise. The exception is k=4: 0.31 on the inner side (n=104) and 0.16 on the outer, so openings cluster mildly near the axes.
  The same exact angles recur in different maps, for example 349.4° in 18517, 18541, 18559 and 18565, and 342.1° in 18517, 18559 and 18565. That points to a fixed set of candidate gap sites where lattice passages meet the circle.
- If the organisers' "about 3 direct spawn-to-centre paths per map" holds, the bottleneck is the maze between the rings, not the ring walls. The partial observations cannot count full paths.

## 6. Other structure

- **Fixed frame, fresh maze.** Every map shares the rim, the outer ring, the inner ring corridor, most of the inner ring's outer wall and the exit area (section 1 table). The maze between them is regenerated for each map.
  There are no repeated tiles larger than one lattice cell: kappa against any other map under any of the 200 transforms is at noise level.
- **Phase-shifted patches.** 207 room cells are walls, in about 20 rounds, concentrated near the vertical axis. These are local areas whose lattice is offset by one cell. A planner trusting the lattice rule there will call floor wall (section 3).
- **Spawn rim** (d ≥ 397): it is open ground with no lattice (93–98% of blocks mixed) and identical in every map. Because it is fixed, a stored rim map is exact.
