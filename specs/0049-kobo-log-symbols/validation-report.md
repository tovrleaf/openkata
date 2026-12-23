# Validation: Symbols in kobo run's Log

## Requirements Check

- [x] R1 task line format `<symbol> <id>  <text>`, with the number
  padded to the widest number of the plan: verified by `taskf` in
  `internal/factory/schedule.go:233-244`, which reads `s.Plan` on each
  call. `cmd/kobo/run.go` sets `sched.Plan` again each round, so a fix
  task can widen it. Tested by `TestScheduleLinesPadTaskNumber`
- [x] R1 `▶ <id>  try N/M  <title>` with the whole title:
  `schedule.go:113`, `TestScheduleLines`
- [x] R1 `↻` a check failed, did not apply to the new HEAD, used its
  tries in an earlier run: `schedule.go:97,163,168`,
  `TestScheduleLines`, `TestScheduleFreshTriesAfterFailedRun`
- [x] R1 `✓ committed`, `✗ failed its last try`, `⏸ usage limit[ until
  15:04 Mon]`, `! <error>`: `schedule.go:152-180`, `TestScheduleLines`
  (with a time and without one)
- [x] R2 `●` lines (Building, Round N: make ci, Round N: the eval of,
  Writing the pull request description): `cmd/kobo/run.go:208`,
  `verify.go:211,291`, `pr.go:136`. Tested by `TestVerifyRoundLines*`
  and `TestPRLines`
- [x] R2 `✓` lines (make ci passed, found no problem, Committed the
  changelog fragment): `verify.go:154,227`, `pr.go:196`, tested
- [x] R2 `✗` lines (make ci failed, found N problems, the error that
  stops the run): `verify.go:151,232`, `run.go:69,73`, tested by
  `TestVerifyRoundLinesFail` and `TestRunStopLine`
- [x] R2 `⏸` lines (rate limit, waiting for the usage limit):
  `vm.go:104`, `run.go:187`, `TestVMRunRetriesRateLimit`
- [x] R2 `↻` pull request description failed a check: `pr.go:83`,
  `TestPRLines`
- [x] R2 `★` lines: `run.go:248,253`, `TestVerifyAndOpenResumes`
- [x] R2 `→` lines (Opened, already has a pull request): `pr.go:70,102`,
  `TestPRLines`, `TestPRAlreadyOpenLine`
- [x] R2 `⚠` for every warning (settings, removing old VMs, sending to
  the planner, saving the run state, the job log in `vm.go` and
  `run.go`, reviewer turned off): `run.go:127,170,290,296,398`,
  `schedule.go:221`, `vm.go:45`, `verify.go:127`
- [x] R3 warnings and the stop error lose `warning: ` and `error: `; a
  flag error keeps `error: `: `run.go:64` keeps it, `TestRunFlags`
  checks it
- [x] R4 `Removed N VMs a stopped run left.` has no symbol:
  `run.go:172`. Snapshot and eval output were not changed (no diff in
  `internal/sandbox` or `internal/evals`)
- [x] R5 `Paint` colors by the first rune (red `✗ !`, green `✓ ★ →`,
  yellow `↻ ⏸ ⚠`, bold `●`, plain `▶` and no symbol):
  `internal/factory/watch.go:28-62`, `TestPaint`. Word matching is
  gone
- [x] R6 a line with no symbol is red after `error:` and yellow after
  `warning:`: `watch.go:50-54`, `TestPaint`
- [x] R7 without color, `Paint` returns the line as it is:
  `watch.go:45-47`
- [x] R8 the planner message and `Result` have no symbol: unchanged
  in the diff, and `TestNotifyPlanner` checks for no symbol
- [x] R9 `The run ended: …` is unchanged: `watch.go:146`, no diff
- [x] R10 `## The run's log` section with one table of symbol, color
  and meaning, and the `kobo watch` row links to it:
  `web/docs/architecture/kobo.md` (diff lines 851-880)
- [x] R11 changelog fragment: the spec says the pull request writer
  adds it, so it is not expected on the branch yet. Not present in
  `.changes/`, as expected
- [ ] AC: `go test ./internal/factory/...` compares each task line of
  requirement 1 with a plan whose widest number has two digits:
  FAILED: the "did not apply to the new HEAD" line and the "used its
  N tries in an earlier run" line are tested only with one-digit
  plans (`TestScheduleLines` conflict case,
  `internal/factory/schedule_test.go:436-439`;
  `TestScheduleFreshTriesAfterFailedRun`, `schedule_test.go:284`).
  `TestScheduleLinesPadTaskNumberOnEachLine` (`schedule_test.go:473`)
  covers only the failed, usage limit, stopped, last try, start and
  committed lines. The `⏸` line with a time is also tested only with
  a one-digit plan
- [x] AC: the verifier, pull request writer and VM lines of R2 are
  compared: `TestVerifyRoundLinesPass`, `TestVerifyRoundLinesFail`,
  `TestVerifyReviewerOffLine`, `TestPRLines`, `TestPRAlreadyOpenLine`,
  `TestVMRunRetriesRateLimit`
- [x] AC: `TestPaint` makes `↻ 3  a check failed` yellow:
  `watch_test.go:814`
- [x] AC: `TestPaint` covers each symbol of R5, a plain line, and the
  `error:` and `warning:` lines: `watch_test.go:809-838`
- [x] AC: `go test ./cmd/kobo/...` covers the `⚠` warning of a failed
  send, both `★` lines, the `✗` stop line, and a planner message with
  no symbol: `run_test.go` (`TestNotifyPlanner`,
  `TestVerifyAndOpenResumes`, `TestRunStopLine`)
- [x] AC: `make ci` passes: `/job/ci.md` shows every check ok. I also
  ran `go test ./internal/factory/... ./cmd/kobo/...`, and it passed

## Out of Scope Verified

- Confirmed: `kobo status`, `kobo eval`, `kobo snapshots` and `kobo
  approve` output was not changed (no diff in `status.go`,
  `approve.go`, `cmd/kobo/eval*`, `cmd/kobo/snapshots*`)
- Confirmed: the job log (`jobs.jsonl`) and the run state formats were
  not changed
- Confirmed: no color support was added for old runs' word lines.
  `Paint` matches no words, so a symbol-free `Waiting for…` line is
  plain (`watch_test.go:838`)
- Confirmed: `⏳` is not used, and no symbol is followed by U+FE0F
  (`internal/factory/symbols.go`)

## Issues Found

- Some task lines lack a two-digit width test, as in the failed
  acceptance item above (`internal/factory/schedule_test.go:436-439`,
  `schedule_test.go:284`)
- Stale comment: `internal/factory/watch.go:25-26` says a line with no
  symbol is plain "unless textCodes colors it". No `textCodes` exists,
  and `Paint` checks the prefixes inline

## Beyond the Spec

- `specs/0049-kobo-log-symbols/` files (`brief.md`, `notes/width.md`,
  `review-report.md`, `validation-report.md`, spec edits): planning and
  factory records. Not checked. Suggest: accept
- `internal/factory/verify_test.go`: the new test helpers
  `syncBuffer` and `hasLines`. Not checked. Suggest: accept

Result: 26 of 27 requirements and acceptance criteria pass; make ci passes.
One fails: two task lines lack a test with a two-digit task number.
