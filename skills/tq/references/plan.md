# A task on the tq board

Write to the registry only through `tq` (`tq --help`). Read with `tq show <task> --json`, `tq list --json`.

## Task dependencies

- Use `tq dep add TASK-2 TASK-1` when TASK-2 must wait for TASK-1. Remove the link with
  `tq dep remove TASK-2 TASK-1`. The dependent task always comes first. Avoid cycles and self-links.
- Read `predecessors` and `blocked_by` in `tq show TASK-2 --json` or `tq list --json`.
  The first lists all direct predecessors. The second lists those still outside `done`.
- A blocked backlog task cannot start through `tq start` or a subtask move, even with
  `--reason`. Recheck after a predecessor closes or reopens. Clearing blockers never starts
  work automatically, and new blockers leave ongoing work running.
- Use `--after` for dependencies between subtasks within a task.

## Project queue

- Read `tq queue list --project <key> --json` in execution order. Each row has a one-based
  `position`, `priority`, `task_id`, `key` and `title`. An empty queue returns `[]`.
- Use `tq queue add TASK-1 [--priority LEVEL]` for a backlog task in an active project.
  Priority order is `high`, `normal` (default), `low`. Queue commands never start work.
- Change groups with `tq queue priority TASK-1 high`. The task joins the end of its new group.
  Use `tq queue move TASK-1 --before TASK-2` only for distinct queued tasks in the same project
  and priority group.
- Use `tq queue remove TASK-1` to keep the task in the backlog without a queue position.
  After changes, read the queue again for current positions.

## Task labels

- Check `tq label list --json` for the shared catalog. Use exact, case-sensitive names.
  Create a missing label with `tq label new epic:spaces --color '#3478FF'`.
- Use `tq label add TASK-1 epic:spaces` or `tq label remove TASK-1 epic:spaces` on a parent task.
  Labels work without a project and survive project moves. Subtasks have no labels of their own.
- Use `tq list --label epic:spaces --label feature --json` to require both labels.
  Add `--project <key>` or `--no-project` as needed. Omit all label flags to include unlabeled tasks.
  Read task labels from `tags` (id, name, color). The `labels` field describes status.
- `tq label rename <name> <new-name>` and `tq label color <name> '#3478FF'` apply globally.
  `tq label delete <name>` removes the label from the catalog and every task.

## Projects

- On request, use `tq project init [path] [--template name]` in the original directory.
  The default and university templates work without Git. Fullstack initializes Git in an empty
  directory outside a checkout. Do not initialize a disposable worktree.
- Check `tq project context [key] --json` for root `AGENTS.md` and `CLAUDE.md` paths.
  Read them without editing and follow links as needed. An empty list is fine.
  Use the profile for settings, skills and integrations. Ignore legacy `.tq/` files.
  Custom templates use `template.toml` and `files/`. Move old template rules into
  `files/AGENTS.md` or `files/CLAUDE.md` and skills into the profile.
  For shared documents use a project stage. Keep temporary drafts in the task folder and use
  worktrees for code. Coordinate concurrent edits to the same shared document.
- `tq project open [key]` opens the project in the configured editor. On explicit request
  `tq project detach [key]` clears the folder and manual links while keeping files and tasks.

- Inspect `tq project list --json`, `tq project show <key> --json` and `tq list --project <key> --json`.
  Use `--all` for archived projects or completed tasks. Use `tq list --no-project --json` for loose tasks.
- For a local task use the returned `task.key` from `tq new "Title" --json`.
  Use `--prefix MCP` for a one-time override, including with `--no-project`.
  Otherwise the project prefix wins over top-level `task_prefix` (default `TASK`).
  Use up to 64 ASCII characters. Start with a letter, then use letters, digits or underscores.
  Each uppercase prefix shares one counter across projects and loose tasks. Occupied keys
  are skipped. Never infer the key from a numeric ID or rename tasks after a move.
- Set a project prefix with `tq project prefix <key> MCP` or clear it with
  `tq project prefix <key> --clear`. Both affect future tasks only. Project new and init
  accept `--prefix MCP`. Check `task_prefix` in project show JSON.
- Keep tracker keys on import. Do not combine `--ticket` with `--prefix`. If a local key
  already occupies the ticket key, report the conflict to the person.
