# Validation: Symbols in kobo run's Log

## Requirements Check

- [x] Req 1, task line format `<symbol> <id>  <text>`, with the
  number padded on the right to the widest task number of the plan:
  verified by `Scheduler.taskf` in `internal/factory/schedule.go`,
  which uses `%-*s` and two spaces. It reads `s.Plan` on each call, so
  a fix task added to the plan widens the number. Tests:
  `TestScheduleLinesPadTaskNumber` and
  `TestScheduleLinesPadTaskNumberOnEachLine` in
  `internal/factory/schedule_test.go`
- [x] Req 1, `▶` line `▶ 6  try 1/3  <whole title>`: verified by
  `schedule.go` (`taskf(SymStart, ..., "try %d/%d  %s", ...)`, title
  not cut) and `TestScheduleLines`
- [x] Req 1, `↻ a check failed`, `↻ did not apply to the new HEAD`,
  `↻ used its N tries in an earlier run; starts again from try 1`:
  verified by `schedule.go`, `TestScheduleLines`,
  `TestScheduleLinesPadTaskNumberOnEachLine` and
  `TestScheduleFreshTriesPadTaskNumber`
- [x] Req 1, `✓ committed`, `✗ failed its last try`: verified by
  `schedule.go` and the same tests
- [x] Req 1, `⏸ usage limit` with or without `until 15:04 Mon`:
  verified by `schedule.go` (`untilText`) and tests "usage limit" and
  "usage limit with a time"
- [x] Req 1, `! <error>`: verified by `schedule.go`
  (`taskf(SymError, id, "%v", ...)`) and test "stopped try"
- [x] Req 2, `●` lines (Building, Round N make ci, Round N eval,
  Writing the PR description): verified by `cmd/kobo/run.go:208`,
  `internal/factory/verify.go:211,291` and `internal/factory/pr.go:136`.
  Tests: `TestVerifyRoundLinesPass`, `TestVerifyRoundLinesFail` and
  `TestPRLines`
- [x] Req 2, `✓` lines (make ci passed, found no problem, committed
  the changelog fragment): verified by `verify.go:154,227`,
  `pr.go:196` and the same tests
- [x] Req 2, `✗` lines (make ci failed, found N problems, the error
  that stops the run): verified by `verify.go:151,232`,
  `cmd/kobo/run.go:69,73`, `TestVerifyRoundLinesFail` and
  `TestRunStopLine`
- [x] Req 2, `⏸` lines (rate limit, waiting for the usage limit):
  verified by `internal/factory/vm.go:104`, `cmd/kobo/run.go:187` and
  `TestVMRunRetriesRateLimit`
- [x] Req 2, `↻` PR description failed a check: verified by
  `pr.go:83` and `TestPRLines`
- [x] Req 2, `★` lines (built and verified, passed verification at
  this commit): verified by `cmd/kobo/run.go:248,253` and
  `TestVerifyAndOpenResumes`
- [x] Req 2, `→` lines (Opened, already has a pull request): verified
  by `pr.go:70,102`, `TestPRLines` and `TestPRAlreadyOpenLine`
- [x] Req 2, `⚠` for every warning (settings, removing old VMs, the
  planner send, the run state, the job log, the reviewer turned off)
  and `Removed N VMs a stopped run left.`: verified by
  `cmd/kobo/run.go:127,170,290,296,398,405`, `schedule.go:221`,
  `vm.go:45` and `verify.go:127`. Tests: `TestNotifyPlanner`,
  `TestVerifyReviewerOffLine` and `TestRemovedLine`. A grep finds no
  `warning:` prefix left in `run.go` or in the factory's run lines
- [x] Req 3, warnings and the stop error lose `warning: ` and
  `error: `, and a flag error keeps `error: `: verified by
  `cmd/kobo/run.go:64` (flag error unchanged) and `:69,73` (`✗`).
  `TestRunFlags` expects `error: --concurrency ...`
- [x] Req 4, other packages' lines stay as they are: no change to
  `internal/sandbox/` or the eval output in the diff
- [x] Req 5, `Paint` colors by first rune: verified by `symbolCodes`
  and `Paint` in `internal/factory/watch.go`. The regex rules are
  gone. `TestPaint` covers each symbol and a plain line
- [x] Req 6, `error:` red and `warning:` yellow on lines with no
  symbol: verified by `watch.go` (`strings.HasPrefix`) and `TestPaint`
- [x] Req 7, no color prints the line as is: `Paint` returns `line`
  when `color` is false (`watch.go`)
- [x] Req 8, planner message and `Result` stay plain: `Result` and
  the `msg` in `notifyPlanner` are unchanged. `TestNotifyPlanner`
  checks that the message has no symbol
- [x] Req 9, `The run ended: …` unchanged: `watch.go:146` is not in the
  diff
- [x] Req 10, `## The run's log` section with one table of symbol,
  color and meaning, linked from the `kobo watch` row: verified in
  `web/docs/architecture/kobo.md`. Each color matches req 5
- [x] Req 11, changelog fragment: the spec gives this to the pull
  request writer, which runs after verification. It is not on the
  branch yet. `.changes/0049-kobo-log-symbols.md` is absent, as
  expected at this stage
- [x] AC: `go test ./internal/factory/...` compares each task line
  with a two-digit plan, and the verifier, PR writer and VM lines:
  verified by the tests above. Run here: `ok`
- [x] AC: `TestPaint` makes `↻ 3  a check failed` yellow (`33`)
- [x] AC: `TestPaint` covers each symbol of req 5, a plain line, and
  `error:` and `warning:`
- [x] AC: `go test ./cmd/kobo/...` covers the `⚠` planner warning,
  both `★` lines, the `✗` stop line and the plain planner message.
  Run here: `ok`
- [x] AC: `make ci` passes: `/job/ci.md` reports every check `ok`

## Out of Scope Verified

- Confirmed: no symbols in `kobo status`, `kobo eval`,
  `kobo snapshots` or `kobo approve`. `status.go`, `approve.go` and
  `number.go` are not in the diff
- Confirmed: the job log (`jobs.jsonl`) format and the run state are
  unchanged
- Confirmed: no code reads lines from older runs in color

## Issues Found

- None

## Beyond the Spec

- `cmd/kobo/run.go:69`: the `os.Getwd` error now starts with `✗`
  instead of `error: `. The spec gives `✗` to "the error that stops the
  run" and keeps `error: ` only for flag errors, so this fits a
  reading of req 3. Suggest: accept
- `internal/factory/symbols.go`: exported `Sym*` constants with doc
  comments. Suggest: accept
- `internal/factory/verify_test.go`: new `syncBuffer` and `hasLines`
  test helpers. Suggest: accept

Result: every requirement and acceptance criterion is met, and the
tests and `make ci` pass. No failures found.
