#!/usr/bin/env bash
# Mail monitor: prints one line per new unread swarmail message in this zone's
# mailbox, so a Claude Code Monitor wakes the agent. Quiet mail is skipped: the
# agent reads it at its next inbox check. It only peeks; the agent
# reads and acks the mail itself.
#
# Run through direnv so ZONE and SWARMAIL_* come from this repo's devenv:
#   direnv exec <repo> <repo>/.claude/mail-monitor.sh
set -u

cd "$(dirname "$0")/.."
box="${ZONE^}Zone"
err=$(mktemp)
trap 'rm -f "$err"' EXIT

announced='[]' # ids already printed and still unread
hub_up=1

while true; do
  if mail=$(swarmail inbox --peek --json --as "$box" 2>"$err"); then
    if [ "$hub_up" = 0 ]; then
      echo "mail monitor: swarmail hub is reachable again"
      hub_up=1
    fi
    jq -r --argjson announced "$announced" --arg box "$box" '
      .[] | select(.notification_policy != "quiet")
      | select(.id as $id | $announced | index($id) | not)
      | "new mail for \($box): #\(.id) from \(.from)"
        + (if .ack_required then " (ack required)" else "" end)
        + ": \(.subject)"' <<<"$mail"
    announced=$(jq -c 'map(.id)' <<<"$mail")
  elif [ "$hub_up" = 1 ]; then
    echo "mail monitor: cannot check $box inbox: $(tr '\n' ' ' <"$err")"
    hub_up=0
  fi
  sleep 5
done
