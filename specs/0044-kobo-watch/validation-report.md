# Validation: kobo watch and the Work Item's Herdr Space

## Requirements Check

### `kobo watch`

- [x] 1. Follows the current run from where it started in `run.log`,
  then each new line: verified by `internal/factory/watch.go`
  (`Watch` reads from `run.LogOffset` and polls).
  `internal/factory/state.go` `Start` records the log size as
  `LogOffset`. Tests: `TestWatch` and `TestStartLogOffset`
- [x] 2. Colors red, green, yellow, bold or plain by what the line
  says, and only on a terminal with `NO_COLOR` unset: verified by
  `paintRules` in `internal/factory/watch.go`, `useColor` in
  `cmd/kobo/watch.go`, and `TestPaint`. The patterns match the real
  output strings in `verify.go`, `schedule.go` and `pr.go`
- [x] 3. Prints a last result line in color and exits 0 for `done`, 1
  otherwise: verified by `Watch` and `Result` in
  `internal/factory/watch.go`, with `TestWatch`, `TestResult` and
  `TestWatchFailedAfterEnd`
- [x] 4. With no run running, prints the last result and exits with
  its code. A work item that never ran says so and exits 1: verified
  by `Watch` (one read when `Running` is false) and
  `TestWatchNeverRan`
- [x] 5. Ctrl+c stops the watch, never the run: verified by
  `signal.NotifyContext` in `cmd/kobo/watch.go` (returns 130). The run
  is a separate `setsid` process, started by `startRun` in
  `cmd/kobo/approve.go`

### `kobo status --watch`

- [x] 6. Clears the screen, shows the time read and redraws every 10
  s. Ctrl+c stops it, and plain `kobo status` works as before:
  verified by `watchStatus` and `watchInterval` in
  `cmd/kobo/status.go`, with `TestWatchStatusTwoRounds` and
  `TestWatchStatusStopsOnCancel`

### `kobo new` in Herdr

- [x] 7. Three named panes: `planner` on the right, and `kobo run`
  top left with `<main>/bin/kobo status --watch` typed in. `shell` sits
  bottom left and gets nothing typed in: verified by `open_space` in
  `scripts/worktree.sh` (`space.new`, two `pane.split`,
  `pane.rename`, `hc send` only to `run_t`). `cmd/kobo/new.go` calls
  `worktree.sh open`. Checked by reading only: the VM has no Herdr
- [x] 8. About 40/60 sizing while the space is shown, then the
  previous space is shown again. A failed resize warns and goes on:
  verified by `resize_to` (42% and 58% limits) and the
  `space.select` calls in `open_space`
- [x] 9. Labels `openkata.pane` and `openkata.worktree` on each
  terminal, and kobo finds panes by them: verified by the `hc label`
  loop in `open_space`, and `Terminal` in `internal/herdr/herdr.go`.
  Test: `internal/herdr/herdr_test.go`
- [x] 10. `worktree.sh new` keeps two panes: verified by `new` calling
  `open_two` in `scripts/worktree.sh`

### `kobo approve`

- [x] 11. Builds `bin/kobo` in the main checkout and starts the run
  with it. A failed build prints Go's output, exits 1 and starts no
  run. It says that the plan is approved and committed.
  `--no-run` skips the build: verified by `defaultApprover`,
  `follow` and `runApprove` in `cmd/kobo/approve.go`, with
  `TestFollowBuildFails` and `TestFollowStartsMainBinary`
- [x] 12. Waits up to 10 s for the run's lock: verified by the
  `a.running` loop in `follow` (`wait: 10 * time.Second`), with
  `TestFollowFailsWhenLockNotTaken`
- [x] 13. Finds the `kobo run` pane, sends ctrl+c, then types
  `<main>/bin/kobo watch`. Without the pane it prints `Follow it with:
  kobo watch`. It never prints `tail -f`: verified by `follow`, with
  `TestFollowSwitchesPane`, `TestFollowFromSubfolder` and
  `TestFollowWithoutTerminal`

### `kobo run`

- [x] 14. At the end, sends the spec folder, the result (the PR URL
  for `done`, the reason for `failed`) and the `run.log` path to the
  `planner` pane with `hc send`: verified by the deferred
  `notifyPlanner` in `cmd/kobo/run.go`. `verifyAndOpen` stores
  `run.PullRequest`, and `Notify` is in `internal/herdr/herdr.go`.
  Test: `TestNotifyPlanner` (done and failed)
- [x] 15. A failed send is only a warning. Outside Herdr, or with no
  planner pane, nothing is sent or printed: verified by
  `notifyPlanner`, which does not touch the return value, and by
  `Notify` returning nil for no pane. Tests: the `failed send` and
  `outside Herdr` subtests

### `kobo number`

