# Kickoff

The first hour after the organisers publish the rules. The humans read the docs in a browser meanwhile; the agents work from the raw sources model saves. Delete this file once kickoff is done.

1. **model** saves the raw sources first, before generating anything:
   - the OpenAPI spec as `contracts/openapi.json` (a Swagger page loads it from a JSON URL in its page source);
   - the rule text as `contracts/rules-source.md`, from the spec's `info.description`, the docs page, or a PDF via `pdftotext`.

   Commit, have your human push, and mail everyone that the sources are in. Then run `go generate ./...` and mail that game types exist. Then write `RULES.md` from the sources, with an "Open questions" section (see AGENTS.md).
2. **bot**, meanwhile, reads `contracts/rules-source.md` as soon as it lands, points the API client and round loop at the real endpoints, then ships the tracer bullet: the simplest bot that scores, usually walking units to the nearest target. Run it as the test bot.
3. **viewer**, meanwhile, reads `contracts/rules-source.md` and draws a game state: first an example from `contracts/openapi.json`, then the test bot's recording, with square, hex or 3D rendering to match the map.

Kickoff is done when the tracer bullet scores on the test server and the viewer shows its recording.
