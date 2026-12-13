# 30: Walk the inner ring to find the long corridor in

**What to build:** A squad that reaches the inner ring goes round it, looking inwards at each opening, and takes the opening whose visible corridor runs farthest towards the exit, instead of entering at the first one. While it circles it stays in the ring corridor, where hatches are rare (1.0 per 1,000 floor cells against 4.7 inside it). The viewer marks the opening chosen and the length seen through it.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** bot

**Source:** the human's idea, 2026-12-14, after rounds where mice entered near the exit and retreated (18651, 18653, 18654). Not tested on recordings.

- [ ] Before coding, the recordings show how far a mouse on the inner ring sees inwards through each opening, and how often the farthest-seen opening leads to the exit
- [ ] On the inner ring with two openings in sight, the squad takes the one with the longer visible corridor inwards (unit test)
- [ ] The squad stops circling and enters after a full lap, or when the turns left only just cover the way in
- [ ] On the bench, evacuations do not fall, by the paired runner
