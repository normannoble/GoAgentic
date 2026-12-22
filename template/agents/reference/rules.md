# Rules

The conventions in `CONVENTIONS.md` are of two kinds.

- A **rule** can be checked mechanically: a script reading the workspace's files can say whether it holds, without judgement. This file lists every rule.
- A **convention** needs judgement: whether a cell says what is true now, or whether the agent challenged the goal before acting. Conventions stay guidance; the agent follows them. The main ones, each with the intent behind it, are at the end of this file.

Read this file when you build a tool that checks workspaces (a doctor, a sweep, a platform that enforces the conventions), or when you change a rule in the master. Agents never read it at startup: the master already tells them what to do; this file tells a checker what to look for.

## How to use this list

- **IDs are stable.** A rule keeps its ID for life. A retired rule keeps its line, marked *retired* with the version, and its ID is never reused. Tools key findings on the ID.
- **Severity** is what a checker reports when the rule fails: **error** (the agent is broken or overloaded: fix now), **warn** (drift: fix at the next wrap or sweep), **info** (worth knowing, no fix needed now). `/agents:doctor` shows them as ❌, ⚠️ and ℹ️.
- **Source** is the section of the master (or reference file) the rule comes from. The master is the spec; when the two disagree, the master wins and this file is fixed.
- **Paths** are relative to the agent's folder (`agents/<Name>/` or `agents/<scope>/<Name>/`) unless they start with `agents/` (the workspace's `agents/` folder).
- **Workspace values.** Where a rule depends on the workspace's `agents/CONVENTIONS.md` frontmatter (`sweep-cadence`, `task-limit`), the default is given; read the value from the frontmatter.
- **Retired agents** (`status: retired` in `context.md`) are checked only by F1. Every other rule applies to active agents.
- **A check reads files only.** It never edits them. Where a rule needs live state (which sessions are running), the check is the host's (Herdr, T3, a platform); a host that cannot see it skips the rule.
- **Changing a rule** changes the conventions. Loosening a threshold or adding a rule at info or warn is additive. Adding an error, tightening a threshold, or removing a rule a tool relies on is breaking.

## W. Workspace

| ID | Rule | Check | Severity | Source |
|----|------|-------|----------|--------|
| W1 | The workspace has conventions | `agents/CONVENTIONS.md` exists and its frontmatter has `extends:` | error | § Inheritance |
| W2 | The reserved list matches the roster | The frontmatter `reserved:` names equal the agent folder names, ignoring case | warn | § Naming |
| W3 | The shared tools index exists | `agents/tools/INDEX.md` exists | warn | § Tooling |
| W4 | The instruction file lists the active agents | The `## Agents` table in `CLAUDE.md` (and `AGENTS.md`, `GEMINI.md` if present) names every active agent and no missing one; a retired agent may stay only struck through | warn | § Directory Structure |
| W5 | The harness is a known one | `harness:` in the workspace frontmatter, and in any `context.md`, is one of `claude`, `codex`, `gemini`, `opencode`, `pi`, `cursor` | warn | § Inheritance |
| W8 | Addresses and consent are well-formed | `workspace:`, if set, and every name in `accepts-from:` are lowercase letters, digits and `-`; `accepts-from:` is a list and does not name the workspace itself | warn | § Inheritance, § Agent-to-agent exchanges |
| W6 | Agents do not share a code checkout | No two active agents' `tools.md` or `context.md` name the same repository path outside the workspace, unless it is a `<repo>.wt/<agent>` worktree | warn | § Code Repositories |
| W7 | One live session per agent | No agent is live in two sessions under the same workspace root at once (including `<name>` beside `<name>-task`). Host check | error | § Session Types |

## F. Agent files

