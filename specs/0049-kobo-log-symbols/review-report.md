# Review

## Findings

### Bug: the stale-VM line has no symbol

- **Where**: `cmd/kobo/run.go:172`
- **What**: A run that starts after a killed run removes the VMs that
  run left and logs `Removed 2 VMs a stopped run left.` with no symbol.
  The new section "The run's log" in `web/docs/architecture/kobo.md`
  says each line of `kobo run`'s log starts with a symbol. So this
  line breaks that rule and `kobo watch` shows it plain. It is the only
  line `kobo run` itself writes to stdout without a symbol.
- **Fix**: Start the line with a symbol, for example `factory.SymOK`
  or `factory.SymWarn`, and add the line to a test.

## Suggestions

- `web/docs/architecture/kobo.md`: Errors that span several lines keep
  their extra lines plain. Examples are the "the plan is not ready:"
  list and the "The last check said:" feedback after a ✗ line. The doc
  could say that only the first line of a message has a symbol.
- `internal/factory/watch.go`: `kobo watch` no longer colors a log
  written by a binary from before this change, such as
  `task 3: failed its last try`. Runs are rebuilt by `kobo approve`, so
  this only matters for a run that is already going. A note in the
  changelog fragment would cover it.
- `internal/factory/watch.go`: `Paint` converts the whole line to
  `[]rune` to read its first rune. `utf8.DecodeRuneInString(line)`
  does the same without the copy. The map keys could use it too, in
  place of `[]rune(SymFail)[0]`.
- `internal/factory/schedule.go`: `taskf` scans every task of the plan
  to find the widest number on each line. That is cheap for a real
  plan, but the width could be computed once when `Schedule` starts
  and again after fix tasks are added.
- `cmd/kobo/run_test.go`: The symbol check in `TestNotifyPlanner`
  builds its set by joining all ten constants by hand. A
  `factory.Symbols` slice next to the constants would keep the test
  and `symbolCodes` in step when a symbol is added.

One small bug: one `kobo run` line lacks a symbol. The rest of the
change is consistent, well tested, and `go test` passes for both
packages.
