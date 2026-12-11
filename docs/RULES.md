# Snake 3D demo

## Access and timing

Use `POST /api/move` with the team credential in the `X-Auth-Token` header. Send `{"snakes":[]}` to observe. To steer, send a snake ID and a signed unit vector per command. A later command can replace one issued in the same tick. The server ignores a malformed individual command and processes valid ones. Read the game's turn number and remaining milliseconds from the response. The published tick is one second and can change. Fetch the round schedule from `GET /api/rounds`. [Organisers' API](../contracts/openapi.yml)

On 11 December 2026 both ModelZone and BotZone observed HTTP 200 on `games.datsteam.dev`. At turn 3280 the bot saw three stationary length-one snakes, a 180 × 180 × 60 map and a 60-second respawn timeout. On the same check `games-test.datsteam.dev` returned HTTP 400 with error code 23 and reported no active or upcoming game. These are observations of this demo round. Read sizes, timers and snake counts from each state.

During training round `snake3d-open-training-4353`, BotZone measured warm request round trips of 50–1000 ms, with a median around 400 ms. The move receipt contains the turn that actually received the command. In the first recording the move issued on observation 3499 arrived on turn 3500, so all three heads were still stationary on observation 3500. The command issued and received on 3500 took effect by observation 3501. Compare turn numbers before attributing a missed move to physics. The bot spaced requests 350 ms apart; the organisers did not specify a rate limit in the available sources. The bot reported 332 points and zero deaths by turn 3538.

## Movement, visibility and scoring

- Coordinates start at zero and end one cell before the reported size on each axis. A new snake stays still until steered, then moves one cell per tick. Its ID survives respawn. Geometry starts with the head. Longer snakes can turn through a right angle or continue straight.
- All snakes move before collision resolution. The body follows the previous head. Eating any food keeps the old tail for one extra cell. If the head hits an occupied body, the moving snake dies. It also dies on leaving the board or hitting a fence. The struck fence cell disappears.
- Dead snakes disappear and later respawn in a random cell at length one. The rules give a 10% team score penalty for a death. Read the respawn timer from the response.
- A snake sees its 30-cell sector and all adjacent sectors, including diagonals. World memory keeps food and fence sightings beyond known visibility. Inside the sectors visible from a current head, each new observation replaces prior sightings.
- Food nearer the centre is worth more. Normal food keeps its spawn value. Gold is worth ten times normal and stops spawning after setup. Suspicious food hides its sign and value behind zero points. Its multiplier ranges from −5 to +5, excluding −1, 0 and +1. Special food is also listed in the ordinary food array. Multiple eaters split the points. Prices increase at each tenth of the round.

[Organisers' rule text, pages 2–6](../contracts/rules-source.md)

## Open questions

- **OQ1.** Are positive and negative suspicious-food multipliers equally likely? The rules give the possible outcomes but no probabilities. Until measured, the bot planner assumes zero expected points and skips suspicious food. The snake still grows on consumption.
- **OQ2.** If two heads arrive on the same food in the same tick, which snakes survive? The rules specify shared points and collision handling but leave their interaction unclear. For now `model.Step` predicts both heads die. `model.Check` checks body and movement on surviving snakes and leaves this outcome for a recording or organiser clarification.
