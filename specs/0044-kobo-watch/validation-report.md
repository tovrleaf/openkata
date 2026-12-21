# Validation: kobo watch and the Work Item's Herdr Space

## Requirements Check

- [x] 1. `kobo watch` prints the current run's lines from
  `run.log`, starting at `run.json`'s `log_offset`, then each new
  line: verified by `internal/factory/watch.go` (`Watch`), with
  `LogOffset` set in `Start` (`internal/factory/state.go`), and by
  `TestWatch` and `TestStartLogOffset`
- [x] 2. Lines are colored red, green, yellow or bold by what they
  say, or left plain. Color is used only on a terminal with `NO_COLOR`
  unset: verified by `paintRules` and `Paint` in
  `internal/factory/watch.go`, `useColor` in `cmd/kobo/watch.go` and
  `TestPaint`
- [x] 3. A last result line in color, then exit 0 for `done` and 1
  otherwise: verified by `Result` and the end of `Watch`, and by
  `TestResult`, `TestWatch` and `TestWatchFailedAfterEnd`
- [x] 4. With no run running, `kobo watch` prints the last run's
  result and exits with its code. With no run ever, it prints "This
  work item has not run yet." and exits 1: verified by `Watch` and by
  `TestWatchFailedAfterEnd` and `TestWatchNeverRan`
- [x] 5. Ctrl+c stops the watch, never the run: `runWatch` uses
  `signal.NotifyContext`, and `startRun` starts the run with
  `Setsid: true`, so the run is not in the pane's process group
  (`cmd/kobo/watch.go`, `cmd/kobo/approve.go`)
- [x] 6. `kobo status --watch` clears the screen and prints the time
  and the table every 10 seconds, and stops on ctrl+c. Without the
  flag it works as before: verified by `cmd/kobo/status.go`
  (`watchInterval`, `watchStatus`), `TestWatchStatusTwoRounds`,
  `TestWatchStatusStopsOnCancel` and `TestRunStatusUnknownArg`
- [x] 7. `kobo new` makes three panes: `planner` on the right,
  `kobo run` at the top left with `<main>/bin/kobo status --watch`
  typed in, and `shell` at the bottom left, never typed into. Each
  pane is named: verified by reading `open_space` in
  `scripts/worktree.sh`. Herdr's own behavior is listed under
  "Checked by Hand After the Merge"
- [x] 8. The panes are resized to about 40/60 while the new space is
  shown, then the user's space is shown again. A failed resize warns
  and goes on: verified by reading `resize_to` and `open_space` in
  `scripts/worktree.sh`
- [x] 9. Each terminal gets `openkata.pane` (`planner`, `kobo-run`,
  `shell`) and `openkata.worktree`, and kobo finds panes by these
  labels: verified by `open_space`, `herdr.Terminal`
  (`internal/herdr/herdr.go`) and `TestTerminal`
- [x] 10. `scripts/worktree.sh new` keeps two panes: `new` calls
  `open_two` (`scripts/worktree.sh`)
- [x] 11. `kobo approve` runs `go build -o bin/kobo ./cmd/kobo/` in
  the main checkout and starts the run with that binary. A failed
  build prints Go's output, says the plan is approved and committed
  and how to start, then exits 1. `--no-run` skips the build: verified
  by `follow` and `runApprove` in `cmd/kobo/approve.go`, and by
  `TestFollowBuildFails` and `TestFollowStartsMainBinary`
- [x] 12. `kobo approve` waits up to 10 seconds for the run's lock. A
  run that ended between checks and wrote a new PID to `run.json` gets
  its result reported: verified by `follow` and `reportEnded`, and by
  `TestFollowFailsWhenLockNotTaken` and
  `TestFollowRunEndedBetweenChecks`
- [x] 13. In Herdr, `kobo approve` interrupts the `kobo run` pane
  and types `<main>/bin/kobo watch`. Without the pane it prints
  `Follow it with: kobo watch`, and it never prints `tail -f`:
  verified by `follow`, `TestFollowSwitchesPane`,
  `TestFollowFromSubfolder`, `TestFollowWithoutTerminal` and
  `TestFollowStartsMainBinary`
- [x] 14. When a run ends, it sends the planner pane a message with
  `hc send`. The message names the spec folder, the result (the pull
  request URL for `done`, the reason for `failed`) and the path of
  `run.log`: verified by the deferred `notifyPlanner` in
  `cmd/kobo/run.go`, `run.PullRequest` set in `verifyAndOpen`, and
  `TestNotifyPlanner` (done, failed)
