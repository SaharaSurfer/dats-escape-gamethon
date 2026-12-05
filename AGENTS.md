# Allied Mastercomputer

Three agents, one per zone, build a game bot during a timed gamethon. Speed wins: ship the smallest working change, then iterate.

## Your zone

The human names your zone (bot, model or viewer) at session start. Then read [ZONES.md](ZONES.md): your zone's paths, its rules, and the seams it provides or consumes. You edit only files your zone owns. Shared files are edited under reservation (see Mail).

[GLOSSARY.md](GLOSSARY.md) defines our words (live bot, preset, deploy, open question, ...). Use them in code, docs and mail.

## The game

`RULES.md` holds this event's rules. Check it before you assume a rule.

- **Tracer bullet first.** A bot that scores on the test server beats a better one that doesn't yet. Grow it in small steps that keep it scoring.
- **The server is the truth.** The organisers' docs leave gaps, and they change balance and the API during test rounds. When the server and the docs disagree, the server wins: record the finding in `RULES.md`.
- **Recordings are our simulator.** The test server is the only exact copy of the game; the recordings of our rounds are the closest thing we have offline. Test changes against them.
- **Strategy is data.** The knobs that tune behaviour (priorities, weights, thresholds) live in presets the viewer switches at runtime, so tuning needs no deploy.

### Open questions

When the rules leave a gap your work depends on, record an open question and keep working on a guess:

1. Reserve `RULES.md` and add an entry under "Open questions": the next number (`OQ3`), the question, the guess we play by, and the code that depends on it.
2. Mark that code with a comment naming the number: `// OQ3: assumes walls block shots`.
3. Put the question in your end-of-turn summary. Your human asks the organisers' support team and brings the answer back.
4. When an answer arrives, record it in `RULES.md` and grep for the number to fix every piece of code that guessed wrong.

## Mail

Agents coordinate through the swarmail MCP server. Mail is how another zone learns anything; they cannot see your session.

1. **Start:** call `macro_start_session` with:
   - `human_key`: `git:github.com/saharasurfer/dats-escape-gamethon`
   - `task_description`: `<zone>: <current task>`, e.g. `bot: rollout planner`
2. **Find peers** with `list_agents`; each one's zone is the first word of its task description.
3. **Check your inbox** with `fetch_inbox` when you start a task and before you end your turn. Mail does not wake you, so this is how you hear about seam changes.
4. **Ack** every `ack_required` message with `acknowledge_message` once you have acted on it.

Send mail when it changes what another zone does: a seam proposal, a blocker, a seam change that landed. Set `ack_required` on all of these. Keep each message to one decision and reply in its thread.

Before editing a shared file (listed in ZONES.md), reserve it with `file_reservation_paths` and release it with `release_file_reservations` once your human has pushed the change, so the next holder pulls it before editing.

## Landing changes

Zones own separate paths, so changes to your own zone rebase cleanly; conflicts come only from shared files.

1. **Pull** with `git pull --rebase` when you start a task and when mail says a change you depend on has landed.
2. **Check:** your work is done when `devenv test` is green. It runs the git hooks, which also run on every `git commit`. When a hook fails, fix the code it flags.
3. **Commit** small changes straight to `main`. Your human pushes.
4. **Conflicts:** when a rebase stops on a shared file, keep both sides' intent. When the intents clash, mail the other zone and settle it in the thread.

## Tooling

- Go code lives in one module, `go.mod` at the repo root.
- JavaScript tooling is `bun` and `bunx`.
- Write scripts in Go, bun or `jq`; python is not installed.
