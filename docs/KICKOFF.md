# Kickoff

The first hour after the organisers publish the rules. The agents work from the raw sources model saves. Delete this file once kickoff is done; [PLAYBOOK.md](PLAYBOOK.md) takes over.

Code that waits for the game carries a `Kickoff:` comment. Grep your zone's paths for it: each one is part of your kickoff work, and the comment goes once the work is done.

1. **model** saves the raw sources first, before generating anything:
   - the OpenAPI spec as `contracts/openapi.yml`, byte for byte as the organisers serve it, JSON or YAML (a Swagger page loads it from a URL in its page source);
   - the rule text as `contracts/rules-source.md`, from the spec's `info.description`, the docs page, or a PDF via `pdftotext`.

   Commit, have your human push, and mail everyone that the sources are in. Then run `go generate ./...`, alias `game.State` and `game.Moves` to the generated types, and mail that game types exist. Then work through the remaining `Kickoff:` comments in `game/` and `model/`, and write `docs/RULES.md` from the sources, with an "Open questions" section (see AGENTS.md). Last, mail every zone the round stats you propose for round analysis: what besides score tells a good round from a bad one in this game.

2. **bot**, meanwhile, reads `contracts/rules-source.md` as soon as it lands and works through the `Kickoff:` comments in `bot/` and `devenv.nix`: endpoints, rate limit, server URLs. Then it ships the tracer bullet: the simplest bot that scores, usually walking units to the nearest target. Run it as the test bot.
3. **viewer**, meanwhile, reads `contracts/rules-source.md` and works through the `Kickoff:` comment in `viewer/src/draw.ts`: draw a game state, first an example from `contracts/openapi.yml`, then the test bot's recording, with square, hex or 3D rendering to match the map.

Kickoff is done when the tracer bullet scores on the test server and the viewer shows its recording.
