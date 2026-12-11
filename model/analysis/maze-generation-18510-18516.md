# What the recordings reveal about the maze generator

**The test server reused terrain across several arena IDs. It also changed layout and size.** The most economical working model is a reusable layout for a given arena setup, with rooms on a four-cell lattice, loops in the maze, concentric ring corridors and numbered spawn rooms near the rim. A saved map, a stable seed, and deterministic generation from configuration can all reproduce the same observations. The recordings reveal the finished terrain; they do not record a seed or carving order.

## Predict a new round from the previous rounds

We replayed 42 recording fragments chronologically, grouped by the full arena ID. For each coordinate, the first visible `cells` or `walls` entry supplies the label. Unknown space contributes nothing. There were no conflicting labels within any of the eight arenas in this sample. Comparisons below use the union of **earlier** arenas before adding the current arena. Repeated observations of a cell during one arena count once.

| Test                                                        | Result                                                                                                                                                                                                                                       |
| ----------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Arenas 18510–18515, including the two different 18514 IDs   | All 11,632 coordinate comparisons with earlier arenas agreed. The shorter 18514 recording had no overlap and contributes no identity evidence.                                                                                               |
| Interior passages alone, omitting room cores and ring bands | At 185 of 185 overlapping held-out passage blocks, the earlier coordinate predicted the label. A majority prediction by passage orientation and radial band got 95 right. This guards against mistaking a common grid for an identical maze. |
| 18516 through result 209                                    | 122 agreed and 73 disagreed out of 195. The first six overlapping coordinates appeared at turn 66; two contradicted the old map, including [26,328], formerly wall, now floor.                                                               |
| Shift the old map by the measured centre displacement       | Looking up old terrain at new coordinates plus [44,44] still gave 346 conflicts out of 959 on the southeastern patch, and 44 out of 108 on the northwestern patch.                                                                           |

A round ID change alone is a poor reason to discard the possibility of reuse. Matching dimensions alone also cannot establish identity: only one layout size transition was observed. In a new round, compare actual wall and floor sightings at distinctive old passages before using an old atlas as a routing hint. A contradiction should take precedence over a historical guess.

## Predict the outer ring and the spawns

BotZone identified the wire field `size` and independently found numbered spawn rooms in the server log. The older explicit dimensions are 911×911 and the new map is 823×823. The geometric centre is half of `size - 1` on each axis. Both square maps fit a patrol radius **18 cells inside that centre-to-edge distance**.

| Geometry                                | Verification                                                                                                                                                                                                                |
| --------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Old centre (455,455), radius 437        | All 7,164 observed cell/arena pairs at radii [436,438) were floor through 18515. In 18516 the same coordinates yielded 71 floor and 49 wall.                                                                                |
| New centre (411,411), radius 393        | Fitting the northwestern patch alone recovered this centre and radius. The band [392,394) held 422 floor cells out of 422 there. On the separate southeastern arc, 420 of 420 were floor; adjacent bands did contain walls. |
| Later observations, kept out of the fit | In 18516 turns 210–355, another 353 **newly revealed** cells in the predicted band were all floor.                                                                                                                          |

The rules describe a second ring roughly halfway to the centre. The recordings here do not establish its exact radius. The outer-ring fit also does not verify the exact evacuation tiles. The checker uses the published central-exit rule and state dimensions. [Rules and open question OQ2](../../docs/RULES.md)

**Spawn room numbers encode angle.** Taking east as 0° and increasing clockwise, `0.9° × room ID` predicted the boundary positions of nine distinct 18516 rooms on two remote arcs to within 0.41°. For example, room 77 was at 69.46° (prediction 69.30°) and room 222 was at 200.08° (199.80°). An independent respawn observation puts the centroid of five mice in room 225 at 202.45° (202.50° predicted). The older maps fit a smaller step of about 0.72°; room 377 recurs at [458,15] in 18512 and 18515. These observations support near-uniform angular placement with a size- or configuration-dependent step. The total number of rooms is unconfirmed. [18516 team log](http://100.111.254.116:8081/recordings/test-18516-6b9e20.logs.jsonl)

## What kind of maze can produce the interior?

**The phase of the lattice survived the size change.** Room cells have both coordinates 0 or 3 modulo 4. Pillar cells have both 1 or 2 modulo 4. On 18516, take cells at 0.58–0.90 of the fitted outer-ring radius to stay between the rings. Through turn 209 all 56 observed room cells were floor and all 40 pillar cells wall. On new cells revealed in turns 210–355 the room prediction held for 353/353; 251/291 pillar cells were walls. In the peripheral band (0.90–1.05, first window), 580/1,036 observed pillar cells were floor. A soft tile-specific pillar cost accounts for these exceptions. The complete interiors of neighbouring blocks can differ even within one 2×2 gate: in 18513, in the radial band 255–385, 89 of 767 fully observed passage blocks contained two wall and two floor cells. Simple uniform 2× upscaling does not explain that detail.

**A fully observed interior loop rules out a finished spanning tree.** In 18515, by result 740, every cell at x=167–172 and y=351–360 had been seen. The following raster uses `.` for floor and `#` for wall. It lies about 300 cells from the old centre, away from both rings. [Recording with the loop](http://100.111.254.116:8081/recordings/test-20261211-181011-18515-c97240.jsonl)

```text
......
......
..##..
..##..
..##..
..##..
..##..
..##..
......
......
```

This forms a cycle even on the **room graph**: six complete 2×2 rooms, with six open passages around the central wall. In 18516 an independent example around rooms [500,768] and [504,772] includes three confirmed central wall cells. Prim, Kruskal or a depth-first backtracker used solely to carve a perfect maze produce a tree. A generator using one of these as its first step would require later changes to account for the observed loops. [Prim and Kruskal as maze generators](https://weblog.jamisbuck.org/2011/1/10/maze-generation-prim-s-algorithm)

Two more specific candidates have testable local constraints:

- A fixed-orientation **Binary Tree** carver gives each interior room an opening in one of two preferred directions. In 18513 we observed rooms with just one open side facing each of the four directions: east at [736,632], south at [720,640], west at [720,636] and north at [756,656]. No single pair works everywhere, even if a later stage only adds openings. [Binary Tree algorithm](https://weblog.jamisbuck.org/2011/2/1/maze-generation-binary-tree-algorithm)
- **Sidewinder** permits one upstream opening per horizontal run. In 18511 we found adjacent rooms in the same run with two distinct upstream links, with counterexamples for all four possible orientations. Extra carving or local overrides could create those links. [Sidewinder algorithm](https://weblog.jamisbuck.org/2011/2/3/maze-generation-sidewinder-algorithm)

The evidence supports loops, repeated layouts and special circular geometry. It does not choose between a maze carved as a tree then opened up, a generator that creates cycles directly, or stored templates. To distinguish size-determinism from selecting a template, the next discriminating observation is another map **of a previously seen size** with contradictory confirmed interior passages. Different sizes already contradicted each other.

## Reproduce the coordinate and ring checks

Run `bun model/analysis/maze-audit.mjs recordings/test-20261211-*.jsonl` over the dated game recordings, excluding team logs. The script prints unique observed cells, chronological agreements and contradictions, and counts in each fitted ring band. For the original snapshot use 18510–18515 plus the first two 18516 fragments through frame 209; later confirmations above use frames 210–355. Counts refer to what the mice could see and therefore favour reachable cells. [Recording index](http://100.111.254.116:8081/recordings/)
