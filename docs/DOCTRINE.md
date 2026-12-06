# Doctrine

The beliefs every change to how the bot chooses moves is checked against.

- **Arrive:** bot adds an entry once the humans agree on a belief, before anyone builds it. Other zones propose entries by mail to `BotZone`.
- **Serve:** mark the code that serves an entry with its number: `// D4: build past the limit`.
- **Retire:** when a round refutes an entry, mark it refuted with the evidence, and grep for its number to rework the code that served it. A refuted entry stays, so nobody tries it again.

Each entry has:

- **Number and belief**, one line: `D4. Build past the unit limit: the oldest units die soon anyway.`
- **Evidence:** a `RULES.md` rule, a round and turn, or a teammate's reading of the game.
- **Status:** `guess`, `confirmed` with the round that showed it, or `refuted` with the round and why.
- **Served by:** the terms, conditions and presets that act on it.

Kickoff: the humans write the first entries from their own reading of the rules: where the points come from, what kills us, and which actions or upgrades the rules make unusually strong.

## Entries
