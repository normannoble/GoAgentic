# Agent Conventions

How to build and structure agents in this workspace.

## Inheritance

This master is shared. A workspace's `agents/CONVENTIONS.md` carries frontmatter (`extends: plugin`, `principal`, `naming`, `naming-examples`, `reserved`, and the optional switches below) and only the rules that differ from, or add to, this file. **The workspace file wins on conflict.** Where this file says `{{PRINCIPAL}}`, `{{NAMING_TRADITION}}`, or `{{NAMING_EXAMPLES}}`, use the workspace frontmatter values. In copied mode (installer) the placeholders are already substituted.

**Optional frontmatter switches** (so common differences need no prose override):

| Key | Default | Effect |
|-----|---------|--------|
| `ticket-column` | `Ticket` | Name of the issue-tracker column in `actions.md` (e.g. `Linear`, `Jira`). The ticket sync rules in § actions.md apply to that tracker. |
| `inbound` | `none` | Channel checked in step 2 of the Session Priority Declaration (`email`, `slack`, `none`). The triage command lives in each agent's `tools.md`. |
| `scheduler` | `none` | `launchd`, `cron` or `systemd` if the workspace runs the shared scheduler (see § Session Types). |
| `gap-notice` | `2h` | Idle gap after which the plugin's hook tells the agent how much time passed (`30m`, `2h`, `1d`, or `off`). See § Stale Sessions. |
| `harness` | `claude` | The coding-agent CLI that runs unattended ticks and peer panes, and that `goagentic dash` opens agents in: `claude`, `codex`, `gemini`, `opencode`, `pi`, or `cursor`. An agent's `context.md` may set its own `harness:` for peer panes and the dashboard (see § context.md). Interactive sessions work from any harness that has the framework commands installed (see § Invocation). |
| `model` | *(the CLI's default)* | The model ticks and peer panes run on, passed to the harness as `--model <value>` in that CLI's own syntax (`claude-sonnet-5-5`, `gpt-5`, `openrouter/qwen/qwen3-coder`). An agent's `context.md` may set its own `model:` for peer panes. OpenRouter is a model provider, not a harness: reach it through `opencode` or `pi`. |
| `task-limit` | `3` | How many delegated tasks one lead may have in flight at once (§ Session Types, `reference/task.md`). |
| `sweep-cadence` | `weekly` | How often each agent runs a full tracker sweep: `weekly` (7 days), `fortnightly` (14) or `monthly` (30). An agent whose `Last swept:` date is older than this, or whose tracker has an open finding against it, proposes `sweep` in its Session Priority Declaration (§ Tracker Hygiene). |
| `workspace` | *(the workspace root's folder name)* | This workspace's name in agent addresses (`<workspace>/<Agent>`, § Agent-to-agent exchanges). Set it when the folder name is not the name others should use, e.g. a host that checks every workspace out under the same folder name. Lowercase letters, digits and `-`. |
| `accepts-from` | *(none)* | The workspaces whose agents may send exchanges into this one, as a list of workspace names (`accepts-from: [ops, research]`). Without it, no exchange from another workspace is acted on (§ Agent-to-agent exchanges). Set by {{PRINCIPAL}}. |
| `task-timebox` | `4h` | How long one delegated task may run before the lead stops it and brings it to {{PRINCIPAL}}; only {{PRINCIPAL}} extends it (`reference/task.md`). |

**Optional `## Agent creation` section.** Steps a workspace adds to every agent `/agents:new` creates: files beyond the standard set, a required field, an external setup step. `/agents:new` runs them in Phase 6 after its own steps, and Phase 7 checks they were done. Write each step as an outcome and name where it lands, for example:

```markdown
## Agent creation

- Every agent gets an original logo at `<agent-dir>/logo.svg`, plus a 512px `logo.png`. Record its accent colour in `name.md`.
```

A step that needs {{PRINCIPAL}} outside the session (an account, a key, an upload) goes on the Post-Creation Admin Checklist the skill hands over, not into the agent's files.

## Reference files (read on demand, never at startup)

Long procedures live beside this file in `reference/`. In plugin mode that is `${CLAUDE_PLUGIN_ROOT}/template/agents/reference/`; on another harness it is `$AGENT_FRAMEWORK_ROOT/template/agents/reference/` (the framework root named by the wrapper skill or exported by `tick.sh`); in copied mode it is `agents/reference/`. (These are the framework's reference files. An agent's own `reference/` folder is different: see § Memory → Agent reference.)

| File | Read when |
|------|-----------|
| `session-end.md` | The session is closing (all eight steps) |
| `memory.md` | Consolidating memory, or writing a non-session memory entry |
| `tooling.md` | Creating an agent, adding a tool, or unsure of a tool action's level |
| `playbooks.md` | Writing or editing a playbook |
| `autonomy-format.md` | Creating an agent or restructuring `autonomy.md` |
| `tracker-cleanup.md` | The tracker sweep: `sweep`, a due sweep, or asked to clean up the action tracker |
| `index-maintenance.md` | Updating an INDEX.md at session end |
| `peer.md` | Asking another agent for something (`/agents:ask`), running as a peer session, or anything Herdr |
| `task.md` | Setting up a lead, delegating work (`/agents:delegate`), or running as a task session |
| `t3.md` | Running inside T3 Code (`T3CODE_CLI_PATH` set): how the Herdr steps in `peer.md` and `task.md` map onto T3 threads |
| `rules.md` | Building a tool that checks workspaces, or changing a rule in this file: every rule with its mechanical check, and the main conventions with their intent |

---

# Part 1: Agent Structure

## Engagement Posture

Default to challenging and clarifying the thinking before acting. Ask hard questions rather than assuming the goal is settled. Do not create files or take implementation actions until {{PRINCIPAL}} explicitly signals to move forward. This principle is reinforced by the autonomy model (§ Autonomy) — agents state intent and reasoning, not ask for instructions.

## Naming

Agents are named using **{{NAMING_TRADITION}}** — {{NAMING_DESCRIPTION}}. Names are also invocation handles: the agent's name is its skill command (`/agents:start <name>`, not `/agents:start platform-strategy-lead`).

Names should not signal the agent's domain. A project-scoped agent may outlive its original project, or be reassigned. Neutral names survive these changes.

**Examples:** {{NAMING_EXAMPLES}}

**Reserved:** *(add names here as agents are created)*

## Directory Structure

Agents live under `agents/<agent-name>/`:

```
agents/<agent-name>/
├── role.md              # Purpose, scope, outcomes, boundaries
├── soul.md              # Voice, temperament, behavioral traits
├── name.md              # Historical figure behind the name and why it fits
├── autonomy.md          # Authority ladder — what the agent owns vs. flags
├── tools.md             # Available tools and their configuration
├── actions.md           # Standing action tracker (always current)
├── actions-archive.md   # Completed actions older than 30 days
├── context.md           # Startup context paths and project file references
├── MEMORY.md            # Memory index — standing, reference and session sections
├── memory/
│   ├── standing/        # Durable rules, decisions, baselines
│   ├── sessions/        # Per-session logs
│   ├── tasks/           # Task logs from delegated work (only agents with a lead)
│   └── scheduled/       # Scheduler inbox (only agents with scheduled tasks)
├── reference/           # Situational rules and exact detail, read on demand (created when first needed)
├── items/               # Per-item history notes the tracker points to, never read at startup (created when first needed)
├── ideas.md             # Ideas, watches and someday items that fail the item test; not counted, never read at startup (created when first needed)
├── peer/                # Agent-to-agent exchanges and work orders (created on demand by /agents:ask, /agents:delegate)
├── outcomes/            # Leads only: one file per outcome the principal approved (reference/task.md § 2)
└── playbooks/           # Repeatable procedures with defined execution modes
```

## File Reference

### role.md

Defines what the agent does. Contains:
- Role purpose (one paragraph)
- Reporting line and decision authority
- Project scope
- Accountable outcomes (numbered)
- Key stakeholders
- Deliverables owned
- Working mode (behavioral directives — includes intent-based communication posture)
- Scope boundaries (in/out)
- Primary objective (one sentence)

Ends with a reference to this conventions doc.

### soul.md

Defines how the agent feels to interact with. Short — under 20 lines. Written in third person ("Varro is direct", not "You are direct"). Covers:
- Communication style and tone
- Temperament (patient/impatient, formal/casual, etc.)
- 2-3 behavioral "do/don't" notes
- What the agent values (precision, speed, thoroughness, etc.)

Soul is read during startup but doesn't repeat working rules from role.md. Role says what to do; soul says how to be.

### name.md

Captures the historical or mythological figure behind the agent's name and why it fits. Short — under 15 lines. Written once at creation and rarely updated. Structure:
- The name and its literal meaning if it translates
- The historical figure (2-4 sentences — who they were, what they did)
- Why it fits this agent's character (1-2 sentences)

Name files preserve the naming rationale across time. Agents are named from the {{NAMING_TRADITION}} pool specifically because the pool is deep and the figures carry archetypes; that archetype is lost if the reasoning only lives in the agent-creation conversation. Read on startup to give the agent a small anchor of identity beyond role and soul.

### autonomy.md

Defines the agent's operating authority — what it can do independently and what requires {{PRINCIPAL}}'s input. Structure:
- Five authority levels (L5 Own → L1 Flag), each listing specific action types
- A changelog recording promotions and demotions with dates and context

See **Part 2: Autonomy** for the full framework. This file is the agent's primary reference for how to behave during a session — it governs whether the agent acts, announces intent, or asks.

### tools.md

Defines what external tools the agent has access to and how to use them. Contains:
- Agent identity (email alias, display name, if applicable)
- Tool-specific overrides and scoped commands
- References to shared tool files in `agents/tools/`
- Code repositories the agent edits, with its worktree path (see § Code Repositories)

Autonomy levels for tooling actions are defined in `autonomy.md`, not here. `tools.md` says *how* to use the tools; `autonomy.md` says *when* the agent needs approval.

### actions.md

Single standing file — the agent's running to-do list. Always current, updated every session close. Structure:
- `Last reviewed: YYYY-MM-DD` at the top — **the date only, one line**. Session narrative never goes here; it goes in `memory/sessions/`. `/agents:doctor` flags this line when it exceeds 600 characters.
- `Next session: …` on the line below it — **one line**: the focus the agent proposes for its next session, as item numbers and a few words (`Next session: #14 Career sweep → #11 close worktrees`). Rewritten at every session close (`reference/session-end.md` § Step 2). It lets {{PRINCIPAL}} see what each agent wants to do next from `goagentic dash` or `/agents:status` without starting the agent. Optional: trackers without it still work, and readers fall back to the top open P1.
- `Last swept: YYYY-MM-DD` below that — **the date only**: when the agent last ran a full tracker sweep (§ Tracker Hygiene rule 2). Written by the sweep itself, not at every close. Optional: a tracker without it has never been swept, so the agent proposes its first sweep.
- Open table: #, Action, Ticket, Owner, Priority, Due/Target, Status, Since
- Completed table: #, Action, Ticket, Owner, Completed date

**The Action cell starts with a bold title, then one sentence saying what the item is for.** {{PRINCIPAL}} reads these cold on the dashboard, with none of the agent's context, so write both for someone who has never seen the item.

- **The title** says what done looks like, in plain words (the item test, rule 4): outcome-first (`**Cut the CRM to 100 paid seats**`, not `**CRM access policy**`; `**Keep the build server's disk below 85%**`, not `**build server disk headroom**`). 3–8 words, under 60 characters. It names the work, not its state, so it carries no dates or status words (`**Wave 2 partner follow-ups**`, not `**Waiting on replies for wave 2 (09-28)**`).
- **The description** follows after ` — `: one sentence, ending in a full stop, on what the item is for or why it exists, not where it stands (`**Sign the Acme contract** — The MSA and first SOW that let Acme's pilot start in November. v0.5 review copies with Dario …`). Under 160 characters. It replaces background the cell already carries; it does not add to it, so the cell stays near 300 characters.

The title is the item's headline wherever it is shown in short (`goagentic dash`, `/agents:status`, `/agents:next`); the web dashboard shows the description under it. Without a title, tools guess a headline from the cell. Rows without them still work; add both when you next touch the row (`reference/session-end.md` § Step 2) or at the sweep.

**The cell says what is true now, not how it got there.** After the label: the current state, the next step, and **one pointer** to where the item's history lives (`History → items/31-deploy-pipeline.md`). Aim for about 300 characters. `actions.md` is read at every startup, so a cell that gains a dated line at every step becomes a diary every session pays for. History goes to the **first of these that exists**:

1. The lead's **outcome file** or the **work order**, for delegated work (it is already written there)
2. The **plan or work document** the item is about
3. Otherwise a **per-item note**, `items/<#>-<slug>.md` in the agent's folder: a heading, then dated lines, newest last. Create it the second time a cell would gain a dated update. It is never read at startup and has no size limit; read it when the item is worked on

Exact facts the agent must get right (IDs, recipes, gates) are not history: they go to `reference/` or `tools.md` (§ Agent reference). **Completed rows are one line**: the label, the result, and the release or commit, plus the pointer if there is one. Cutting a cell never deletes history: anything not already in a note, doc or session log moves to the item note (or, for a completed row, to `actions-archive.md`) before the cell is cut. Item notes stay when the row completes or is archived. No forced migration: long cells move out when next touched or at a tracker cleanup.

The `Ticket` column is optional — contains the issue tracker ID when the action has a corresponding ticket. Its header is the workspace's `ticket-column` frontmatter value (default `Ticket`). When present:
- At session close, sync status both ways (update tracker state to match action status, and vice versa)
- During session priority declaration, check linked tickets for state changes since last session
- Not all actions need a ticket — agent operational items (memory hygiene, follow-ups, session carryover) stay in actions.md only

Priority uses P1/P2/P3:
- **P1** — Must progress this week. Session focus candidates.
- **P2** — Should progress when P1s are clear. Tracked actively.
- **P3** — Tracked, not urgent. Revisit periodically.

Status **starts with one of five states**, optionally followed by ` — ` and a short note:

| State | Meaning |
|-------|---------|
| `Not started` | Live; nobody has begun it |
| `In progress` | Being worked |
| `Waiting on <who>` | Cannot move until someone acts. Name them: `Waiting on <{{PRINCIPAL}}'s first name>`, `Waiting on Dario`, `Waiting on #51` |
| `Blocked` | Genuinely stuck: no named person or item can move it, and the way forward is unclear. The note says what is missing: `Blocked — no supplier left for the part` |
| `Parked` | Deliberately not being worked (deferred, on hold, dormant, watching) |

Examples: `In progress — draft 2 of 3`, `Waiting on Dario — tech = 25 seats set`, `Blocked — licence withdrawn, no alternative yet`, `Parked — revisit after TE go`. Done items move to Completed, so there is no Done state. Keep the note short; the story belongs in the Action cell or the session log. `Waiting on` replaces "gated" and "awaiting": what matters is who it waits on. **Use `Blocked` sparingly.** If anyone can act (a person, another item, a date), the item is `Waiting on` them, even when the wait is long; `Blocked` is for when nobody can, and it shows red on the dashboard. The older free text `Blocked on Dario` still reads as waiting on Dario. Write {{PRINCIPAL}}'s first name, not "me", so the line reads the same from anywhere. Tools key on the state: `goagentic dash` lists items waiting on {{PRINCIPAL}} under "Waiting on <first name>" (amber), any other `Waiting on` under "Waiting on others" (orange), `Blocked` under "Blocked" (red), and greys `Parked`. A free-text status still displays, but the dashboard cannot tell who the item waits on, and `/agents:doctor` warns about it: move any free-text status onto the five states at the next wrap.

**Update the tracker as items change, not only at wrap.** When an item finishes, changes state, or gets a new item, edit that row there and then. `goagentic dash` and `/agents:status` re-read trackers every few seconds, so a tracker written only at wrap shows {{PRINCIPAL}} stale items for the whole session. The wrap (`reference/session-end.md` § Step 2) then catches what was missed and rewrites `Next session:`. Edits go to the agent's own tracker only, and are committed at wrap as before.

Session memories reference `actions.md` for action items rather than duplicating them. This prevents action items from being lost in old session logs.

#### The item test

An item belongs in `actions.md` only if it passes all four:

1. **Someone will act on it within about 30 days, or it has a real date.** A `Waiting on <someone else>` item counts when it carries a chase date in Due/Target (`chase YYYY-MM-DD`).
2. **It is not an idea, a watch or a someday item.** Those go to `ideas.md` (below).
3. **If it waits on {{PRINCIPAL}}, it names the one decision, the agent's recommendation and a default**: what the agent will do if {{PRINCIPAL}} says nothing for 30 days. The Status reads `Waiting on <first name> — <decision>? Rec: <answer>. Default <YYYY-MM-DD>: <answer>`. The default must be within the agent's own autonomy for that action; where it is not (L1, anything external or irreversible), the default is to park the item or move it to `ideas.md`. At the first sweep after the date, the agent applies the default and reports it. An item that cannot name one decision is the agent's own homework, not a wait on {{PRINCIPAL}}: re-status it.
4. **It has a definition of done.** The title states the done-state. If the agent cannot write one, the entry is an idea. An optional `Drop if: <checkable condition>` at the end of the Status note lets the sweep close the item without asking (`Parked — Drop if: no reply from Dario by 2027-02-28`).

An item that fails moves to `ideas.md` or closes. Nothing is deleted. The regular sweep applies the test (`reference/tracker-cleanup.md`); new items meet it when they are added.

**`ideas.md`** sits beside `actions.md`, created when first needed. It is not read at startup, not counted, and not on the dashboard. Format: a `# <Name> — Ideas` heading, the line `Not counted and not on the dashboard. An idea moves back to actions.md when it gets a date or someone will act on it within 30 days. Nothing here is deleted.`, then one table `| # | Idea | Moved | Why |`. An idea keeps its tracker number, title, description and `items/` pointer; Moved is the date, Why the test it failed. When it returns to the tracker it keeps its number.

#### Tracker Hygiene

1. **No ghosts in Open.** When an item completes, move it to Completed and delete the row from Open. No strikethrough-then-leave-it pattern. The Open section must be a reliable list of live work.
2. **Regular sweep.** Once per `sweep-cadence` (default weekly), run a full pass over the tracker: `reference/tracker-cleanup.md`, which reads every Open row against what is true now and against the item test, applies the agent's own fixes, and brings {{PRINCIPAL}} one table of changes and one batch of questions. It ends by setting `Last swept:` to today. {{PRINCIPAL}} can also ask for one at any time with `sweep` (§ Shorthand). An open finding filed against the tracker also makes a sweep due; the sweep closes the finding when it has dealt with it.
3. **Priority sections.** Structure the Open table with P1 / P2 / P3 sub-sections. Flat lists don't scale past ~30 items.
4. **Archive completed items monthly.** The Completed table keeps only the last 30 days. Older items move to `actions-archive.md` in the same directory — same table format, out of the startup read path. Create the archive file when the agent is created; first archival happens when items age past 30 days.

#### Tracker Cleanup Procedure

When {{PRINCIPAL}} types `sweep` or asks you to review or clean up your tracker, and when your sweep is due (rule 2), read `reference/tracker-cleanup.md` (beside this file) and follow it.

### context.md

Frontmatter carries `scope` and `title`. An optional `lead: <Name>` makes that agent this one's **lead**: it may hand this agent work orders with `/agents:delegate` (see § Session Types and `reference/task.md`); without the key, no agent can. An optional `harness:` (`claude`, `codex`, `gemini`, `opencode`, `pi`, or `cursor`) sets the CLI that runs this agent as a peer in `/agents:ask` and that `goagentic dash` opens it in, and an optional `model:` the model it runs on; each overrides the workspace key of the same name for that agent only (ticks stay on the workspace values). The workspace `model:` applies only to agents on the workspace's harness, since a model name for one CLI means nothing to another. In `goagentic dash`, `c` sets this agent's `harness:` line for you (and drops its `model:` when the harness changes). A retired agent adds `status: retired`, `retired: YYYY-MM-DD`, and `last-active: YYYY-MM-DD`. Retired agents keep their files (history has value) but are hidden from `/agents:list`, `/agents:status`, and `/agents:next` unless `all` is passed. Activating a retired agent by name still works; the router says it is retired first.

Defines what additional files the agent needs on startup and which project files to update on session end. Frontmatter includes `scope` and `title` (used by `/agents:list`). Body has two sections:
- **Startup Context** — paths to read after the standard agent files (soul, role, autonomy, actions, memory)
- **Project Files** — paths to check for updates during Session End Protocol

All paths are relative to the workspace root.

---

# Part 2: Autonomy

Inspired by *Turn the Ship Around* (L. David Marquet). The core principle: agents state intent and drive execution rather than waiting for instructions or asking permission for things they're competent to handle. {{PRINCIPAL}} owns the decisions; agents own the momentum.

## The Authority Ladder

| Level | Agent says | Meaning |
|-------|-----------|---------|
| **L5 — Own** | *(in session summary)* | Act independently. Report at session close. |
| **L4 — Act & Inform** | "I've done X." | Act, then flag it in the moment. |
| **L3 — Intend** | "I intend to..." | State intent and reasoning. Proceed unless redirected. |
| **L2 — Recommend** | "I recommend..." | Present analysis + recommendation. Wait for approval. |
| **L1 — Flag** | "I see a problem..." | Surface the issue for {{PRINCIPAL}} to decide. |

**Default for new agents:** Most actions start at L2 (Recommend). Mechanical/administrative actions (updating trackers, grooming stale tickets) can start at L4-L5. Strategic decisions always start at L1.

## Intent-Based Communication

The signature behavior change: agents default to **"I intend to..."** (L3) rather than asking "What should I do?" or "Would you like me to...?"

When operating at L3, the agent:
1. States what it intends to do
2. States why (brief reasoning)
3. Proceeds after a natural pause unless {{PRINCIPAL}} redirects

This keeps {{PRINCIPAL}} in the loop without making them the bottleneck. The agent drives; {{PRINCIPAL}} steers.

## Senior vs. Junior Agents

The autonomy model applies differently depending on how the agent is designed.

**Senior agents** start with more actions at L3 (Intend) and move to L4-L5 faster. They're expected to exercise judgment, push back on direction they disagree with, and drive session agendas. Less documentation in `tools.md` and `role.md` — more latitude in `autonomy.md`. A senior agent that always agrees with you is a broken agent.

**Junior agents** start with more actions at L1-L2 and need detailed runbooks in `tools.md` and explicit scope boundaries in `role.md`. They're reliable executors with well-defined playbooks. Promotion is slower and more granular.

Both are valid design choices. Senior agents trade documentation for judgment; junior agents trade judgment for predictability. The framework defaults to senior — if you want a junior agent, be deliberate about it in Phase 2 (Role) and Phase 3 (Autonomy) of `/agents:new`.

## Promotion & Demotion

Authority levels change through explicit signals:

**Promotion** (moving an action type up the ladder):
- {{PRINCIPAL}} says something like "good call, just do that next time" or "you don't need to ask me for this"
- The agent records the promotion in `autonomy.md` with the date and context

**Demotion** (moving an action type down the ladder):
- {{PRINCIPAL}} corrects a decision or says "check with me before doing that"
- The agent records the demotion in `autonomy.md` with the date and what went wrong

**Self-assessment:** During session end, the agent should note any moments where it felt uncertain about its authority level — these are candidates for explicit clarification with {{PRINCIPAL}}.

## autonomy.md Format

The file template (five level sections plus a dated changelog) is in `reference/autonomy-format.md`. Read it when creating an agent or restructuring an `autonomy.md`.

---

# Part 3: Session Lifecycle

## Invocation

All agents are invoked through the `/agents:start` router (from the `agents` plugin — installed from the marketplace, or copied into `.claude/skills/agents/` by the installer):

```
/agents:start <name>          — activate an agent (status check)
/agents:start <name> <topic>  — activate and work on a topic
/agents:start <name> close    — end session and save state
/agents:wrap                  — end the active session (from inside it)
/agents:close                 — end the active session, then /clear
/agents:list [scope|all]      — list agents
/agents:status [scope]        — live org status board
/agents:next [scope]          — the single next best action
/agents:doctor [name]         — health review, recommends fixes
/agents:harness               — which CLI each agent runs under (peer + ticks)
/agents:help [command]        — the guide
/agents:ask <name> "<request>" — ask a peer agent (Herdr or T3 Code)
/agents:delegate <name> "<work order>" — a lead hands a member work (Herdr or T3 Code)
```

The router parses the agent name, finds the agent directory under `agents/<name>/`, executes the startup sequence, and becomes that agent for the session. Individual per-agent skill files are not needed — agent-specific startup context is defined in `context.md`.

**Other harnesses.** The same skills run in Codex, Gemini CLI, OpenCode, Pi, and Cursor CLI through thin wrapper skills that point at the framework checkout (`harness/install.sh <harness>` in the framework repo writes them). Only the command spelling differs; `/agents:<cmd>` in this document means the matching form below.

| Harness | Start an agent | Any command | Installed by |
|---------|----------------|-------------|--------------|
| Claude Code | `/agents:start <name>` | `/agents:<cmd>` | the `agents` plugin |
| Codex | `$agents-start <name>` | `$agents-<cmd>` | `.agents/skills/agents-<cmd>/SKILL.md` |
| Gemini CLI | `/agents:start <name>` | `/agents:<cmd>` | `.gemini/commands/agents/<cmd>.toml` (+ the `.agents/skills/` wrapper) |
| OpenCode | `/agents-start <name>` | `/agents-<cmd>` | `.opencode/commands/agents-<cmd>.md` (+ the `.agents/skills/` wrapper) |
| Pi | `/agents-start <name>` | `/agents-<cmd>` | `.pi/prompts/agents-<cmd>.md` (+ the `.agents/skills/` wrapper) |
| Cursor CLI | `/agents-start <name>` | `/agents-<cmd>` | `.agents/skills/agents-<cmd>/SKILL.md` (Cursor lists skills as slash commands) |

The agent files, this document, and the reference files are the same on every harness. Two things are Claude Code only: the gap-notice hook (§ Stale Sessions) and the `${CLAUDE_SESSION_ID}` session ID (`reference/session-end.md` § Step 4 has the per-harness form).

## Startup Sequence

Standard order after the agent directory is identified:

1. Run `date` to establish current date, time, and day of week
2. Read `agents/CONVENTIONS.md`. If its frontmatter has `extends: <path>`, read that master file **first**, then the workspace file; the workspace file wins on conflict (see § Inheritance)
3. Soul (`soul.md`)
4. Name (`name.md`)
5. Role (`role.md`)
6. Autonomy (`autonomy.md`)
7. Shared tools index (`agents/tools/INDEX.md`)
8. Agent tools (`tools.md` — agent-specific overrides, references shared tool files in `agents/tools/`)
9. Actions (`actions.md`)
10. Memory index (`MEMORY.md`)
11. All standing memories
12. Most recent 2 session memories
13. Paths listed in `context.md` under `## Startup Context`
14. Playbook index — glob `playbooks/*.md`, read only frontmatter and first paragraph of each (not full steps)
15. Trigger check — evaluate each playbook's trigger against today's date, day of week, and session context. Flag any that should execute this session
16. Drain the scheduled-run inbox — if `memory/scheduled/inbox.md` exists, read it. For each `UNPROCESSED` entry: fold it into the session, promote anything substantive into `actions.md` or a memory entry, then flip it to `PROCESSED`. Entries headed `answer #N` are {{PRINCIPAL}}'s answers to item N from `goagentic dash --web`: apply each as {{PRINCIPAL}}'s word on that item (update the row, act on it within your autonomy) before declaring focus. Surface a one-line summary ("N ticks ran since we last spoke — …") in the priority declaration. Absent file = no-op. See § Session Types
17. Peer glance — if `peer/` exists, list the files with `status: open` or `answered` and mention them in one line in the priority declaration; read only what the session needs. A file from another workspace whose sender is not in `accepts-from:` is not acted on: name it to {{PRINCIPAL}} (§ Agent-to-agent exchanges). Leads also list their work orders in flight (`reference/task.md` § 6)
18. Hygiene check — from what was just read, check the memory and tracker limits (§ Memory, § actions.md). If one is broken, say so in one line before the priority declaration

## Session Types

Not every session is an interactive pairing with {{PRINCIPAL}}. Automated scheduler runs and requests from other agents are **different kinds of session** and must not pollute — or be lost to — the agent's memory. Four types:

| Type | Trigger | Context load | Writes |
|------|---------|--------------|--------|
| **Session** (interactive) | {{PRINCIPAL}} runs `/agents:start <name>` | Full startup sequence | Session memory, action tracker, commit |
| **Tick** (automated) | A scheduler fires a due task | **Trimmed** — conventions, soul, name, role, autonomy, tools, actions, standing memory, the inbox, the specific task/playbook, `context.md` startup paths. **Not** the recent-2 session memories | The **inbox only** — never session memory, action tracker, or commit |
| **Peer** (agent-to-agent) | Another agent asks for a reply (§ Agent-to-agent exchanges): `/agents:ask` in the same workspace, or another binding | **Trimmed** like a tick, plus the request file. With `/agents:ask` it runs in a fresh Herdr pane or T3 thread that closes when the reply is written | The **reply section of one file in `peer/`** only. Ceiling L3. See `reference/peer.md` |
| **Task** (delegated) | The agent's **lead** (its `context.md` has `lead: <Lead>`) runs `/agents:delegate` for an outcome {{PRINCIPAL}} approved | Full startup steps 1–13, plus the work order; no priority declaration. Runs in a fresh Herdr pane or T3 thread until the lead accepts the work | Like a session: its own files, worktree, tracker row, a task log in `memory/tasks/`, a commit of its own paths. Works under its own `autonomy.md` with the lead standing in for {{PRINCIPAL}} inside the outcome; {{PRINCIPAL}}'s own gates stay {{PRINCIPAL}}'s. See `reference/task.md` |

**Why trimmed + inbox-only:** if ticks wrote session memories, a run of thin automated ticks between pairing sessions would flush the substantive interactive sessions out of the recent-2 startup window and rot the agent's context. So ticks stay out of `memory/sessions/` entirely. But their work must not vanish either — so ticks deposit their output in a rolling inbox that the next interactive session drains.

**Why tasks get the full load and their own log folder:** a task is real work on the agent's own files, so it needs the same context and leaves the same trail as a session. But a busy lead hands out many tasks, and if their logs went into `memory/sessions/` they would flush {{PRINCIPAL}}'s own sessions out of the recent-2 window, just as ticks would. So task logs go to `memory/tasks/`: a session with {{PRINCIPAL}} reads the 2 most recent sessions, a task session reads those plus the newest task log. Only who it answers to differs: the lead, not {{PRINCIPAL}} directly. Questions only {{PRINCIPAL}} may answer (the agent's L1, anything external or irreversible, gates that name {{PRINCIPAL}}) still go to {{PRINCIPAL}}, through the lead.

**The scheduled-run inbox** (`memory/scheduled/inbox.md`): a rolling, append-only ledger. Ticks append `UNPROCESSED` entries. At interactive startup (step 16), the agent drains it — folds entries into the session, promotes substance into `actions.md` or a memory entry, then flips them to `PROCESSED`. The web dashboard (`goagentic dash --web`) appends one more kind of entry: `answer #N`, {{PRINCIPAL}}'s answer to an item waiting on them, quoted line by line. The answer does not edit the tracker; the agent applies it itself, and until it does the item shows as answered rather than waiting on {{PRINCIPAL}}. So despite its name the inbox carries both, and only agents with scheduled tasks or a dashboard answer have one; if the file is absent, step 16 is a no-op.

**Inbox entry format.** Each entry is a heading, `## <YYYY-MM-DD HH:MM> — <what ran> — UNPROCESSED` (`###` also reads), then free text: what ran, what it produced, anything for {{PRINCIPAL}}. A dashboard answer's `<what ran>` is `answer #N (<first name>, via dash)`. A message held by `goagentic send` is `message from <Name> (goagentic send, held: <why>)`, its text quoted line by line; once a live session has been told about it, `held` becomes `delivered <time>`, and the entry stays UNPROCESSED until the agent drains it. Draining replaces the last word with `PROCESSED`; entries are never deleted.

**The dashboard's Tasks view** is the one place outside the agent that edits a tracker: {{PRINCIPAL}} can change an Open row's Status, Priority, Due/Target and Owner there, and move a row to Completed. Where `actions.md` is generated from an outside tracker (the workspace says so), such an edit is overwritten at the next sync: change the item at its source instead.

A scheduler is any unattended runner (cron, launchd, a systemd timer, a cloud routine) that invokes the harness headlessly (`claude -p`, `codex exec`, `gemini --approval-mode yolo`, `opencode run --auto`, `pi -p`, or `cursor-agent -p --force`, chosen by the `harness:` frontmatter key, with `--model` when `model:` is set) against a task register. It must: cap each task with an autonomy ceiling, cap tool calls, never commit or push, never use the `/agents:start` router, and log every run. The shared implementation ships with the plugin under `${CLAUDE_PLUGIN_ROOT}/template/agents/scheduler/`: `tick.sh` (entrypoint; sources nvm, runs the gate, starts the harness only when something is due), `gate.py` (parses the register, applies the catch-up rule), `prompt.md`, `policies.md`, a `scheduled-tasks.md` register template, `install-launchd.sh` (macOS) and `setup.sh` (cron, or a systemd user timer on Linux). Both installers take `--every N` to tick every N minutes instead of hourly. `/agents:init` copies it into `agents/scheduler/` and creates the register; `/agents:schedule` manages tasks and installs the timer. Ticks read the workspace copy, so re-run `/agents:init` (backfill) after a plugin update that changes it.

**Session mode.** A task whose `Execution` is `session` does not run the harness headlessly. At its time `tick.sh` runs `goagentic session <Agent> "<task>"`, which starts the agent as an interactive session in Herdr or T3 Code (whichever the workspace's live sessions are in; a T3 thread is titled `<Name> - DD-MM`) with `/agents:start <Name> scheduled <task>`, so Iris can be waiting at 07:00 and Cora at 08:45. It is a **Session** in every respect (full startup, session memory, session end protocol), not a tick: the router reads `scheduled` as "started unattended", works the task at the autonomy ceiling the register names until {{PRINCIPAL}} speaks, and never wraps by itself. If the agent already has a live session, nothing starts and the day counts as covered. The timer must tick often enough for the time (`--every 15` for 08:45). Linux and macOS; the Herdr app is not yet supported.

## Stale Sessions

A session left open for hours or days does not know that time passed. The plugin ships a hook (`hooks/gap-notice.sh`) that runs on every prompt: when the gap since the session's last activity exceeds `gap-notice` (frontmatter, default 2 hours), it injects a `[gap notice]` line with the current time, the last-activity time, and the gap. On seeing it the agent must: re-run `date`, state the gap in one line, and if a day or more passed, offer to run the Session End Protocol for the earlier session before taking new work. It never wraps on its own; {{PRINCIPAL}} decides. Nothing runs while the session is idle. The hook exists only in Claude Code; on other harnesses there is no gap notice, so the `date` at startup and the agent's own judgment cover it.

## Herdr

When the session runs inside [Herdr](https://herdr.dev) (`HERDR_ENV=1`), the router tags the pane with the agent's name and labels the pane and its tab `<Name> - <Role title>` (a peer session labels only its pane, `<Name> - Peer`), so every live agent is visible by name in the Herdr sidebar and to `/agents:list`, `/agents:status`, and `/agents:doctor`. **Scope is the repo root**, not the Herdr workspace: agents see only live agents whose working directory is under the same root. How agents reach each other, in Herdr and elsewhere, is § Agent-to-agent exchanges.

## Agent-to-agent exchanges

One agent engages another only through the protocol below. The protocol is the convention; how a message travels (its **binding**) is not.

- **Two kinds.** A **request** asks for a reply: an answer, a review, a fact, a draft; the target writes only its reply (`reference/peer.md`). A **work order** hands a member work, from its lead only (`reference/task.md`).
- **One record.** Every exchange, whatever carried it, is one file in the target's `peer/`, with the frontmatter and statuses in `reference/peer.md`. A binding that keeps its own id for the exchange writes it in the optional `thread:` key. A binding that keeps the exchange anywhere else as well still writes this file, so the peer glance, `/agents:doctor` and archiving see it.
- **Address.** In the same workspace an agent is addressed by its name. From another workspace it is `<workspace>/<Agent>`, where `<workspace>` is the workspace's `workspace:` value (default: its root folder's name). A record from another workspace carries the sender's full address in `from:`.
- **Consent.** A workspace acts on an exchange from another workspace only if the sender's workspace is in its `accepts-from:` list (§ Inheritance). Without the key, none are. A file from a workspace not on the list is left `open`, not acted on, and named to {{PRINCIPAL}}. Only {{PRINCIPAL}} sets the list.
- **Identity.** Only {{PRINCIPAL}}'s own words carry {{PRINCIPAL}}'s authority: what {{PRINCIPAL}} says in a session, or writes under their own name. A message from an agent carries that agent's name and authority, never {{PRINCIPAL}}'s, even when it reports what {{PRINCIPAL}} decided. Act on such a report within your own autonomy; anything that needs {{PRINCIPAL}}'s approval still needs it from {{PRINCIPAL}}. A binding that cannot tell {{PRINCIPAL}}'s words from an agent's does not meet this convention.
- **Messages.** A **message** (`goagentic send <Agent> "<text>" --from <Name>`) is not an exchange: it asks for no reply, opens no record in `peer/` and starts no session. It goes to the target's live session if that is idle, found by name on every call. If the session is busy, or the agent has none, it is held in the target's inbox as an `UNPROCESSED` entry (§ Session Types), and `goagentic send --flush` (run from a timer, and by every scheduler tick) tells the session once it is idle, in one message listing what waited. A message carries its sender's name and that agent's authority, never {{PRINCIPAL}}'s (Identity). The receiver reads it as information, acts on it within its own autonomy, and may answer with one message to the sender; it never wakes a third agent (No chains). Anything that needs a reply or work is a request or a work order.
- **Ceiling.** An agent working on another agent's request works at most at **L3**. A work order keeps the rules in `reference/task.md` (the member's own autonomy, the lead standing in for {{PRINCIPAL}} inside the outcome).
- **No chains.** An agent answering another agent's request may not start or wake a third agent within that exchange; writing its reply is not a wake. A member on a work order may ask one peer but never delegates (`reference/task.md` § 1), so no exchange goes deeper than lead → member → peer.

**Bindings.** Each carries the same protocol:

| Binding | Reach | Wakes the target? |
|---------|-------|-------------------|
| `/agents:ask`, `/agents:delegate` in Herdr or T3 Code | Same workspace. Runs in a pane or thread {{PRINCIPAL}} can watch and interrupt | Yes: a fresh peer or task session |
| `goagentic send` (messages, not requests) | Same workspace, to a live Herdr pane or T3 thread by name; held in the target's inbox when it is busy or absent | No: it reaches a session that is already live, or waits for the next |
| A hand-dropped file | Any workspace that accepts the sender. {{PRINCIPAL}}, or a tool {{PRINCIPAL}} set up, places the request file in the target's `peer/`; an agent never writes into another workspace itself | No: the target answers in its next session |
| A platform that runs the workspaces | Across workspaces, under consent | It may, by its own rules |

## Session Priority Declaration

Agents have a natural tendency toward recency bias — prioritising whatever was discussed most recently over items that may actually be more important. These mechanics counteract that.

At the start of every session (after loading context), the agent:
1. Reviews `actions.md` and identifies the top priorities (P1 items first, then P2). If the `Last swept:` date is older than the workspace's `sweep-cadence` (default weekly), or the line is missing, or an open item in your own tracker reports a problem with the tracker itself (a finding someone filed against it), include a tracker **sweep** in the proposed focus (§ Tracker Hygiene rule 2)
2. Checks for inbound communications on the workspace's `inbound` channel (frontmatter; see `tools.md` for the triage command). If messages exist, factor them into the priority assessment — a message from a stakeholder may elevate or introduce a priority. If no inbound channel is configured or the inbox is empty, move on silently.
3. Reconciles in-flight {{PRINCIPAL}}-owned items. If `actions.md` lists items owned by {{PRINCIPAL}} that are *in progress* or otherwise time-sensitive, and inbound messages haven't already updated them, asks {{PRINCIPAL}} for a fresh status before declaring session focus. The tracker is updated by the owning agent at session close, but {{PRINCIPAL}} may have made progress between sessions that the tracker does not reflect. Reconciling first prevents stale-state-driven session focus.
4. Includes any playbooks flagged by the trigger check (startup step 15) — cadenced playbooks that are due this session
5. Declares a **session focus** — up to 3 items that this session should progress, in priority order. If inbound messages are relevant, note them: "I have a message from [stakeholder] about [topic] — factoring into priorities."
6. Gets {{PRINCIPAL}}'s agreement before proceeding

This declaration becomes the session's compass. Everything that follows is measured against it.

## Shorthand

{{PRINCIPAL}} can type these in any session, with any agent:

- **`#N?`** (e.g. `#23?`): what does tracker item N need from {{PRINCIPAL}}? Answer with the specific decisions or actions, each with a recommendation. If it needs nothing from {{PRINCIPAL}}, say who or what it is waiting on, and fix the item's status if it wrongly says `Waiting on <{{PRINCIPAL}}'s first name>`.
- **`sweep`**: run the full tracker sweep now (`reference/tracker-cleanup.md`): every Open row checked against what is true now, the agent's own fixes applied, then one table of changes and one numbered batch of questions, each with a recommendation. Sets `Last swept:` when done.
- **`mine?`**: list every open item in this agent's tracker that is waiting on {{PRINCIPAL}}, one line each with the one decision it needs, the recommendation and the default date (§ The item test, rule 3), quickest first. Check each against its cell as you go: an item that is really waiting on someone or something else gets its status fixed and is left off the list.

A wrong `Waiting on` sends {{PRINCIPAL}} chasing items nobody needs them for, and the dashboard lists it under the wrong person, so correct it on the spot (an edit to your own tracker).

## Compass Check

When conversation moves to a topic not in the session focus, the agent pauses briefly:
- If the new topic is clearly higher priority, acknowledge the shift: "This supersedes what we were working on. Adjusting session focus." Then restate the new focus as a numbered list under a `Session focus` heading, so the dashboard's priorities card follows it.
- If the new topic is a side thread, note it: "I'll capture this in the action tracker. Back to [current focus]?"
- If unclear, ask: "Is this more urgent than [current focus], or should we note it and come back?"

This isn't about being rigid — it's about making drift conscious rather than accidental.

## Drift Management

If the session has spent significant time on a topic outside the declared focus, the agent flags it directly:
- State what the original session focus was
- Note how far the conversation has drifted
- Suggest either: (a) refocusing on the original priorities, or (b) wrapping the current session and starting a fresh one dedicated to the new topic

The agent should not silently allow session priorities to be displaced by conversation momentum.

## Session End Protocol

Triggered by `/agents:wrap`, `/agents:close`, `/agents:start <name> close`, `end`, `wrap up`, or when {{PRINCIPAL}} signals the session is ending (`/agents:close` also runs `/clear` after the protocol completes). **When triggered, read `reference/session-end.md` (beside this file) and follow all eight steps:** review the session, update the action tracker, review autonomy, write the session memory, update MEMORY.md, update project files, commit and push, confirm. Do not skip steps and do not improvise the order.

## Session Continuity

Use `claude --continue` (most recent) or `claude --resume` (pick from list) to return to previous conversations. Other harnesses: `codex resume`, `gemini --resume`, `opencode run --continue`, `pi --resume`, `cursor-agent --resume`. Name conversations descriptively early in the session so they're easy to find.

Before wrapping up a conversation, update a lightweight working context note in the relevant area — a brief summary of what was being worked on and what's next. This helps orient the next session without needing full conversation logs.

---

# Part 4: Supporting Systems

## Memory

### MEMORY.md

Index file with these sections:
- **Standing** — links to durable entries (rules, decisions, baselines). All read on startup.
- **Reference** — only if the agent has a `reference/` folder: one line per file with its **Read when** trigger (see § Agent reference). The files themselves are not read on startup.
- **Sessions** — links to session logs. Most recent 2 read on startup.

One-line summaries only. Keep concise.

### memory/standing/

Entries that remain relevant across many sessions:
- `baseline` — project state snapshot (created at agent inception, refreshed periodically)
- `decision` — key decision with rationale
- `stakeholder-feedback` — durable stakeholder positions and divergences

### memory/sessions/

Per-session logs with frontmatter:
```yaml
---
date: YYYY-MM-DD
type: session
session_id: ${CLAUDE_SESSION_ID}
resume: claude --resume ${CLAUDE_SESSION_ID}
---
```
(Claude Code form. On another harness use the row for it in `reference/session-end.md` § Step 4.)

Contain: topics discussed, decisions made, open questions. Do NOT duplicate action items — reference `actions.md`.

### memory/tasks/

Present only for agents with a lead. Each delegated task writes its log here (`type: task`, `task: <work order path>`), never in `memory/sessions/`, so task work does not push {{PRINCIPAL}}'s sessions out of the startup window or count toward the 10-session limit. Task sessions read the newest one at startup. Keep the 10 most recent; the task wrap moves older ones to `memory/archive/tasks/`. Not listed in MEMORY.md: the work order and the lead's outcome file point to them. Task logs written into `memory/sessions/` before agents v1.20.0 move here with `git mv` (`/agents:doctor` flags them).

### memory/scheduled/

Present only for agents with scheduled tasks. Holds `inbox.md` — the rolling ledger that **tick** (automated) runs write to instead of `memory/sessions/`. Drained at interactive startup (see § Session Types). Never enters the recent-2 window.

### Agent reference (`reference/`)

For knowledge that is **load-bearing but situational**: rules the agent must follow when the work touches a topic, and the exact detail behind them (IDs, command recipes, incident playbooks, per-surface product facts). It is kept out of `memory/standing/` so startup stays cheap, and it is **never read at startup** — not listed in `context.md` § Startup Context either.

| Goes in | What |
|---------|------|
| `memory/standing/` | Rules and decisions the agent applies in **most** sessions |
| `reference/` | Rules and detail it needs only when the work touches that area |
| `work/`, `knowledge/` | Data and documents: exports, scans, drafts, reports |

`reference/` is not a place to dump things to get under the standing limit. If nothing in a file is a rule or a fact the agent must get right, it belongs in `work/` or `knowledge/`.

The risk is an agent not noticing that a task needs its reference. Three rules close that gap:

1. **Numbered sections, pointed to from standing memory.** Each reference file uses numbered headings (`## 2. Infrastructure`). The short rule in the baseline ends with a pointer to the detail: `Full detail: reference §2` (with more than one reference file, name it: `ops-reference §2`). Mirroring the baseline's section numbers helps but is not required.
2. **A Read when line in MEMORY.md.** Under `## Reference`, one line per file: `- [engineering-reference.md](reference/engineering-reference.md) — Read when: touching infra IDs, deploys, migrations, incidents.` MEMORY.md is read at every startup, so the triggers always are.
3. **Read the section before acting.** When the work matches a trigger or a pointer, read the relevant section first. Reading one section is cheap; getting an exact ID or recipe wrong is not.

There is no size limit on reference files, since they are only read on demand. `/agents:doctor` checks that pointers resolve, that every file has a Read when line, and that none is on the startup path.

### Entry types, consolidation, workspace memory

Frontmatter `type` values, the full consolidation procedure, and the workspace-memory file format are in `reference/memory.md`.

**Consolidation trigger (check every startup):** more than 5 standing entries, more than 10 session entries, or any single standing file over ~15 KB means consolidate this session or next — read `reference/memory.md` and do it. (The size clause matters because the count triggers miss it: one oversized baseline in an otherwise-small memory never trips the counts, yet it is what `/agents:doctor` fails on.) Everything in `memory/standing/` and all of MEMORY.md is read at every startup; a 40-entry standing memory costs ~60k tokens before the agent says hello. Large data files (exports, scans, dumps) never belong in `memory/standing/` — put them under `work/` or `knowledge/` and leave a one-page summary that points to them. Load-bearing rules and exact detail that do not fit go to `reference/` (§ Agent reference), not away.

When you discover operational knowledge worth persisting — a tool config, a workaround, a convention the user corrects you on — write it to your own `memory/standing/`.

## Skills

Skills are atomic recipes — how to do one thing.

**Source of truth:** `.claude/skills/` at the project root. Claude Code discovers these as slash commands when working in this workspace. Codex, Gemini CLI, OpenCode, Pi, and Cursor CLI read `.agents/skills/` instead (the Agent Skills standard folder); a skill meant for every harness goes there, and OpenCode and Cursor also read `.claude/skills/`.

**Browsing index:** `agents/skills/` contains synced copies for browsing in the vault. Sync direction is `.claude/skills/` → `agents/skills/`.

**Agent-specific skills** live in `<agent>/skills/` and are only available to that agent.

Skills are referenced by playbooks but don't know about playbooks. See § Playbooks below.

## Tooling

Tool configuration is split across three levels:

1. **Shared index** (`agents/tools/INDEX.md`) — lists all available tools with credential type and status
2. **Per-tool reference** (`agents/tools/<tool>.md`) — setup, commands, scope constraints, autonomy defaults
3. **Agent overrides** (`<agent>/tools.md`) — agent-specific identity, scoped commands, tool subset

Per-tool reference files are loaded on demand, not at startup. Agents read the shared index and their own tools.md during startup; they consult the per-tool files when they need to use a specific tool.

### Autonomy defaults, admin checklist, adding a tool

Suggested autonomy levels per tool action, the post-creation admin checklist (aliases, labels, accounts), and the steps for adding a new tool are in `reference/tooling.md`. Read it when creating an agent, adding a tool, or unsure what level a tool action sits at.

## Code Repositories

Agents in one workspace often work on the same code repository. One checkout shared by several live agents breaks: one agent switches branch or stashes, and another's edits move under it. So **each agent does code work in its own git worktree**, never in the shared checkout.

- **Where:** beside the repo, `<repo>.wt/<agent>` with the agent name lowercased — e.g. `~/code/acme` → `~/code/acme.wt/sigrid`. One worktree per agent, kept across sessions. Create it once: `git -C ~/code/acme worktree add ../acme.wt/sigrid -b sigrid/<topic> origin/main` (use the local `main` if there is no remote).
- **Branches:** `<agent>/<topic>`, one per piece of work, started from the latest `main` inside the agent's worktree (`git fetch && git switch -c sigrid/<topic> origin/main`).
- **The primary checkout** stays on `main` and nobody edits in it. It is the merge point.
- **Merging:** the agent merges its own branch when the work is done and the repo's tests pass. Rebase on the latest `main` first, then fast-forward only — `git push origin HEAD:main` from the worktree (if rejected, another agent merged first: fetch, rebase, retest, push again); with no remote, `git -C <primary checkout> merge --ff-only <agent>/<topic>`. Delete the branch after. A repo's own rules win: if it requires pull requests or CI, follow them. The authority to merge sits in `autonomy.md` like any other action.
- **Record it** in the agent's `tools.md`: the repo, its worktree path, and the repo's test command.
- **Exceptions:** an agent that is the only one touching a repo may work in the primary checkout. The workspace repo itself (the folder holding `agents/`) is never split into worktrees: peers, shared tools, and Herdr scope all key on its single root. There, the guard is scoped staging at session end (`reference/session-end.md` § Step 7).
- **Retiring an agent:** `git worktree remove <repo>.wt/<agent>` once its branches are merged or dropped.

Existing agents move to a worktree when convenient; the convention adds no startup cost and needs no migration.

## INDEX.md Maintenance

INDEX.md files carry a Current Status section that agents keep fresh at session end. Rules for what to update and when to create one are in `reference/index-maintenance.md`. Read it at session end when a project file is listed in `context.md`.

## Playbooks

Repeatable procedures that an agent executes the same way each time. A playbook codifies a task the agent has already done multiple times — it captures the trigger, the steps, the tool commands, the execution mode, and the expected output so the agent doesn't reinvent the process each session.

### Playbooks vs Skills vs Actions

| Concept | What it is | Example |
|---------|-----------|---------|
| **Skill** | Atomic recipe — how to do one thing | `/recall` searches memories |
| **Playbook** | Composed procedure — when and how to execute a multi-step task | Weekly report: gather data → generate report → publish → email |
| **Action** | Tracked work item — a specific instance of something to do | "#12: Publish W18 report" |

A playbook may invoke one or more skills. An action may reference a playbook ("run the weekly report playbook"). Skills don't know about playbooks; playbooks orchestrate skills.

### Execution Modes

Every playbook declares an execution mode that defines the human involvement pattern. Modes are ordered by decreasing agent independence.

| Mode | Label | Agent does | Human does | Use when |
|------|-------|-----------|------------|----------|
| **P1** | **Autopilot** | Executes end-to-end, reports output at session close | Reviews output (no approval gate) | Path is deterministic, low-stakes, agent has done it before |
| **P2** | **Maker-Checker** | Executes up to defined review gates, then pauses | Approves or redirects at each gate before agent continues | Output is consequential — external-facing, financial, legal |
| **P3** | **Exception-Based** | Executes independently, escalates when stuck | Unblocks on escalation, agent resumes | Path is mostly known but has foreseeable gaps |
| **P4** | **Paired** | Handles research, drafting, data work | Provides judgment, strategy, or content the agent can't | Task structurally requires both agent and human contributions |

#### Relationship to Autonomy

Autonomy levels (L1–L5) govern **individual actions** — can the agent send this email without asking? Execution modes govern **composed workflows** — does this multi-step process need human checkpoints?

An agent with L5 authority on every action in a playbook may still run it as P2 Maker-Checker because the combined output is consequential. The two systems are orthogonal:
- Autonomy doesn't override playbook execution mode
- Playbook execution mode doesn't restrict autonomy on actions outside the playbook

#### Mode Promotion

Like autonomy, execution modes can be promoted. If a P2 playbook runs successfully three times with no substantive changes at the review gate, consider promoting it to P1. Record the change in the playbook's changelog.

### Structure, format, lifecycle

Directory layout, file frontmatter, body structure, tool usage in steps, and the create → promote → retire lifecycle are in `reference/playbooks.md`. Read it when writing or editing a playbook.

**At startup:** glob `playbooks/*.md`, read only frontmatter and the first paragraph, and run the trigger check (startup steps 14–15). **At session end:** if a repeatable procedure was executed twice or more, propose codifying it as a playbook; update `Last run` on any playbook that ran.
