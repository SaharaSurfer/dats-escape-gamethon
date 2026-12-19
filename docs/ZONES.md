# Zones and seams

## Ownership

| Zone   | Owns                               | Builds                                                                                                  |
| ------ | ---------------------------------- | ------------------------------------------------------------------------------------------------------- |
| bot    | `bot/`, `docs/DOCTRINE.md`         | API client, round loop, planner, presets, recorder, live stream and control, doctrine                   |
| model  | `model/`, `game/`, `docs/RULES.md` | Generated game types, world memory, `Step` prediction, `Check`, checker, replay harness, round analysis |
| viewer | `viewer/`                          | Live and recorded rounds, bot selector, preset and stage controls, planner debug, alarms, rounds list   |

Shared, edited only under reservation: `contracts/`, `go.mod`, `go.sum`, `devenv.nix`, `devenv.yaml`, `.golangci.yml`, `.gitignore`, `AGENTS.md`, and every file in `docs/` except `RULES.md` and `DOCTRINE.md`. Any zone may add an open question to `docs/RULES.md` under reservation. Any zone may edit `bot/presets.json` when its human tunes a preset ([PLAYBOOK.md](PLAYBOOK.md), Presets).

Generated code (`game/`, TypeScript types in `viewer/`) comes from `go generate ./...`. Change the source, regenerate, and commit the regenerated files with it, including those in other zones; generation is deterministic, so two zones regenerating the same source produce the same files. Generated files are rebuilt, never edited.

## Zone rules

### bot