- [x] 16. Renames the space whose folder is the worktree. On failure
  it warns and the number stays the last line: verified by
  `renameSpace` in `cmd/kobo/number.go`, which writes the warning to
  stderr before the number goes to stdout, and by `RenameSpace` in
  `internal/herdr/herdr.go`. Tests: `TestRenameSpaceRenames`,
  `TestRenameSpaceFailureWarns` and `TestRenameSpaceOutsideHerdr`

### Docs

- [x] 17. `HERDR.md`, `web/docs/architecture/kobo.md` and `AGENTS.md`
  cover the three panes, `kobo watch`, `kobo status --watch`, the
  result message and the build in approve: verified in the diff.
  `AGENTS.md` mentions the panes without naming them. The other two
  files name them
- [x] 18. The `kobo-plan` skill says the `kobo run` pane follows the
  run, the result comes as a message from kobo run, and the planner
  tells the user the result and the next step: verified in
  `.agents/skills/kobo-plan/SKILL.md`, with a CHANGELOG entry

### Acceptance Criteria

- [x] `go test ./...` covers the colors of `kobo watch`, its exit codes
  and the start of the current run: `TestPaint`, `TestResult`,
  `TestWatch*` and `TestStartLogOffset`. I ran `go test ./cmd/kobo/
  ./internal/factory/ ./internal/herdr/` and all passed
- [x] Tests cover the `kobo run` message for `done` and `failed`, and
  that a failed send gives only a warning: `TestNotifyPlanner`
- [x] Tests cover `kobo approve`: a failed build starts no run, and
  the run uses the main checkout's `bin/kobo`:
  `TestFollowBuildFails` and `TestFollowStartsMainBinary`
- [x] Herdr calls go through one replaceable package:
  `internal/herdr` (`Runner`), plus `herdrAvailable` and
  `approver.available` in `cmd/kobo`. No test needs Herdr
- [ ] `scripts/worktree.sh` follows the bash style rule and passes
  `shellcheck`: FAILED. `scripts/worktree.sh:236` is 82 characters,
  over the 80-character limit in `rules/bash-style/RULE.md:26`.
  `shellcheck` was not run: it is not installed in this VM or in the
  builder VMs (the commit messages say so), and `make ci` does not run
  it. So the criterion is unproven. Also, `open_space` uses
  `A && B || C` in the resize step (`resize_to ... && resize_to ... ||
  echo`), which shellcheck reports as SC2015
- [x] `make ci` passes: `/job/ci.md` shows every check `ok`

## Out of Scope Verified

- Confirmed: there is no layout that follows the window size. The
  split is set once, in `open_space`
- Confirmed: there is no message outside Herdr (no desktop
  notification). `notifyPlanner` returns early when Herdr is not
  available
- Confirmed: `kobo watch` for `kobo eval` was not built. The eval code
  is unchanged
- Confirmed: no code migrates old spaces. `open_space` runs only from
  `kobo new`
- Confirmed: nothing handles `SIGKILL`. `Watch` ends when `Running`
  reports the lock free

## Issues Found

- `scripts/worktree.sh:236`: line over 80 characters, and shellcheck
  was never run (see the failed criterion above)
- `cmd/kobo/approve.go:104-113`: a run that takes its lock and ends
  within one 100 ms poll can be missed. One example is a run that
  fails at once on `settings.Load`, which now happens after `Start`.
  Then `kobo approve` reports "kobo run did not start" and exits 1,
  although the run started and failed. The log tail it prints shows
  the real reason. Requirement 12 does not cover this case, so it is
  not counted as a failure

## Beyond the Spec

- `lockRun` in `internal/factory/state.go` retries for up to a second
  (`lockWait`), so a `Running` check does not block a new run: not
  checked. Suggest: accept
- `kobo approve` exits 1 and prints the end of `run.log` when the run
  does not take its lock within 10 s, and does not switch the pane:
  not checked. Suggest: add to the spec
- `Watch` starts again at offset 0 when `run.log` is shorter than the
  recorded offset: not checked. Suggest: accept
- `kobo run` now calls `factory.Start` before it loads the settings
  and checks the plan, so those failures are recorded as `failed`
  (`cmd/kobo/run.go`): not checked. Suggest: add to the spec
- `kobo status` with an unknown argument prints the usage and exits 2:
  not checked. Suggest: accept
- `HERDR.md` has a new section, "The result of a run", which warns
  that the message is typed into the planner pane: not checked.
  Suggest: accept
- `internal/herdr` accepts two JSON shapes from `hc ls` (a list, or an
  object with `terminals`), and skips terminals that are not live: not
  checked. Suggest: accept
- `specs/0044-kobo-watch/review-report.md` and `validation-report.md`
  from earlier rounds are in the diff: not checked. Suggest: accept

Result: all 18 requirements and 5 of 6 acceptance criteria pass.
One fails: `worktree.sh` breaks the 80-column limit, and shellcheck was never run.
