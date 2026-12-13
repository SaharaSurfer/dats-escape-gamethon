# 06: Dense numbers from a recording, with a scoreboard

**What to build:** One command reads a recording (and its team log when present) and prints the dense numbers per round and per trip: turns to pass each ring, best depth per mouse, HP lost per new cell revealed by cause (hatch, ball, enemy), coins carried past ring 2, deaths by cause and turn, turns from a respawn back to the previous depth, kills and deaths in the spawn band, and the score from the team log. The viewer shows the same numbers for the round on screen. Trips are split by time, since a respawned squad reuses mouse ids.

**Blocked by:** None (can start immediately)

**Status:** done (vumlqqxr, qprrstmt)

**Area:** model, viewer

**Source:** README 1, Measuring progress; BACKLOG A4

- [x] The command prints one JSON line per round
- [x] On final 18569 it reports 3 evacuated mice and the logged score of 193
- [x] The viewer panel shows the numbers for the selected round
- [x] The code that computes the numbers is one package that other tools can call