- An explicit project wins. Use `tq new "Title" --project <key> --json` or `--no-project`.
  With neither flag, new and import use a linked clone first, then the closest active
  project folder, otherwise no project. Check `tq project current --json` in the relevant
  directory. It returns null outside projects. Use the explicit key when working elsewhere.
- Projects group tasks. Keep the agent profile independent. Choose the subtask clone from
  the linked repositories according to the request. Ask if ambiguous. Read its AGENTS.md.
  Linking a clone never grants trust. Never start a session just to assign a project.
- On request, use `tq project new "Name" --path <folder> --json` and keep its returned key.
  The folder is optional. Set or change it with `tq project path <key> <folder>` and detach
  with `tq project path <key> --clear`. This never moves files or changes existing subtask paths.
- Use `tq project repos <key> --json` for current checkout paths, including manually linked
  clones. List and current expose only manual links in repos. For additional clones use
  `tq project repo add <key> <clone>` or repo remove to unlink.
- For sub add and sub update, `--repo <basename>` resolves against the task's project.
  Use an absolute path for duplicate names. Check the repository instructions before editing.
- Move with `tq project move <task> <key>` or `tq project move <task> --no-project`.
  Inspect the returned task before reporting success. An existing ticket keeps its original assignment.
- Rename with `tq project rename <key> "Name"`. Keys stay stable. Set a color with
  `tq project color <key> "#60A5FA"`. Archive and restore with `tq project archive <key>`
  and `tq project restore <key>`. Archived tasks stay visible in the combined board.
  All commands support `--json`.

## Local task description

When creating or picking up a task, check `tq show <key> --json`. Only for a task
without a tracker ticket, use `DESCRIPTION.md` in the folder from `tq dir show <key>`.
Read it before planning. If missing, create it from the request in the person's language.
Preserve existing notes. Omit unknown details and optional sections that do not apply.

```markdown
# <Task title>

## Context
<What is difficult today and for whom?>

## Expected result
<What should the person be able to do when this is done?>

## Acceptance criteria (when known)
<How can we verify the result?>

## Constraints (optional)
<Agreed boundaries or exclusions.>
```

Use the optional checklist for manual steps that need separate tracking. Avoid
duplicating the description or planned subtasks. Preserve existing checklist items
and read them alongside the description. Carry relevant constraints into subtask notes.

## Planning

- Bring from the tracker — `tq import KEY`.
- Before proposing a code route, run `git -C <clone> remote` for each repository. Offer `--route local`
  only if the command succeeds with empty output. Any remote, even without `origin`, keeps the usual
  workflow. Git, network and authentication errors are blockers to investigate, never proof of no remote.
  Explain that `local` keeps the commit on the subtask branch after self-review and tests. If the route is
  missing, consult `references/setup.md`. Never change a selected route without my agreement.
- Break down: gather context (ticket, links, code), discuss the solution with me, propose subtasks — one
  per PR/service: suffix, title, route (by how it is rolled out; routes with explanations are in `[routes]` in `~/.config/tq/config.toml`), repository, dependencies. After "ok" —
  `tq sub add … --repo <clone> --note "…"`; a route that works with code does not take a subtask without
  `--repo`, so ask where the clone is. If the decision is already made, skip the route's research stage (`--skip <stage>`).
- Suffix — a short name of what the subtask changes: `api`, `client`, `migration`, `alerts`; not letters or
  numbers. It becomes part of the branch, worktree and workspace names, and of `--after` dependencies.
- `--note` — what was decided, 3–10 lines in plain words: what to do and how to tell it is done.
  Details go as a link to an ADR or thread, not a retelling. The subtask's agent does not see this session.
- Change an existing subtask — `tq sub update <task>/<suffix>` with flags `--note`, `--repo`,
  `--order N` (execution order, the number on the card), `--after` (adds a dependency), `--drop-after` (removes one), `--title` (`tq help`).
- Rewrite the whole breakdown — `tq edit <task> --print` → edit → `tq edit <task> --file -`: title,
  ticket, profile, checklist, subtasks and their routes in one transaction. For the task title alone, `tq rename` is simpler.
- The session starts in the task folder (`tq dir show <task>`): notes, exports, drafts go there, not into
  repositories or the home directory. Subtask agents see the same folder.
- Do not move stages or start agents unless asked.
