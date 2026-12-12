# Gamethon template

What to extract from this repository into a reusable template for the next DatsTeam gamethon. Written 2026-12-14 from the post-mortem ([README.md](README.md), section 1) and a review of the code; the template itself is not built yet.

## Evidence that a template pays

- The skeleton (`kqltuovsxxvk`, 2026-12-05) was game-agnostic from the start. It carried two games: the Snake 3D practice on 2026-12-11, then the tree was restored (`swmlxsknxspr`), then DatsEscape. The DatsEscape tracer bullet scored within about 2 hours of the rules.
- The recordings it wrote are the source of every finding in the post-mortem: 226 files, 250 MB. They include 62 per-round server logs (`*.logs.jsonl`).
- What slowed the team was organisation, not the skeleton:
  - three fixed zones;
  - mail;
  - one serial bot session;
  - no per-round scoreboard.

## Recordings archive

The raw recordings are not in the repository (`recordings/` is gitignored). They are published as a GitHub release of this repository.

To use them, download and unpack the release into `recordings/` at the repository root. The research code in [research/](research/) reads them from there as `../../../recordings`.

File names are `<server>-<round>-<hash>.jsonl` (format in the Recording section below) and `<server>-<round>-<hash>.logs.jsonl` (the server's `/api/logs` entries for the round).

## Keep

### Bot runtime (Go)

| Piece                   | Today                                          | What it does                                                                                                                                                                                                           |
| ----------------------- | ---------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Round loop              | `bot/loop.go`                                  | Fetch, update world, plan, send, publish; then side work (server logs every N turns) after the hot path. Skips a turn already played. Sleeps until the server's time-to-next-turn plus a margin, capped at one period. |
| HTTP client             | `client.do` in `bot/game.go`, `bot/limiter.go` | One rate limiter shared by every request; the planning budget is the time until the next request slot.                                                                                                                 |
| Recorder and restore    | `bot/recorder.go`                              | One JSONL per round. On restart, replays the round's earlier recordings into the world, so the bot remembers what it saw.                                                                                              |
| Server logs             | `bot/logs.go`                                  | Saves the organisers' event log next to the recording.                                                                                                                                                                 |
| Live stream and control | `bot/stream.go`                                | WebSocket with compression; a slow viewer skips to the newest line. Serves recordings read-only and gzipped over HTTP, lists presets. Controls carry the sender's name.                                                |
| Presets                 | `bot/presets.go`, `bot/presets.json`           | Named presets re-read from JSON on every switch, so tuning needs no deploy.                                                                                                                                            |
| Debug output            | `contracts/`                                   | Free-text `note`, plus `marks` (position, arrow, shape, colour, label) and `hud` (key/value lines). A new decision shows in the viewer with no viewer change.                                                          |

### Contracts and generation

- **Recording line:** `Header` (revision with `+dirty`, server, round, start) or `Turn`. A `Turn` holds:
  - raw state;
  - moves and reply;
  - debug;
  - preset and who set it;
  - mismatches;
  - fetch, plan and send times.

  Recording and live stream share one format, so the viewer has one code path.

- **Types:** the organisers' OpenAPI → Go via oapi-codegen (`game/`); Go contracts → TypeScript via tygo. Generated files are never edited; generation is deterministic.

### Model tools (Go)

- **`Check`** compares a prediction with the next state and names the rule that missed. **The checker** runs it over recordings.
- **The replay harness** runs the real planner over recordings, turn by turn, and reports choices, time and differences from the recorded bot.

### Viewer (TypeScript, bun)

The shell carries over unchanged:

- live and recorded playback;
- the bot selector (test or final, with a red banner on final);
- preset buttons;
- the timing chart with a per-turn health strip;
- the rounds list;
- the silence alarm;
- the debug `note`, `marks` and `hud`.

The game renderer is rewritten for each game. Today it is `draw.ts`, `world.ts`, `movement.ts`, `attacks.ts`, `deaths.ts`, `goals.ts`, `exit.ts`, `waypoints.ts`, `map-geometry.ts` and `sample.ts`.

### Environment

- **One `devenv.nix`:**
  - writes the MCP config for Claude Code (`.mcp.json`), Codex (`.codex/config.toml`) and OpenCode (`.opencode/opencode.json`);
  - runs `bot-test`, `bot-final` and the viewer as processes;
  - runs the git hooks (gofmt, golangci-lint, alejandra, prettier, whitespace, large files, viewer typecheck).
- **CI** runs `devenv test` as a backstop.
- **Deploy** is a binary swap. Build to `bin/bot-test` while the old binary plays, then restart the process. A failed build never stops a live bot.
- **Secrets** (`.game-token*`) are gitignored and read at runtime, never placed in the Nix store.

### Docs and process

- **[GLOSSARY.md](../docs/GLOSSARY.md):** one word per concept (live bot, round, recording, preset, deploy, promotion, open question).
- **The server is the truth.** `RULES.md` holds the rules in our own words, the server's findings with round and turn, and balance changes with the first round that showed them.
- **Open questions:** `OQn` entries in `RULES.md` with the guess we play by, marked in code; grep the number when the answer arrives.
- **Doctrine:** numbered beliefs (`Dn`) with evidence and status, cited in code. Refuted entries stay.
- **Commit messages cite rounds, turns and doctrine numbers.** This was cheap and was the best audit trail in the post-mortem.
- **PLAYBOOK:** tracer bullet first; an improvement loop of find, fix, replay, deploy; tune presets by copying them.

## Drop

| What                                                                       | Why                                                                                                                                                        |
| -------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Three fixed zones, a lead zone, file reservations                          | Work went serially through one session; ViewerZone went silent; ModelZone was fast and underused (README, section 1).                                      |
| swarmail mail and `.claude/mail-monitor*`                                  | 196 inbox checks and 33 agent turns spent only re-arming the watch. Replace with a shared work queue.                                                      |
| Presets with stages, roles, `keep`, `until`, `Jump`                        | Specified in ZONES.md, never built. The real `presets.json` held 3 presets of 4–6 flat numbers. Presets are `name → knobs`.                                |
| Drift alarm and a full `Step` with rng and enemy policies, as kickoff work | Drift never came (balance changes were announced), and `Step` stayed partial. Build `Step` only for the rules a planner term reads.                        |
| Doctrine edits in every commit                                             | 35 entries and 251 lines, yet strategy still changed on feel. Cap doctrine at beliefs a preset or term serves; put strategy decisions in the decision log. |
| The human as push-and-deploy relay                                         | 40 prompts were only "push" or "deploy". The agent deploys to the test bot at round boundaries itself; the human decides promotions.                       |

## Add

1. **Per-round scoreboard.** It runs automatically when a round ends: the game's `Stats(recording)` gives dense round stats (for DatsEscape: depth, HP lost per new cell by cause, coins past ring 2, deaths by cause). The rounds list shows them per bot revision. Work is picked from the scoreboard. A **build-out exit criterion** in the PLAYBOOK.
2. **Branch scorer.** `bench <rev>` builds a revision and runs it through replay or a simulator, then scores it on the scoreboard's numbers against `main`. It is the merge gate.
3. **Unknown-field check.** The checker reports JSON keys in game states that the generated types lack. It would have caught enemy `walked` on day 1.
4. **Decision log for strategy:** what changed, why, evidence, and who decided.
   - Restarts restore the active preset.
   - One named human switches presets during finals.
   - Strategy freezes about 4 hours before the finals.
5. **Work queue and integration branch.** One lead session plans and merges. Worker sessions (any harness) take tasks in their own worktrees or branches; an idle worker takes the next task. The candidates are multica for the board, and ao or Claude Code agent teams for local fan-out (README, section 1, Tooling).
6. **Subagents from hour 1** for reading-heavy work: corpus analysis, incident replays, rules lookups.

## Proposed layout

```
kit/                  game-agnostic Go, unchanged between events
  loop/               round loop, limiter, turn sleep, refetch of repeated turns
  record/             recorder, restore, recordings over HTTP
  stream/             WebSocket hub, controls, preset switching
  contracts/          Line, Header, Turn, Control, Debug (note/marks/hud), Mismatch
  tools/              drivers: checker, replay, bench, scoreboard, unknown fields
game/                 rewritten each event
  api.go              adapter: Fetch, Send
  oapi.yaml, game.gen.go
model/                world memory, Check, Step (rules as needed), Stats
bot/                  main, planner, presets.json
viewer/
  shell/              playback, timing, rounds list + scoreboard, debug layers, controls
  game/               renderer for this event
docs/                 AGENTS-facing: GLOSSARY, PLAYBOOK, RULES, DOCTRINE, DECISIONS
devenv.nix
```

### Adapter interface

```go
type Game interface {
	// Fetch returns the current round, turn, time to the next turn and the
	// raw state; ErrNoRound when no round is running.
	Fetch(ctx context.Context) (State, error)
	Send(ctx context.Context, moves json.RawMessage) (reply json.RawMessage, err error)
}

type Planner interface {
	Plan(world World, preset Preset, budget time.Duration) (moves, debug json.RawMessage)
}

// Stats turns one recording into the round stats the scoreboard shows.
type Stats func(turns []contracts.Turn) map[string]float64
```

### Control message

`set_preset` stays generic. Game-specific commands become `order` with a raw JSON payload the game defines; today's `Waypoint` and `Recall` are DatsEscape orders.

### Game words to move out of generic code

- `contracts.Mismatch.MouseID` → `Unit`.
- `Control.Waypoint` and `Control.Recall` → `order`.
- The `arena` fields in `bot/game.go`.
- `recallThreshold` and `alive` in `bot/loop.go`.
- Game words in `stream.go`, `recorder.go` and `presets.go`: 5–12 hits each.

## Docs to rewrite

- **AGENTS.md:** one lead session plus workers. It covers:
  - the work queue;
  - where the scoreboard and bench are;
  - the deploy rule;
  - the decision log.

  No zones, mail or reservations.

- **PLAYBOOK.md:** phases become kickoff, build-out and improvement loop, with these changes:
  - Kickoff stays: the tracer bullet scores and the viewer shows it.
  - Build-out ends when the scoreboard posts a round and `bench` scores a branch.
  - In the improvement loop, the scoreboard picks the work.
  - A change is done at unit test, green `devenv test` and deploy. Judging it belongs to the bench and the next rounds' scoreboard.
- **ZONES.md** becomes **SEAMS.md:** the adapter, the recording and the controls. Ownership goes.
- **GLOSSARY.md:**
  - drop zone, hub and stage;
  - add scoreboard, bench, work queue and decision log.

## Human side

- **Sleep in shifts.** One human with deploy and promotion authority is awake at all times.
- **A strategy freeze before the finals.** The finals run a preset with test rounds behind it. In 2026, `corridor` was added 17 minutes before the first final round.

## Steps when building it

1. Start a new repository from this one's skeleton commit (`kqltuovsxxvk`), not from `main`. Port the later generic fixes:
   - WebSocket compression;
   - gzipped recordings;
   - refetching repeated turns;
   - restore on restart;
   - server logs;
   - silence alarm, timing chart and rounds list.
2. Carve `kit/` with the adapter interfaces above. Keep a stub game, so `devenv test` and the viewer run with no event.
3. Build the scoreboard, bench and unknown-field drivers against the DatsEscape recordings release as a test corpus.
4. Rewrite the docs as listed above.
5. Dry run: point the stub at a mock server that replays a recording, and check the loop, the viewer and the scoreboard end to end.
