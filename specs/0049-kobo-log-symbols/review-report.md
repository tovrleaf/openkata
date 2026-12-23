# Review

## Findings

### Bug: the factory package's tests do not compile

- **Where**: `internal/factory/verify_test.go:452` and
  `internal/factory/schedule_test.go:302`
- **What**: Both files are in `package factory`, and each declares a
  `wantLines` helper with a different signature: `(t, got, want
  []string)` in `schedule_test.go` and `(t, got []string, want
  ...string)` in `verify_test.go`. `go test ./internal/factory/` fails
  with `wantLines redeclared in this block` and `too many arguments in
  call to wantLines`. So none of the package's tests run, including
  the new tests for the schedule, verify, PR and VM lines.
- **Fix**: Keep one helper. The variadic form in `verify_test.go`
  checks that each line is present, and `schedule_test.go` checks the
  exact sequence, so rename the schedule helper (for example to
  `wantExactLines`) and update its callers in `schedule_test.go`.

## Suggestions

- `web/docs/architecture/kobo.md`: the new section says each line of
  `kobo run`'s log starts with a symbol. Some lines still have none:
  `Removed %d VMs a stopped run left.` (`cmd/kobo/run.go:172`) and the
  job log warning in `evalLog` (`cmd/kobo/run.go:398`). That warning
  has neither `⚠` nor `warning:`, so `kobo watch` shows it plain. Give
  it `factory.SymWarn`, as `VM.log` now does.
- `cmd/kobo/run.go:64` and `cmd/kobo/run.go:69`: these still print
  `error:`, while the error from `build` now prints `✗`. They render
  red either way, but one form would be more consistent.
- `cmd/kobo/run_test.go:100`: the check that the planner message has
  no symbol lists only five of the ten symbols. Building the set from
  the `factory.Sym*` constants would cover all of them.
- `internal/factory/schedule.go:294`: `taskf` scans the whole plan for
  the widest task number on every line. You could compute the width
  once when `Schedule` starts.

The branch's log symbols and colours look right, but the duplicate
`wantLines` helper stops `internal/factory`'s tests from compiling, and
that has to be fixed first.