- **Live bots.** At most two, the test bot and the final bot; the final bot runs the binary built from the `final` branch.
- **The game adapter.** `bot/game.go` holds everything specific to the game's API; the round loop, recorder and live stream stay the same from game to game.
- **Deploy** in two steps: build with `nice go build -o bin/bot-test ./bot` while the test bot keeps playing, then call the devenv MCP's `restart_process` on `bot-test`. The restart only swaps binaries, and a failed build leaves the live bot playing. Deploy between rounds. Deploy mid-round only when the live bot is broken or the fix is worth more than the turns lost while it restarts. In past events a restarted bot resumed its round without registering again; confirm this on the test server and record it in `docs/RULES.md`.
- **Others' changes.** When mail says a change the live bot uses has landed, deploy it at the next round boundary; an urgent fix follows the mid-round rule above.
- **Promotion** is your human's call. When they make it, build the `final` revision from a separate checkout of it (`go -C <checkout> build -o "$PWD/bin/bot-final" ./bot`) and restart `bot-final`. During the finals block, restart it only between final rounds.
- **The hot path** is receive state, plan, send moves. Everything else (`Check`, recording, live stream) happens after the moves are sent.
- **`docs/DOCTRINE.md`** is yours; how entries arrive and retire is in the file.
- **Planner budget.** Plan until the server's time-to-next-turn (or, without one, the measured ping) leaves just enough to send; then send the best plan so far.
- **Turn timing.** Take the turn period from the rules and learn only its offset: each game state votes for when the next turn starts (arrival, minus half the measured round trip, plus the server's time-to-next-turn), and the median of the last 15 votes, modulo the period, wins. Wake a fixed margin after each turn starts, and cap every sleep at one period plus that margin. When a game state repeats a turn number we already played, fetch again shortly without planning or sending. Between rounds (no turn, or a turn number that drops), drop the votes. Every refetch counts against the server's rate limit.
- **New command shapes** (a new action, a longer path, a new field) are tried on the test server before the planner relies on them; mail model what the server did, for `docs/RULES.md`.
- **Shared CPU.** Run builds, tests and `devenv test` under `nice`: live bots share this machine's cores.
- **Restarts.** `bot-test` and `bot-final` restart when they crash. Each live bot saves its active preset and stage to a gitignored file per server on every switch, and restores them on start.
- **One working copy.** Both live bots run from the repo root. Both read `bot/presets.json`, re-read on every `set_preset`, so a new or tuned preset needs no deploy. The final bot thus sees presets written for newer code: it refuses one that names a term or condition its build lacks, and keeps playing its current preset. Both write to `recordings/`, told apart by the server prefix of each file name. A restart mid-round starts a new recording for the rest of that round.
- **Watching recordings without playing.** `devenv up bot-recordings viewer` (or `go run ./bot -play=false -addr :8083` from the repo root) starts a bot that serves `recordings/` and the presets on port 8083, joins no round and needs no `.game-token`; `-recordings <dir>` points it at another folder. The viewer falls back to it when no live bot answers; pick a round from the rounds list (the round button, or `R`).

### model

- **`docs/RULES.md`** is yours: the rules in our own words, constants, findings from the server, and open questions with their answers. Your human relays the event channel: record each balance or API change there and mail the zones it affects.
- **The checker** runs `Check` over recordings and reports, per `Step` rule, how often prediction and server disagree. Fix the largest mismatch first rather than chase an exact clone.
- **Drift** comes before your other work. When the viewer's drift alarm fires, or the checker shows a rule that held in earlier rounds now missing, the organisers changed the game: find what changed from the mismatches, record it in `docs/RULES.md` with the round it first showed in, fix `Step`, and mail the zones it affects.
- **The replay harness** runs the planner over recordings and reports, per turn, what it chooses, how long it takes, and where it differs from the recorded bot. Planner changes are tested here before a deploy.
- **Round analysis** reports, per recording, the round stats agreed at kickoff (where the round won and lost points) and the mismatch rate per `Step` rule. The humans rank the next work from it, and the viewer's rounds list shows it.

### viewer

- **Synchronized.** Live mode follows the live stream, so every teammate sees the same turn. Scrolling back and the camera are local to each browser.
- **Bot selector.** Switch between the test bot's and the final bot's view. The final bot's view carries a red banner and confirms before a preset switch.
- **Preset buttons** are open to everyone: last press wins, and every viewer shows the active preset and who set it. Once presets have stages, the viewer also shows the active stage with its exit condition's progress (`gather: 9/12 soldiers`) and offers jump-to-stage.
- **Alarms.** Every viewer raises the silence alarm when a live bot's stream goes quiet for several turns, and the drift alarm when a `Step` rule that rarely mismatched in earlier rounds starts mismatching often.
- **Build order** after kickoff: the planner's debug output (the note as a text panel, marks and HUD on the map), the rounds list, a timing chart (planning time against budget) with a strip of per-turn health (on time, refetched, missed), then each turn's mismatches and the drift alarm.
- **Rounds list.** Every recording with its score, round stats, mismatch rate and bot revision: the evidence for a promotion.

## Seams

A **seam** is a contract one zone provides and another consumes. Each lives in exactly one place.

| Seam                    | Provider | Consumers     | Lives in                                        |
| ----------------------- | -------- | ------------- | ----------------------------------------------- |
| Game types              | model    | bot, viewer   | `contracts/openapi.yml`, generated into `game/` |
| World and `Step`        | model    | bot           | `model/`                                        |
| Recording               | bot      | model, viewer | `contracts/`                                    |
| Live stream and control | bot      | viewer        | `contracts/`                                    |
| Planner                 | bot      | model         | `bot/`                                          |
| Presets                 | bot      | viewer        | `bot/presets.json`                              |

- **Game types.** The organisers' OpenAPI spec is the source of truth. When they change it mid-event, model downloads the new one, regenerates and mails consumers what changed. When the organisers publish no spec, model writes the types in `game/` by hand from `contracts/rules-source.md`, and they are edited like any other code.
- **World and `Step`.** The world merges each game state into a memory of everything seen so far, so the bot remembers what the latest game state no longer shows. `Step(world, moves, rng)` predicts the next turn: pure, deterministic for a given `rng`, and fast, since the planner calls it thousands of times per turn. `moves` are ours; `Step` predicts every other actor itself: NPCs by their rules in `docs/RULES.md`, enemies by a policy fitted to what recordings show them doing, and whatever is uncertain drawn from `rng`. Different seeds give different futures, so the planner can weigh what others might do. The world memory keeps the history those predictions need.

  `Check(world, moves, next)` compares `Step`'s prediction with the game state the server sent next and returns the mismatches, each naming the `Step` rule that missed (the game state's field, until `Step` has named rules). It compares only what `Step` predicts the same under any seed, and returns none when `next` is not exactly one turn after `world`. The checker calls it over recordings; the live bot calls it every turn after sending its moves, with the world it planned the previous turn on, so drift shows within turns of a balance change and a command the server ignored shows on the next turn. The mismatch type lives in `contracts/`, since recordings carry it.

