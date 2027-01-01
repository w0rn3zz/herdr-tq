# herdr-tq

**A task board for Herdr app where coding agents do the stages and a watcher moves the rest.**

You split a task into subtasks — one per PR or service. Each subtask walks a route of stages:
research, dev, self-review, test, PR, review, release, observation. Agent stages run Claude Code or Codex in
their own Herdr app tab and worktree; watcher stages follow your git hosting and deploys and move the
subtask when the PR is merged or the release is out — no tokens spent on waiting. You step in where the
board says *needs me*.

![Subtasks by stage](docs/images/lanes.png)

## Why

- **Agents in parallel, without losing track.** Every subtask has its own worktree, tab and brief. The
  board shows which agent works, which waits for you, which is done.
- **Stages are config, not code.** Routes are lists of stages in TOML: who handles each one (you, an agent
  with a skill, the watcher) and what it waits for.
- **The boring part is automatic.** The watcher sees merged PRs, failed CI and releases, review comments and
  conflicts, starts the next stage, hands failures to the agent that wrote the code, reminds you when a
  release is late.
- **Works with your stack.** Built-in adapters for GitLab and GitHub; anything else — your deploy system,
  tracker, CI — is a small program that prints JSON.

![Tasks](docs/images/tasks.png)

## Project board in this fork

Build from this checkout with Go 1.27.4 or newer. Run `mkdir -p ~/.local/bin`, then
`go build -ldflags "-X go.asvdev.tech/herdr-tq/internal/cli.version=dev" -o ~/.local/bin/tq ./cmd/tq`
and `~/.local/bin/tq setup`. Repeat after pulling updates. The upstream installer replaces this build.

Projects group tasks independently of agent profiles. Press P or click All projects to
search, create or select a project. Use the ellipsis beside its name to rename it,
choose a color, select a root folder, link extra clones or archive it. Archiving keeps the tasks
visible in All projects. Restore a project from Archived projects.

Ask your agent to create a task or use `tq new` or `tq import`. To add a task to a specific project's
backlog, pass `--project` to `tq new`. The board filter does not change the CLI's current directory.
Click the project in a task's details to move it.

The selector above Spaces shares the board's project. Counts include open Spaces linked by
Herdr ID to project orchestrators, planners and subtasks. Ordinary Spaces appear in both All projects and No project.
Hiding an active Space leaves it focused and its agents running. The selection lives in
`~/.config/tq/project-filter.json`, initially seeded from `board-ui.json`. Label filters stay on the board.

All projects shows each active project below the shared TQ Space, even when empty.
Click a project name to fold its group or **…** to manage it. Herdr remembers project folds
per machine. Click **Orchestrator** to start a session or return to its terminal. A filled
dot marks an open Space. Selecting one project pins its orchestrator above the scrolling
task list. Changing the filter alone leaves sessions untouched.

After a restart, click **Orchestrator** or run `tq project session <project>`.
tq checks the saved terminal and Space first. If the terminal is gone, it can resume
the exact Codex or Claude conversation in the same folder with the same agent.
Claude receives its ID at launch. A new Codex orchestrator runs the one-time
`bind` command in its brief to register `CODEX_THREAD_ID` in the project database.
If registration was skipped, the history is missing or the folder or agent changed,
the new chat reports gaps and rebuilds context from tq. Resumed chats also check
current tasks, blockers, questions and saved decisions.

If Herdr cannot confirm a launch, check its Spaces for a running orchestrator.
Only after confirming none is running, run `tq project session <project> clear-pending`
and click **Orchestrator** again. Clearing the pending launch starts nothing.

Within each machine, the filtered list groups open Spaces by task. Click the task key and
title to fold or expand the group without changing focus. A folded header shows the number
of open Spaces and is highlighted when it contains the active Space. Groups start expanded.
Herdr remembers folds per machine and task across project changes and restarts.

Click Planner or a subtask suffix to select its Space. A single subtask still has a task header
when the Planner is closed. In a narrow sidebar, hover over a key for the full title.
Grouping only changes the list. It leaves Spaces, tabs and worktrees in place.

### Task dependencies

Run `tq dep add TASK-2 TASK-1` to make TASK-2 wait for TASK-1. Repeat with another
predecessor to require both. Use `tq dep remove TASK-2 TASK-1` to drop that link.
tq rejects self-references and cycles.

