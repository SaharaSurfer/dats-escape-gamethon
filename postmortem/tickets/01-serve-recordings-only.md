# 01: Bot serves recordings without playing

**What to build:** A way to start the bot so that it serves the recordings, the presets and the viewer stream, and never contacts a game server. Our human opens the viewer locally and scrubs any recorded round without joining a live one.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** bot

**Source:** BACKLOG A1 (prerequisite)

- [ ] One command starts the bot in this mode with no game token present
- [ ] The viewer lists and plays every recording on disk
- [ ] No request leaves the machine for a game server in this mode
- [ ] The devenv process list has an entry for it, and the way to start it is documented
