# Validation: Symbols in kobo run's Log

## Requirements Check

- [x] Req 1, task line format `<symbol> <id>  <text>`, with the id
  padded to the widest task number of the plan: verified by
  `Scheduler.taskf` in `internal/factory/schedule.go:233-244`. The
  width is computed from `s.Plan.Tasks` on every call, so a fix task
  that widens the plan is picked up. The `▶` line uses the whole
  `t.Title` (`schedule.go:119`)
- [x] Req 1, each row of the task table (`▶`, `↻` x3, `✓`, `✗`, `⏸`
  with and without a time, `!`): verified in `schedule.go:97-180` and
  `untilText` (`schedule.go:246-251`, ` until 15:04 Mon`). Checked by
  `TestScheduleLines` and `TestScheduleFreshTriesAfterFailedRun`
- [x] Req 2, `●` lines (Building, Round N: make ci, Round N: the eval,
  Writing the pull request description): `cmd/kobo/run.go:208`,
  `internal/factory/verify.go:211`, `verify.go:291`,
  `internal/factory/pr.go:136`
- [x] Req 2, `✓` lines: `verify.go:227`, `verify.go:154`, `pr.go:196`
- [x] Req 2, `✗` lines: `verify.go:232`, `verify.go:151`, and the
  stopping error at `cmd/kobo/run.go:73`
- [x] Req 2, `⏸` lines: `internal/factory/vm.go:104`,
  `cmd/kobo/run.go:187`
- [x] Req 2, `↻` PR description line: `pr.go:83`
- [x] Req 2, `★` lines: `cmd/kobo/run.go:248`, `run.go:253`
- [x] Req 2, `→` lines: `pr.go:70`, `pr.go:102`
- [ ] Req 2, `⚠` on every warning, including writing the job log:
  FAILED: `evalLog` in `cmd/kobo/run.go:398` is kobo run's own code
  and still writes `writing the job log: %v` with no `⚠`. The other
  warnings carry `⚠`: settings `run.go:127`, old VMs `run.go:170`,
  planner `run.go:290,296`, run state `schedule.go:221`, the VM's job
  log `vm.go:45`, and reviewer off `verify.go:127`
- [x] Req 3, warnings and the stopping error lose `warning: ` and
  `error: `, and a flag error keeps `error: `: `cmd/kobo/run.go:64`
  keeps it for the flag error, and `run.go:73` uses `✗`. Note: the
  `os.Getwd` error at `run.go:69` also keeps `error: `. See Issues
- [x] Req 4, `Removed N VMs a stopped run left.` has no symbol
  (`run.go:172`). The snapshot lines and the eval output are not
  changed by the diff
- [x] Req 5, `Paint` colors a line by its first rune:
  `symbolCodes` and `Paint` in `internal/factory/watch.go:25-62`,
  checked by `TestPaint`
- [x] Req 6, a line with no symbol is red after `error:` and yellow
  after `warning:`: `watch.go:52-55`, checked by `TestPaint`
- [x] Req 7, without color the line is printed as is: `watch.go:45-47`.
  `TestPaint` checks `Paint(line, false)`
- [x] Req 8, the planner message and `Result` have no symbol:
  `run.go:294` and `Result` are unchanged. `TestNotifyPlanner` checks
  the message has no symbol
- [x] Req 9, `The run ended: …` is unchanged (`watch.go:146-154`)
- [x] Req 10, `## The run's log` section with one table of symbol,
  color and meaning, and a link from the `kobo watch` row:
  `web/docs/architecture/kobo.md:116-140`
- [x] Req 11, changelog fragment: the spec says the pull request
  writer adds it during the run, so it is not expected on the branch
  yet. `.changes/0049-kobo-log-symbols.md` is absent, as expected
- [ ] Acceptance, `go test ./internal/factory/...` compares the task
  lines and the round lines: FAILED: the package does not compile.
  `wantLines` is declared twice, in
  `internal/factory/schedule_test.go:302` (`got, want []string`) and
  `internal/factory/verify_test.go:452` (`got []string, want
  ...string`). The callers in `verify_test.go`, `pr_test.go` and
  `vm_test.go` use the second signature. In a scratch copy with the
  second helper renamed, `go test ./internal/factory/...
  ./cmd/kobo/...` passes, so only the duplicate breaks the build
