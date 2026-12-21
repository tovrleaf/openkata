# Review

## Findings

None.

## Suggestions

- `cmd/kobo/new.go:19`: `herdr()` repeats what the new
  `herdr.Available` checks, and `run.go` now holds `herdrAvailable`
  for the same test. `kobo new` could use `herdrAvailable` too, so
  one place decides whether kobo runs in Herdr.
- `cmd/kobo/run.go:118`: `notifyPlanner` is deferred in `build`, but
  no test shows that a failure on an early path, such as a missing
  `tasks.md`, ends as `failed` in `run.json` and sends that result. A
  test of `build` that fails after `factory.Start` would cover the
  move of `Start` above `settings.Load`.
- `cmd/kobo/approve.go:154`: the `StageDone` branch of `reportEnded`
  has no test. Only the failed branch is tested.
- `cmd/kobo/approve.go:128`: after `hc interrupt`, `kobo status
  --watch` can still be in `factory.Status`, which calls `gh`. That
  call can take longer than the 300 ms pause, so `hc send` may type
  `kobo watch` while the old command still runs. The tty most likely
  keeps the typed text for the shell, but it would be safer to wait
  for the prompt, or for the pane's process to end.
- `scripts/worktree.sh:208`: if `space.new` answers with no
  `terminal`, `json_field` fails under `set -e` and the script exits
  with a Python traceback instead of a `die` message. The next line
  handles a missing pane with `die`, and this line could do the same.
- `internal/factory/state.go:135`: `lockRun` now waits up to a second
  before it reports a run in progress. That is needed for `Running`'s
  shared lock, but a comment on `Start` could say that a refused
  start takes a second.

Summary: no findings. The tests pass. The watch, notify and
three-pane changes hold up, with a few suggestions on duplication and
test coverage.