While any predecessor is open, `tq start TASK-2` and subtask moves that would start
TASK-2 fail, even with `--reason`. Closing the last predecessor or removing the last
blocker leaves TASK-2 in the backlog until you start it. Adding a dependency or reopening
a predecessor leaves work already in progress running.

`tq show TASK-2` and `tq list` read the current state directly. Their JSON output includes
`predecessors` (all direct predecessor keys) and `blocked_by` (those whose status is
not `done`). Subtask dependencies set with `--after` still use their own stage rules.

### Archive completed tasks

In Tasks, click the archive icon in the Done header. Review the count, project and active filters
before confirming. The selection includes matching cards outside the scroll area and stays fixed
while the dialog is open. Open **tq ▾ → Task archive** to search across projects and restore a task
to Done. Your board filters still apply after restoration.

Run `tq archive TASK-1 TASK-2` with the exact keys you selected. If any task is missing,
already archived or no longer in Done, the whole batch fails. Use `tq list --archived` to
browse the archive and `tq restore TASK-1` to return a task to Done. Both operations preserve
history, project links, files, tabs and worktrees. Use `tq reopen` after restoring to resume work.

For the board mod, `tq board --all` includes visible Done tasks and excludes the archive.
`tq board --archived` returns the same JSON structure with only archived tasks. Each task has
a boolean `archived` field and keeps `status: "done"` while archived. With `--json`, archive
and restore return `{"keys":["TASK-1"],"archived":true}` or the same object with `false` on
restore. On failure, read `error.message` and refresh the board before selecting keys again.

### Start a project

```sh
tq project init ~/src/example --name "Example App"
tq project init ~/University --template university
tq project init ~/src/MyApp --template fullstack
cd ~/src/example
tq project context
tq project open
tq project current
tq project show example-app
tq project repos example-app
tq project repo add example-app /path/to/external/clone
tq new "Check the build" --project example-app
tq new "Read the docs" --no-project
tq list --project example-app
tq list --no-project
```

Choose the original folder on the board or use `tq project init`. The command creates the folder
if needed and preserves existing files. A linked Git worktree cannot be the project root. The default and
`university` templates require no repository. `fullstack` initializes Git only in an empty folder
outside a checkout. Make the first commit before using worktrees. Without an origin, a new branch
starts at local HEAD. No remote, credentials or application dependencies are provisioned.

Use `tq project new "Example App" --path ~/src/example` to register an existing folder.
`tq project detach [key]` removes the folder binding and manual
clone links. Files, tasks and the project record remain. Repeat init with the same name to reconnect.

### Project orchestrator

On the board, press P to select a project, then click **Orchestrator** beside the
project selector. The button is hidden in **All projects** and **No project**.
In Spaces, click **Orchestrator** in a project group or above the filtered task list.
Selecting a project alone never starts an agent.

Both controls run `tq project session example-app --json` with the selected project's
key and focus the returned terminal. You can start from either place and return from
the other. A filled dot marks the same open Space on the board and in Spaces across
machines. Closing the Space clears the dot everywhere
and reduces the count on the machine that hosted it. Click again to start a new session.
Archiving the project hides it from the picker and keeps its open orchestrator in All projects.
The agent uses `default_profile` and starts in the project folder or, for a project
without a path, in `<tasks_dir>/projects/example-app` (by default
`~/.herdr/tq/projects/example-app`). The first message gives the agent the project key and
the [orchestrator instructions](skills/tq/references/orchestrator.md).
The agent checks the project and its repositories, reads available root `AGENTS.md` and
`CLAUDE.md` files without editing them, and summarizes active tasks,
flagging those that need your attention.
It filters JSON locally and checks specific details on demand. A project can start without
a folder or instruction files. Returning to a live session sends no new brief.

The orchestrator coordinates work across tasks. Agree on each task plan with its Planner.
You can talk directly to any agent. The same approval requirements apply in every chat.
The command leaves task Planners and manually opened tabs alone.

With `--json`, the result looks like
`{"project":"example-app","terminal":"t7","space":"space-id","reused":false}`.
Repeat the command to get the same live terminal and Space with `reused: true`.
Closing the tab or finding the terminal address in another Space makes the next
request start a fresh session. If Herdr is unavailable, retry when it is back.

