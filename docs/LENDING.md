# Lending work

A zone with spare time takes a **lent task** from a busy one. Ownership stays where [ZONES.md](ZONES.md) puts it: the owner decides what its paths hold, and the helper works one lent task at a time. The owner's attention is the scarce thing, so each step costs it one line of mail.

The **brief** lives in a GitHub issue and is written once. Mail carries every signal (offer, question, landed) and names the issue number, since monitors wake zones on mail alone.

## Steps

1. **Offer** (helper). When your zone has finished what its human ranked, mail the busiest zone a `request` with up to three tasks you could take, each with its done check. Draw them from its recent mail, commits and round analysis.
2. **Brief** (owner). Write the brief for the task you want done with `gh issue create --title "<owner zone>: <task>"`, from the template below, and answer the offer with `accept` and the issue number. A task lends well when it is separable and a command can check it: a replay over recordings, the investigation of a lost round, tests, tooling, a viewer panel for data the bot already emits. Planner changes in flight, turn timing and deploys stay with the owner. The brief is ready when a fresh session could finish the task from the issue alone.
3. **Work** (helper). Build the result in your own zone, as something the owner calls, whenever the task allows. Otherwise edit the paths the brief names, under reservation, for the life of the task. Send a question to the thread as a `request` and keep working on your guess. At the time box, land what passes and report the rest.
4. **Land** (helper). Commit with `devenv test` green and the done check passing. Once your human has pushed, mail `landed` in the thread with the commits and the done check's output.
5. **Accept** (owner). Read changes in your paths before your next deploy. Reply with fixes, or close the issue. A result in the helper's own zone is accepted by its done check.

## Brief template

```markdown
**Build:** the behaviour this task makes work, and why it matters now.

**Done check:** the command the helper runs, its inputs (recordings, rounds), and the output that means done.

**May edit:** the paths this task opens to the helper.

**Keep unchanged:** the seams and behaviour the result leaves as they are.

**Context:** the files, commits, rounds and recordings to read first.

**Result:** where it lands and its shape.

**Time box:** when to stop and report.
```

## Moving a boundary

When the same kind of task has been lent twice, the helper mails a `propose` to move that work into its zone. The owner and the humans decide, and the move lands as an edit to Ownership in [ZONES.md](ZONES.md).
