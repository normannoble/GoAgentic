---
description: How the agents plugin works — the commands, the flow from setup to daily use, what an agent is made of, and fixes for common problems. Use /agents:help, or /agents:help <command> for one command.
disable-model-invocation: true
allowed-tools: Read, Glob
argument-hint: [start|wrap|close|list|status|next|doctor|harness|schedule|ask|new|init]
---

# /agents:help — Guide

If `$ARGUMENTS` names a command, read `${CLAUDE_PLUGIN_ROOT}/skills/<command>/SKILL.md` (if the variable is empty, glob `~/.claude/plugins/cache/*/agents/*/skills/<command>/SKILL.md` and take the highest version; in copied mode use `.claude/skills/agents/skills/<command>/SKILL.md`). Print its `description` and `argument-hint`, then explain what it does in five lines or fewer, in plain words. Stop.

Otherwise your whole reply is the guide below, **as is**. Start with its first heading. No sentence before it, nothing after it. Do not read any file.

---

# Agents — quick guide

An **agent** is a named, persistent collaborator that lives in this repo as markdown files. It keeps its own memory, its own action tracker, and a level of autonomy you set. You start it by name and it becomes that agent for the session.

## Commands

| Command | What it does |
|---------|--------------|
| `/agents:init` | Set up this repo as a workspace. Run once. Re-run to backfill missing pieces. |
| `/agents:new` | Design and create an agent. Asks you questions. |
| `/agents:start <name>` | Start an agent. It reads its files and tells you its priorities. |
| `/agents:start <name> <topic>` | Start an agent and work on one thing. |
| `/agents:start <name> close` | End the session. The agent saves memory and updates its tracker. |
| `/agents:wrap` | End the active session and save state (memory, tracker, commit). Run from inside the session; no name needed. |
| `/agents:close` | Same as `/agents:wrap`, then clears the conversation for a fresh start. |
| `/agents:list` | List agents. Add `<scope>` to filter, `all` to include retired ones. |
| `/agents:status` | Live board: each agent's role, current focus, and freshness. |
| `/agents:next` | The single next best action across all agents, and why. |
| `/agents:doctor` | Health review. Finds bloat, stale trackers, missing files. Recommends fixes. Changes nothing. |
| `/agents:harness` | Show which CLI each agent runs under — peer sessions and ticks — and whether it is installed. Changes nothing. |
| `/agents:ask <name> "<request>"` | Ask another agent in this workspace. Opens a pane, runs it as a peer, reads its written reply, closes the pane. Herdr or T3 Code (a thread instead of a pane). |
| `/agents:delegate <name> "<work order>"` | From inside a **lead**: hand a member (an agent whose `context.md` says `lead: <you>`) a work order. It does the work in its own pane under its own autonomy, asks the lead its questions, hands back for review. Herdr or T3 Code. |
| `/agents:schedule` | Unattended tasks. `add`, `list`, `remove <id>`, `enable`/`disable <id>`, `status`, `install` (the timer, hourly or `--every 15`). A `session` task starts an agent in Herdr or T3 Code at a set time. |
| `/agents:help <command>` | Details for one command. |

**Dashboard (outside Claude):** `goagentic dash` shows every agent's next item, harness, health and what waits on you, with no session running; `enter` opens an agent in its harness, `c` changes the harness. `goagentic dash --fleet` shows every workspace under `~/agents`, one row each. In Herdr, `prefix+a` opens the dashboard and `prefix+shift+a` the fleet. Install or update it with `curl -fsSL https://raw.githubusercontent.com/normannoble/GoAgentic/main/install.sh | sh -s -- --dash`.

## The flow

