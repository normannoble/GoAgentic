#!/usr/bin/env bash
set -euo pipefail

# Idempotent launchd installer for the agent scheduler (macOS).
# Ships with the `agents` plugin; copy agents/scheduler/ into the workspace first.
#
# Why launchd instead of cron: launchd runs a missed StartCalendarInterval job
# ON WAKE. A closed/asleep laptop that skips the :07 slot runs the job as soon as
# it wakes, so the cycle survives a closed laptop. Plain cron just silently skips.
#
# The job runs tick.sh. tick.sh sources nvm (launchd has a bare PATH, and npx-based MCP
# servers need node), runs gate.py against the register, and starts `claude -p` only when
# a task is actually due. An idle hour costs one log line, not a Claude run.
#
# This DRAFT is not run automatically. Review it, then run it yourself:
#   bash agents/scheduler/install-launchd.sh [--every MINUTES]
#
#   --every N   tick every N minutes (5, 10, 15, 20 or 30), on the hour and then every N,
#               instead of hourly at :07. A `session` task starting at 08:45 needs
#               --every 15 (or finer). Run again with another value to change it.
# To remove:
#   launchctl unload -w ~/Library/LaunchAgents/com.<workspace>.agent-scheduler.plist

EVERY=60
if [[ "${1:-}" == "--every" ]]; then
    EVERY="${2:-}"
    shift 2
fi
case "$EVERY" in
    5|10|15|20|30|60) ;;
    *) echo "Usage: bash agents/scheduler/install-launchd.sh [--every MINUTES]  (5, 10, 15, 20, 30 or 60)"; exit 2 ;;
esac

# Resolve workspace root (two levels up from this script) and derive the label from its folder name
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WORKSPACE="$(cd "$SCRIPT_DIR/../.." && pwd)"
SLUG="$(basename "$WORKSPACE" | tr '[:upper:]' '[:lower:]' | tr -c 'a-z0-9\n' '-')"
LABEL="com.${SLUG}.agent-scheduler"
PLIST="$HOME/Library/LaunchAgents/$LABEL.plist"

if [[ ! -f "$WORKSPACE/agents/scheduled-tasks.md" ]]; then
    echo "Error: Cannot find agents/scheduled-tasks.md in $WORKSPACE"
    exit 1
fi

TICK="$SCRIPT_DIR/tick.sh"
if [[ ! -x "$TICK" ]]; then
    echo "Error: $TICK missing or not executable"
    exit 1
fi

LOGS_DIR="$WORKSPACE/agents/scheduler/logs"
mkdir -p "$LOGS_DIR"

echo "Workspace:  $WORKSPACE"
echo "Tick:       $TICK"
echo "Plist:      $PLIST"

# Unload any existing job so this is idempotent
if [[ -f "$PLIST" ]]; then
    launchctl unload -w "$PLIST" 2>/dev/null || true
fi

mkdir -p "$(dirname "$PLIST")"

# Hourly keeps the :07 slot; a shorter interval fires at :00, :N, :2N ...
if [[ "$EVERY" == "60" ]]; then
    SLOTS='    <dict>
        <key>Minute</key>
        <integer>7</integer>
    </dict>'
    HUMAN="hourly at :07"
else
    SLOTS=""
    for ((m = 0; m < 60; m += EVERY)); do
        SLOTS+="        <dict><key>Minute</key><integer>$m</integer></dict>"$'\n'
    done
    SLOTS="    <array>
${SLOTS}    </array>"
    HUMAN="every $EVERY minutes"
fi

cat > "$PLIST" <<PLIST_EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>$LABEL</string>

    <key>ProgramArguments</key>
    <array>
        <string>/bin/bash</string>
        <string>-lc</string>
        <string>"$TICK" &gt;&gt; "$LOGS_DIR/launchd.out.log" 2&gt;&amp;1</string>
    </array>

    <!-- Fire $HUMAN. launchd runs a missed slot on next wake. -->
    <key>StartCalendarInterval</key>
$SLOTS

    <key>RunAtLoad</key>
    <false/>

    <key>StandardOutPath</key>
    <string>$LOGS_DIR/launchd.out.log</string>
    <key>StandardErrorPath</key>
    <string>$LOGS_DIR/launchd.err.log</string>
</dict>
</plist>
PLIST_EOF

launchctl load -w "$PLIST"

echo ""
echo "Installed and loaded. Scheduler fires $HUMAN (catches up on wake); the harness runs only when a headless task is due."
echo "Verify: launchctl list | grep $LABEL"
echo "Logs:   $LOGS_DIR/cron.log"
