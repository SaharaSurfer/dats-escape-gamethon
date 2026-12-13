# 14: Cell prices from the predicted map and hatch zones

**What to build:** The planner prices an unknown cell by its probability of being floor and a known-floor cell by its hatch risk: 0 on walked cells and in the safe squares and lane zones, 0.2% under a coin or cheese, 2.0% at exactly 3 from a known trap, 1.5% elsewhere. A mate's cells of the same turn count as walked when the mate reaches them at an earlier step. A bag of unknown source counts as a hatch, and only a mouse above 50 HP or wearing a cap steps on it. This replaces the wall-guess costs; the hard rule for pinched cells stays.

**Blocked by:** 04 (Safe-cell layer); 11 (Predicted map with a belief layer); 13 (Dense distance field (prefactor))

**Status:** merged (llnnloxt), not deployed; bench by the paired runner pending

**Area:** bot

**Source:** README 4; DECISIONS, Hatches and safe cells

- [x] The old wall-guess costs are deleted
- [x] The price values live in the preset
- [ ] On the bench, hatch hits per new cell and wall-cut moves fall against the previous build, by the paired runner
- [x] A mouse at 50 HP or less without a cap does not step on a suspect bag (unit test)
