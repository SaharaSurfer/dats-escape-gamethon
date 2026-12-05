# Zones and seams

## Ownership

| Zone   | Owns                          | Builds                                                                         |
| ------ | ----------------------------- | ------------------------------------------------------------------------------ |
| bot    | `bot/`                        | API client, round loop, planner, presets, recorder, live stream and control    |
| model  | `model/`, `game/`, `RULES.md` | Generated game types, world memory, `Step` prediction, checker, replay harness |
| viewer | `viewer/`                     | Live and recorded rounds, bot selector, preset buttons, score and timing       |

Shared, edited only under reservation: `contracts/`, `go.mod`, `go.sum`, `devenv.nix`, `devenv.yaml`, `.golangci.yml`, `.gitignore`, `AGENTS.md`, `ZONES.md`, `GLOSSARY.md`, `KICKOFF.md`. Any zone may add an open question to `RULES.md` under reservation.

Generated code (`game/`, TypeScript types in `viewer/`) comes from `go generate ./...`. Change the source, regenerate, and commit the regenerated files with it, including those in other zones; generation is deterministic, so two zones regenerating the same source produce the same files. Generated files are rebuilt, never edited.

## Machines

- **Bot machine:** the bot owner's laptop. It runs the live bots and the mail hub, and holds `.game-token`, so a bot started anywhere else cannot play.
- **Viewer machine:** runs the viewer's dev server. Every teammate's browser loads the viewer from it and connects to the live bots on the bot machine.
- All machines reach each other over Tailscale.
- Each machine starts only its own devenv processes: `devenv up swarmail bot-test` on the bot machine once `bin/bot-test` is built (plus `bot-final` during the finals), `devenv up viewer` on the viewer machine.

## Zone rules

### bot

- **Live bots.** At most two: the test bot on the test server runs the newest code; the final bot on the final server runs the binary built from the `final` branch. One live bot per server, always.
- **The game adapter.** `bot/game.go` holds everything specific to the game's API; the round loop, recorder and live stream stay the same from game to game.
- **Deploy** in two steps: build with `nice go build -o bin/bot-test ./bot` while the test bot keeps playing, then call the devenv MCP's `restart_process` on `bot-test`. The restart only swaps binaries, and a failed build leaves the live bot playing. Deploy between rounds. Deploy mid-round only when the live bot is broken or the fix is worth more than the turns lost while it restarts. In past events a restarted bot resumed its round without registering again; confirm this on the test server and record it in `RULES.md`.
- **Others' changes.** When mail says a change the live bot uses has landed, deploy it at the next round boundary; an urgent fix follows the mid-round rule above.
- **Promotion** is your human's call. When they make it, build the `final` revision from a separate checkout of it (`go -C <checkout> build -o "$PWD/bin/bot-final" ./bot`) and restart `bot-final`.
- **The hot path** is receive state, plan, send moves. Everything else (recording, live stream) happens after the moves are sent.
- **Planner budget.** Plan until the server's time-to-next-turn (or, without one, the measured ping) leaves just enough to send; then send the best plan so far.
- **Shared CPU.** Run builds, tests and `devenv test` under `nice`: live bots share this machine's cores.
- **Presets** live in `bot/presets.json`; the bot re-reads it on every `set_preset`, so a new or tuned preset needs no deploy.
- **One working copy.** Both live bots run from the repo root. The final bot reads the same `bot/presets.json` as the test bot, so it sees presets written for newer code: a knob its build doesn't know reads as zero. Both write to `recordings/`, told apart by the server prefix of each file name. A restart mid-round starts a new recording for the rest of that round.

### model

- **`RULES.md`** is yours: the rules in our own words, constants, findings from the server, and open questions with their answers.
- **The checker** replays recordings through `Step` and reports where prediction and server disagree. Fix the largest mismatch first rather than chase an exact clone.
- **The replay harness** runs the planner over recordings and reports, per turn, what it chooses, how long it takes, and where it differs from the recorded bot. Planner changes are tested here before a deploy.

### viewer

- **Synchronized.** Live mode follows the live stream, so every teammate sees the same turn. Scrolling back and the camera are local to each browser.
- **Bot selector.** Switch between the test bot's and the final bot's view. The final bot's view carries a red banner and confirms before a preset switch.
- **Preset buttons** are open to everyone: last press wins, and every viewer shows the active preset and who set it.
- **Rounds list.** Every recording with its score and bot revision: the evidence for a promotion.

## Seams

A **seam** is a contract one zone provides and another consumes. Each lives in exactly one place; consumers read it there instead of copying it.

| Seam                    | Provider | Consumers     | Lives in                                         |
| ----------------------- | -------- | ------------- | ------------------------------------------------ |
| Game types              | model    | bot, viewer   | `contracts/openapi.json`, generated into `game/` |
| World and `Step`        | model    | bot           | `model/`                                         |
| Recording               | bot      | model, viewer | `contracts/`                                     |
| Live stream and control | bot      | viewer        | `contracts/`                                     |
| Planner                 | bot      | model         | `bot/`                                           |

- **Game types.** The organisers' OpenAPI spec is the source of truth. When they change it mid-event, model downloads the new one, regenerates and mails consumers what changed. When the organisers publish no spec, model writes the types in `game/` by hand from `contracts/rules-source.md`, and they are edited like any other code.
- **World and `Step`.** The world merges each game state into a memory of everything seen so far, so the bot remembers what the latest game state no longer shows. `Step(world, moves, rng)` predicts the next turn: pure, deterministic for a given `rng`, and fast, since the planner calls it thousands of times per turn. `moves` are ours; `Step` predicts every other actor itself: NPCs by their rules in `RULES.md`, enemies by a policy fitted to what recordings show them doing, and whatever is uncertain drawn from `rng`. Different seeds give different futures, so the planner can weigh what others might do. The world memory keeps the history those predictions need.
- **Recording.** A header line (bot revision, server, round start), then one JSON line per turn: the raw game state, the moves we sent, the planner's debug output, the active preset, and timings (when the state arrived, planning time, send time). Files go to `recordings/`, one per round, gitignored. The bot serves the folder read-only over HTTP, so other machines fetch recordings from it.
- **Planner.** `Plan(world, preset, budget)` returns moves and debug output. No network inside and it stops when the time budget runs out, so the round loop and the replay harness call the same code.
- **Live stream and control.** A WebSocket on the live bot. The bot sends each recording line as it is written; a viewer that falls behind skips to the newest line. The viewer sends commands such as `set_preset` with a preset name and the sender. Recording and live stream share one format, so the viewer has one code path. TypeScript types for `contracts/` Go structs are generated with tygo.

## Changing a seam

1. Mail every consumer a proposal: the change and why.
2. Wait for each consumer's ack. Their objections win over your convenience; settle them in the thread.
3. Reserve the seam's files, make the change on the provider side, and keep `devenv test` green.
4. Mail consumers that it landed. Each consumer updates its own zone.

An additive change (a new optional field, a new command) skips steps 1 and 2: make it, then mail consumers that it landed.