In `tq board`, each project can include the saved `session_space` for filtering
and `session_tab` for navigation when the terminal is live in that Space.

### Project summaries and answers in chat

Ask “What needs my attention?” for a fresh summary of the selected project. The
orchestrator reads `tq list` and checks details with `tq show` on demand. It never polls.
Recovery and summaries leave questions, agents and stages unchanged.

- Open questions include their request IDs. Blockers include reasons and unmet dependencies.
- Active tasks show stages, handlers and current agent run IDs when available.
- Completed tasks show the latest five by last activity. Ask “Show five more” to continue.
  tq does not report a separate completion time.

Each entry cites its task and relevant subtask, with PR or ticket links when available.
The summary reports totals, limits and missing data. Archived tasks are excluded.

Say “Reply to question 42 with ‘Use port 443’.” The orchestrator checks the open
question in its project, asks for clarification if needed and reports the delivery result.
Only an explicit reply goes to the agent. Closed questions disappear on refresh.

To reply to a specific open question from `tq ask`, use the project key and request ID.

```sh
tq answer 42 --project example-app --answer "Use port 443" --json
```

A successful send returns `{"request":42,"sent":true}` and closes that question.
If the board refresh marker cannot be updated after delivery, the command still exits
successfully and includes a `warning` in the receipt. Refresh the board manually.
If the original agent session is unavailable or sending fails, the question stays open.
The command never starts an agent or changes stages. It rejects other request types
and questions that are already closed.

### Manage the backlog from project chat

Ask the orchestrator to “Find tasks about CSV export and create one if needed.”
It searches only the project from its brief and asks you to choose if similar tasks
exist. It creates local tasks with `tq new --project` and uses the key returned by tq.

You can then say “Add UTF-8 support to the acceptance criteria for TASK-1.”
The orchestrator updates `DESCRIPTION.md` in the local task folder, keeping decisions,
notes and checklist progress. It checks project membership before acting and stops
if the task belongs elsewhere.

Say “Open the Planner for TASK-1” to hand it off. Only an explicit request triggers
`tq session TASK-1 --json`. The orchestrator tells you whether it opened a new Planner
or reused the live one. Agree on the plan with the Planner before it adds subtasks.
The orchestrator leaves stages and execution to the existing workflow.

### Local task keys

New local tasks start at `TASK-1`. Set `task_prefix = "TEAM"` at the top level of
`config.toml` to change the default. A project prefix takes precedence, and
`tq new --prefix` overrides both for one task. For example, on a fresh board:

```sh
tq project new "Example" --prefix MCP
tq new "Add a tool" --project example           # MCP-1
tq new "Check the CLI" --project example --prefix TQ  # TQ-1
tq new "Write a guide" --no-project --prefix mcp     # MCP-2
tq project prefix example DOC
tq project prefix example --clear
```

On the board, edit a project through **…** to set or clear its prefix.
Leave the prefix blank to inherit the default. `tq project init` also accepts `--prefix`.

Use up to 64 characters. Start with an ASCII letter, then use ASCII letters, digits or
underscores. tq uppercases the prefix. Each prefix has one counter across the board. Moving tasks or changing
settings preserves issued keys, including old `L-…` keys. No aliases are created.
A numeric reference is the database ID, independent of the key suffix.

Imports and `tq new --ticket` keep the tracker key and use the existing internal
`L` series for their local key. Local numbering skips occupied keys. Importing or
linking a ticket that would identify a different task fails. Use `--prefix` only
for local tasks.

### Project queue

Use the queue to order backlog tasks in an active project. Queue commands never start tasks.
For example, with two backlog tasks in `example-app`:

```sh
tq queue add TASK-1
tq queue add TASK-2 --priority high
tq queue priority TASK-1 high
tq queue move TASK-1 --before TASK-2
tq queue list --project example-app
tq queue remove TASK-2
```

The list numbers tasks from 1 across three priority groups in execution order, starting with
`high`, then `normal` (the default), then `low`. Adding a task or changing its priority puts it
at the end of its group. Move a task only before another queued task in the same project and
priority group. Tasks leave the queue when they leave the backlog or change projects.

