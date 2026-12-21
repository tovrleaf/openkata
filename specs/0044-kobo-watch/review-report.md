# Review

## Findings

### Bug: approve's lock polling can make the new run refuse to start

- **Where**: `cmd/kobo/approve.go:106` (the loop that calls
  `a.running`), with `internal/factory/state.go:152` and
  `internal/factory/state.go:163`
- **What**: `factory.Running` checks the lock by taking a shared
  `flock` on `.lock` for a moment. `kobo approve` now calls it every
  100 ms while the `kobo run` it just started is still setting up. If
  one of those checks holds the shared lock at the moment `Start` calls
  `lockRun`, the `LOCK_EX|LOCK_NB` call returns `EWOULDBLOCK`. `Start`
  then fails with "a run is in progress for this work item (process
  0)", or with the PID of an earlier run. The run exits, approve warns
  after 10 s that the lock was not taken, and nothing is built. The
  window is short, but this branch makes the check happen right at the
  moment the run takes its lock. `kobo watch` (every 500 ms) and
  `kobo status --watch` (every 10 s) make the same collision possible
  when a user resumes a run with `kobo run`.
- **Fix**: have `lockRun` retry `LOCK_EX|LOCK_NB` a few times over a
  short interval before it reports that another run holds the lock.
  Another fix is to have `Running` read the lock without taking it,
  for example by checking that the PID in `run.json` is alive while
  `.lock` exists.

### Bug: kobo watch shows an old result when the new run fails before it starts

- **Where**: `cmd/kobo/approve.go:104-125`, `internal/factory/watch.go:66-75`
- **What**: `kobo run` can exit before `factory.Start` writes
  `run.json`. This happens when `openkata.yaml` fails to load, when
  `CheckApproved` refuses, or when `Start` refuses as in the finding
  above. `follow` prints a warning to stderr after 10 s, but it still
  sends `kobo watch` to the kobo run pane. On a first run, `kobo watch`
  prints "This work item has not run yet." On a resumed item, it
  prints the earlier run's lines from that run's `log_offset`, then
  "The run ended: it failed: <earlier reason>". In both cases the
  pane hides the real error, which is only in `run.log`. The planner
  also gets no message, because `notifyPlanner` is deferred only after
  `Start`.
- **Fix**: when the lock is not taken before the deadline, do not
  switch the pane. Print the tail of `run.log` and the path to it
  instead. Another fix is to let `kobo watch` show the log from the
  size it had before approve started the run.

## Suggestions

- `scripts/worktree.sh`: `hc send "${run_t}" "${root}/bin/kobo status
  --watch"` does not quote the path for the shell, so a checkout path
  with a space breaks the command. `approve.go` quotes it with
  `shellQuote`; do the same here, for example with `printf %q`.
- `internal/herdr/herdr.go:19`: `PaneShell` is never used in Go code.
  Drop it, or keep it only if it documents the label that
  `worktree.sh` sets.
- `internal/factory/watch.go`: no test covers the context-cancel path
  that returns 130, or the exit code that `runWatch` passes on. A short
  test with a cancelled context and a held lock would cover it.
- `internal/factory/watch.go`: if `run.log` is shorter than
  `log_offset` because someone truncated or removed it, the `Seek` goes
  past the end and the watch prints nothing until the run ends.
  Resetting `offset` to 0 when the file is shorter than `offset` would
  handle this.
- `internal/factory/state.go:176`: `LogOffset` is set in `Start`, so
  any output `kobo run` writes before `Start` is never shown by
  `kobo watch`, such as settings warnings. This is acceptable, but
  approve could record the offset before it starts the process.
- `cmd/kobo/approve.go`: each approve builds `bin/kobo` in the main
  checkout. If two work items are approved at the same moment, both
  builds write the same file. It is rare, but building to a temp file
  and renaming it into place would avoid a half-written binary.

Two bugs block the PR, both in starting and following a run: a rare
lock race that keeps the run from starting, and an old result shown
when the run fails before it starts.
