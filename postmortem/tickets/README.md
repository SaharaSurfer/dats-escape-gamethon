# Tickets

The work in [BACKLOG.md](../BACKLOG.md), cut into tickets on 2026-12-14. Each ticket is one file and can be checked on its own. A ticket is ready when everything in "Blocked by" is done. Paths to documents in the "Source" lines are relative to `postmortem/` (TEST-IDEAS is in `docs/`).

Reviewed against the fresh maps of test rounds 241 on (18782–18793) on 2026-12-16: 22, 28, 29 and 30 carry the new numbers, 29 is held because no map has repeated since, and 31 is new. The other open tickets do not depend on the map and were not rechecked.

Held, with no ticket: a geared group and scouts, offensive fighting, the stall tax, retraining map beliefs between rounds, the exit door cells.

| #                                  | Ticket                                                   | Blocked by | Area               | State   |
| ---------------------------------- | -------------------------------------------------------- | ---------- | ------------------ | ------- |
| [01](01-serve-recordings-only.md)  | Bot serves recordings without playing                    | none       | bot                | done    |
| [02](02-sim-clock.md)              | Simulator deadline in simulated time                     | none       | simulator          | done    |
| [03](03-sim-rounds-in-viewer.md)   | Simulated rounds play in the viewer                      | 01         | simulator, viewer  | done    |
| [04](04-safe-cell-layer.md)        | Safe-cell layer                                          | none       | model, viewer      | done    |
| [05](05-ball-lines-kept.md)        | Ball lines kept all round, with a lane layer             | none       | model, viewer      | done    |
| [06](06-dense-numbers.md)          | Dense numbers from a recording, with a scoreboard        | none       | model, viewer      | done    |
| [07](07-sim-dense-numbers.md)      | Simulator reports the same dense numbers                 | 03, 06     | simulator          | done    |
| [08](08-paired-runner.md)          | Paired runner                                            | 02, 07     | simulator          | done    |
| [09](09-hold-and-look.md)          | "Hold and look" button                                   | none       | bot, viewer        | ready   |
| [10](10-preset-recall-criteria.md) | Preset survives a restart; recall criteria in the preset | none       | bot, viewer        | ready   |
| [11](11-predicted-map.md)          | Predicted map with a belief layer                        | none       | model, viewer      | done    |
| [12](12-sim-realism.md)            | Simulator realism                                        | 02         | simulator          | done    |
| [13](13-dense-field.md)            | Dense distance field (prefactor)                         | none       | bot                | done    |
| [14](14-cell-prices.md)            | Cell prices from the predicted map and hatch zones       | 04, 11, 13 | bot                | merged  |
| [15](15-ball-schedule.md)          | Ball schedule in time                                    | 05, 13     | bot                | dropped |
| [16](16-leader-search.md)          | Space-time leader search with reservations               | 14         | bot                | dropped |
| [17](17-trail-slots.md)            | Members on trail slots                                   | none       | bot                | ready   |
| [18](18-enemy-walked.md)           | Enemy walked cells and inferred teleports                | none       | bot, model         | done    |
| [19](19-teleport-recharge.md)      | No command on a recharging teleport                      | none       | bot                | done    |
| [20](20-teleport-policy.md)        | Teleport policy                                          | 17, 18, 19 | bot                | done    |
| [21](21-round-logic.md)            | Round logic                                              | 10         | bot                | ready   |
| [22](22-spawn-rim.md)              | Spawn and rim rules                                      | none       | bot                | done    |
| [23](23-eating.md)                 | Eating thresholds                                        | none       | bot                | done    |
| [24](24-loot-value.md)             | Loot value                                               | none       | bot                | ready   |
| [25](25-defensive-fighting.md)     | Defensive fighting                                       | none       | bot                | done    |
| [26](26-sim-vs-recordings.md)      | Simulator checked against recordings                     | 07, 12     | simulator          | ready   |
| [27](27-sim-opponents.md)          | Simulator opponents                                      | 12         | simulator          | done    |
| [28](28-exit-chain.md)             | Repeat a mate's teleport chain to the exit               | none       | bot, model         | done    |
| [29](29-map-memory.md)             | Map memory as a test preset                              | none       | bot, model, viewer | held    |
| [30](30-ring-corridor.md)          | Walk the inner ring to find the long corridor in         | none       | bot                | ready   |
| [31](31-stay-inside-ring-2.md)     | Stay inside ring 2                                       | none       | bot                | done    |
