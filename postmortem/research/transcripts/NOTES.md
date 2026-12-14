# DatsEscape retro: BotZone transcript notes

Sources: the 7 BotZone sessions plus 15 subagent transcripts (fc2ce3e7, 9c88ba16). Timestamps are UTC, written MM-DDTHH:MM.
Scratch extracts are in this directory:

- tl_<sid>.txt: timeline of human prompts, AI text, mail, agents and commits
- d_all.tsv: duration of every tool call
- mail.tsv and mailbodies.jsonl: all mail BotZone saw
- sent.jsonl: mail BotZone sent
- hp.txt: the 187 human prompts

Kickoff was at 12-11T15:37 (93d87f11: "yes, start the kickoff"). Finals began at 12-12T14:00.
Session 52c43361 (12:40 to 15:30) was the Snake 3D practice.

## Tool time by category (all Bash calls, seconds)

| Category                                                     | Time  | Calls |
| ------------------------------------------------------------ | ----- | ----- |
| probe/replay (zz_*_test.go, TestDump, model/replay, RECMAZE) | 1.1 h | 135   |
| go test                                                      | 0.8 h | 95    |
| devenv test                                                  | 0.2 h | 57    |
| sleep/until waits                                            | 1.0 h | 113   |
| git                                                          | 0.3 h |       |
| other (mostly perl/python edits chained with test runs)      | 2.7 h |       |

Further detail:

- 65 throwaway probe test files were created with `cat > ...zz_*_test.go` or `dump_test.go`.
- model/replay: 37 runs, 30 min. Hazard-free maze harness: 22 runs, 27 min. Waiting for a round or recording: 95 calls, 28 min.
- The longest calls hit the 600 s timeout: 07:18 zz_tmp_test, 21:52 zz_tmp_real_test, 21:09 preset comparison maze loop, 05:37 zz_tmp_test (571 s), 23:47 model/replay before/after (527 s).

## 1. Feature cycles

