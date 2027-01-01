#!/usr/bin/env bash
# SessionStart hook: its stdout lands in the agent's context.
root="$CLAUDE_PROJECT_DIR"
cat <<MSG
Mail monitor: unless one is already running in this session, start the Monitor tool now with
  command: direnv exec "$root" "$root/.claude/mail-monitor.sh"
  timeout_ms: 1800000
  description: new swarmail mail
Each event is new unread mail (or a hub outage): read it with fetch_inbox and ack as AGENTS.md says. When the monitor expires, start it again.
MSG