- **Recording.** A header line (bot revision, server, round start), then one JSON line per turn: the raw game state, the moves we sent, the planner's debug output, the active preset, the mismatches `Check` found in the previous turn's prediction, and timings (when the state arrived, planning time, send time, how far into the turn the moves landed, and the refetches before this turn's state). Files go to `recordings/`, one per round, gitignored. The bot serves the folder read-only over HTTP, so other machines fetch recordings from it.
- **Planner.** `planner.New(preset)` starts a preset's scenario, `p.Plan(world, budget)` returns moves and debug output, and `p.Jump(stage)` moves to a stage by name. No network inside, and `Plan` stops when the time budget runs out, so the round loop and the replay harness call the same code. The planner keeps the scenario's state (current stage, roles) between turns, so the replay harness plays turns in order. The debug output's type lives in `contracts/`, so the viewer gets generated types for it. Its free-text `note` gives, per unit, the chosen move, its term-by-term score, and any ban that removed a better-scoring move. One field the viewer draws without knowing the game: `marks` (a position in the game's coordinates, a second one for an arrow, a shape, a colour and a label). Through it the bot shows a new decision (a target, a danger zone, a score) with no viewer change.
- **Presets.** A preset is a list of stages. Each stage has an exit condition (`until`), gives each unit type a role, and may hold units back in a role (`keep`). `behaviours` give each role weights over named terms, the game score among them:

  ```json
  "raid": {
    "stages": [
      {"name": "gather", "until": {"soldiers_at_least": 12},
       "roles": {"soldier": "guard", "builder": "farm"}},
      {"name": "hunt", "until": {"enemy_base_destroyed": true},
       "roles": {"soldier": "hunt", "builder": "farm"},
       "keep": {"guard": 3}}
    ],
    "behaviours": {
      "guard": {"w_danger": 5, "w_base_dist": 3},
      "hunt": {"w_hunt": 4, "w_danger": 1}
    }
  }
  ```

  Terms and conditions are Go functions the planner registers by name, and the JSON gives their weights, thresholds and schedules (a list, such as an upgrade order). `set_preset` refuses a preset that names anything unregistered, and the old preset keeps playing. A unit keeps its role until the stage changes or it respawns; roles go to the nearest units when a stage starts. Switching to a preset with a stage of the current stage's name keeps that stage and the roles; otherwise the new preset starts at its first stage. A one-stage preset is the flat case: stages and roles are built only once a scenario has earned them ([PLAYBOOK.md](PLAYBOOK.md), Presets).

- **Live stream and control.** A WebSocket on the live bot. The bot sends each recording line as it is written; a viewer that falls behind skips to the newest line. The viewer sends commands with the sender's name: `set_preset` with a preset name, `set_stage` with a stage name, `recall` to recall the squad with the next moves (dropped while more than two of our mice are on the map). Recording and live stream share one format, so the viewer has one code path.

## Changing a seam

1. Mail every consumer a proposal: the change and why.
2. Wait for each consumer's ack. Their objections win over your convenience; settle them in the thread.
3. Reserve the seam's files, make the change on the provider side, and keep `devenv test` green.
4. Mail consumers that it landed. Each consumer updates its own zone.

An additive change (a new optional field, a new command) skips steps 1 and 2: make it, then mail consumers that it landed.
