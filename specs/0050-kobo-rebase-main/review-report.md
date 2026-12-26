# Review

## Findings

### Bug: other tasks build on a tree that still holds conflict markers

- **Where**: `internal/factory/resolve.go:42` (the resolve task's
  `Depends: None`), with `internal/factory/schedule.go:188`
- **What**: a sync before a round commits conflict markers into the
  branch and adds the resolve task with no dependencies. The plan can
  hold other pending tasks too, such as a fix task from the round
  before or tasks left by a resumed run. `Scheduler.ready` starts every
  task whose boundary does not overlap a running one, and
  `openkata.yaml` sets concurrency 2. So a fix task for
  `internal/factory/verify.go` starts next to a resolve task for
  `internal/factory/sync.go`. Its builder gets a tree where the package
  does not compile, so its Verify step fails. Then the builder either
  burns its tries or edits the conflicted file, which is outside its
  boundary and fails too.
- **Fix**: make the resolve task finish before any other pending task
  starts. One way is to add the resolve task's ID to the `Depends` of
  every pending task. Another is to have the scheduler run a resolve
  task alone, first.

## Suggestions

- `internal/factory/verify.go:511`: production code no longer calls
  `Rounds`. Only the tests do. Point the tests at `RoundsSynced` with a
  nil sync and remove the wrapper, or note that it is kept for them.
- `internal/factory/resolve.go:31`: `ResolveTask` is exported but only
  `AddResolveTask` calls it. It could be unexported.
- `internal/factory/verify.go:682`: the late `make ci` log is named
  `ci-late-<round>.log`. A second late run in the same round, after
  `main` moves again, overwrites the first one's log. Adding a counter
  or a short base hash to the name would keep both.
- `internal/factory/sync.go:487`: when `origin/main` has not moved, each
  round prints "origin/main has not moved." With several rounds and the
  late sync, that line repeats. Printing it once, or only when it moved,
  would cut the noise.
- `cmd/kobo/run.go:155`: `hasOpenPR` now runs `gh pr list` on every
  `kobo run`, before any VM starts. When `gh` is not logged in or the
  network is down, the run fails at once. That may be what you want,
  but the error could say that `kobo run` needs `gh` to check for an
  open pull request.
- `internal/factory/pr.go:362`: when the fetch after a leased push
  fails, `refs/remotes/origin/<branch>` stays stale. The next leased
  push is then refused with "changed since kobo read it", even though
  only kobo pushed. A warning when that fetch fails would explain the
  refusal later.
- `internal/factory/resolve.go:136`: `leftMarkers` does not check for
  `=======` lines. That is reasonable, since Markdown setext headings
  use them, but a short comment would explain why it is left out.

One finding: a resolve task can run at the same time as other tasks
that need the conflicted files to compile.
