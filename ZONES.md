# Zones and seams

## Ownership

| Zone   | Owns              | Builds                                                                   |
| ------ | ----------------- | ------------------------------------------------------------------------ |
| bot    | `bot/`            | API client, round loop, planner, strategy presets, recorder, control WS  |
| model  | `model/`, `game/` | Generated game types, world memory, `Step` prediction, prediction checker |
| viewer | `viewer/`         | Live and recorded games, strategy buttons, score and losses panel        |

Shared, edited only under reservation (see AGENTS.md): `contracts/`, `go.mod`, `go.sum`, `devenv.nix`, `devenv.yaml`, `AGENTS.md`, `ZONES.md`, `RULES.md`.

Generated code (`game/`, TypeScript types in `viewer/`) comes from `go generate ./...`. Change the source and regenerate; the generated files are rebuilt, never edited.

## Seams

A **seam** is a contract one zone provides and another consumes. Each lives in exactly one place; consumers read it there instead of copying it.

| Seam              | Provider | Consumers     | Lives in                                         |
| ----------------- | -------- | ------------- | ------------------------------------------------ |
| Game types        | model    | bot, viewer   | `contracts/openapi.json`, generated into `game/` |
| World and `Step`  | model    | bot           | `model/`                                         |
| Recording         | bot      | model, viewer | `contracts/`                                     |
| Control WebSocket | bot      | viewer        | `contracts/`                                     |

- **Game types.** The organisers' OpenAPI spec is the source of truth. When they change it mid-event, model downloads the new one, regenerates and mails consumers what changed.
- **World and `Step`.** The world merges each arena response into a memory of everything seen so far, so units remember what fog of war hides. `Step(world, moves, rng)` predicts the next turn: pure, deterministic for a given `rng`, and fast, since the planner calls it thousands of times per turn. The checker replays recordings through `Step` and reports where prediction and server disagree.
- **Recording.** One JSON line per turn: when it arrived, the raw arena response, the moves we sent, and the planner's debug output. Files go to `recordings/`, one per round, gitignored.
- **Control WebSocket.** The bot streams each recording line live; the viewer sends commands such as `set_strategy` with a preset name. Recording and live stream share one format, so the viewer has one code path. TypeScript types for `contracts/` Go structs are generated with tygo.

## Changing a seam

1. Mail every consumer a proposal with `ack_required`: the change and why.
2. Wait for each consumer's ack. Their objections win over your convenience; settle them in the thread.
3. Reserve the seam's files, make the change on the provider side, and keep `devenv test` green.
4. Mail consumers that it landed. Each consumer updates its own zone.

An additive change (a new optional field, a new command) skips steps 1 and 2: make it, then mail consumers that it landed.
