# Allied Mastercomputer

Three agents, one per zone, build a game bot during a timed gamethon. Speed wins: ship the smallest working change, then iterate.

## Your zone

The human names your zone (bot, model or viewer) at session start. You edit only files your zone owns; [ZONES.md](ZONES.md) maps zones to paths and lists the seams between them. Read it before you touch a path outside your zone or anything in `contracts/`.

## The game

`RULES.md` holds this event's rules. Check it before you assume a rule.

- **Tracer bullet first.** A bot that scores on the test server beats a better one that doesn't yet. Grow it in small steps that keep it scoring.
- **The server is the truth.** The organisers' docs leave gaps, and they change balance and the API during test rounds. When the server and the docs disagree, the server wins: record the finding in `RULES.md`, and list what is still unknown under "Open questions".
- **Recordings are our simulator.** The test server is the only exact copy of the game. Every turn we play is recorded, and `Step` is a prediction measured against those recordings: fix its largest mismatch rather than chase an exact clone.
- **Strategy is data.** Upgrade order, aggression and target weights live in named presets the viewer switches at runtime, so tuning between rounds needs no code change.

## Mail

Agents coordinate through the swarmail MCP server. Mail is how another zone learns anything; they cannot see your session.

1. **Start:** call `macro_start_session` with:
   - `human_key`: `git:github.com/saharasurfer/dats-escape-gamethon`
   - `task_description`: `<zone>: <current task>`, e.g. `bot: rollout planner`
2. **Find peers** with `list_agents`; each one's zone is the first word of its task description.
3. **Check your inbox** with `fetch_inbox` when you start a task and before you end your turn. Mail does not wake you, so this is how you hear about seam changes.
4. **Ack** every `ack_required` message with `acknowledge_message` once you have acted on it.

Send mail when it changes what another zone does: a seam proposal, a blocker, a seam change that landed. Set `ack_required` on all of these. Keep each message to one decision and reply in its thread.

Before editing a shared file (listed in ZONES.md), reserve it with `file_reservation_paths` and release it with `release_file_reservations` when your change is merged.

## Checks

Your work is done when `devenv test` is green. It runs gofmt and golangci-lint through git hooks, which also run on every `git commit`. When a hook fails, fix the code it flags.

## Tooling

- Go code lives in one module, `go.mod` at the repo root.
- JavaScript tooling is `bun` and `bunx`; npm is not installed.