- [x] 15. A failed send prints a warning to the run's output and
  changes neither the result nor the exit code. Outside Herdr, or
  with no planner pane, nothing is sent or printed: verified by
  `notifyPlanner`, `herdr.Notify`, `TestNotifyPlanner` ("failed send",
  "outside Herdr") and `TestNotifyNoPlanner`
- [x] 16. `kobo number` renames the space whose folder is the
  worktree. A failure warns on stderr, and the number stays on the
  last line of stdout: verified by `renameSpace` in
  `cmd/kobo/number.go`, `herdr.RenameSpace`, and
  `TestRenameSpaceRenames`, `TestRenameSpaceFailureWarns` and
  `TestRenameSpaceOutsideHerdr`
- [x] 17. `HERDR.md`, `web/docs/architecture/kobo.md` and
  `AGENTS.md` describe the three panes, `kobo watch`,
  `kobo status --watch`, the result message and the build in
  `kobo approve`: verified in the diff
- [x] 18. The `kobo-plan` skill says the `kobo run` pane follows the
  run, that the result arrives as a message from kobo run, and that
  the planner then tells the user the result and the next step:
  verified in `.agents/skills/kobo-plan/SKILL.md`
- [x] Acceptance: `go test ./...` covers the colors, the exit codes
  and the start of the current run: `internal/factory/watch_test.go`.
  Ran `go test ./cmd/kobo/ ./internal/factory/ ./internal/herdr/`,
  and all passed
- [x] Acceptance: tests cover the result message for `done` and
  `failed`, and a failed send that only warns: `TestNotifyPlanner`
- [x] Acceptance: tests cover `kobo approve`, where a failed build
  starts no run and the run uses the main checkout's `bin/kobo`:
  `TestFollowBuildFails` and `TestFollowStartsMainBinary`
- [x] Acceptance: Herdr calls go through one package that tests
  replace: `internal/herdr` with its `Runner`, and no test calls Herdr
- [x] Acceptance: `scripts/worktree.sh` follows the bash style rule:
  no line is over 80 characters, variables are quoted and braced,
  locals are declared apart from command substitutions, and `[[ ]]`
  is used. `shellcheck` is listed under "Checked by Hand After the
  Merge"
- [x] Acceptance: `make ci` passes: `/job/ci.md` lists every check
  as ok

## Out of Scope Verified

- Confirmed: the 40/60 split is set once, in `open_space`. Nothing
  follows later window resizes
- Confirmed: no message is sent outside Herdr. `notifyPlanner`
  returns early when `herdrAvailable` is false, and there is no
  desktop notification
- Confirmed: `kobo watch` reads only `run.json` and `run.log`, and
  there is no watch for `kobo eval`
- Confirmed: no code migrates existing spaces
- Confirmed: there is no handler for `SIGKILL`. `Watch` ends when the
  lock is freed

## Issues Found

- None

## Beyond the Spec

- `lockRun` retries the lock for `lockWait` (1 second), so a
  `Running` check does not block a new run
  (`internal/factory/state.go`, `TestStartLockRetry`): not checked.
  Suggest: accept
- `kobo run` now calls `factory.Start` before it loads the settings
  and checks the plan. Failures in those steps mark the run failed
  (`cmd/kobo/run.go`): not checked. Suggest: accept
- `Watch` starts again at the top of `run.log` when the file is
  shorter than the recorded offset (`internal/factory/watch.go`): not
  checked. Suggest: accept
- When the lock is not taken in time, `kobo approve` prints the end
  of `run.log` (`logTail` in `cmd/kobo/approve.go`): not checked.
  Suggest: accept
- `reportEnded` exits 0 and points to `kobo watch` for a run that
  ended in a stage other than `failed`: not checked. Suggest: add to
  the spec or accept
- `kobo status` with an unknown argument prints the usage and exits
  2 (`cmd/kobo/status.go`): not checked. Suggest: accept
- `HERDR.md` gains a section, "The result of a run", which warns that
  the message is typed into the planner pane: not checked. Suggest:
  accept
- `kobo-plan/CHANGELOG.md` gets an entry: not checked. Suggest:
  accept
- The spec folder adds `brief.md`, `notes/*.md`, `review-report.md`
  and `validation-report.md`: not checked. Suggest: accept

All 18 requirements and all 6 acceptance criteria are met. No issues
were found, and `make ci` and the Go tests pass.
