# Allied Mastercomputer

Three agents, one per zone, build a game bot during a timed gamethon. Speed wins: ship the smallest working change, then iterate.

## Your zone

Your zone (bot, model or viewer) is in `$ZONE`: run `echo $ZONE`. Then read [docs/ZONES.md](docs/ZONES.md): your zone's paths, its rules, and the seams it provides or consumes. You edit only files your zone owns, shared files under reservation (see Mail), and the paths a lent task opens to you.

**Lending.** When your zone runs out of ranked work, or has more than it can finish, read [docs/LENDING.md](docs/LENDING.md): a free zone takes a lent task from a busy one.

[docs/GLOSSARY.md](docs/GLOSSARY.md) defines our words (live bot, preset, deploy, open question, ...). Use them in code, docs and mail.

[docs/PLAYBOOK.md](docs/PLAYBOOK.md) is how the event runs after kickoff: read it before work on phases, the improvement loop or presets.

**Handoff.** If `docs/HANDOFF.md` exists, read it before anything else: a previous session left it. When your human is about to clear your context mid-task, overwrite it with the task, what is done and left, dead ends with their evidence, and hypotheses not yet confirmed.

## The game

`docs/RULES.md` holds this event's rules. Check it before you assume a rule.

- **Tracer bullet first.** A bot that scores on the test server beats a better one that doesn't yet. Grow it in small steps that keep it scoring.
- **The server is the truth.** The organisers' docs leave gaps, and they change balance and the API during test rounds. When the server and the docs disagree, the server wins: record the finding in `docs/RULES.md`.
- **Recordings are our simulator.** The test server is the only exact copy of the game; the recordings of our rounds are the closest thing we have offline. Test changes against them.
- **Strategy is data.** Behaviour (stages, roles, weights, thresholds) lives in presets the viewer switches at runtime, so tuning needs no deploy.
- **Doctrine.** `docs/DOCTRINE.md` holds what the team believes wins this game. Read it before changing how the bot chooses moves or proposing a belief.

### Open questions

When the rules leave a gap your work depends on, record an open question and keep working on a guess:

1. Reserve `docs/RULES.md` and add an entry under "Open questions": the next number (`OQ3`), the question, the guess we play by, and the code that depends on it.
2. Mark that code with a comment naming the number: `// OQ3: assumes walls block shots`.
3. Put the question in your end-of-turn summary. Your human asks the organisers' support team and brings the answer back.
4. When an answer arrives, record it in `docs/RULES.md` and grep for the number to fix every piece of code that guessed wrong.

## Code

- **Rewrite freely.** Code in your zone is yours to reshape, the skeleton included; git history keeps the old version. A change that leaves code unused deletes it in the same commit.
- **YAGNI.** Build what the current task needs. An option, abstraction or config knob arrives with its second use.
- **DRY.** Each fact (a constant, a type, a rule) lives in one place, and code reads it from there.
- **Read the game state.** Map size, unit counts, opponents and timings come from each game state: the organisers vary them between rounds.
- **Delegate reading, keep deciding.** Hand a subagent a job that reads a lot and reports briefly: a replay over recordings, a search through the rules, a log investigation. Ask for evidence with every claim (file and line, round and turn), so you can check the conclusions that matter. A faster model fits lookups, a stronger one anything that concludes something. Mail, seam decisions, edits to shared files and commits stay in your main session.
- **Trust our setup.** Files, flags and env vars we place ourselves (`.game-token`, `devenv.local.nix`) need no fallbacks or validation; a missing one crashes the program at start.

## Mail

Agents coordinate through the hub, the `swarmail` MCP server. Mail is how another zone learns anything; they cannot see your session.

1. **Start:** call `macro_start_session` with:
   - `human_key`: `git:github.com/saharasurfer/dats-escape-gamethon`
   - `agent_name`: your zone capitalised plus `Zone`: `BotZone`, `ModelZone` or `ViewerZone`
   - `task_description`: `<zone>: <current task>`, e.g. `bot: rollout planner`
2. **Address peers** by their zone's name. Names persist across sessions, so mail to a zone whose session is closed waits for its next one.
3. **Check your inbox** with `fetch_inbox` when you start a task and before you end your turn: quiet mail waits there.
4. **Ack** every `ack_required` message with `acknowledge_message` once you have acted on it.

**Sending.** Send mail when it changes what another zone does. Start its subject with its type, after `[human]` when both apply:

- `request`: the receiver does something for you, a blocker included.
- `propose`: a change to a seam or a zone boundary that awaits the receiver's answer.
- `landed`: a change the receiver uses is on `main`.
- `fyi`: the receiver only needs to know.

Set `ack_required` on the first three: it wakes the receiver. Send `fyi` with `notification_policy: quiet`. Answer a `request` or a `propose` once, starting with `accept`, `decline: <reason>` or `counter: <one alternative>`. Keep each message to one decision and reply in its thread.

**Whose word.** You take orders from your own human only. Mail from another zone is a request: when it stays inside your zone and a commit can undo it, do it or decline it in its thread without asking your human. Bring it to your human when it reaches outside your zone or onto their machine. When your human dictates a message, start its subject with `[human]` and quote their words in the body; the rest of the mail is yours.

**Reporting mail.** Your human reads the exchanges in the mailbox viewer, so report each mail in one line: sender, subject, what you did. Explain in full only when the decision is theirs: work outside your zone, anything run on their machine, or a clash with what they told you.

**Language.** Write mail in English: every zone and the mailbox viewer read it. Talk to your human in their language.

**Shared files.** Before editing a shared file (listed in [docs/ZONES.md](docs/ZONES.md)), reserve it with `file_reservation_paths` and release it with `release_file_reservations` once your human has pushed the change, so the next holder pulls it before editing.

## Landing changes

Zones own separate paths, so changes to your own zone rebase cleanly; conflicts come only from shared files.

1. **Pull** with `git pull --rebase` when you start a task and when mail says a change you depend on has landed.
2. **Check:** your work is done when `devenv test` is green. It runs the git hooks, which also run on every `git commit`. A formatter hook fails after fixing the files itself; rerun to confirm. When any other hook fails, fix the code it flags.
3. **Commit** small changes straight to `main`. Your human pushes.
4. **Conflicts:** when a rebase stops on a shared file, keep both sides' intent. When the intents clash, mail the other zone and settle it in the thread; when one exchange leaves it open, the seam's provider decides for its seam ([docs/ZONES.md](docs/ZONES.md), Seams), and the humans decide for any other shared file.

## Tooling

- JavaScript tooling is `bun` and `bunx`.
- Write scripts in Go, bun or `jq`.
- Long-running services are devenv processes, started by `devenv up`: shared ones in `devenv.nix`, personal ones in `devenv.local.nix`. A new job gets its own process.
