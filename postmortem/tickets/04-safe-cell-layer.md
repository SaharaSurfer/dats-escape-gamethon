# 04: Safe-cell layer

**What to build:** The model classifies cells by hatch risk and the viewer paints the classes permanently (not as a fading trail). Classes: walked; within 2 cells (a 5×5 square) of a fired hatch or teleport; on or within 2 of a ball lane with at least one observed end; exactly 3 from a known trap (the riskiest); a coin or cheese on the cell; a bag whose source is unknown (suspect). The live bot applies the lane rule only from lane ends or walls it has seen.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** model, viewer

**Source:** DECISIONS, Hatches and safe cells; TEST-IDEAS 3; research/trap-spacing/REPORT.md

- [ ] Each class is computed in the model from what was known that turn, with unit tests for the 5×5 square and the lane rule
- [ ] The viewer shows the classes with a toggle and a legend, and they survive scrubbing
- [ ] On a recorded round, no hatch fires on a first entry into a cell the layer marked safe by the square or lane rule
- [ ] The planner's behaviour is unchanged by this ticket
