---
description: Manage the workspace's unattended scheduled tasks — list, add, remove, enable, disable a task in agents/scheduled-tasks.md; check the timer and last runs with status; install the launchd/cron/systemd timer (hourly, or every 15 minutes for session tasks). Use /agents:schedule, /agents:schedule add, /agents:schedule status.
disable-model-invocation: true
allowed-tools: Read, Write, Edit, Glob, Grep, Bash(date), Bash(ls), Bash(tail), Bash(launchctl list), Bash(crontab -l), Bash(systemctl --user list-timers:*), Bash(bash agents/scheduler/tick.sh --dry-run), Bash(bash agents/scheduler/install-launchd.sh:*), Bash(bash agents/scheduler/setup.sh:*), Bash(uname), AskUserQuestion
argument-hint: [list | add | remove <id> | enable <id> | disable <id> | status | install [--every N] [--systemd]]
---

# /agents:schedule — Scheduled Tasks

You manage the task register at `agents/scheduled-tasks.md` and the timer that runs it. You never run a task yourself and never change anything but the register and the timer.

## Setup check

Glob for `agents/scheduled-tasks.md` and `agents/scheduler/tick.sh`. If either is missing, say `Scheduler not set up. Run /agents:init (it backfills the scheduler folder).` and stop.

Read the register. Each task is a `### <id>` block with these fields, one per line: `Schedule` (cron in backticks + human note), `Agent`, `Execution` (`direct` | `agent` | `session`), `Autonomy ceiling` (L3–L5), `Task`, `Enabled`, `Last run`, `Created`, and optional `Note`/`Updated` lines.

Route on the first word of `$ARGUMENTS` (empty = `list`).

## list

Table, one row per task: `| Id | Agent | Schedule | Mode | Ceiling | Enabled | Last run |`. Below it one line: `Timer: <installed as <label>, <hourly | every N minutes> | not installed>` (macOS: `launchctl list | grep agent-scheduler`; Linux: `crontab -l | grep agent-scheduler`, or `systemctl --user list-timers | grep agent-scheduler`). End with `Add: /agents:schedule add · Status: /agents:schedule status`.

## add

Ask, in one AskUserQuestion call, for what is not obvious from `$ARGUMENTS`:
1. **Agent** — must be an existing active agent (glob `agents/*/context.md`).
2. **When** — plain words ("every Friday 10:00", "1st of the month 09:00"). Convert to a 5-field cron. Confirm the conversion back in words.
3. **Mode** — `direct` (mechanical, no judgment, reads only named files), `agent` (loads the agent's trimmed tick context) or `session` (starts the agent as a real interactive session in Herdr or T3 Code at that time, so it is already up when the principal arrives; the task is its first instruction). Offer `session` when the principal says they want an agent up or running at a time.
4. **What** — the task text. Push for precision: every file to read, every channel or record ID, and what must NOT be touched. Ticks cannot ask questions.

Then set the ceiling: `direct` → L4; `agent` and `session` → L3 unless the principal asks for L4. Never L2/L1 (the scheduler skips those). For `session`, the ceiling holds until the principal speaks in that session.

Read `agents/scheduler/policies.md` and check the task against it (no email sends, no writes to shared records without an explicit ID, no messages outside the named channels). Say if something in the task text conflicts and get a fix before writing.

Append the block to `## Tasks` with `Enabled: true`, `Last run: never`, `Created: <today>`. Id is a lowercase-hyphen slug. Remove the shipped `example-task` block if it is still there and still disabled.

If the agent has no `memory/scheduled/inbox.md`, create it with a one-line header (`# Scheduled-run inbox — <Agent>`) so ticks have somewhere to write.

A `session` task starts within one tick of its time, so a time that is not on a tick (08:45 on an hourly :07 timer) needs a finer timer: if the timer is hourly or not installed, say `Timer: hourly. 08:45 needs /agents:schedule install --every 15`. A session task also needs the `goagentic` CLI on this machine and Herdr or T3 Code running when it fires; check `command -v goagentic` and say if it is missing.

Finish: show the block, then `Timer: <installed | not installed — run /agents:schedule install>`. Say that the register change is uncommitted and the next interactive session with the agent commits it.

## remove <id> / enable <id> / disable <id>

Find the block. `remove` deletes it (show it first, one confirmation). `enable`/`disable` flip the `Enabled` field. Say what changed and that it is uncommitted.

## status

Show:
- Timer: label and whether loaded (`launchctl list` / `crontab -l`).
- `bash agents/scheduler/tick.sh --dry-run` → what is due right now.
- Last 5 gate lines from `agents/scheduler/logs/cron.log` (`tail`); session starts and skips are logged there as `session: <id> (<Agent>): …`.
- The newest `## ` entry in the newest `agents/scheduler/logs/YYYY-MM.md`.
- For each agent with `memory/scheduled/inbox.md`: count of `UNPROCESSED` entries. If any, say `Drain: /agents:start <Agent>`.

## install

Cadence: hourly at :07 is the default. If any enabled task has `Execution: session`, or a time that is not on the hour, install with `--every 15` (5, 10, 15, 20 or 30 also work); `$ARGUMENTS` can carry it. `uname` → macOS: run `bash agents/scheduler/install-launchd.sh [--every N]`; Linux: `bash agents/scheduler/setup.sh [--every N]` (cron), or with `--systemd` for a systemd user timer when there is no `crontab` or the principal prefers it. Running it again with a new `--every` changes the cadence. Show the script's output. Then set `scheduler: launchd` (or `cron`, `systemd`) in the frontmatter of `agents/CONVENTIONS.md`. Say: `Timer fires <hourly at :07 | every N minutes>. The harness runs only when a direct or agent task is due; session tasks start the agent's session. Check: /agents:schedule status`.

## Rules

- Do not commit.
- Do not edit `agents/scheduler/prompt.md` or `policies.md`; those come from the plugin.
- Do not run a task by hand. To test one, tell the principal to lower nothing and use `--dry-run` plus wait for the timer, or run `bash agents/scheduler/tick.sh` themselves.
