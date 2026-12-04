# Kickoff

The first hour after the organisers publish the rules. Delete this file once kickoff is done.

1. **model** downloads the OpenAPI spec into `contracts/openapi.json`, runs `go generate ./...`, and mails everyone that game types exist. Then it writes `RULES.md`: the rules in our own words, the constants, and an "Open questions" list for gaps the doc leaves.
2. **bot**, meanwhile, points the API client and round loop at the real endpoints, then ships the tracer bullet: the simplest bot that scores, usually walking units to the nearest target.
3. **viewer**, meanwhile, draws an arena response saved from the test server, with square, hex or 3D rendering to match the map.

Kickoff is done when the tracer bullet scores on the test server and the viewer shows its recording.
