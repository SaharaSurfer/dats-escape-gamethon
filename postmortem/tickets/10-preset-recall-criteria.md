# 10: Preset survives a restart; recall criteria in the preset

**What to build:** The chosen preset is remembered across a bot restart. The preset carries the recall criteria for a remnant of 1–2 mice with an on/off switch: recall only when it is before a turn threshold (about 450), no mouse is inside ring 2, no mouse has HP plus 50 per cheese of at least 100, and no mouse carries coins on schedule. Recall is free at score 0; otherwise the trip penalty is compared. The score is read from the team log ("(total N)"). The manual button stays.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Area:** bot, viewer

**Source:** DECISIONS, Recall; README 1

- [ ] After a restart the bot plays the preset chosen before it
- [ ] With the switch off the bot never recalls by itself
- [ ] Each criterion is a preset value, and the viewer's HUD shows which criteria hold this turn
- [ ] The score parsed from the log matches the log's last total on three recorded rounds
- [ ] Unit tests cover each criterion blocking a recall