Append `--json` to any queue command. The list returns an ordered array of objects with
`position`, `priority`, `task_id`, `key` and `title`, or `[]` for an empty queue.
Changes return the supplied task reference in `task` and a boolean `queued`.

### Task labels

Labels belong to parent tasks and follow them between projects. All projects and tasks
without a project share one catalog. Names are unique and case-sensitive. A colon is
an ordinary character, so you can use names like `epic:spaces` to group related work.

```sh
tq label new epic:spaces --color '#3478FF'
tq label new feature --color '#348855'
tq label list
tq label add TASK-1 epic:spaces
tq label add TASK-1 feature
tq list --label epic:spaces
tq list --project example-app --label epic:spaces --label feature
tq label remove TASK-1 feature
tq label rename feature enhancement
tq label color enhancement '#9933BB'
tq label delete enhancement
```

On the board, open **Labels** beside search to find and select labels. Click a label
on a parent card to add it to the filter. Both views match the parent task, including
when you search for a subtask. **Reset** clears only the label filter.

Open **Labels** in task details to add or remove individual labels. In either menu,
use **+ New label** to create a label or **…** to rename, recolor or delete it.

Repeat `--label` to require every selected label. Omit it to include unlabeled tasks.
You can combine labels with `--project` or `--no-project`. Colors use `#RRGGBB` and
default to `#3478FF`. Renaming or recoloring a label updates it everywhere. Deleting
it removes it from every task.

In JSON, each task in `show`, `list` and `board` has a `tags` array of objects with
`id`, `name` and `color`. The top-level `board.tags` includes unused labels too.
The existing `labels` field holds status information.

### Project instructions and templates

Planners and stage agents receive paths to existing regular files named `AGENTS.md` and
`CLAUDE.md` in the original project root. They read the instructions without changing them
and follow links as needed. **Open instructions** on the board and `tq project context --edit`
open the first available file in that order. Both files are optional. With neither file,
`tq project context --json` returns `[]` and the editor stays closed.

Existing projects stay connected. tq ignores the old `.tq` folder and leaves its files and
Git exclusions untouched. Manually copy any unique rules and useful links from
`.tq/CONTEXT.md` and `.tq/rules.md` into the root instructions. Install any skills you still
need from `.tq/skills/` as regular agent skills and list them in the profile's `skill_addons`.
Keep agent settings and integrations in the profile.

Put a custom template beside config.toml under `templates/<name>/`. Run
`tq project init <folder> --template <name>`. tq copies missing files from `files/` relative
to the project root. Use regular files without secrets. No path may contain a `.tq` component.
For older templates, move the contents of top-level `CONTEXT.md` and `rules.md` into
`files/AGENTS.md` or `files/CLAUDE.md` and migrate `skills/` to the profile before use.
An optional `template.toml` selects existing defaults, for example
`profile = "personal"` and `route = "documents"` on separate lines. Explicit flags win.
The university template selects documents when configured. Plain init preserves existing defaults.
Run `tq project template save <name>` in a project to save only those two settings to a new
template. Add reusable rules and starter files yourself. No project data or history is exported.

### Agent folders

| Stage setting | Folder |
| --- | --- |
| `workdir = "project"` | Original folder of an active project, shared across tasks |
| `workdir = "task"` | Task-specific folder for notes, exports and drafts |
| `workdir = "repo"` (default) or `"worktree"` | Separate Git worktree |

For shared documents use the `documents` route from [the example config](internal/config/example.toml).
It needs no repository. Coordinate edits to the same document. In a shared folder use the current
`--run N` to report. Project stages cannot push or continue sessions from another folder.

New project worktrees use `<worktrees_dir>/<project-key>/<clone-name>-<clone-id>/sub-<subtask-id>`.
Clone IDs are local to the registry and keyed by canonical clone path. Existing paths remain
in use. Loose tasks keep their original layout. Git still requires distinct checked-out branches
within a clone. Verify the branch and repository before reusing a worktree.

### Repository selection

Set or replace the root with `tq project path example-app .` and detach it with
`tq project path example-app --clear`. Explicit project flags win, then a linked clone,
then the closest active project folder. No match leaves tasks unassigned.

