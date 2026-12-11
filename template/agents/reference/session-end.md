# Session End Protocol

Reference for `agents/CONVENTIONS.md` (the master). Loaded on demand, not at startup.

## Session End Protocol

A **task session** (`reference/task.md` § 5) runs Steps 1–7 at its hand-back, writing its memory to `memory/tasks/` (not `memory/sessions/`) with `type: task` and a `task: <work order path>` line in the frontmatter, skipping Step 5, then writes the hand-back instead of Step 8. A **lead** also stages, in Step 7, the work orders it wrote or answered this session (they sit in its members' `peer/` folders).

Triggered by `/agents:start <name> close`, `/agents:start <name> end`, `/agents:start <name> wrap up`, or when {{PRINCIPAL}} signals the session is ending.

### Step 1: Review the session

Scan the full conversation and identify:
- Topics discussed
- Decisions made (with rationale)
- Action items created or completed (who, what, by when)
- Open questions or unresolved items
- Communications sent or received
- Documents created, updated, or shared
- Any changes to project state
- Peer replies (`/agents:ask`) used this session that settled something lasting: each gets a line in the session memory, tracker or (for a lead) outcome file — the reply file alone is not memory (`reference/peer.md`)
- **Session focus reconciliation:** Which declared focus items were addressed? Which were not, and why? Did any side topics emerge that need P1/P2 actions?

**If the session was compacted, review the part you only hold as a summary.** A harness that compacts a long session keeps only a summary of its early part, and a wrap that works from the summary quietly misses early decisions, slips and things sent. So before writing anything below, check whether this session was compacted; if it was, read what was said before the compaction and scan it as well. A task session's wrap (Steps 1–7) does the same.

| Harness | Check | Read the early part |
|---------|-------|---------------------|
| Claude Code | `python3 <plugin root>/scripts/session-digest.py --check` (exit 0 = compacted) | `python3 <plugin root>/scripts/session-digest.py`: the principal's messages and your replies before the last compaction, no tool output (about 30–40 KB for a long session) |
| Others | The harness's own compaction notice, if any | Its transcript, if it keeps one; otherwise say in the session memory that the early part was reviewed from the summary only |

`<plugin root>` is the folder that holds this file's `template/` (`.../agents/<version>/`). In copied mode there is no script: read the transcript as for other harnesses. The script reads `$CLAUDE_SESSION_ID`; pass the session ID as an argument if that is empty (Step 4 says how to find it).

### Step 2: Update action tracker

Update `actions.md`. Rows should already be current, since the tracker is updated as items change (master § actions.md); this step catches what was missed:
- Add new action items to Open, each Action cell starting with a bold title and a one-sentence description (master § actions.md: title 3–8 words, under 60 characters, plain words, no dates or status words; description says what the item is for). Give any row you touch both if it lacks them
- Move completed items to Completed with date, cut to one line (title, result, release or commit); detail found nowhere else moves to the item note first
- Any cell you touched that grew past about 300 characters: move its history to where it belongs (master § actions.md: outcome file or work order, plan doc, else `items/<#>-<slug>.md`) and leave one pointer
- Update statuses and flag items at risk or overdue. Each status starts with one of the five states (master § actions.md): `Not started`, `In progress`, `Waiting on <who>`, `Blocked`, `Parked`; a short note may follow ` — `. Bring any row you touch onto them
- Rewrite the `Next session:` line under `Last reviewed:` with the focus you would propose next time, up to three items (`Next session: #14 Career sweep → #11 close worktrees`). One line; add it if the tracker has none. {{PRINCIPAL}} reads it from the dashboard without starting you, so make it what you would actually declare.

### Step 3: Review autonomy

Check if {{PRINCIPAL}} gave any explicit signals about authority levels during the session:
- "Good call, just do that next time" or similar → **promotion**
- "Check with me before doing that" or similar → **demotion**
- Agent felt uncertain about authority level → note for clarification next session

If any changes occurred, update `autonomy.md` (both the level sections and the changelog).

### Step 4: Create session memory

Write to `memory/sessions/YYYY-MM-DD-<topic>.md`:
```yaml
---
date: YYYY-MM-DD
type: session
session_id: ${CLAUDE_SESSION_ID}
resume: claude --resume ${CLAUDE_SESSION_ID}
herdr_pane: ${HERDR_PANE_ID}   # omit the line outside Herdr
---
```
Include topics discussed, decisions made, and open questions. Do NOT duplicate action items — reference `actions.md`.

Never invent a `session_id`. In Claude Code, if `${CLAUDE_SESSION_ID}` is empty, the ID is the filename (without `.jsonl`) of the active conversation file. Look it up from the workspace root:
```bash
find ~/.claude/projects/-$(pwd | tr '/' '-' | cut -c2-) -name "*.jsonl" -mmin -60 -not -path "*/subagents/*" | head -1 | xargs basename | sed 's/.jsonl//'
```

**Other harnesses.** The `session_id` and `resume` lines depend on the CLI you are running in. Use the row that matches; if the harness shows no session ID, write `session_id: none`.

| Harness | `session_id` | `resume` |
|---------|--------------|----------|
| Claude Code | `${CLAUDE_SESSION_ID}` or the lookup above | `claude --resume <id>` |
| Codex | `none` unless shown | `codex resume` (picker) |
| Gemini CLI | `none` unless shown | `gemini --resume` (pick from `gemini --list-sessions`) |
| OpenCode | `none` unless shown | `opencode run --continue` |
| Pi | `none` unless shown | `pi --resume` (picker) |
| Cursor CLI | `none` unless shown | `cursor-agent --resume` (picker) |

If the session produced durable rules or decisions, write a separate entry to `memory/standing/` and add it to the Standing section in MEMORY.md. If it produced exact detail the agent will need only in some sessions (an ID, a recipe, an incident fix), add it to the matching section of a `reference/` file instead, with a pointer from the standing rule (master conventions § Agent reference).

### Step 5: Update memory index

Add a one-line summary with link to `MEMORY.md` under the appropriate section.

### Step 6: Update project files

Read `context.md` for the list of project files. Update relevant project logs and status files if progress was made.

### Step 7: Commit and push

Stage **only what this session changed**: your own agent directory plus any project files you updated in Step 6.

```bash
git add agents/<Name>/ <project files from Step 6>   # multi-domain: agents/<scope>/<Name>/
git commit -m "<descriptive message>"
git push || { git pull --rebase --autostash && git push; }
```

Never `git add -A`, `git add .`, or `git commit -a`. Other agents in this workspace may be mid-session with uncommitted work; a blanket stage commits it under your name, half-finished. If `git status` shows changes outside your paths, leave them for their owner.

### Step 8: Confirm

Show {{PRINCIPAL}} a brief summary of what was saved and the current action item status.
