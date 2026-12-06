# Allied Mastercomputer

How our three-person team runs a game bot during a DatsTeam gamethon: who owns what, what runs where, and how the bot's behaviour changes while it plays.

## Team

**Zone**:
One of bot, model or viewer: the area of the code one person and their coding agent own.
_Avoid_: area, module

**Hub**:
The mail server that lets the three coding agents talk to each other.
_Avoid_: server, swarmail server

**Bot machine**:
The bot owner's laptop, which runs the live bots and the hub. Only it holds `.game-token`, so a bot started anywhere else cannot play.
_Avoid_: host, server

**Handoff**:
`docs/HANDOFF.md`, gitignored: what an agent leaves for the fresh session that follows a context clear mid-task.
_Avoid_: notes, summary

## Playing

**Live bot**:
A running bot that plays with our team token. Exactly one plays on each game server at a time.
_Avoid_: prod bot, running bot

**Test server**:
The organisers' game server for practice rounds. It runs for the whole event, including during the finals, and its rounds do not count.
_Avoid_: sandbox, dev server

**Final server**:
The organisers' game server whose rounds count for the final standings.
_Avoid_: prod, main server

**Test bot**:
The live bot on the test server. It runs the newest code.

**Final bot**:
The live bot on the final server. It runs the last promoted build.
_Avoid_: prod bot, main bot

**Round**:
One game on a game server, from registration to the final score.

**Game state**:
What the server tells us about the current turn: the part of the game we can see.
_Avoid_: arena, response, world

**Recording**:
The turn-by-turn log of one round as the live bot saw and played it.
_Avoid_: log, replay, trace

**Live stream**:
The recording of the current round as the live bot sends it, turn by turn, to every open viewer.
_Avoid_: feed, socket

**Mismatch**:
A place where `Step`'s prediction differs from the next game state, named by the `Step` rule that missed. `Check` finds them.
_Avoid_: diff, error

**Drift**:
`Step` missing where it used to hold, because the organisers changed the game's balance or rules.
_Avoid_: regression, desync

**Open question**:
A gap or ambiguity in the organisers' rules, together with the guess we play by until their support team answers it.
_Avoid_: unknown, TODO, assumption

## Changing behaviour

**Preset**:
A named scenario the live bot plays by: stages, roles and behaviours, kept in `bot/presets.json`.
_Avoid_: strategy, mode, profile

**Stage**:
One step of a preset's scenario. It gives units their roles and ends on its exit condition, or when a human jumps to another stage.
_Avoid_: phase, state

**Role**:
What a unit does in the current stage (guard, hunt, escort).
_Avoid_: job, task

**Behaviour**:
The weights over named terms (the game score among them) that rank a role's possible moves.
_Avoid_: strategy, weights

**Doctrine**:
What the team believes wins this game, each belief numbered (`D4`) with its evidence and status, in `docs/DOCTRINE.md`. Presets and terms put it into play.
_Avoid_: strategy, ideas, principles

**Preset switch**:
Making the live bot play by a different preset, chosen in the viewer, without restarting it. Any teammate can do this; every viewer shows who did it.
_Avoid_: strategy change, strategy update

**Deploy**:
Restarting a live bot on newer code.
_Avoid_: update, release, strategy update

**Improvement loop**:
One cycle of finding the biggest loss, fixing it, replaying the fix over recordings and deploying it ([PLAYBOOK.md](PLAYBOOK.md)).
_Avoid_: iteration, sprint

**Round stats**:
What round analysis reports per recording besides score, agreed at kickoff: our evidence that a change helped.
_Avoid_: metrics, KPIs

**Promotion**:
Making a build the final bot's code, after its clean test rounds show better round stats than the current final build.
_Avoid_: release, final deploy