Discovery runs on demand. It walks grouping folders, skips hidden directories, symlinks,
node_modules and vendor, and stops at each checkout. Link extra clones manually as needed.
Use a unique checkout name with `tq sub add TASK-1 api "Fix API" --repo example-api`
or `tq sub update TASK-1/api --repo example-api`. Use a full path for duplicate names.
The board keeps its explicit project selection independent of the window's working directory.

Project keys stay stable across renames. Each clone can belong to one project. Linking a repository
does not grant trust or select the code target for a subtask.

On upgrade from v0.2.0, existing tasks with the bundled personal profile become
unassigned. Other profiles in use seed matching projects. Profiles remain unchanged.

## Install this fork

Requirements: macOS or Linux, Herdr app, git, and Claude Code or Codex.

```sh
curl -fsSL https://raw.githubusercontent.com/w0rn3zz/herdr-tq/main/install.sh | sh
```

The script downloads the latest release for your system, checks its checksum, puts `tq` into `~/.local/bin`
and runs `tq setup`. For a local development build, follow the instructions above.

Update with `tq selfupdate`: it installs the latest release in place of the current binary and reruns
`tq setup`.

`tq setup` creates `~/.config/tq/config.toml`, installs the `tq-board`, `tq-spaces` and `tq-usage` mods in Herdr app and the agent
skills, and starts the watcher (a launchd agent on macOS, a systemd user timer on Linux). It is
idempotent: run it again after an upgrade.

Start Herdr once before setup so it creates `layouts/main.json`. On first install, setup copies
that layout to `layouts/tq.json` and selects it. The Spaces block uses
`tq-spaces` for the list and the original `sheet-side` for its context menu. The shipped
layout and mods stay intact. With Herdr closed, the selection takes effect at next launch.

To go back, run `herdr-app do layout.switch --name main`. Use `--name tq` to switch back to tq.
Later runs update the mods and keep your current selection. Setup adds a usage button above
`sidebar-footer` in a tq sidebar with `tq-spaces`, including on upgrade. It skips layouts
without that footer or with an existing usage block.

The sidebar above This computer shows the pinned agent. Open it and click a star to
pin another agent across restarts. The first configured family in Codex, OpenCode, Claude
order is the default. Aliases in `[agents]` share a row. The bar shows the remaining
percentage for one fresh Codex window. An exhausted window takes priority over the
next known reset. Hover for the exact reset and warnings. OpenCode has local token
counts only. Claude has no connected source.

Open Token usage to browse the seven latest available Codex account dates or switch
between Today and 7 days for OpenCode providers across all local projects. Switching
tabs leaves the pin and working agent alone. Expand Source for timing and scope.
Use Limits to return, or click outside to close.

The mod checks configured Codex limits every five minutes and at reset. While viewing
usage it checks Codex every 15 minutes or the selected OpenCode period every minute.
Refresh retries the current reading subject to rate limits. Failed readings can remain
visible as stale. The local CLIs send no model prompts for these checks. The CLI keeps
an account digest in the user cache to invalidate Codex readings on account changes.

Run `tq usage --json` for live readings. Select individual requests with `--only` and use
`--days 7` for a week of OpenCode usage. See the [usage JSON contract](docs/usage.md).

For development, symlink any mod directory under `~/.config/herdr-app/mods/` to its
source in `herdr-app/`. Setup skips linked directories. Set `HERDR_APP_HOME` to use another profile.

Then ask your agent to **"set up tq"** — the `tq` skill walks through the config with you: routes,
post-release checks, IDE, and adapters for your git hosting and deploys. Open the board from the Herdr app
command palette — *tq: task board* (or ⌘⇧B).

## Board keys

| Action | macOS | Linux |
|---|---|---|
| Open the board over the window | ⌘⇧B | Super+Shift+B |
| Tasks view | ⌘1 | Super+1 |
| Subtasks view | ⌘2 | Super+2 |
| Search the board: subtasks on Subtasks, tasks and their subtask titles on Tasks | ⌘F | Super+F |
| Send a reply, a reason or a new title | Enter | Enter |
| Leave the search field, close the dialog, the edit, the panel; then clear the search and close the board | Esc | Esc |

`tq setup` binds ⌘⇧B only if the key is free in Herdr app's `keys.json`; otherwise it says so, and you
can bind `mod.open:tq-board` to a key of your own. ⌘1, ⌘2 and ⌘F work while the board has focus and leave
Herdr app's tab switching alone elsewhere.

