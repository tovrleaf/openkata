# Validation: kobo watch and the Work Item's Herdr Space

## Requirements Check

### `kobo watch`

- [x] 1. `kobo watch` follows the run from where the current run started
  in `run.log`, then each new line: verified by
  `internal/factory/watch.go` (`Watch` seeks to `run.LogOffset` and
  polls), `internal/factory/state.go` (`Start` sets `LogOffset` to the
  size of `run.log`) and the tests `TestWatch` and `TestStartLogOffset`
- [x] 2. Each line is colored by what it says (red, green, yellow,
  bold, plain), and only on a terminal with no `NO_COLOR`: verified by
  `paintRules` in `internal/factory/watch.go`, `useColor` in
  `cmd/kobo/watch.go` and `TestPaint`. Red matches `stopped by` and
  `stopped:`, not a bare `stopped` (see Issues Found)
- [x] 3. When the run ends, it prints one result line in color. It
  exits 0 for `done` and 1 otherwise: verified by `Watch` and `Result`
  in `internal/factory/watch.go`, and by `TestWatch`, `TestResult` and
  `TestWatchFailedAfterEnd`
- [x] 4. With no run running, it prints the last run's result and exits
  with its code. A work item that never ran gets a message and exit 1:
  verified by `Watch` (the lock is free, so the loop ends after one
  read), `TestWatchFailedAfterEnd` and `TestWatchNeverRan`
- [x] 5. Ctrl+c stops the watch, not the run: verified by
  `signal.NotifyContext` in `cmd/kobo/watch.go`. The run starts in its
  own session (`Setsid` in `startRun`, `cmd/kobo/approve.go`)

### `kobo status --watch`

- [x] 6. Clears the screen and redraws every 10 seconds, with the time
  on top. Ctrl+c stops it, and plain `kobo status` works as before:
  verified by `watchStatus` and `runStatus` in `cmd/kobo/status.go` and
  `TestWatchStatusTwoRounds`, `TestWatchStatusStopsOnCancel` and
  `TestRunStatusUnknownArg`

### `kobo new` in Herdr

- [x] 7. Three panes, `planner` right, `kobo run` top left with
  `<main>/bin/kobo status --watch` typed into it, `shell` bottom left:
  verified by reading `open_space` in `scripts/worktree.sh` (split
  right for the planner, split down for the shell, `pane.rename`,
  `hc send` to the run terminal only). No Herdr here, so it was not
  run. The spec checks it by hand after the merge
- [x] 8. About 40/60 sizes, set while the new space is shown, then the
  first space is shown again. A failed resize warns and goes on:
  verified by reading `resize_to` and `open_space` in
  `scripts/worktree.sh`. Not run, as with requirement 7
- [x] 9. The labels `openkata.pane` and `openkata.worktree` go on each of
  the three terminals: verified by the `hc label` loop in `open_space`.
  kobo finds panes by these labels (`Terminal` in
  `internal/herdr/herdr.go`)
- [x] 10. `scripts/worktree.sh new` keeps two panes: verified by
  `new` calling `open_two` in `scripts/worktree.sh`

### `kobo approve`

- [x] 11. Builds `bin/kobo` in the main checkout and starts the run with
  it. A failed build prints Go's output, exits 1, starts no run, and
  says the plan is approved and how to start the run. `--no-run` skips
  the build: verified by `approver.follow` and `runApprove` in
  `cmd/kobo/approve.go`, and by `TestFollowBuildFails` and
  `TestFollowStartsMainBinary`
- [x] 12. Waits up to 10 seconds for the run's lock: verified by the
  wait loop in `follow` (`wait: 10 * time.Second`) and
  `TestFollowWarnsWhenLockNotTaken`
- [x] 13. In Herdr, interrupts the `kobo run` pane and types
  `<main>/bin/kobo watch` into it. Without the pane it prints `Follow it
  with: kobo watch`, and it never prints `tail -f`: verified by `follow`
  and `TestFollowSwitchesPane`, `TestFollowWithoutTerminal` and
  `TestFollowStartsMainBinary`

### `kobo run`

- [x] 14. When the run ends, it sends the planner pane the spec folder,
  the result, the PR URL for `done` or the reason for `failed`, and the
  `run.log` path: verified by the deferred `notifyPlanner` in `build`,
  `cmd/kobo/run.go`, by `run.PullRequest` set in `verifyAndOpen`, and
  by `TestNotifyPlanner` (done, failed)
- [x] 15. A failed send is only a warning. Outside Herdr or with no
  planner pane, nothing is sent or printed: verified by `notifyPlanner`
  and `Herdr.Notify` (no terminal returns nil), and by the
  `TestNotifyPlanner` subtests "failed send" and "outside Herdr"

### `kobo number`

- [x] 16. After the rename, it renames the space whose folder is the
  worktree. A failure warns, and the number is still the last line:
  verified by `renameSpace` in `cmd/kobo/number.go`,
  `Herdr.RenameSpace` and `TestRenameSpaceRenames`,
  `TestRenameSpaceFailureWarns` and `TestRenameSpaceOutsideHerdr`

### Docs

- [ ] 17. `HERDR.md`, `web/docs/architecture/kobo.md` and `AGENTS.md`
  describe the three panes, `kobo watch`, `kobo status --watch`, the
  result message and the build in `kobo approve`: FAILED.
  `web/docs/architecture/kobo.md` covers all five. `AGENTS.md:74-76`
  adds only `kobo watch`. It does not mention the three panes,
  `kobo status --watch`, the result message or the build in
  `kobo approve`. `HERDR.md:51-59` covers the panes, both watch
  commands and the result message. It does not say that
  `kobo approve` builds `bin/kobo`, and step 1 (`HERDR.md:30-34`)
  still says to build it by hand
