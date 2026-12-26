# Review

## Findings

### Weak test: `AddRebaseFixTask` has no test

- **Where**: `internal/factory/verify.go:441`
- **What**: `AddRebaseFixTask` is new. It parses `tasks.md`, adds a
  task, writes the file back and commits it. No test calls it.
  `TestVerifyAndOpenLateRebase` replaces it with a fake `fix` that only
  records the call. The function could add a task with the wrong title,
  give it no `Depends`, write a plan that does not parse, or skip the
  commit, and every test would still pass. The commit matters: if it is
  skipped, the next `Sync` sees a dirty worktree and stops the run.
  `AddResolveTask`, which does the same job, has `TestAddResolveTask`.
- **Fix**: Add a test like `TestAddResolveTask`. It calls
  `AddRebaseFixTask` on a plan with a `make ci` failure, then checks the
  new task's title, status and Details, a clean `git status`, and the
  `docs(specs):` commit.

## Suggestions

- `web/docs/architecture/kobo.md:120`: the paragraph "When the branch
  has an open pull request…" has no blank line before it. Markdown
  joins it to the paragraph about `--force-with-lease`. Put a blank line
  between them, and move it next to the sync paragraphs, since it is
  about syncing, not pushing.
- `cmd/kobo/run.go:155`: `hasOpenPR` now runs `gh pr list` before the
  first build. Before this change, a run needed `gh` only at the PR
  step. If `gh` is offline or logged out, the run now stops before it
  builds anything. That is probably fine. If it is, consider saying so
  in the error, for example "kobo run checks for an open pull request
  first".
- `internal/factory/verify.go:190`: `Verifier.CI` and its empty-base
  guard have no test. A short test with `fakeVerifyVM` would check that
  the command carries `BASE=<hash>` and that the log goes to
  `ci-late-N.log`.
- `internal/factory/verify.go:511`: only tests call `Rounds` now. You
  could drop it, and have the tests call `RoundsSynced` with a nil sync.
- `internal/factory/resolve.go:31`: `ResolveTask` is exported, but only
  `AddResolveTask` uses it. A lowercase name would keep the package API
  smaller.
- `cmd/kobo/run.go:345`: the late-sync loop calls `rounds`, and
  `RoundsSynced` syncs again before it builds. After that, the loop's
  next `late.sync` fetches a third time. This does no harm, but a comment
  saying the repeat is on purpose would help the next reader.

One weak-test finding: `AddRebaseFixTask` is untested. The sync,
resolve and lease code reads well, and the tests for `internal/factory`
and `cmd/kobo` pass.