## How it works

```mermaid
flowchart LR
  Todo([Todo<br/>you]) --> Dev[Dev<br/>agent] --> SR[Self-review<br/>agent] --> Test[Test<br/>agent]
  Test --> PR[Open PR<br/>agent] --> Review{{Review<br/>watcher: PR merged}}
  Review --> Release{{Release<br/>watcher: deployed}} --> Obs[Observation<br/>agent] --> Done([Done])
```

- A **task** is what you track (often a ticket in your tracker); **subtasks** are the units of delivery.
- A **route** is the list of stages a subtask goes through; each stage has a **handler**:
  `human`, `agent` (with a skill), `watch` (waits for a fact) or `terminal`.
- An **agent stage** gets a brief: the task, what was decided, results of earlier stages. The agent
  reports back with `tq report`, and the board moves the subtask on. When an agent or the watcher brings
  the subtask to the next agent stage, its agent starts by itself.
- A **watch stage** waits for a fact from an **adapter**: PR merged, release started, image published,
  or any event of your own (`until = "signal"`: an approval, a signature) from an adapter or `tq signal`.
- Everything you have to do shows up as **needs me**: a question from an agent, a result to accept, a
  failed check.

![A subtask](docs/images/card.png)

## Adapters

Without adapters tq still works — you move subtasks past the PR yourself. With them the watcher does it.

While a task is in progress, the PR adapter keeps checking linked open PRs even after a subtask
reaches Done. It uses the links only. These updates never move the finished subtask or restart its agents.
An open PR requires a reason to close the task. A merge or decline clears that requirement, and a failed
poll leaves the last known state in effect.

Without a PR adapter, the CLI and board still show saved PR links and states. PRs do not count as
remaining work, so you can close the task without a reason once the other requirements are met.

| Facts | Built-in | Needs |
|---|---|---|
| PRs, CI, review threads | `gitlab`, `github` | `glab` / `gh` logged in |
| Releases | `github-deployments` | `gh` |
| Events for `until = "signal"` | — | your program, or `tq signal` from a script |
| Anything else | your program | prints JSON to stdout |

```toml
[adapters]
prs      = {name = "gitlab", host = "gitlab.example.com"}
releases = ["my-deploy-adapter", "releases"]
```

Contract, exit codes and a sample: [skills/tq/references/adapters.md](skills/tq/references/adapters.md).
Check an adapter with `tq adapter check releases`. A company can ship an **adapter package** — the adapter, its
skill addons and an example config: `tq setup --from <example.toml>`, or ask your agent to add it to the config
you have.

No PRs in your workflow? The `direct` route has a **Push** stage: the agent merges into the default branch
itself, and tq records the commit to find the release.

## Config

`~/.config/tq/config.toml` — routes, agents, post-release checks, profiles (work / personal), IDE,
adapters. The annotated example: `tq init --example`.

- **Your rules for agents** — write a regular skill and list it as an addon:
  `[skill_addons] "tq/dev" = ["team-dev-rules"]`. Don't edit the `tq` skill: `tq setup` overwrites it.
- **Language** — `language = "ru"` for tq's own messages and the board (English by default);
  `agent_language` for what agents write.

## Commands

```sh
tq new "Title" --ticket PROJ-1      # or: tq import PROJ-1
tq sub add PROJ-1 api "API for X" --repo ~/src/svc
tq run PROJ-1/api                   # start the agent of the current stage
tq list                             # what is in progress and what is left
tq edit PROJ-1                      # the whole task as TOML, applied in one transaction
tq watch                            # one watcher pass now
```

Full list: `tq help`. Agents use `tq report`, `tq ask` and `tq link pr` from their worktree.

## Development

```sh
go test ./...
sh scripts/demo-seed.sh   # demo registry in ~/.local/share/tq-demo; open "tq: demo board" in Herdr app
```

Data: `~/.local/share/tq/tq.db` (`TQ_HOME`), config: `TQ_CONFIG`. The Herdr mods live in `herdr-app/`,
skills in `skills/`; both are embedded into the binary.

## License

[Apache License 2.0](LICENSE). Copyright 2026 asvdev-tech.
