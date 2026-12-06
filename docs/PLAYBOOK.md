# Playbook

How the event runs after [kickoff](KICKOFF.md).

## Phases

1. **Kickoff** ends when the tracer bullet scores on the test server and the viewer shows its recording.
2. **Build-out** ends when every seam in [ZONES.md](ZONES.md) is real: the test bot writes recordings and restarts on a crash with its preset restored, the viewer replays recordings, the checker runs `Check` over them and the test bot records `Check`'s mismatches every turn, round analysis reports a round, and the planner plays by a preset. Bot runs improvement loops on the planner throughout build-out, judged by the viewer and the test bot's recordings, while it builds its share of the seams.
3. **Improvement loop** runs until the last promotion before the finals.
4. **Finals:** the final bot plays the finals block on the last promoted build, while the improvement loop goes on with the test bot.

## Improvement loop

One cycle: find the biggest loss, fix it, replay it, deploy it.

1. **Find.** Your human hands you the biggest loss in your zone, ranked from round analysis, the viewer and the leaderboard. For model, drift comes first ([ZONES.md](ZONES.md), model).
2. **Fix** it with the smallest change that removes the loss. A fix that goes against an entry in [DOCTRINE.md](DOCTRINE.md) goes to the humans first.
3. **Replay** the change over recent recordings: the replay harness shows no crash and no turn over budget, and the checker's mismatch rate has not grown.
4. **Deploy** to the test bot at the next round boundary. Judge the result by the round stats of the next rounds and by what the viewer shows.

## Presets

A preset's shape is in [ZONES.md](ZONES.md), Presets.

- **Tune by copy.** Add a copy of the preset under a new name (`hunt` → `hunt2`) in `bot/presets.json`, tune the copy, and switch to it. Both live bots read this one file, so a preset's numbers must stay fixed for as long as its name exists. Delete copies nobody plays.
- **Terms arrive one at a time.** A behaviour gains a weighted term when a recording shows a loss no existing term can fix.
- **`Step` earns trust one term at a time.** A term that scores moves by `Step`'s prediction enters a preset once the checker, over recent recordings, shows no mismatches in the rules that term reads. Keep the preset it replaces, so a rollback is a preset switch.
- **Bans only for illegal or fatal moves.** Everything else the planner avoids is a weighted term, so a unit still acts when every option is bad. The debug note says when a ban fired and what it removed.
- **Stages arrive with evidence.** The first scenario is a sequence of preset switches a human made by hand in a round that went well. An exit condition replaces a switch the humans have made by hand at least twice.