- [x] 18. The `kobo-plan` skill says the `kobo run` pane follows the run,
  that the result arrives as a message from kobo run, and that the
  planner tells the user the result and the next step: verified by
  `.agents/skills/kobo-plan/SKILL.md:122-126`

### Acceptance Criteria

- [x] `go test ./...` covers `kobo watch`'s colors, exit codes and the
  start of the current run in `run.log`: verified by
  `internal/factory/watch_test.go` (`TestPaint`, `TestResult`,
  `TestWatch`, `TestWatchNeverRan`, `TestWatchFailedAfterEnd`), which
  pass in `/job/ci.md`
- [ ] Tests cover the result message of `kobo run` for `done` and
  `failed`, and that a failed send changes only a warning: FAILED. The
  tests in `cmd/kobo/run_test.go:135-199` are written but do not
  compile. `fakeHerdr` at `cmd/kobo/run_test.go:135` also exists at
  `cmd/kobo/approve_test.go:93`, with another signature, so the
  `cmd/kobo` package does not build its tests
- [ ] Tests cover `kobo approve`: a failed build starts no run, and the
  run starts with the main checkout's `bin/kobo`: FAILED for the same
  reason. `TestFollowBuildFails` and `TestFollowStartsMainBinary` in
  `cmd/kobo/approve_test.go` are in the package that does not compile.
  In a scratch copy with `run_test.go`'s `fakeHerdr` renamed, all
  `cmd/kobo` tests pass, so the build error is the only fault
- [x] Herdr calls go through one small package that tests replace:
  verified by `internal/herdr/herdr.go` (`Herdr.Run` is a `Runner`) and
  by `internal/herdr/herdr_test.go`. The Go code makes no other `hc`
  or `herdr-app` calls
- [ ] `scripts/worktree.sh` follows the bash style rule and passes
  `shellcheck`: FAILED, as it could not be checked. `shellcheck` is
  not in this VM. Commit `763a855` says it was not in the builder VM
  either, so only `bash -n` ran. `bash -n scripts/worktree.sh` passes
- [ ] `make ci` passes: FAILED. `/job/ci.md` reports
  `Failed: tests`, from `cmd/kobo/run_test.go:135`, which redeclares
  `fakeHerdr`, and `cmd/kobo/run_test.go:174,184,194`, which call it
  with the wrong arguments

## Out of Scope Verified

- Confirmed: the layout does not follow the window's size. The resize
  runs once, in `open_space` (`scripts/worktree.sh`)
- Confirmed: no message is sent outside Herdr. `notifyPlanner` returns
  when `herdrAvailable()` is false, and there is no desktop
  notification
- Confirmed: `kobo watch` does not cover `kobo eval`. `cmd/kobo/watch.go`
  reads only the work item's `run.json` and `run.log`
- Confirmed: spaces made before this change are not changed. No code
  migrates them
- Confirmed: nothing handles `SIGKILL`. `kobo watch` ends when the
  lock is freed (`Running` in `Watch`)

## Issues Found

- `make ci` fails: `fakeHerdr` is declared in both
  `cmd/kobo/approve_test.go:93` and `cmd/kobo/run_test.go:135`, with
  different signatures, so no test in `cmd/kobo` runs
- `AGENTS.md:74-76` and `HERDR.md:30-59` do not describe all of what
  requirement 17 lists (see requirement 17)
- `kobo approve` looks for the `kobo run` pane by the working
  directory (`a.herdr.Terminal(cwd, hd.PaneRun)`,
  `cmd/kobo/approve.go`). `worktree.sh` labels the terminals with the
  worktree's root. Run from a subfolder of the worktree, `kobo approve`
  finds no pane and prints `Follow it with: kobo watch`. `kobo run`
  and `kobo number` use `git rev-parse --show-toplevel`
- Red matches `stopped by` and `stopped:` but not a bare `stopped`
  (`internal/factory/watch.go`, `paintRules`). Requirement 2 lists
  `stopped`. A line such as `The run stopped.` stays plain
- `herdr.Terminal` parses `hc ls --json` and `hc get --json` in shapes
  the builder guessed. Commit `d79407f` says the exact JSON was not
  known and asks for a check against the real tools. The tests use the
  same guessed shapes, so they cannot catch a mismatch

## Beyond the Spec

- `kobo status` with an unknown argument prints its usage and exits 2
  (`cmd/kobo/status.go`): not checked. Suggest: accept
- `kobo watch` with an argument prints its usage and exits 2
  (`cmd/kobo/watch.go`): not checked. Suggest: accept
- `kobo approve` warns on stderr when the run has not taken its lock
  in 10 seconds, or when switching the pane fails
  (`cmd/kobo/approve.go`): not checked. Suggest: accept
- `kobo approve` prints `Building in the background.` and
  `Following the run in the kobo run pane.` (`cmd/kobo/approve.go`):
  not checked. Suggest: accept
- `run.json` gains `log_offset` and `pull_request` fields
  (`internal/factory/state.go`). This is the design the spec names
  under Rejected Approaches: not checked. Suggest: accept
- `herdr.Terminal` skips terminals that `hc ls` reports as not live
  (`internal/herdr/herdr.go`): not checked. Suggest: accept
- An entry in `.agents/skills/kobo-plan/CHANGELOG.md`: not checked.
  Suggest: accept
- `scripts/worktree.sh` splits `open_space` into the helpers `prepare`,
  `pane_of`, `json_field` and `split_args`: not checked. Suggest:
  accept

Result: 17 of 18 requirements are met. Requirement 17 (docs) and four
acceptance criteria fail, chiefly because `make ci` fails.
The `cmd/kobo` tests do not compile, as `fakeHerdr` is declared twice.
Renaming one fixes them, and `shellcheck` still has to run on the
script.
