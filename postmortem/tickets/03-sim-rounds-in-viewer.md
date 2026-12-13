# 03: Simulated rounds play in the viewer

**What to build:** The simulator can write a recording in our recording format: the state each mouse squad would receive, the moves, and the planner's debug output. The viewer plays it like a live round. The traps the mice cannot see (hatches, teleports, ball lanes) are carried as an extra layer the viewer can show or hide.

**Blocked by:** 01 (Bot serves recordings without playing)

**Status:** done (tzpuvmvq); browser checks left to our human

**Area:** simulator, viewer

**Source:** BACKLOG A1

- [ ] A simulated round written with one flag appears in the viewer's round list and plays from the first to the last turn
- [ ] Planner debug marks and notes show as they do for a live round
- [ ] A toggle shows the hidden traps; with it off the view matches what the bot knew
- [x] The recording format stays one format for live and simulated rounds