- [ ] Acceptance, each task line of req 1 is compared with a plan
  whose widest number has two digits: FAILED:
  `TestScheduleLinesPadTaskNumber` (`schedule_test.go:339-353`) uses a
  10-task plan but compares only `▶` and `✓` lines. The `↻`, `✗`, `⏸`
  and `!` lines are compared only with a one-task plan
  (`TestScheduleLines`, `schedule_test.go:308-337`), where no padding
  happens
- [x] Acceptance, `TestPaint` makes `↻ 3  a check failed` yellow:
  `internal/factory/watch_test.go`
- [x] Acceptance, `TestPaint` covers each symbol of req 5, a plain
  line, and the `error:` and `warning:` lines: `watch_test.go`
- [ ] Acceptance, `go test ./cmd/kobo/...` covers the `⚠` warning of a
  failed send, the `★` lines, the `✗` line of a run that stops, and a
  planner message with no symbol: FAILED: the `⚠` warning and the
  planner message are covered (`cmd/kobo/run_test.go:177-202`). Only
  one `★` line is covered, `passed verification at this commit`
  (`run_test.go:108`). No test checks `★ … is built and verified, in
  round N.` or the `✗ <error>` line that `runRun` writes when the run
  stops (`run.go:73`)
- [ ] Acceptance, `make ci` passes: FAILED: `/job/ci.md` reports two
  failed checks. `tests` fails because `internal/factory` does not
  compile (see above). `writing` flags long sentences in
  `specs/0049-kobo-log-symbols/spec.md:25,37,44,155` and in the plan

## Out of Scope Verified

- Confirmed: no symbols were added to `kobo status`, `kobo eval`,
  `kobo snapshots` or `kobo approve`. Their files are not in the diff
- Confirmed: the job log (`jobs.jsonl`) and the run state are not
  changed. `Job` and `Run` are untouched
- Confirmed: no code reads or colors the lines of runs from before
  this change. `Paint` has no word fallback beyond `error:` and
  `warning:` at the start of a line
- Confirmed: `⏳` is not used, and no U+FE0F follows a symbol
  (`internal/factory/symbols.go`)
- Confirmed: `Paint` does not match words and symbols together

## Issues Found

- `internal/factory/verify_test.go:452`: `wantLines` redeclares the
  helper from `schedule_test.go:302`. The `internal/factory` test
  package does not build, so none of its tests run in `make ci`
- `cmd/kobo/run.go:398`: the job-log warning of `evalLog` has no `⚠`
- `cmd/kobo/run.go:69`: the `os.Getwd` error keeps `error: `. Req 3
  allows that prefix only for a flag error. This error does stop
  kobo run before it starts, so the spec is ambiguous here. Commit
  7d45a92 states this choice
- `/job/ci.md`: the `writing` check flags sentences in
  `specs/0049-kobo-log-symbols/spec.md` at lines 25, 37, 44 and 155
- Commit 7d45a92 says "The tests check … the ★ line of a run verified
  at HEAD". That claim holds. The spec also asks for the other `★`
  line and the `✗` stop line, and no test checks those

## Beyond the Spec

- Exported symbol constants in `internal/factory/symbols.go`, with a
  doc comment for each: not checked. Suggest: accept
- The old word-based `TestPaint` cases were removed. The test now
  expects `Waiting for the usage limit to reset at 10:00.` with no
  symbol to stay plain: not checked. Suggest: accept
- `syncBuffer` test helper in `verify_test.go`: not checked. Suggest:
  accept
- The kobo.md section adds prose before the table: a task line gives
  the number, and lines from other commands stay plain apart from
  `error:` and `warning:`. Not checked. Suggest: accept

Result: FAILED. `make ci` fails, because a duplicate `wantLines` breaks
the `internal/factory` tests, and the spec has writing findings.
One warning in `evalLog` lacks `⚠`, and the tests for two-digit task
lines and for the `★` and `✗` lines of `cmd/kobo` are missing.