| ID | Rule | Check | Severity | Source |
|----|------|-------|----------|--------|
| F1 | The standard files exist | `role.md`, `soul.md`, `name.md`, `autonomy.md`, `tools.md`, `actions.md`, `context.md`, `MEMORY.md`, `memory/standing/`, `memory/sessions/` all exist | error | § Directory Structure |
| F2 | `context.md` has its frontmatter | Frontmatter has `scope` and `title`; a retired agent also has `retired:` and `last-active:` dates | warn | § context.md |
| F3 | Startup paths resolve | Every path under `## Startup Context` exists (a glob may match nothing; placeholder bullets are skipped) | error | § context.md |
| F4 | Startup paths are workspace paths | Every bullet under `## Startup Context` is a path, not a URL or prose | warn | § context.md |
| F5 | Reference stays off startup | No path under `## Startup Context` points into the agent's `reference/` | warn | § Agent reference |
| F6 | The folder is spelled like the name | The folder name equals the name in `name.md`'s `# <Name> — Name` heading, case included | warn | § Naming |
| F7 | A lead exists | If `context.md` has `lead:`, it names another active agent in the workspace | warn | § context.md |
| F8 | Startup fits the budget | Bytes read at startup (startup steps 2–13: the conventions, the agent's files, standing memory, the 2 newest sessions, Startup Context paths) ÷ 4 is at most 25,000 tokens; warn above, error above 50,000. Report the biggest file | warn / error | § Memory |
| F9 | Playbooks have a trigger | Every `playbooks/*.md` has a `## Trigger` section | warn | § Playbooks |

## T. Tracker (`actions.md`)

| ID | Rule | Check | Severity | Source |
|----|------|-------|----------|--------|
| T1 | The tracker is small | `actions.md` is at most 20 KB; warn above, error above 40 KB | warn / error | § Tracker Hygiene |
| T2 | `Last reviewed:` is one short line | The line exists, is at most 600 characters, and does not contain "Prior review" more than once | error (missing: warn) | § actions.md |
| T3 | The tracker is reviewed | The `Last reviewed:` date is at most 14 days old; error above 45 days; info above 60 days (retire the agent?) | warn / error | § actions.md |
| T4 | The tracker is swept | A `Last swept:` line exists and its date is at most twice `sweep-cadence` old (weekly 14 days, fortnightly 28, monthly 60) | info | § Tracker Hygiene rule 2 |
| T5 | Open is split by priority | The Open section has `### P1`, `### P2`, `### P3` sub-sections | warn | § Tracker Hygiene rule 3 |
| T6 | P1 is short | At most 8 rows under `### P1` | warn | § actions.md |
| T7 | No ghosts in Open | No Open row's Action cell starts with `~~` | warn | § Tracker Hygiene rule 1 |
| T8 | Status uses the five states | Every Open Status starts with `Not started`, `In progress`, `Waiting on`, `Blocked` or `Parked` (case ignored) | warn | § actions.md |
| T9 | Items have a title | Every Open Action cell starts with a bold title of at most 60 characters | info | § actions.md |
| T10 | Cells are short | Every Open Action cell is at most 500 characters | info | § actions.md |
| T11 | Item pointers resolve | Every `items/…` path in `actions.md` exists | warn | § actions.md |
| T12 | Waits are chased | A row whose Status starts `Waiting on` (or `Blocked`) and whose `Since` is more than 30 days old is reported | warn | § Tracker Hygiene rule 2 |
| T13 | A wait on someone else has a chase date | A `Waiting on <someone other than the principal>` row has `chase YYYY-MM-DD` in Due/Target | info | § The item test rule 1 |
| T14 | A wait on the principal names one decision | A `Waiting on <principal's first name>` Status matches `Waiting on <name> — <decision>? Rec: <answer>. Default YYYY-MM-DD: <answer>` | warn | § The item test rule 3 |
| T15 | Lapsed defaults are applied | A T14 row whose default date has passed is reported (the next sweep applies the default) | warn | § The item test rule 3 |
| T16 | Completed is archived | No Completed row is dated more than 30 days ago | warn | § Tracker Hygiene rule 4 |
| T17 | The archive exists | `actions-archive.md` exists | warn | § Directory Structure |

## M. Memory

| ID | Rule | Check | Severity | Source |
|----|------|-------|----------|--------|
| M1 | Standing memory is small | At most 5 files in `memory/standing/` | error | § Memory, consolidation trigger |
| M2 | Standing files are small | No file in `memory/standing/` is over 15 KB | error | § Memory, consolidation trigger |
| M3 | Session memory is small | At most 10 files in `memory/sessions/` (task logs excluded) | error | § Memory, consolidation trigger |
| M4 | Task logs are in their folder | No file in `memory/sessions/` has `type: task` | warn | § memory/tasks/ |
| M5 | Task logs are few | At most 10 files in `memory/tasks/` | warn | § memory/tasks/ |
| M6 | The index is small | `MEMORY.md` is at most 6 KB | warn | § MEMORY.md |
| M7 | The index resolves | Every `memory/…` link and `[[name]]` in `MEMORY.md` matches a file | warn | § MEMORY.md |
| M8 | Reference files have a trigger | Every file in the agent's `reference/` has a line under `## Reference` in `MEMORY.md` containing `Read when` | warn | § Agent reference rule 2 |
| M9 | Reference pointers resolve | Every `reference §N` (or `<file> §N`) in `memory/standing/` matches a `## N.` heading in that reference file | warn | § Agent reference rule 1 |
| M10 | Sessions are written | The newest file in `memory/sessions/` or `memory/tasks/` is at most 7 days older than `Last reviewed:` | warn | § Session End Protocol |
| M11 | Session logs have frontmatter | Every file in `memory/sessions/` has `date:` and `type:` | info | § memory/sessions/ |
| M12 | The inbox is drained | `memory/scheduled/inbox.md` has no entry heading (`##` or `###`, starting with a date) that ends `— UNPROCESSED` | warn | § Session Types |

## P. Peers and delegated work

| ID | Rule | Check | Severity | Source |
|----|------|-------|----------|--------|
| P1 | Peer files have a known status | A `peer/*.md` request's `status:` is `open`, `answered`, `needs-principal` or `done`; a work order's (`type: task`) is `open`, `working`, `question`, `review`, `needs-principal`, `done` or `stopped` | warn | `reference/peer.md`, `reference/task.md` § 4 |
| P2 | Requests get answered | No peer request is `open` more than 7 days after its `date:` | warn | `reference/peer.md` |
| P3 | `peer/` is tidy | At most 10 files directly in `peer/` (`peer/archive/` not counted) | warn | `reference/tracker-cleanup.md` |
| P4 | Work orders move | No work order is in `working`, `question` or `review` for more than 3 days | warn | `reference/task.md` § 6 |
| P5 | Work orders stay in their box | No work order in flight is past its `due:` or at 5 or more `rounds` | warn | `reference/task.md` § 6 |
| P6 | A lead's load is capped | A lead has at most `task-limit` (default 3) work orders in flight (`open`, `working`, `question`, `review`) | warn | `reference/task.md` |
| P7 | Work orders point to an outcome | A work order's `outcome:` names an outcome file that exists | warn | `reference/task.md` § 2 |
| P8 | Outcomes are not stalled | An `outcomes/*.md` with `status: active` has a work order in flight or a `## Next` line | warn | `reference/task.md` § 2 |
| P10 | Cross-workspace records have consent | A `peer/*.md` whose `from:` is `<workspace>/<Agent>` names a workspace in `accepts-from:`, unless its status is `open` (not yet acted on). A work order (`type: task`) never has such a `from:` | warn | § Agent-to-agent exchanges |
| P9 | `needs-principal` is reported | Every peer file or work order with `status: needs-principal` is listed for the principal | info | `reference/peer.md`, `reference/task.md` |

## Conventions (judgement, not rules)

These have no mechanical check. Each one is listed with the reason it exists, so that whoever applies it, an agent or a reviewer, can judge a case the wording does not cover.

| Convention | Intent | Source |
|------------|--------|--------|
| Challenge and clarify before acting | The principal's goal is rarely settled at the first ask; an early question is cheaper than a wrong build | § Engagement Posture |
| State intent at L3, do not ask | Keep the principal informed without making them the bottleneck | § Intent-Based Communication |
| Act at the level `autonomy.md` gives | Trust is earned per action type and recorded, so the agent neither overreaches nor stalls | § The Authority Ladder |
| The cell says what is true now | The tracker is read at every startup and by the principal cold; history belongs where it is not paid for every session | § actions.md |
| The title says what done looks like | A reader who has never seen the item knows when it is finished | § actions.md |
| The item test (beyond T13–T15) | The tracker holds only work someone will do; ideas and watches do not crowd it | § The item test |
| Use `Blocked` sparingly | Red should mean nobody can act, so it stays rare enough to notice | § actions.md |
| Update the tracker as items change | Dashboards read the tracker live; a tracker written only at wrap is stale all session | § actions.md |
| Declare a session focus and keep to it | Counter recency bias; the most important item, not the latest one, gets the session | § Session Priority Declaration, § Compass Check |
| Wrap every session (all eight steps) | The next session starts from files, not from this conversation | § Session End Protocol |
| Consolidate by owner judgement | What is durable is the owner's call; a script can count files but not decide what matters | § Memory |
| Standing for most sessions, reference for some | Startup stays cheap without losing load-bearing rules | § Agent reference |
| Soul is short and third person | Voice and temperament, not rules; role says what to do | § soul.md |
| Names do not signal the domain | An agent may outlive its project | § Naming |
| One worktree per agent per code repo | Live agents must not move each other's branches | § Code Repositories |
| Only the principal's own words carry the principal's authority | An agent reporting a decision is not the principal deciding; a route that blurs the two lets any agent approve for the principal | § Agent-to-agent exchanges |
| Playbook execution modes | The human checkpoints match the stakes of the combined output, whatever each action's level | § Playbooks |
