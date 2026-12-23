# Validation: Symbols in kobo run's Log

## Requirements Check

- [x] Req 1, task line format `<symbol> <id>  <text>` with the id padded
  to the widest task number of the plan: verified by `taskf` in
  `internal/factory/schedule.go:231`, which reads `s.Plan.Tasks` on
  each call, so a fix task can widen it. Tested by `TestScheduleLines`,
  `TestScheduleLinesPadTaskNumber` and
  `TestScheduleLinesPadTaskNumberOnEachLine` in
  `internal/factory/schedule_test.go`
- [x] Req 1, `▶` try line with the whole title (`try 1/3  <title>`):
  verified by `schedule.go:119` and `TestScheduleLines`
- [x] Req 1, `↻` lines (a check failed, did not apply to the new HEAD,
  used its tries in an earlier run): verified by `schedule.go:97`,
  `:163`, `:167`, `TestScheduleLines` and
  `TestScheduleFreshTriesAfterFailedRun`
- [x] Req 1, `✓ committed` and `✗ failed its last try`: verified by
  `schedule.go:153`, `:158` and the schedule tests
- [x] Req 1, `⏸` usage limit, with or without a time
  (`until 15:04 Mon`): verified by `schedule.go:170`, `untilText` at
  `schedule.go:246` and the two usage limit subtests
- [x] Req 1, `!` with the error of a stopped try: verified by
  `schedule.go:177` and the `stopped try` subtest
- [x] Req 2, `●` lines (Building, Round N: make ci, Round N: the eval,
  Writing the pull request description): verified by
  `cmd/kobo/run.go:208`, `internal/factory/verify.go:211`, `:291`,
  `internal/factory/pr.go:136`, `TestVerifyRoundLinesPass`,
  `TestVerifyRoundLinesFail` and `TestPRLines`
- [x] Req 2, `✓` lines (make ci passed, found no problem, changelog
  fragment): verified by `verify.go:227`, `:154`, `pr.go:196` and the
  same tests
- [x] Req 2, `✗` lines (make ci failed, found N problems, the error that
  stops the run): verified by `verify.go:232`, `:151`, `run.go:73` and
  `TestVerifyRoundLinesFail`, `TestRunStopLine`
- [x] Req 2, `⏸` lines (rate limit, waiting for the usage limit):
  verified by `internal/factory/vm.go:104`, `run.go:187` and
  `TestVMRunRetriesRateLimit`
- [x] Req 2, `↻` pull request description failed a check: verified by
  `pr.go:83` and `TestPRLines`
- [x] Req 2, `★` lines (built and verified, passed verification at this
  commit): verified by `run.go:248`, `:253` and
  `TestVerifyAndOpenResumes`
- [x] Req 2, `→` lines (Opened, already has a pull request): verified by
  `pr.go:70`, `:102`, `TestPRLines` and `TestPRAlreadyOpenLine`
- [x] Req 2, `⚠` on every warning (settings, removing old VMs, planner
  send, run state, job log in `vm.go` and in `evalLog`, reviewer turned
  off): verified by `run.go:127`, `:170`, `:290`, `:296`, `:398`,
  `schedule.go:221`, `vm.go:45`, `verify.go:127`, `TestNotifyPlanner`
  and `TestVerifyReviewerOffLine`
- [ ] Req 3, a flag error that stops kobo run before it starts keeps
  `error: `: FAILED: `cmd/kobo/run.go:64` writes
  `✗ --<flag> must be 1 or more` instead of
  `error: --<flag> must be 1 or more`. Commit 3700747 made this change
  on the reviewer's advice, against the spec. The `os.Getwd` error at
  `run.go:69` also became `✗`. The spec does not name that case, so it
  is not counted as a failure here
- [ ] Req 4, `Removed N VMs a stopped run left.` gets no symbol: FAILED:
  `cmd/kobo/run.go:172` writes it as `→ Removed N VMs a stopped run
  left.` Commit 3700747 added `factory.SymNext`
