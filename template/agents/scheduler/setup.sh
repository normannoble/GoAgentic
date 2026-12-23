#!/usr/bin/env bash
set -euo pipefail

# Idempotent timer installer for the agent scheduler on Linux (or macOS without launchd).
# Ships with the `agents` plugin; copy agents/scheduler/ into the workspace first.
# On macOS prefer install-launchd.sh: cron silently skips slots while the machine sleeps.
# Installs a cron entry (or, with --systemd, a systemd user timer) that runs tick.sh,
# which checks the task register and acts on what is due.
#
# Usage: bash agents/scheduler/setup.sh [--every MINUTES] [--systemd]
#   --every N   tick every N minutes (5, 10, 15, 20 or 30), on the hour and then every N.
#               Default: hourly at :07, as before. A `session` task starting at 08:45
#               needs --every 15 (or finer).
#   --systemd   a systemd user timer instead of cron. It catches up after sleep
#               (Persistent=true). Run `loginctl enable-linger "$USER"` once if ticks
#               must also run while you are logged out.
#
# Run again with a different --every to change the cadence. Without --every, an
# installed timer is left as it is.

EVERY=""
SYSTEMD=false
while [[ $# -gt 0 ]]; do
    case "$1" in
        --every)   EVERY="${2:-}"; shift 2 ;;
        --systemd) SYSTEMD=true; shift ;;
        *) echo "Usage: bash agents/scheduler/setup.sh [--every MINUTES] [--systemd]"; exit 2 ;;
    esac
done
case "${EVERY:-60}" in
    5|10|15|20|30|60) ;;
    *) echo "Error: --every takes 5, 10, 15, 20, 30 or 60 (minutes)"; exit 2 ;;
esac

# Resolve workspace root (two levels up from this script)
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WORKSPACE="$(cd "$SCRIPT_DIR/../.." && pwd)"
SLUG="$(basename "$WORKSPACE" | tr '[:upper:]' '[:lower:]' | tr -c 'a-z0-9\n' '-')"
MARKER="${SLUG}-agent-scheduler"

# Verify we're in the right place
if [[ ! -f "$WORKSPACE/agents/scheduled-tasks.md" ]]; then
    echo "Error: Cannot find agents/scheduled-tasks.md in $WORKSPACE"
    echo "Copy scheduled-tasks.md from the plugin template to agents/ first."
    exit 1
fi

TICK="$SCRIPT_DIR/tick.sh"
[[ -x "$TICK" ]] || { echo "Error: $TICK missing or not executable"; exit 1; }

LOGS_DIR="$WORKSPACE/agents/scheduler/logs"
mkdir -p "$LOGS_DIR"

echo "Workspace: $WORKSPACE"
echo "Tick:      $TICK"

# Cadence: cron and systemd spell it differently; hourly keeps the old :07 slot.
if [[ "${EVERY:-60}" == "60" ]]; then
    CRON_WHEN="7 * * * *";           TIMER_WHEN="*:07";             HUMAN="every hour at :07"
else
    CRON_WHEN="*/$EVERY * * * *";    TIMER_WHEN="*:0/$EVERY";       HUMAN="every $EVERY minutes"
fi

if $SYSTEMD; then
    command -v systemctl >/dev/null || { echo "Error: systemctl not found"; exit 1; }
    UNIT_DIR="$HOME/.config/systemd/user"
    SERVICE="$UNIT_DIR/$MARKER.service"
    TIMER="$UNIT_DIR/$MARKER.timer"
    if [[ -z "$EVERY" && -f "$TIMER" ]]; then
        echo "Already installed. systemd timer: $TIMER"
        systemctl --user list-timers "$MARKER.timer" --no-pager || true
        exit 0
    fi
    mkdir -p "$UNIT_DIR"
    cat > "$SERVICE" <<UNIT_EOF
[Unit]
Description=Agent scheduler tick ($WORKSPACE)

[Service]
Type=oneshot
ExecStart=/bin/bash "$TICK"
StandardOutput=append:$LOGS_DIR/launchd.out.log
StandardError=append:$LOGS_DIR/launchd.out.log
UNIT_EOF
    cat > "$TIMER" <<UNIT_EOF
[Unit]
Description=Agent scheduler tick, $HUMAN ($WORKSPACE)

[Timer]
OnCalendar=$TIMER_WHEN
Persistent=true

[Install]
WantedBy=timers.target
UNIT_EOF
    systemctl --user daemon-reload
    systemctl --user enable --now "$MARKER.timer"
    echo "Installed. Scheduler will run $HUMAN; the harness runs only when a headless task is due."
    echo ""
    systemctl --user list-timers "$MARKER.timer" --no-pager || true
    echo ""
    echo "To remove: systemctl --user disable --now $MARKER.timer && rm $SERVICE $TIMER"
    echo "Logs: $LOGS_DIR/cron.log"
    exit 0
fi

# Check if cron entry already exists
if crontab -l 2>/dev/null | grep -q "$MARKER"; then
    if [[ -z "$EVERY" ]]; then
        echo "Already installed. Scheduler cron entry exists."
        echo ""
        echo "Current entry:"
        crontab -l | grep "$MARKER"
        exit 0
    fi
    # A new cadence replaces the old entry
    (crontab -l 2>/dev/null | grep -v "$MARKER" || true) | crontab -
fi

# Build the cron entry
CRON_ENTRY="$CRON_WHEN $TICK >> $LOGS_DIR/launchd.out.log 2>&1 # $MARKER"

# Append to crontab
(crontab -l 2>/dev/null || true; echo "$CRON_ENTRY") | crontab -

echo "Installed. Scheduler will run $HUMAN; the harness runs only when a headless task is due."
echo ""
echo "Entry:"
crontab -l | grep "$MARKER"
echo ""
echo "To remove: crontab -e and delete the line with '$MARKER'"
echo "Logs: $LOGS_DIR/cron.log"
