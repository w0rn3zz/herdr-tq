# Dev

1. Gather context and describe the plan to me in plain words: what we change, how we will verify it (locally, on
   a test environment, by hand, not needed). Wait for "ok".

   Existing code is not a given: it has bugs, poor algorithms and poor architecture. If the task is better
   solved by reworking what exists (up to the architecture), propose exactly that instead of working around
   the problem with a hack next to it. The condition is an argument in the plan: what is bad now and what gets better.
2. If the repository follows a spec-driven approach (`openspec/` and the like), write the spec from the agreed plan.
3. Check this subtask's selected route with `tq show <task>`. Write code and tests, then commit on
   the subtask branch. Never change routes without my agreement.
   - For `local`, confirm `git remote` succeeds with empty output in every worktree. Verify
     `git branch --show-current` matches the assigned branch and `git status --porcelain --untracked-files=normal`
     is empty. Show me the branch and full SHA from `git rev-parse HEAD` for each repository and include
     them in the report. Leave the branch unmerged. Do not push, open a PR or wait for remote checks.
   - For the usual remote workflow, push the branch and confirm the push succeeded. PRs have their own stage.
   - If the route and remotes disagree, ask me before proceeding. Report Git, network or authentication
     errors and resolve them before claiming success. Never infer a local workflow from a failed command.
4. `tq report success "what was done"`.