- [x] Req 4, lines of other packages (snapshot lines, eval output) stay
  as they are: no change to `internal/sandbox/` or the evals package in
  the diff
- [x] Req 5, `Paint` colors by the first rune: red `✗ !`, green `✓ ★ →`,
  yellow `↻ ⏸ ⚠`, bold `●`, plain `▶` and no symbol: verified by
  `symbolCodes` and `Paint` in `internal/factory/watch.go:27-62` and
  `TestPaint`, which has `↻ 3  a check failed` as yellow
- [x] Req 6, a line with no symbol that starts with `error:` is red, and
  one with `warning:` is yellow: verified by `watch.go:53-56` and
  `TestPaint`
- [x] Req 7, without color the line prints as `run.log` holds it:
  verified by `Paint` returning `line` when `color` is false
  (`watch.go:45`)
- [x] Req 8, the planner message and `Result` stay plain: `Result` and
  the message format at `run.go:294` are unchanged, and
  `TestNotifyPlanner` checks that the message holds no symbol
- [x] Req 9, `The run ended: …` stays as it is: `watch.go:146` is
  unchanged
- [x] Req 10, `## The run's log` section with one table of the symbols,
  their colors and meanings, linked from the `kobo watch` row: verified
  in `web/docs/architecture/kobo.md:116` and `:120-140`
- [x] Req 11, changelog fragment: the spec says the pull request writer
  adds it after verification, so its absence from the diff is expected
- [x] Acceptance, `go test ./internal/factory/...` compares each task
  line with a two-digit widest number, and the verifier, PR writer and
  VM lines: verified by the tests named above
- [x] Acceptance, `TestPaint` covers each symbol, a plain line, and the
  `error:` and `warning:` lines: verified in
  `internal/factory/watch_test.go`
- [x] Acceptance, `go test ./cmd/kobo/...` covers the `⚠` planner
  warning, the `★` lines, the `✗` stop line and a plain planner message:
  verified in `cmd/kobo/run_test.go`
- [ ] Acceptance, `make ci` passes: FAILED: `/job/ci.md` shows the
  `writing` check failed on long sentences in
  `specs/0049-kobo-log-symbols/spec.md:25`, `:37`, `:44`, `:155` and in
  `specs/0049-kobo-log-symbols/tasks.md`

## Out of Scope Verified

- Confirmed: no symbols were added to `kobo status`, `kobo eval`,
  `kobo snapshots` or `kobo approve`. The diff touches only `run.go` in
  `cmd/kobo/`, and the factory's `status.go` and `approve.go` are
  unchanged
- Confirmed: the job log (`jobs.jsonl`) and the run state are not
  changed. Only the warnings about writing them changed
- Confirmed: no coloring of lines from older runs was added. `Paint` no
  longer matches words

## Issues Found

- `cmd/kobo/run.go:64`: the flag error lost its `error: ` prefix,
  against requirement 3
- `cmd/kobo/run.go:172`: the VM cleanup line has a `→` symbol, against
  requirement 4
- `make ci` fails the `writing` check on the spec folder's `spec.md`
  and `tasks.md`
- Commit 3700747's message presents the two changes above as fixes. They
  contradict the spec

## Beyond the Spec

- `cmd/kobo/run.go:69`: the `os.Getwd` error now starts with `✗`
  instead of `error: `. The spec covers neither case. Suggest: add to
  the spec
- `TestPaint` checks that `Waiting for the usage limit to reset at
  10:00.`, without a symbol, is plain. Not checked. Suggest: accept
- `specs/0049-kobo-log-symbols/review-report.md` and
  `validation-report.md` from round 1 are in the diff. Not checked.
  Suggest: accept

Result: 3 failures. Requirements 3 and 4 are broken in `cmd/kobo/run.go`,
and `make ci` fails its writing check. Everything else meets the spec.
