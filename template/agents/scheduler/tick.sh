#!/usr/bin/env bash
# Scheduler tick. Called by launchd, cron or a systemd user timer: hourly at :07 by
# default, or every 5 to 30 minutes (setup.sh / install-launchd.sh --every N) so a
# session task can start at 08:45.
#
# Step 0 tells idle agents about messages held for them (`goagentic send --flush`).
# Step 1 is a cheap gate (gate.py, no Claude): parse agents/scheduled-tasks.md and
# decide whether any enabled task is due right now. If none is, log one line and exit.
# Step 2 starts the day session of every due `session` task (`goagentic session`, in
# Herdr or T3 Code) and stamps its Last run.
# Step 3 runs the harness headlessly on agents/scheduler/prompt.md only when a `direct`
# or `agent` task is due.
#
# Harness = the coding-agent CLI that runs the tick. Read from `harness:` in the
# frontmatter of agents/CONVENTIONS.md (claude | codex | gemini | opencode | pi |
# cursor; default claude). Override with AGENT_HARNESS=<name>. AGENT_HARNESS_CMD="<cmd
# and flags>" replaces the whole command; the prompt is appended as its last argument.
#
# Model = `model:` in the same frontmatter (override: AGENT_MODEL), passed as --model
# in the harness's own syntax (e.g. opencode: openrouter/<id>). Absent = the CLI's default.
#
# Usage: bash agents/scheduler/tick.sh           # normal tick
#        bash agents/scheduler/tick.sh --dry-run # print what is due, never call the harness
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WORKSPACE="$(cd "$SCRIPT_DIR/../.." && pwd)"
REGISTER="$WORKSPACE/agents/scheduled-tasks.md"
LOGS_DIR="$SCRIPT_DIR/logs"
mkdir -p "$LOGS_DIR"
cd "$WORKSPACE"

DRY_RUN=false
[[ "${1:-}" == "--dry-run" ]] && DRY_RUN=true

log() { echo "$(date '+%Y-%m-%d %H:%M') $*" >> "$LOGS_DIR/cron.log"; }

# One tick at a time: at a short cadence a long headless run is still going when the
# next tick fires, and both would find its task due. mkdir is atomic and works on
# macOS, which has no flock.
if ! $DRY_RUN; then
  LOCK="$LOGS_DIR/.tick.lock"
  if ! mkdir "$LOCK" 2>/dev/null; then
    if [[ -f "$LOCK/pid" ]] && kill -0 "$(cat "$LOCK/pid" 2>/dev/null)" 2>/dev/null; then
      log "gate: previous tick still running"
      exit 0
    fi
    rm -rf "$LOCK"; mkdir "$LOCK"   # left behind by a tick that died
  fi
  echo $$ > "$LOCK/pid"
  trap 'rm -rf "$LOCK"' EXIT
fi

# nvm: launchd/cron start with a bare PATH; npx-based MCP servers need node.
export NVM_DIR="${NVM_DIR:-$HOME/.nvm}"
# shellcheck disable=SC1091
[[ -s "$NVM_DIR/nvm.sh" ]] && . "$NVM_DIR/nvm.sh" >/dev/null 2>&1 || true

# Find a CLI: PATH first, then the places installers put them.
find_bin() {
  if command -v "$1" >/dev/null 2>&1; then command -v "$1"
  elif [[ -x "$HOME/.claude/bin/$1" ]]; then echo "$HOME/.claude/bin/$1"
  elif [[ -x "/usr/local/bin/$1" ]]; then echo "/usr/local/bin/$1"
  elif [[ -x "$HOME/.local/bin/$1" ]]; then echo "$HOME/.local/bin/$1"
  elif [[ -x "/opt/homebrew/bin/$1" ]]; then echo "/opt/homebrew/bin/$1"
  fi
}

if ! command -v python3 >/dev/null; then
  log "gate: python3 missing, cannot evaluate register"
  exit 1
fi

# Step 0: messages held for a busy or absent session (goagentic send). Only when one
# is waiting, so an idle tick stays cheap.
if ! $DRY_RUN && grep -rqs "goagentic send, held" "$WORKSPACE"/agents/*/memory/scheduled/inbox.md "$WORKSPACE"/agents/*/*/memory/scheduled/inbox.md 2>/dev/null; then
  GOAGENTIC="$(find_bin goagentic)"
  if [[ -n "$GOAGENTIC" ]]; then
    "$GOAGENTIC" send --flush --root "$WORKSPACE" >> "$LOGS_DIR/cron.log" 2>&1 || log "send --flush failed"
  fi
fi

DUE="$(python3 "$SCRIPT_DIR/gate.py" "$REGISTER")" || rc=$?
rc=${rc:-0}
if [[ $rc -eq 2 ]]; then
  log "gate: no register at agents/scheduled-tasks.md"
  exit 0
fi
SESSIONS="$(python3 "$SCRIPT_DIR/gate.py" "$REGISTER" --sessions)"

if [[ -z "$DUE" && -z "$SESSIONS" ]]; then
  log "gate: no tasks due"
  $DRY_RUN && echo "no tasks due"
  exit 0
fi