| Feature                          | Start, end                                                               | Duration            | Where the time went                                                                                                                                                                                                                                                                      | Verdict                                                                                                                                                                                                                                                                                              |
| -------------------------------- | ------------------------------------------------------------------------ | ------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Flank and dash fight (D6, D8-10) | 16:40:05 to 16:42:45                                                     | 3 min               | No replay or test.                                                                                                                                                                                                                                                                       | Under-verified. At 17:03 the human said "Now it looks like our mice are attacking first", which forced a portal-first rework.                                                                                                                                                                        |
| frontier preset (FPAS paper)     | 18:59:59 to 19:39:05                                                     | 40 min              | Built a maze simulator harness and ran it (15 min of tools). The 19:39:53 result said "in simulation it is not clearly better", yet it shipped. At 21:35 presets were "indistinguishable". At 22:47 it became the only preset.                                                           | The harness had no hazards, so the instrument couldn't separate the presets.                                                                                                                                                                                                                         |
| 1-wide passages                  | Hypothesis 21:25 (day 1), ban 06:02-06:06 (day 2)                        | about 8.5 h elapsed | BotZone explored it itself from 21:25 to 22:17 (28 min tools: 10 min probes, 11 min waits). The human re-raised it at 22:17 ("!!!"), 22:49, 23:09 and 04:34. Delegated to ModelZone at 05:50 (#210), which answered in 4 min (#211: 624 cells at r>=385, 1 between the rings, 0 inside). | The worst avoidable delay.                                                                                                                                                                                                                                                                           |
| Teleport left behind (D25)       | 23:09 to 00:03                                                           | 54 min              | 50 min of tools: TestDump probe rewritten 4 times, 6 probe or replay runs (17 min), a 527 s model/replay before/after, and perl edits chained with tests.                                                                                                                                | 1 recording incident cost about an hour. Disproportionate.                                                                                                                                                                                                                                           |
| Aim commitment (D26)             | 00:13 to 00:31                                                           | 18 min              | 5 min of tools, the rest model time.                                                                                                                                                                                                                                                     | Fine.                                                                                                                                                                                                                                                                                                |
| Scouts                           | Added 18:55 day 1 (blind). Removed 22:47. Re-added 02:46. Removed 03:38. |                     | The Opus subagent (02:31 to 02:43) found no gain and 28-56% more steps onto unseen cells. The human re-added it anyway: "I want to see it in actual maze".                                                                                                                               | Churn.                                                                                                                                                                                                                                                                                               |
| expand                           | Idea 03:51, commit 05:03                                                 | 72 min              | Queued behind 3 subagents ("after 3 agents land").                                                                                                                                                                                                                                       | ModelZone's simulator (05:22-05:31, #205, #207) showed expand beating frontier on 9/12 maps (coins 197->247, deaths 52->40). Restarts kept resetting the preset to frontier (05:52, 06:15). At 06:53 BotZone blamed expand for the edge walk. The finals ran corridor, then frontier (14:00, 15:06). |
| Ball-plan perf                   | 08:04 to 08:23                                                           | 19 min              | 8 min of probes. Plan time fell to 114 ms median.                                                                                                                                                                                                                                        | Proportional, since late turns are a real risk.                                                                                                                                                                                                                                                      |
| split 3+4                        | 08:57 to 09:19                                                           | 22 min              | 6 min of tools. ModelZone reviewed rounds 18555/18556 at 09:46: no evacuations. Removed at 13:15.                                                                                                                                                                                        | A good pattern: ship fast, then the other zone judges.                                                                                                                                                                                                                                               |
| Speed after the balance change   | 10:18 to 10:49                                                           | 31 min              | Deploy held for the round boundary until 11:07, then 300 turns of server check until 11:15. A squad reached radius 136.                                                                                                                                                                  | Data-backed. It was followed by 78 min idle (11:17 to 12:35) with only mail-monitor re-arms.                                                                                                                                                                                                         |

Day-1 cycles took 2-15 min and were mostly blind. Night cycles took 30-55 min and were dominated by single-incident probes and hazard-free maze runs. The problem was not just how long verification took: it ran on the wrong instrument.

## 2. Cross-zone flow

- ModelZone answered BotZone requests fast: median 3.3 min (n=39). The max was 15.5 h, on ViewerZone thread #93, sent 18:22 and answered 09:57 (#253).
- ViewerZone went silent after 16:16 on day 1. ModelZone took over viewer work: human prompts at 19:45 ("since he took viewer responsibilities") and 02:57, plus #109 ("ViewerZone ... availability not confirmed").
- ModelZone showed spare capacity:
  - #137: viewer trail request.
  - #145-#148 (23:09-23:40): trap-simulator results and 3 frontier proposals. BotZone replied at 00:02: "I defer all three".
  - #150: sighted-corners (rejected after a subagent review).
  - #261: scout spacing patch. Integrated as the opt-in `file` preset, removed at 13:15.
  - #76/#83: RAIDER, requested by ModelZone's human. Added at 18:06, removed at 22:47.
- ModelZone's trap simulator existed by 23:09 (#145). BotZone asked it to run A/B experiments only at 04:27 (#183), after the human's prompt "ModelZone agent has some advanced simulation with traps".
- ModelZone sent the first ranked round analysis only on request, at 04:12 (#181) and 08:48 (#228). #229 (08:55) found "in all three rounds we evacuated no mice ... every point came from kills".
- BotZone kept most work. Of the 23 human prompts that relayed work to ModelZone, most were viewer UI requests.
- Seam friction was small:
  - 13 reservations.
  - Push retry loops: `until git pull --rebase && git push`.
  - A maze_test.go conflict between worktree branches (02:42).
  - ModelZone's unpushed b813486: BotZone refused to hand-apply it and asked for a rebase (13:08).
- Preset friction was real:
  - Teammates switched presets in the viewer: "amogus" switched to RAIDER at turn 754 (18:12), and someone chose the untested corridor in the finals (14:00).
  - Every restart reset the preset to frontier.

## 3. Subagents

- First used 12-12T00:47, 9 h after kickoff, at the human's request ("Allocate subagent on opus").
- 15 spawns, all Opus, 11 in worktrees. Durations ran 1 to 86 min:
  - ac9a52ee: 86 min
  - ae1b64dd: 80 min
  - aa5175e0: 78 min, diagnosis only
- 6 came back "don't build" or "no gain":
  - sighted (00:50)
  - teleport search (02:28)
  - turn-to-look (02:32)
  - fan-out (02:42)
  - corridor bonus (04:10)
  - dead-end rules A/B/C (04:57: "changes 1 leader choice in 11 375")
- Useful results:
  - Stall fix: 64->17 stalled turns, 02:49.
  - Distance-field leak: merged 04:13.
  - Stale loot: 04:34.
  - Hatch step-off: merged 04:43.
  - Standing teleport order: 06:26.
  - Ball-lane standstill diagnosis: 06:55. It took 78 min, and the fix landed at 07:28.
  - One answered a human misreading: the mouse "vanished at 684" had evacuated (02:49).
- Why they disappointed:
  - They tested the human's hunches, not ranked losses.
  - They measured on the hazard-free maze harness, so "no gain" was nearly preordained for exploration ideas.
  - Merging stayed serial in the main session (04:39-04:58; 11 commits unpushed).
  - ModelZone's simulator later showed D29 (stop beside the wall) cutting evacuations 52->41 and coins 156->132 (#198, 05:02). Replay on one incident is not score.

## 4. Human steering

- 187 real prompts:
  - 40 (21%) were bare push/deploy/commit/go ahead.
  - 23 relayed to ModelZone.
  - 24 cited a recording or turn.
  - 41 were questions.
- Strategy ran on feel: "I feel like" appears on 00:13, 02:06, 08:40 and 08:57.
- Fight churn, while #229 (08:55) said all points came from kills:
  1. 01:40: hunt deep.
  2. 07:11: kill them first.
  3. 07:40: "No, we just run from spawn".
  4. 08:40: "Remove agressive fighting ... only makes things worse".
  5. 09:51: no spawn attack.
  6. 09:56: leaders don't fight.
  7. 10:10: "return fights ... only if we can 1 shot".
- The leader rule changed 4 times (17:45, 20:09, 21:35, 22:42). The same question came at 21:33 and again at 22:40: "What is the order of leader preference?"
- Fatigue signs:
  - Typos: "deplot" (01:43), "redeplot" (04:13).
  - Duplicate prompts: 17:15/17:16, 04:13:49/04:13:51, 07:11:50/07:12:01.
  - Prompt length fell to an average of 45-48 chars in the 04-05 h, against about 120 in the evening.
  - 13:47: "We have no time left... Final rounds are in 14 minutes." The agent picked the build itself. The finals preset was the untested corridor, added at 13:43.
- The exit was hard-coded at (450,450) until 18:27 on day 1. The viewer drew the wrong exit until 02:54 on day 2 (#161).

## 5. Process overhead

- 35 compactions, averaging 50 s each (29 min total). 15 came in 93d87f11 alone, about every 27 min, each followed by re-reading files.
- Mail volume:
  - BotZone sent 131 mails averaging 910 chars (119k chars in all).
  - 196 fetch_inbox calls and 95 acks.
  - 29 "Monitor expired" wakeups. 33 AI turns did nothing but re-arm the mail watch.
- 145 ToolSearch calls (6 min).
- devenv: "Try to run devenv up yourself" (14:31-14:33).
- A worktree had no hook config, so the subagent committed with PREK_ALLOW_NO_CONFIG=1.
- Deploys waited for round boundaries: 8 messages; about 28 min waiting.
- The agent could not push. The human typed 40 push/deploy prompts.
- Doctrine edits (D1-D35) rode along with nearly every commit.
- Commit messages carried round and turn evidence: good traceability, small cost.

## 6. Strategy churn

- Presets added and removed:
  - portal and aggressive: removed 18:13.
  - stagger: added, then removed 21:07 as "untried".
  - RAIDER (from ModelZone's human), column and scouts: removed 22:47.
  - scouts: re-added 02:46, removed 03:38.
  - expand: added 05:03. It won in the simulator, but no evidence shows it became the default.
  - split: 09:19 to 13:15.
  - file: 10:49 to 13:15.
  - corridor: 13:43, then played in the finals untested.
- Hunt deep: 01:43 to 08:40. Fights returned at 10:10.
- Data behind each removal:
  - stagger: "untried".
  - scouts: offline "no gain".
  - fight: "I feel like".
  - split: ModelZone review.

## 7. Other

- No per-round scoreboard. "No mouse got out" was found by hand at 05:32, 08:55, 09:46 and 13:00. The team tuned micro-behaviour (jams, 1-wide, leader order) for about 10 h without a top-line metric.
- What worked:
  - Early tracer bullet and fast landing.
  - Restoring World from recordings on restart (16:25).
  - Fast ModelZone mail turnaround.
  - The paired simulator A/B once it was used.
  - The 10:18 speed fix, backed by server evidence.
  - Evidence-linked commit messages.
