# GoAgentic

A convention-based system for building persistent AI collaboration partners in [Claude Code](https://docs.anthropic.com/en/docs/claude-code). Agents that challenge your thinking, drive the agenda, and hold you accountable — not task runners that wait for instructions.

## Why This Approach

Most AI agent setups build obedient assistants. You tell them what to do, they do it, they report back. That works for repeatable tasks with clear playbooks. It fails for the work that actually needs a collaborator — strategy, prioritisation, synthesis, judgment under ambiguity.

This framework takes the opposite position. Agents are **drivers, not passengers.** At session start, the agent reviews its action tracker, checks for inbound communications, and declares what it thinks the priorities are. You agree, redirect, or override — but the agent sets the agenda. When conversation drifts from declared priorities, the agent notices and names it. Not rigidly, but consciously. Drift becomes a decision, not an accident.

The autonomy model isn't about delegation. It's about **calibrating collaboration.** An agent at L3 (Intend) doesn't just do more stuff unsupervised — it exercises more judgment independently. You do different work as autonomy rises: steering instead of deciding, correcting instead of approving. The collaboration gets richer, not thinner.

See [PHILOSOPHY.md](PHILOSOPHY.md) for the full position.

## Quick Start

### Install as a plugin (recommended)

Inside Claude Code:

```
/plugin marketplace add normannoble/GoAgentic
/plugin install agents@normannoble
```

Or from the shell:

```bash
claude plugin marketplace add normannoble/GoAgentic
claude plugin install agents@normannoble
```

This gives every project these skills:

| Skill | What it does |
|-------|--------------|
| `/agents:help` | The guide: commands, the flow, what an agent is, common fixes |
| `/agents:init` | Set up the current repo as a workspace (run once) |
| `/agents:new` | Design and create an agent |
| `/agents:start <name>` | Run an agent (`<name> <topic>` to work on something, `<name> close` to end) |
| `/agents:wrap` | End the active session from inside it — save tracker, memory, and commit |
| `/agents:close` | Same as `/agents:wrap`, then clears the conversation for a fresh start |
| `/agents:list` | List agents (`<scope>` to filter, `all` to include retired) |
| `/agents:status` | Live org status board |
| `/agents:next` | The single next best action across the org |
| `/agents:doctor` | Health review: startup cost, tracker and memory hygiene, staleness. Read-only, recommends the next commands |
| `/agents:harness` | Show which CLI each agent runs under — peer sessions and ticks — and whether it is installed. Read-only |
| `/agents:ask` | Ask another agent in the same workspace (Herdr or T3 Code): fresh pane, peer session, written reply, pane closed |
| `/agents:delegate` | A lead hands one of its members a work order (Herdr or T3 Code): the member does the work in its own pane under its own autonomy, asks the lead its questions, hands back for review |
| `/agents:schedule` | Unattended tasks: `add`, `list`, `remove`, `enable`, `disable`, `status`, `install` the launchd/cron/systemd timer (hourly, or `--every 15`). A gate script runs Claude only when a task is due; a `session` task starts the agent's own session in Herdr or T3 Code instead |

Then, in the repo where you want agents:

```
/agents:init
/agents:new
/agents:start <name>
```

`/agents:init` asks for your name and a naming tradition, then writes a short `agents/CONVENTIONS.md` that `extends: plugin`. The full conventions ship inside the plugin; the workspace file holds only your overrides and wins on conflict. Update the plugin later with:

```bash
claude plugin marketplace update normannoble && claude plugin update agents@normannoble
```

### Add the dashboard (optional)

See what every agent wants to do next, and what is waiting on you, without starting any of them:

```bash
curl -fsSL https://raw.githubusercontent.com/normannoble/GoAgentic/main/install.sh | sh -s -- --dash
```

This installs the `goagentic` CLI into `~/.local/bin` (prebuilt for macOS and Linux, no Go needed). If you use [Herdr](https://herdr.dev), it also installs a plugin and binds `prefix+a` to open the dashboard in any Space. Without Herdr, run `goagentic dash` from a workspace. Run the same line again to update. See [Dashboard](#dashboard).

### Use it from Codex, Gemini CLI, OpenCode, Pi, or Cursor CLI

The agents are markdown; only the command layer is harness-specific. From a clone of this repo:

```bash
bash harness/install.sh codex    /path/to/workspace   # or gemini, opencode, pi, cursor
bash harness/install.sh gemini   /path/to/workspace --user          # user-level commands for every repo
bash harness/install.sh opencode /path/to/workspace --set-default   # ticks and peer panes use this CLI too
```

It writes thin wrapper skills into `.agents/skills/agents-<cmd>/` (the Agent Skills folder they all read), native slash commands where the harness has them (`.gemini/commands/agents/*.toml`, `.opencode/commands/agents-*.md`, `.pi/prompts/agents-*.md`; Codex and Cursor use the skills directly), and the `## Agents` block in `AGENTS.md` or `GEMINI.md`. Each wrapper points at this checkout, so `git pull` updates every harness at once. Nothing under `.claude/` is touched; Claude Code keeps using the plugin.

| Harness | Start an agent | Any command |
|---------|----------------|-------------|
| Claude Code | `/agents:start <name>` | `/agents:<cmd>` |
| Codex | `$agents-start <name>` | `$agents-<cmd>` |
| Gemini CLI | `/agents:start <name>` | `/agents:<cmd>` |
| OpenCode | `/agents-start <name>` | `/agents-<cmd>` |
| Pi | `/agents-start <name>` | `/agents-<cmd>` |
| Cursor CLI | `/agents-start <name>` | `/agents-<cmd>` |

`harness: <name>` in the workspace's `agents/CONVENTIONS.md` frontmatter picks which CLI the scheduler (`tick.sh`) and `/agents:ask` peer panes use: `claude -p`, `codex exec`, `gemini --approval-mode yolo`, `opencode run --auto`, `pi -p`, or `cursor-agent -p --force`. Default `claude`. Not ported: the gap-notice hook (Claude Code hooks only) and `${CLAUDE_SESSION_ID}` in session memories (each harness has its own resume command; see `template/agents/reference/session-end.md`).

#### Choosing a model (OpenRouter and others)

The framework never picks a model; each CLI uses its own default. To choose one, set `model:` in `agents/CONVENTIONS.md` frontmatter (every tick and peer pane) or in one agent's `context.md` (that agent's peer panes). It is passed to the CLI as `--model <value>`, so write it the way that CLI expects:

```yaml
harness: opencode
model: openrouter/qwen/qwen3-coder   # opencode and pi: <provider>/<model id>
```

[OpenRouter](https://openrouter.ai) is a model provider, not a harness. Use it through OpenCode or Pi: set `OPENROUTER_API_KEY` and a `model: openrouter/<id>`. Cursor CLI runs only the models in Cursor's own list (`cursor-agent --list-models`); a free Cursor plan allows only `model: auto`.

### Install by copying (the installer)

If you would rather have every file inside your repo, with the same `/agents:*` commands:

```bash
curl -fsSL https://goagentic.sh/install.sh | sh
```

The installer downloads the release asset for your operating system and architecture, verifies its SHA-256 checksum, and opens an interactive terminal wizard. It collects the target repository, principal, naming tradition, and optional components, then shows the complete installation plan before writing anything. No Python or Go installation is required.

### Run from a source checkout

Developing the installer requires Go 1.25.8 or newer:

```bash
git clone https://github.com/normannoble/GoAgentic.git
cd GoAgentic
./setup.sh
```

`setup.sh` builds a temporary native binary from the checkout and runs the same wizard. It does not install anything globally.

The CLI is written in Go and uses Charm's [Huh](https://github.com/charmbracelet/huh) forms with a project-owned Lip Gloss theme. Framework templates and skills are embedded in the release binary.

### Public installer

`install.sh` is the release bootstrap served by the project domain:

```bash
curl -fsSL https://goagentic.sh/install.sh | sh
```

The bootstrap detects macOS or Linux and ARM64 or AMD64, downloads the pinned binary from GitHub Releases, verifies the adjacent `.sha256` file, and runs `goagentic init`. The temporary binary is removed when setup exits.

To test that exact release path locally from Nushell before publishing:

```nu
with-env {GO111MODULE: on} {
  go build -o dist/goagentic ./cmd/goagentic
}
let target = (mktemp -d)
git -C $target init -q
$env.AGENT_FRAMEWORK_BINARY = (pwd | path join dist goagentic)
./install.sh $target
hide-env AGENT_FRAMEWORK_BINARY
```

### Releasing the CLI

A merge does not update the CLI downloaded by `install.sh`. Publish a new release when the Go CLI, embedded framework templates, or embedded skills change. Documentation-only and website-only changes do not require a CLI release.

First, choose the next version and update the fallback `VERSION` near the top of `install.sh`. The release tag must match it exactly; for example, `VERSION=${AGENT_FRAMEWORK_VERSION:-0.1.1}` requires the tag `v0.1.1`. Commit that version bump and get it merged into `main` before tagging.

From an up-to-date `main` checkout, create and push the matching tag:

```nu
git switch main
git pull --ff-only
git tag v0.1.1
git push origin v0.1.1
```

Pushing the tag starts `.github/workflows/release.yml`. The workflow verifies the version, runs the tests and shell checks, builds checksummed binaries for macOS and Linux on ARM64 and AMD64, smoke-tests the bootstrap, and publishes the GitHub Release.

Watch the run and verify the published release with GitHub CLI:

```nu
let run_id = (gh run list --workflow release.yml --limit 1 --json databaseId --jq '.[0].databaseId')
gh run watch $run_id
gh release view v0.1.1
```

Always increment the version for a new release. Do not move or reuse an existing release tag.

### Automation and CI

The same installer has a fully non-interactive interface:

```bash
curl -fsSL https://goagentic.sh/install.sh | sh -s -- ./my-repo \
  --principal Fauzaan \
  --naming roman \
  --skills \
  --workspace \
  --no-claude \
  --conflict fail \
  --yes
```

Use `--dry-run` to preview without writing and add `--json` for machine-readable output. An unresolved inspection is returned with `plan.ready: false`; automation should check that field. `--yes` approves the final plan but never implies that customized files may be overwritten.

## What Gets Installed

The framework installs two layers of conventions and the runtime skills:

### Workspace Layer

- **`CONVENTIONS.md`** — Workspace structure: folder layout (thinking, work, knowledge, outputs, agents), INDEX.md patterns, knowledge system, deliverables vs. reports, lifecycle flows
- **`PHILOSOPHY.md`** — The principles behind the framework
- **Standard directories** — `thinking/`, `work/projects/`, `work/operations/`, `knowledge/` (with categories), `outputs/`, `agents/`

### Agent Layer

- **`agents/CONVENTIONS.md`** — The agent framework: structure, autonomy model, session lifecycle, tooling, playbooks. Organized into 4 parts:
  1. **Agent Structure** — file reference, naming, directory layout
  2. **Autonomy** — L1-L5 authority ladder, promotion/demotion, intent-based communication
  3. **Session Lifecycle** — startup sequence, priority declaration, compass check, drift management, session end protocol
  4. **Supporting Systems** — memory, skills, tooling (3-level architecture), INDEX.md maintenance, playbooks
- **`agents/tools/INDEX.md`** — Shared tool index (credential types, status, references)

### Runtime Skills

- **`skills/start/SKILL.md`** — Router skill that activates agents (`/agents:start <name>`)
- **`skills/wrap/SKILL.md`**, **`skills/close/SKILL.md`** — End the session (`/agents:wrap`, `/agents:close`); `close` also clears the conversation
- **`skills/list/SKILL.md`**, **`skills/status/SKILL.md`**, **`skills/next/SKILL.md`** — Org views (`/agents:list`, `/agents:status`, `/agents:next`)
- **`skills/help/SKILL.md`** — In-product guide (`/agents:help`)
- **`skills/doctor/SKILL.md`** — Health review (`/agents:doctor`); thresholds mirror the master conventions
- **`skills/harness/SKILL.md`** — Harness view (`/agents:harness`); which CLI each agent runs under, peer and ticks
- **`skills/ask/SKILL.md`** — Peer request (`/agents:ask`); protocol in `template/agents/reference/peer.md`
- **`skills/delegate/SKILL.md`** — Delegated task (`/agents:delegate`); protocol in `template/agents/reference/task.md`
- **`skills/schedule/SKILL.md`** — Scheduled tasks (`/agents:schedule`); edits `agents/scheduled-tasks.md` and installs the timer from `template/agents/scheduler/`
- **`skills/new/SKILL.md`** — Builder skill for interactive agent creation (`/agents:new`)
- **`skills/init/SKILL.md`** — Workspace setup (`/agents:init`; marketplace plugin only — the installer does this job in copied mode)

In plugin mode the skills come from the plugin and are namespaced (`/agents:help`, `/agents:start`, `/agents:wrap`, `/agents:close`, `/agents:list`, `/agents:status`, `/agents:next`, `/agents:doctor`, `/agents:harness`, `/agents:schedule`, `/agents:ask`, `/agents:new`, `/agents:init`). In copied mode the installer writes a small in-repo plugin at `.claude/skills/agents/` (manifest plus the `help`, `start`, `wrap`, `close`, `list`, `status`, `next`, `doctor`, `harness`, `schedule`, `ask`, and `new` skills). Claude Code loads it as `agents@skills-dir` once the folder is trusted, so the commands are the same. Browsing copies are synced to `agents/skills/`. Do not also install the marketplace plugin in that repo, or both will answer to the same names.

The master conventions load a lean core at every agent start. Long procedures (session end, memory consolidation, tooling admin, playbook format, and so on) live in `template/agents/reference/` and are read only when needed.

## How It Works

### Agents Are Files

Each agent is a directory of markdown files under `agents/`:

```
agents/<name>/
├── role.md          What the agent does — purpose, outcomes, boundaries
├── soul.md          How it communicates — voice, temperament, values
├── name.md          The historical figure behind the name and why it fits
├── autonomy.md      Authority levels — what it owns vs. what it flags
├── tools.md         Agent-specific tool overrides (references agents/tools/)
├── actions.md       Standing to-do list, updated every session
├── actions-archive.md  Completed actions older than 30 days
├── context.md       Startup file paths and project references
├── MEMORY.md        Index of standing knowledge and session logs
├── memory/
│   ├── standing/    Durable rules, decisions, baselines (all loaded on startup)
│   ├── sessions/    Per-session logs (most recent 2 loaded on startup)
│   └── tasks/       Delegated task logs (agents with a lead; newest read in task sessions)
└── playbooks/       Repeatable procedures with defined execution modes
```

No database, no API, no runtime. Just markdown in your git repo. Works with any workspace — personal wiki, knowledgebase, codebase, or multi-project monorepo. Compatible with Obsidian for browsing, linking, and tagging.

### The Autonomy Model

Based on *Turn the Ship Around* by L. David Marquet. Agents operate on a five-level authority ladder:

| Level | Agent Says | Meaning |
|-------|-----------|---------|
| **L5 — Own** | *(in summary)* | Acts independently, reports at close |
| **L4 — Act & Inform** | "I've done X." | Acts, then flags |
| **L3 — Intend** | "I intend to..." | States intent, proceeds unless redirected |
| **L2 — Recommend** | "I recommend..." | Presents analysis, waits for approval |
| **L1 — Flag** | "I see a problem..." | Surfaces for you to decide |

New agents start conservative (mostly L2). Authority moves up the ladder as trust is demonstrated — "good call, just do that next time" promotes an action type; "check with me first" demotes it. All changes are logged with dates and context.

The signature behaviour: agents default to **"I intend to..."** rather than **"What should I do?"** — keeping you in the loop without making you the bottleneck.

### Three-Level Tooling

Tool configuration is split to avoid duplication and support multiple agents:

1. **`agents/tools/INDEX.md`** — shared index of all available tools (credential type, status, reference)
2. **`agents/tools/<tool>.md`** — per-tool reference files (setup, commands, scope constraints, autonomy defaults)
3. **`<agent>/tools.md`** — agent-specific overrides (identity, scoped commands)

Per-tool reference files are loaded on demand, not at startup. Agents read the shared index and their own overrides at startup; they consult the per-tool files when they need to use a specific tool.

### Playbooks

Agents codify repeatable procedures as playbooks — markdown files that capture the trigger, steps, tool commands, and execution mode for tasks they've done multiple times. Each playbook declares one of four execution modes:

| Mode | Label | Human Involvement |
|------|-------|----|
| **P1** | **Autopilot** | Agent runs end-to-end, reports output |
| **P2** | **Maker-Checker** | Agent pauses at review gates for approval |
| **P3** | **Exception-Based** | Agent runs independently, escalates when stuck |
| **P4** | **Paired** | Agent and human alternate contributions |

Playbooks are lazy-loaded on startup (frontmatter only) and fully read only when triggered. The trigger check at startup flags any cadenced playbooks due this session.

### Session Mechanics

Every session follows a pattern:

1. **Startup** — Agent loads conventions, soul, role, autonomy, shared tools, agent tools, action tracker, memories, and playbook index
2. **Trigger check** — Agent evaluates playbook triggers against current context
3. **Priority declaration** — Agent proposes up to 3 focus items (including triggered playbooks), checks inbound communications, gets your agreement
4. **Work** — Compass checks make drift conscious rather than accidental
5. **Close** — Agent reviews the session, updates tracker, saves memory, commits and pushes

Session focus prevents recency bias — the agent won't silently let conversation momentum displace declared priorities.

Startup is quiet: the agent batches its reads and says nothing until the load is done, then prints one block (pane label, any hygiene warning, the priority declaration).

### Stale Sessions

Leave a session open for two days and the agent still thinks it is two days ago. The plugin ships a hook that runs on every prompt and, when the idle gap passes a limit (`gap-notice:` in `agents/CONVENTIONS.md`, default `2h`, `off` to disable), tells the agent the current time and how long passed. The agent then states the gap and offers to wrap the old session first. Nothing runs while you are away, and nothing wraps without you.

### Wrapping after a compaction

A long session gets compacted: the agent keeps only a summary of its early part. The wrap (`reference/session-end.md` Step 1) checks for that and reads what was said before the compaction, so early decisions are not lost from the session memory. In Claude Code the plugin's `scripts/session-digest.py` does it from the session transcript: `--check` says whether the session compacted, and with no flag it prints the principal's messages and the agent's replies from before the last compaction, without tool output.

### Four Session Types

| Type | Who starts it | Context | May write |
|------|---------------|---------|-----------|
| **Session** | You, with `/agents:start` | Full | Memory, tracker, commits |
| **Tick** | The scheduler timer | Trimmed | `memory/scheduled/inbox.md` only |
| **Peer** | Another agent, with `/agents:ask` | Trimmed plus the request file | The reply section of one file in `peer/` |
| **Task** | The agent's lead, with `/agents:delegate` | Full plus the work order | Like a session (its own files, tracker, a task log in `memory/tasks/`, commits), answering to the lead |

Ticks and peer sessions never commit, never send anything, and stay at autonomy L3. A human session drains the inbox and glances at `peer/` at its next start.

**Leads.** One agent can run others. Give each member `lead: <Lead>` in its `context.md`. Agree an outcome with the lead; it hands members work orders with `/agents:delegate`, answers their questions itself inside that outcome, and brings you only what it cannot answer or may not approve: each member's L1 items, anything external or irreversible, and any gate that names you. A lead can never approve more than you delegated to it. Limits: `task-limit` tasks in flight per lead (default 3), five rounds per task (answers and rejected hand-backs), a `task-timebox` per task (default 4 hours; only you extend it), and no task on an agent that is already open. These are rules the agents follow, not a hard stop: `/agents:doctor` flags any task past its limits. Sessions stay small: each work order is sized to one session and ends in the member's wrap (a `type: task` session memory, tracker, commit), work too big for one session comes back as a partial hand-back, and the lead keeps each outcome's state in `agents/<Lead>/outcomes/` so it can wrap between phases like any session. Protocol: `template/agents/reference/task.md`.

### Scheduler

`/agents:init` copies `agents/scheduler/` and a task register `agents/scheduled-tasks.md` into the workspace. `/agents:schedule add` writes a task (agent, cron-style time, mode, instructions); `/agents:schedule install` starts a launchd (macOS), cron or systemd user timer (Linux), hourly at :07 by default or every 5 to 30 minutes with `--every N`. Each tick `tick.sh` runs a gate that checks the register, so an idle tick costs nothing. A `direct` or `agent` task starts Claude headlessly, and its results land in the agent's inbox. A `session` task starts the agent as an interactive session, in a Herdr tab or a T3 Code thread titled `<Name> - DD-MM`, running `/agents:start <Name> scheduled <task>`: Iris can be up at 07:00 and Cora at 08:45 (`--every 15`). Nothing starts if the agent already has a live session. `goagentic session <Name> "<task>"` is the command the tick uses.

### Messaging a live agent

`goagentic send <Name> "<message>" --from <Sender>` types a message into that agent's live Herdr pane or T3 Code thread, found by name each time. If the session is busy, or the agent has none, the message waits in its `memory/scheduled/inbox.md` as an `UNPROCESSED` entry (the agent drains it at its next start), and `goagentic send --flush` (every scheduler tick runs it when something is held; or run it from a timer) tells the session once it is idle, in one message listing what waited. A message carries its sender's authority, never yours. Protocol: `template/agents/reference/peer.md`, § Messages to a live session.

### Herdr

Inside [Herdr](https://herdr.dev) (`HERDR_ENV=1`) the agent names its pane and tab `<Name> - <Role>`, so the sidebar shows who is live. Scope is the repo root: `/agents:list`, `/agents:status`, and `/agents:doctor` show only live agents under the same root. `/agents:ask <name> "<request>"` opens a fresh pane, runs the target as a peer session, waits for its written reply in `agents/<Name>/peer/`, and closes the pane. Protocol: `template/agents/reference/peer.md`. Outside Herdr everything degrades to a no-op. For a live view of every agent in a Space, see [Dashboard](#dashboard).

### T3 Code

Inside T3 Code (`T3CODE_CLI_PATH` set, `HERDR_ENV` empty) the same works with threads instead of panes. The agent renames its thread `<Name> - <Role>`; `/agents:ask` and `/agents:delegate` open the target in a fresh thread titled `<Name> - Peer` or `<Name> - Task` through T3's `t3 thread` command, and wait for it to end its turn; `/agents:list`, `/agents:status` and `/agents:doctor` read live agents from `t3 thread list`. Members run on Claude Code only for now. The dashboard shows T3 threads as live sessions beside Herdr panes and can start Claude agents in a new thread. Map: `template/agents/reference/t3.md`.

### Herdr app

The Herdr desktop app runs its terminals in herdr-core (`hc`). The dashboard reads them with `hc ls` and `hc get`, so agents running in the app show as live, and typing a line, Wrap and Close work on them. Run inside the app, it opens agents in a new tab of the same Space (`hc run` with the app's `herdr.space` and `herdr.tab` labels); the web dashboard does the same for a workspace whose live sessions are all in the app. To open the dashboard from the app, bind a key in `~/.config/herdr-app/keys.json`, for example `"cmd-alt-a": {"command": "tab.new", "args": {"name": "Dashboard", "argv": ["goagentic", "dash"]}}`. The app names tabs itself, so a tab the dashboard opens gets a number until you rename it.

### Dashboard

`goagentic dash` shows one workspace's agents without starting any of them. It reads only files, plus `herdr agent list` for live panes and Claude Code transcripts for "last started", and refreshes every 5 seconds. It changes nothing, except one line when you change an agent's harness (`c`).

```bash
curl -fsSL https://raw.githubusercontent.com/normannoble/GoAgentic/main/install.sh | sh -s -- --dash
```

The installer puts `goagentic` in `~/.local/bin`. With Herdr, `goagentic herdr install` then adds the `goagentic.dash` plugin and binds `prefix+a`. That key opens the dashboard as a "GoAgentic Dashboard" tab at the left of the current Space's tab row, or takes over the current tab if it is an idle shell. Re-run the line to update. `goagentic herdr status` shows what is installed; `goagentic herdr uninstall` removes the plugin, its key and its files, backing up `config.toml` first.

**What each row shows:** the agent's next item (its own `Next session:` line, else its top open P1), the harness it opens in, when it last ran, file health, and whether its Herdr pane is live. Its last session and where its harness is set are in the detail (`→`). The top line counts the Space's live agents, items waiting on you, overdue items, P1s waiting on others, blocked items and health findings. Items waiting on you are also listed under it. Tracker statuses start with one of five states — `Not started`, `In progress`, `Waiting on <who>`, `Blocked`, `Parked` — optionally followed by ` — note`; the dashboard keys on that state and falls back to reading free text in older trackers. An item counts as waiting on you when you are its only owner, or when its status is `Waiting on <you>` (older trackers: "awaiting Norman", "blocked on Norman"). `→` shows six sections, always in this order and always present ("None" when empty; the short preview folds the empty ones into one line): **Next session** (green, the agent's own plan), **Waiting on <you>** (amber), **Waiting on others ◆** (orange, any priority), **Blocked ■** (red, status `Blocked`: nobody named can move it), **Open actions** (everything else, items under way before not started), and **Parked** (grey, folded to its count until you press `p`). Each item shows in one section only.

**Colours:** a dot before an agent's name says whether it needs you. Red means an item is blocked (status `Blocked`). Orange means a P1 waits on someone other than you. Overdue items and health problems show in the header counts and the HEALTH column, not the dot. Amber means something is waiting on you. Green means the agent is working. No dot means nothing to act on.

**Keys:** `↑`/`↓` select an agent. `enter` opens it in its harness: it focuses the agent's pane if it is running, starts it in its old pane, or starts it in a new tab. It never starts a second copy. `c` changes the agent's harness without opening it: a menu lists all six, the current one filled in and the workspace default named; any whose CLI is not installed (on the PATH your login shell sets up) or whose framework commands the workspace lacks (`harness/install.sh <harness>`) shows why and cannot be picked. `enter` saves: it writes `harness:` into the agent's `context.md`, or removes the line when the pick is the workspace default, and drops the agent's own `model:` when the harness changes. A running agent keeps its CLI until its next start. The agent's next wrap commits the change. `→` shows full detail, `p` lists or folds its parked items, `r` refreshes, `a` includes retired agents, `q` quits.

**Fleet:** `goagentic dash --fleet` shows every workspace under `~/agents` (or `--root <dir>`) as one row: agents, live, for you, overdue, P1s waiting on others, blocked items, health, and who needs you. `enter` opens that workspace's dashboard; `esc` comes back. In Herdr, `prefix+shift+a` opens it in its own tab. Symlinked workspace names are skipped, so a renamed workspace is listed once.

**Scripts:** `--once` prints a snapshot (also with `--fleet`), `--json` the data, `--summary` one line. The Herdr plugin also writes each Space's summary to a `$agents` sidebar token. Plugin details: `integrations/herdr/README.md`.

**Web (optional):** `goagentic dash --web` serves the same view as a page at `http://127.0.0.1:7777/` (`--fleet` for every workspace, `--addr` for another address); nothing runs unless you start it. Each agent gets a card with its priorities, items waiting on you, scheduled tasks and session health; its page shows the live session read-only. A lead's team (agents whose `context.md` names it as `lead:`) gets its own watch-only page: every member, who is working, their work orders and log. You can answer an item waiting on you (the answer lands in the agent's `memory/scheduled/inbox.md` as `answer #N`, applied at its next start), send a line into a live Herdr session, start an agent, or wrap and close one. It listens on loopback only by default and refuses cross-site requests; on any other address, anyone who can reach it can read your trackers and type into your agents. To give an agent a picture in the dashboard, drop an `avatar.svg` (or `.png`, `.webp`, `.jpg`, up to 512 KB) in its folder; without one it shows its initial.

### Memory

Two types:
- **Standing** (durable) — baselines, decisions, stakeholder feedback. All loaded on startup.
- **Sessions** (temporal) — per-session logs. Most recent 2 loaded on startup.

Session memories reference `actions.md` instead of duplicating action items. When entries accumulate (>5 standing or >10 sessions, or a standing file over ~15 KB), the agent consolidates into a new baseline.

A mature agent can know more than one startup page holds. Rules it needs only in some sessions, and the exact detail behind them (IDs, recipes, incident playbooks), go in the agent's own **`reference/`** folder, read on demand. The baseline keeps the short rule with a pointer (`Full detail: reference §2`), and `MEMORY.md` lists each reference file with a **Read when** trigger, so the agent knows when to open it.

### Workspace Structure

The framework installs a standard workspace layout:

```
your-repo/
├── CONVENTIONS.md          # Workspace structure conventions
├── PHILOSOPHY.md           # Framework principles
├── thinking/               # Unstructured capture — ideas, notes, backlog
├── work/
│   ├── projects/           # Time-bounded initiatives
│   └── operations/         # Ongoing responsibilities
├── knowledge/
│   ├── systems/            # Platform architecture, technical concepts
│   ├── people/             # People you work with
│   ├── processes/          # Operational processes and standards
│   ├── company/            # Org structure, strategy, context
│   └── MOC.md              # Map of Content — conceptual relationships
├── outputs/                # Audience-facing artifacts
├── agents/
│   ├── CONVENTIONS.md      # Agent framework conventions
│   ├── tools/              # Shared tool configuration
│   │   ├── INDEX.md        # Tool index (credential types, status)
│   │   └── <tool>.md       # Per-tool reference files
│   ├── skills/             # Browsing copies of .claude/skills/
│   └── <name>/             # One directory per agent
│       ├── role.md
│       ├── soul.md
│       ├── name.md
│       ├── autonomy.md
│       ├── tools.md
│       ├── actions.md
│       ├── actions-archive.md
│       ├── context.md
│       ├── MEMORY.md
│       ├── memory/
│       │   ├── standing/
│       │   └── sessions/
│       └── playbooks/
└── .claude/
    └── skills/
        └── agents/         # Copied mode only: an in-repo plugin (agents@skills-dir)
            ├── .claude-plugin/plugin.json
            └── skills/
                ├── help/SKILL.md
                ├── start/SKILL.md
                ├── wrap/SKILL.md
                ├── close/SKILL.md
                ├── list/SKILL.md
                ├── status/SKILL.md
                ├── next/SKILL.md
                ├── doctor/SKILL.md
                ├── harness/SKILL.md
                ├── schedule/SKILL.md
                ├── ask/SKILL.md
                └── new/SKILL.md
```

Lifecycle flows connect the areas: thinking → work (when ideas become active), thinking → knowledge (when notes crystallize), work → knowledge (when insights emerge), work → outputs (when artifacts are produced).

## Setup Details

### Prerequisites

- [Claude Code](https://docs.anthropic.com/en/docs/claude-code) installed and configured
- A git repository where you want agents — personal wiki, knowledgebase, codebase, anything

### What the Setup Script Does

1. **Collects setup choices interactively** — arrow-key menus for the target, principal, naming convention, skills, workspace directories, and `CLAUDE.md` integration
2. **Preflights the complete change set** — identifies additions, managed updates, unchanged files, and customized conflicts without writing anything
3. **Reviews conflicts safely** — keep, replace, or inspect a diff; existing files are kept by default
4. **Shows the final plan** — every file and directory is listed before confirmation
5. **Applies safely** — uses atomic per-file replacements and rolls back caught failures while installing philosophy, conventions, shared tools, skills, workspace directories, and the optional managed `CLAUDE.md` block
6. **Records managed state** — `.agent-framework/install.json` makes identical reruns true no-ops and enables safe future updates

### Creating Your First Agent

In your target repository:

```
/agents:new
```

This walks you through 7 phases: scope, role definition, autonomy levels, soul/personality, naming, file creation, and verification. No files are created until phase 6 — the first five phases are pure design conversation.

## Releasing the plugin

Plugin users get a new version only when `version` in `.claude-plugin/plugin.json` changes. From a clean checkout:

```bash
./release.sh          # patch bump, validate, commit, push, update your local install
./release.sh minor    # or major, or an exact version like 1.4.0
```

On a machine that cannot push (a sandbox without push credentials), run the steps apart: `./release.sh prepare [minor]` bumps, validates and commits there; `./release.sh publish` pushes the release commit from wherever the credentials are; `./release.sh install` updates the plugin on each machine that uses it.

Then restart Claude Code. The Go installer has its own release flow (below); a plugin release does not publish a binary.

## Developing the framework without the plugin (symlinks)

To see edits instantly without a release, symlink the checkout itself into your user skills folder. The repo root already has the plugin layout, so it loads as `agents@skills-dir` with the same `/agents:*` commands:

```bash
ln -s /path/to/GoAgentic ~/.claude/skills/agents
```

Uninstall the marketplace copy first (`claude plugin uninstall agents@normannoble`), or both will answer to the same names.

In each workspace, set `extends:` in `agents/CONVENTIONS.md` to the absolute path of `template/agents/CONVENTIONS.md` instead of `plugin`.

## Customisation

### Tool Permissions

The `/agents:start` skill includes tool permissions in its frontmatter:

```yaml
allowed-tools: Read, Write, Edit, Glob, Grep, Bash(date), Bash(ls), AskUserQuestion
```

Edit `skills/start/SKILL.md` (or the copied `.claude/skills/agents/skills/start/SKILL.md`) to match your toolchain. If your agents need database access, API calls, or CLI tools, add the relevant permissions here.

### Adding Tools

The three-level tooling architecture makes it easy to add new tools:

1. Create `agents/tools/<tool>.md` with setup, commands, and autonomy defaults
2. Add a row to `agents/tools/INDEX.md`
3. Add the tool to each agent's `tools.md` with agent-specific config
4. Update each agent's `autonomy.md` with the tooling actions

### Workspace Layout

The framework auto-detects two layouts:
- **Single-domain** (`agents/<name>/`) — one project per repo (most common)
- **Multi-domain** (`agents/<scope>/<name>/`) — multiple projects per repo

No configuration needed. The router globs for both patterns and uses whichever matches.

### Custom Naming Pool

Edit the **Naming** section of `agents/CONVENTIONS.md` to use any naming convention. The only requirements are:
- Names should not signal the agent's domain
- The pool should be deep enough to scale (20+ names)
- Each name should carry an archetype — a historical or mythological figure that gives the agent identity beyond its role

### Obsidian Integration

The workspace is fully compatible with Obsidian:
- System files use UPPERCASE names for visual distinction
- INDEX.md files use `type: index` frontmatter for Dataview exclusion
- Wiki-links (`[[entry-name]]`) connect knowledge entries
- Skills are synced to `agents/skills/` for vault browsing
- MOC.md provides a conceptual relationship map

## Background

The autonomy model is inspired by *Turn the Ship Around* by L. David Marquet — specifically the idea that people (and agents) perform better when they state intent and drive execution rather than waiting for instructions. The five-level authority ladder gives you granular control over how much independence each agent has, with a built-in mechanism for that independence to grow (or shrink) based on demonstrated judgment.

The session mechanics — priority declaration, compass checks, drift management — exist because AI agents have a strong recency bias. Without explicit structure, conversation momentum displaces strategic priorities. These mechanics make drift conscious rather than accidental.

The memory system is designed around the constraint that Claude Code sessions don't share context. Standing memories give agents institutional knowledge; session logs give them continuity. The consolidation rules prevent context bloat while preserving what matters.

The two-tier conventions — workspace structure and agent framework — separate concerns cleanly. Workspace conventions govern how the workspace is organized; agent conventions govern how agents behave. Both evolve independently.
