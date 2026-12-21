# Validation: kobo watch and the Work Item's Herdr Space

## Requirements Check

### `kobo watch`

- [x] 1. Follows the current run from where it started in `run.log`,
  then each new line: verified by `Watch` in
  `internal/factory/watch.go` (reads from `run.LogOffset`, prints whole
  lines only), `Start` setting `LogOffset` in
  `internal/factory/state.go`, and `TestWatch` and `TestStartLogOffset`
- [x] 2. Colors red, green, yellow and bold by what the line says, only
  on a terminal without `NO_COLOR`: verified by `paintRules` and
  `Paint` in `internal/factory/watch.go`, `useColor` in
  `cmd/kobo/watch.go` and `TestPaint`. The patterns match the real
  messages (`The %s found %d problems`, `found no problem`, `Opened`,
  `is built and verified`, `runs again`, `did not apply`,
  `Waiting for`, `Building %s:`, `Round %d:`)
- [x] 3. Prints a colored result line when the run ends. Exits 0 for
  `done`, 1 otherwise: verified by `Watch` and `Result`, `TestWatch`,
  `TestResult` and `TestWatchFailedAfterEnd`
- [x] 4. With no run running, prints the last result and exits with its
  code. A work item that never ran gets a message and exit 1: verified
  by `Watch` (lock free, so one read), `TestWatchFailedAfterEnd` and
  `TestWatchNeverRan`
- [x] 5. Ctrl+c stops the watch, not the run: verified by
  `signal.NotifyContext` in `cmd/kobo/watch.go` and the run's own
  session (`Setsid` in `startRun`, `cmd/kobo/approve.go`)

### `kobo status --watch`

- [x] 6. Clears the screen and redraws every 10 seconds with the time on
  top. Ctrl+c stops it, and plain `kobo status` is unchanged: verified
  by `runStatus`, `watchStatus` and `watchInterval` in
  `cmd/kobo/status.go`, `TestWatchStatusTwoRounds`,
  `TestWatchStatusStopsOnCancel` and `TestRunStatusUnknownArg`

### `kobo new` in Herdr

- [x] 7. Three named panes: `planner` on the right, `kobo run` at the
  top left with `<main>/bin/kobo status --watch` typed in, `shell` at
  the bottom left, untouched: verified by reading `open_space` in
  `scripts/worktree.sh`. There is no Herdr in this VM, so it was not
  run. The spec leaves the live check for after the merge
- [x] 8. About 40/60, resized while the new space is shown, then the
  first space is shown again. A failed resize warns and goes on:
  verified by reading `resize_to` and `open_space`. Not run, as for 7
- [x] 9. Labels `openkata.pane` (`planner`, `kobo-run`, `shell`) and
  `openkata.worktree` on each terminal: verified by the `hc label` loop
  in `open_space`. `Terminal` in `internal/herdr/herdr.go` finds panes
  by both labels (`TestTerminal`)
- [x] 10. `scripts/worktree.sh new` keeps two panes: verified by `new`
  calling `open_two`

### `kobo approve`

- [x] 11. Builds `bin/kobo` in the main checkout with
  `go build -o bin/kobo ./cmd/kobo/` and starts the run with it. A
  failed build prints Go's output, exits 1, starts no run and says the
  plan is approved and committed, and how to start the run. `--no-run`
  skips the build: verified by `defaultApprover`, `follow` and
  `runApprove` in `cmd/kobo/approve.go`, `TestFollowBuildFails` and
  `TestFollowStartsMainBinary`
- [x] 12. Waits up to 10 seconds for the run's lock: verified by the
  wait loop in `follow` and `TestFollowWarnsWhenLockNotTaken`
- [x] 13. In Herdr, interrupts the `kobo run` pane and types
  `<main>/bin/kobo watch`. Without the pane it prints
  `Follow it with: kobo watch`. It never prints `tail -f`: verified by
  `follow`, `TestFollowSwitchesPane`, `TestFollowFromSubfolder` and
  `TestFollowWithoutTerminal`

### `kobo run`

- [x] 14. When a run ends, it sends the planner pane the spec folder,
  the result (the URL for `done`, `run.Stopped` for `failed`) and the
  path of `run.log`: verified by the deferred `notifyPlanner` in
  `build` (`cmd/kobo/run.go`), set after `factory.Start`, so it runs
  after `fail` saves the stage. `verifyAndOpen` stores the URL in
  `run.PullRequest`. `TestNotifyPlanner` covers `done` and `failed`
- [x] 15. A failed send is a warning in the run's output and changes
  nothing else. Outside Herdr, or with no planner pane, nothing is sent
  or said: verified by `notifyPlanner`, `Notify` in
  `internal/herdr/herdr.go` (no pane returns nil),
  `TestNotifyPlanner/failed_send`, `TestNotifyPlanner/outside_Herdr`
  and `TestNotifyNoPlanner`

