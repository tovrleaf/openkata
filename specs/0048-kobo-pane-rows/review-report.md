# Review

## Findings

None.

## Suggestions

- `web/docs/architecture/kobo.md:115`: the `kobo status` row of the
  command table repeats itself: "It shows its phase, pull request and
  totals, with its phase, pull request and totals, in color...". Drop
  the second "with its phase, pull request and totals".
- `internal/factory/watch.go:188`: `WatchAll` takes a run's
  `LogOffset` from `run.json` as soon as `Running` is true. `Start` in
  `internal/factory/state.go:175` takes the lock before it saves the new
  `run.json`. A poll that lands between those two steps reads the
  previous run's offset and prints the whole previous run's log under
  the branch. The window is small. To close it, have `Start` save the
  run before it takes the lock, or have `WatchAll` skip a run whose
  `PID` is not the lock holder's.
- `internal/factory/watch.go:204`: an error from `LoadRun` or
  `l.read` on one work item ends `WatchAll` for every item. `Status`
  notes a failure on the item and goes on. Doing the same here would
  keep one bad `run.json` from stopping the main checkout's watch.
- `internal/factory/watch.go:174`: each 500 ms poll runs
  `git worktree list` and one `git rev-parse` per worktree through
  `StateDir`. The state folders change only when a worktree is added or
  removed, so caching them by worktree path would cut most of these
  processes.
- `internal/factory/watch.go:185`: `followed` is keyed by branch. If a
  followed worktree is removed during its run, its entry stays forever
  and the waiting line never prints again. Keying by worktree path and
  pruning entries missing from `trees` avoids this.
- `cmd/kobo/watch_test.go:32`: `TestWatchUsageNamesBothPlaces` only
  checks the usage string. No test covers `runWatch` choosing
  `WatchAll` in the main checkout and `Watch` in a worktree.
- `scripts/scripts_test.go:820`: the tests cover sizing and a step in
  the wrong direction, but not the guards that refuse a step: a left
  column that would go over half, or fewer than 15 rows in total.

The change is sound and its tests pass. The suggestions are about a
doc typo, a narrow race in `WatchAll` and its error handling.
