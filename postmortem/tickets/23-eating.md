# 23: Eating thresholds

**What to build:** A mouse with cheese eats at 75 HP or less before stepping onto unproven ground or before crossing a ball line, and at 50 HP or less anywhere. It never eats on a ball's line. This replaces healing to full (D16). To confirm first: that eating takes the mouse's turn.

**Blocked by:** None (can start immediately)

**Status:** done (urstlkuz); bench box waits for the paired runner

**Area:** bot

**Source:** DECISIONS, Healing; README 3 (15 deaths with unused cheese)

- [x] Thresholds are preset values
- [x] Unit tests for each case, including not eating on a ball line
- [x] The finding on whether eating takes the turn is recorded in the rules document
- [ ] On the bench, deaths with unused cheese fall