1. **First time in a repo:** `/agents:init`, then `/agents:new`.
2. **Each working session:** `/agents:start <name>` (or with a topic). Do the work. `/agents:wrap` when done (or `/agents:close` to also clear the context).
3. **When you do not know where to go:** `/agents:status` for the whole board, `/agents:next` for the one move. Or, without starting anything, the dashboard (`prefix+a` in Herdr, or `goagentic dash`).
4. **Once a week or so:** `/agents:doctor`. Run the commands it gives you.
5. **When one agent needs another:** `/agents:ask <name> "<request>"` from inside the asking agent's session. Same workspace only. The reply lands in `agents/<Name>/peer/`. To tell a live agent something that needs no reply, run `goagentic send <name> "<message>" --from <you>` in a terminal: it is typed into the agent's session when idle, else held in its inbox.
6. **When you want one agent to run the others:** make it a lead. Give each member `lead: <Lead>` in its `context.md`, agree an outcome with the lead, and it hands out the work with `/agents:delegate`, answers what it can and brings you the rest. See `template/agents/reference/task.md`.
7. **For work that should happen without you:** `/agents:schedule add`, then `/agents:schedule install` once. A timer checks every hour (or every 15 minutes) and runs Claude only when a task is due. Results land in the agent's inbox and surface at its next start.
8. **Inside a session, three shorthands:** `#N?` asks what item N needs from you (with a recommendation, or who it really waits on); `mine?` lists everything in that agent's tracker waiting on you, quickest first; `sweep` runs the full tracker pass now: the agent fixes what it can, then shows you one table of changes and one batch of questions. Each agent also proposes a sweep itself once a week.

Always run these from the workspace root (the folder that holds `agents/`).

## What an agent is made of

```
agents/<Name>/
  role.md        what it does and its goals
  soul.md        how it thinks and talks
  autonomy.md    what it may do alone (L1 ask … L5 act and report)
  tools.md       the tools it may use
  actions.md     its action tracker (P1 / P2 / P3, Completed)
  context.md     scope, title, extra files to read at startup
  MEMORY.md      index of its memory
  memory/        standing/ (durable) and sessions/ (one per session)
  reference/     optional: situational rules and detail, read on demand
  items/         optional: history notes the tracker points to, read on demand
  peer/          replies to /agents:ask requests
  playbooks/     repeatable procedures with triggers
```

`agents/CONVENTIONS.md` holds the rules for this workspace. It is short and says `extends: plugin`. The full rules ship inside the plugin. The workspace file wins on conflict.

## Common problems

- **"Unknown command" after an update.** Restart Claude Code. Plugins load at start.
- **An agent starts slowly or uses many tokens.** Run `/agents:doctor`. Usually the tracker or standing memory has grown. The doctor names the file.
- **An agent is gone from `/agents:list`.** It is retired. `/agents:list all` shows it. `/agents:start <name>` still works.
- **"the name agents is already taken by an installed plugin".** The repo has an in-repo copy of the plugin (copied mode) and the marketplace plugin is also installed. Keep one. Marketplace: `claude plugin uninstall agents@normannoble`. Or delete `.claude/skills/agents/`.
- **Update the plugin:** `claude plugin marketplace update normannoble && claude plugin update agents@normannoble`, then restart.
- **Use the agents from Codex, Gemini CLI, OpenCode, Pi, or Cursor CLI.** Clone the framework repo and run `bash harness/install.sh <codex|gemini|opencode|pi|cursor> <workspace>`. Same agents, same files. Commands are `$agents-start <name>` in Codex, `/agents:start <name>` in Gemini, `/agents-start <name>` in OpenCode, Pi and Cursor.
- **Pick a model (OpenRouter and others).** `model: <id>` in `agents/CONVENTIONS.md` frontmatter (or one agent's `context.md`) is passed to the CLI as `--model` for ticks and peer panes, in that CLI's own syntax. OpenRouter is a model provider, not a harness: use it through OpenCode (`model: openrouter/<id>`) or Pi (`model: openrouter/<id>`, with `OPENROUTER_API_KEY` set).

Source and docs: https://github.com/normannoble/GoAgentic