### `kobo number`

- [x] 16. Renames the space whose folder is the worktree to the new
  branch. A failure warns, and the number is still the last line:
  verified by `renameSpace` in `cmd/kobo/number.go`, `RenameSpace` in
  `internal/herdr/herdr.go`, `TestRenameSpaceRenames`,
  `TestRenameSpaceFailureWarns` and `TestRenameSpaceOutsideHerdr`

### Docs

- [x] 17. `HERDR.md`, `web/docs/architecture/kobo.md` and `AGENTS.md`
  describe the three panes, `kobo watch`, `kobo status --watch`, the
  result message and the build in `kobo approve`: verified by reading
  the three diffs. `AGENTS.md` now names all five: the three Herdr
  panes, `--watch`, `kobo watch`, the result sent to the planner pane
  and the build of `bin/kobo`
- [x] 18. The `kobo-plan` skill says the `kobo run` pane follows the
  run, the result arrives as a message from kobo run, and the planner
  tells the user the result and the next step: verified by
  `.agents/skills/kobo-plan/SKILL.md:122-126`

### Acceptance Criteria

- [x] `go test ./...` covers the colors, the exit codes and the start of
  the current run in `run.log`, with a run the test writes: verified by
  `TestPaint`, `TestResult`, `TestWatch`, `TestWatchFailedAfterEnd`,
  `TestWatchNeverRan` and `TestStartLogOffset`.
  `go test ./cmd/kobo/ ./internal/factory/ ./internal/herdr/` passes
- [x] Tests cover the result message for `done` and `failed`, and that
  a failed send only warns: verified by `TestNotifyPlanner`
- [x] Tests cover `kobo approve`: a failed build starts no run, and the
  run starts with the main checkout's `bin/kobo`: verified by
  `TestFollowBuildFails` and `TestFollowStartsMainBinary`
- [x] Herdr calls go through one small package that tests replace:
  verified by `internal/herdr/herdr.go` (`Runner`, `Herdr.Run`). The
  tests in `cmd/kobo` and `internal/herdr` use fakes and no Herdr
- [ ] `scripts/worktree.sh` follows the bash style rule and passes
  `shellcheck`: FAILED, because it could not be checked. `shellcheck`
  is not in this VM, and the network policy blocks the download from
  github.com. `make ci` does not run it. Commits `763a855` and
  `2766e4f` say the builder VM lacked it too, so it has never run on
  this script. `bash -n scripts/worktree.sh` passes, no line is over
  80 characters, and the script uses `[[ ]]` and braced variables
- [x] `make ci` passes: verified by `/job/ci.md`, where every check is
  `ok`

## Out of Scope Verified

- Confirmed: the 40/60 split is set once in `open_space`. Nothing
  resizes the panes when the window changes
- Confirmed: no message outside Herdr. `notifyPlanner` returns early
  when `herdrAvailable` is false, and there is no desktop notification
- Confirmed: `kobo watch` takes no arguments and reads only `run.json`
  and `run.log`. `kobo eval` is unchanged
- Confirmed: there is no migration for spaces made earlier.
  `worktree.sh` changes only how a new space is opened
- Confirmed: no signal handler for `SIGKILL`. `Watch` ends when the
  lock is freed (`Running`)

## Issues Found

- `run.json` records `LogOffset` in `factory.Start`
  (`internal/factory/state.go:175`), but `kobo run` writes to `run.log`
  before that, such as the settings warnings in `build`
  (`cmd/kobo/run.go:111-113`). `kobo watch` does not show those lines
  of the current run. A run that fails before `Start`, such as on
  "the plan is not ready", leaves the old `run.json`, so `kobo watch`
  shows the last run's result. `kobo approve` prints a warning after
  10 seconds in that case (`cmd/kobo/approve.go:108`)
- `web/docs/architecture/kobo.md:113` says `kobo status --watch` redraws
  "every few seconds". Requirement 6 and the usage text say 10 seconds

## Beyond the Spec

- `HERDR.md` adds a section "The result of a run": the result is typed
  into the planner pane, so the user should not type there while a run
  ends. Not checked. Suggest: accept
- `kobo approve` prints `Following the run in the kobo run pane.` and
  warns when switching the pane fails (`cmd/kobo/approve.go:120-128`).
  Not checked. Suggest: accept
- `kobo status --watch` keeps going when a read fails, and prints the
  error (`watchStatus`, `cmd/kobo/status.go`). Not checked. Suggest:
  accept
- `specs/0044-kobo-watch/review-report.md` and `validation-report.md`
  of round 1 are committed. Not checked. Suggest: accept

---

Result: all 18 requirements and 5 of 6 acceptance criteria pass.
One fails: `shellcheck` could not be run on `scripts/worktree.sh`.
