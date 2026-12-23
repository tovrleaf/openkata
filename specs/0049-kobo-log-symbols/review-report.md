# Review

## Findings

None.

## Suggestions

- `internal/factory/watch.go:39`: `SymError` is the ASCII `!`, so
  `kobo watch` paints any line that starts with `!` red. This includes
  plain lines from other commands, and the follow-on lines of a
  multi-line error. A non-ASCII symbol, such as `‼`, would keep the
  rule "a line with no symbol stays plain" true.
- `internal/factory/schedule.go:233`: `taskf` scans the whole plan for
  the widest task number on every line. The plan does not change while
  `Schedule` runs, so the width could be worked out once at the start.
- `cmd/kobo/run.go:103`: `removedLine` marks an informational line,
  "Removed N VMs a stopped run left", with `⚠`. The doc lists it as a
  warning on purpose. Still, `●` or plain text would fit better, since
  nothing went wrong in this run.
- `cmd/kobo/run.go:64`: the flag error keeps `error:`, while the other
  stop errors now use `✗`. That works, because the line comes before
  the run log starts and `Paint` still colors `error:`. A short comment
  would explain why this line differs.
- `web/docs/architecture/kobo.md:126`: the example `✓ 6   committed`
  shows padding for a plan of ten or more tasks, which a reader may
  take for a typo. `✓ 6  committed` matches the common case. The `✓`
  row says "a reviewer found no problem", but the verifier's line
  uses `✓` too.
- `cmd/kobo/run_test.go:148`: the list of symbols is built by hand. A
  new `Sym*` constant would be left out of the planner message check
  without anyone noticing. A `Symbols` slice in `symbols.go` would
  cover both this test and `symbolCodes`.

Summary: the symbol-led log lines and the coloring by first rune are
consistent and tested, and `go test` passes for `internal/factory`
and `cmd/kobo`. There are no findings, only six suggestions.
