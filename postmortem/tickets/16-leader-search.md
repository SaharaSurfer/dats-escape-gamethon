# 16: Space-time leader search with reservations

**What to build:** The leader plans in space and time over a window of about 8–12 turns, with up to its speed in steps per turn, a terminal cost from the distance field, and a table of reserved end cells that includes mice standing still. It keeps its frontier unless a new one is about 8 cells better; when vision reveals the target before arrival, the commitment passes to the best frontier near it. Cells of a back-and-forth loop are banned for a while. Its command is cut at the first unknown cell that is probably a wall. The committed frontier and the reason for each change show as marks in the viewer. Members still follow as today.

**Blocked by:** 14 (Cell prices from the predicted map and hatch zones); 15 (Ball schedule in time)

**Status:** ready-for-agent

**Area:** bot

**Source:** README 4, Pathfinder (redesign 4–5); DECISIONS, Navigation; research/pathfinder (prototype)

- [ ] Planning stays within a hard budget of about 100 ms per turn
- [ ] On the bench: fewer turns with no move, fewer moves cut by walls, and fewer turns to ring 2 than the previous build
- [ ] The commit margin and loop ban are preset values
- [ ] The frontier re-targeting rules this replaces are deleted