if $DRY_RUN; then
  [[ -n "$DUE" ]] && echo "due: $DUE"
  if [[ -n "$SESSIONS" ]]; then
    while IFS='|' read -r id agent _ceiling _task; do
      echo "session due: $id ($agent)"
    done <<< "$SESSIONS"
  fi
  exit 0
fi

# Step 2: session tasks. `goagentic session` starts the agent in Herdr or T3 Code, or
# says it already has a live session; either way the day is covered and Last run is
# stamped. A failure leaves Last run alone, so the next tick tries again until the
# gate's catch-up window closes.
if [[ -n "$SESSIONS" ]]; then
  GOAGENTIC="$(find_bin goagentic)"
  while IFS='|' read -r id agent ceiling task; do
    if [[ -z "$GOAGENTIC" ]]; then
      log "session: $id ($agent) due but the goagentic CLI was not found"
      continue
    fi
    topic="$task"
    [[ -n "$ceiling" ]] && topic="$task (Autonomy ceiling until the principal speaks: $ceiling.)"
    if result="$("$GOAGENTIC" session "$agent" "$topic" --root "$WORKSPACE" 2>&1)"; then
      log "session: $id ($agent): $result"
      python3 "$SCRIPT_DIR/gate.py" "$REGISTER" --stamp "$id" || log "session: $id: could not stamp Last run"
    else
      log "session: $id ($agent) failed: $result"
    fi
  done <<< "$SESSIONS"
fi

[[ -z "$DUE" ]] && exit 0

# Which harness runs the tick
HARNESS="${AGENT_HARNESS:-}"
if [[ -z "$HARNESS" && -f "$WORKSPACE/agents/CONVENTIONS.md" ]]; then
  HARNESS="$(sed -n '1,/^---$/!d;s/^harness:[[:space:]]*//p' "$WORKSPACE/agents/CONVENTIONS.md" | sed 's/[[:space:]]*#.*//' | head -1)"
fi
HARNESS="${HARNESS:-claude}"

MODEL="${AGENT_MODEL:-}"
if [[ -z "$MODEL" && -f "$WORKSPACE/agents/CONVENTIONS.md" ]]; then
  MODEL="$(sed -n '1,/^---$/!d;s/^model:[[:space:]]*//p' "$WORKSPACE/agents/CONVENTIONS.md" | sed 's/[[:space:]]*#.*//' | head -1)"
fi

# Framework root for non-plugin harnesses: with `extends: plugin` the master
# conventions and reference files live there. Newest Claude plugin cache is the fallback.
if [[ -n "${AGENT_FRAMEWORK_ROOT:-}" ]]; then
  export AGENT_FRAMEWORK_ROOT
else
  newest="$(ls -d "$HOME"/.claude/plugins/cache/*/agents/* 2>/dev/null | sort -V | tail -1 || true)"
  [[ -n "$newest" ]] && export AGENT_FRAMEWORK_ROOT="$newest"
fi

PROMPT="Read agents/scheduler/prompt.md and follow its instructions exactly. The gate script found these tasks due now: $DUE. Verify against the register, then execute only due tasks."

if [[ -n "${AGENT_HARNESS_CMD:-}" ]]; then
  read -r -a CMD <<< "$AGENT_HARNESS_CMD"
  TAIL=()
  HARNESS="custom (${CMD[0]})"
else
  # The CLI's executable, where it differs from the harness name
  case "$HARNESS" in cursor) EXE=cursor-agent ;; *) EXE="$HARNESS" ;; esac
  BIN="$(find_bin "$EXE")"
  if [[ -z "$BIN" ]]; then
    log "gate: due=[$DUE] but $HARNESS CLI ($EXE) not found"
    exit 1
  fi
  # Unattended run: no one can answer an approval prompt, so each harness gets its
  # own "skip approvals" flag. Same trust level as before, only the CLI differs.
  case "$HARNESS" in
    claude)   CMD=("$BIN" -p); TAIL=(--dangerously-skip-permissions --max-turns 50) ;;
    codex)    CMD=("$BIN" exec -C "$WORKSPACE" --dangerously-bypass-approvals-and-sandbox); TAIL=() ;;
    gemini)   CMD=("$BIN" --approval-mode yolo); TAIL=() ;;
    opencode) CMD=("$BIN" run --auto --dir "$WORKSPACE"); TAIL=() ;;
    # pi never asks before a tool call; --approve trusts the workspace's .agents/skills
    pi)       CMD=("$BIN" -p --approve); TAIL=() ;;
    cursor)   CMD=("$BIN" -p --force --trust --workspace "$WORKSPACE"); TAIL=() ;;
    *)
      log "gate: due=[$DUE] but harness '$HARNESS' is unknown (claude|codex|gemini|opencode|pi|cursor)"
      exit 1 ;;
  esac
  [[ -n "$MODEL" ]] && CMD+=(--model "$MODEL")
fi

log "gate: due=[$DUE] — starting $HARNESS"
# ${TAIL[@]+...} keeps bash 3.2 (macOS /bin/bash) happy with an empty array under set -u
"${CMD[@]}" "$PROMPT" ${TAIL[@]+"${TAIL[@]}"} >> "$LOGS_DIR/cron.log" 2>&1
