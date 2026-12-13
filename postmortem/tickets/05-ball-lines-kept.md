# 05: Ball lines kept all round, with a lane layer

**What to build:** The model keeps every ball line seen in the round until the round ends, with which ends were observed, the period when known, and the cells the ball covers next turn. Cells a ball rolled over are known floor. The viewer draws the lanes. The planner still uses what it uses today.

**Blocked by:** None (can start immediately)

**Status:** done (qtsszyll); browser checks and ~63 ambiguous crushes left

**Area:** model, viewer

**Source:** DECISIONS, Balls; README 2, Balls

- [ ] A lane seen once is still in the model and on screen at the last turn
- [ ] Observed and unobserved ends are drawn differently
- [x] For a lane with a known schedule the predicted cells match the next recorded frame on a recorded round
- [ ] The planner's behaviour is unchanged by this ticket
- [ ] A ball crush is not recorded as a hatch when the state carries no ball event. Found by ticket 04: on the recordings the model holds 314 hatches the team logs do not confirm, and the safe-cell layer draws trap squares around them
