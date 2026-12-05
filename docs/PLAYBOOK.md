# Playbook

How the event runs after [kickoff](KICKOFF.md).

## Phases

Each phase ends on its exit condition, and the next starts at once.

1. **Kickoff** ends when the tracer bullet scores on the test server and the viewer shows its recording.
2. **Build-out** ends when every seam in [ZONES.md](ZONES.md) is real: the test bot writes recordings and restarts on a crash with its preset restored, the viewer replays recordings, the checker runs `Step` over them, round analysis reports a round, and the planner plays by a preset.
3. **Improvement loop** runs until the last promotion before the finals.
4. **Finals:** the final bot plays the finals block on the last promoted build, while the improvement loop goes on with the test bot.

## Improvement loop

One cycle: find the biggest loss, fix it, replay it, deploy it.

1. **Find.** Your human hands you the biggest loss in your zone, ranked from round analysis, the viewer and the leaderboard.
2. **Fix** it with the smallest change that removes the loss.
3. **Replay** the change over recent recordings: the replay harness shows no crash and no turn over budget, and the checker's mismatch rate has not grown.
4. **Deploy** to the test bot at the next round boundary. Judge the result by the round stats of the next rounds and by what the viewer shows.

## Presets

A preset is a scenario: stages that run in order, each giving units roles, each role playing by a behaviour. Its shape is in the Planner seam ([ZONES.md](ZONES.md)).

- **Tune by copy.** Add a copy of the preset under a new name (`hunt` → `hunt2`) in `bot/presets.json`, tune the copy, and switch to it. Both live bots read this one file, so a preset's numbers stay fixed for as long as its name exists. Delete copies nobody plays.
- **Terms arrive one at a time.** A behaviour gains a weighted term when a recording shows a loss no existing term can fix.
- **Stages arrive with evidence.** The first scenario is a sequence of preset switches a human made by hand in a round that went well. An exit condition replaces a switch the humans have made by hand at least twice.
