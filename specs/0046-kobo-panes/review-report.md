# Review

## Findings

None.

## Suggestions

- `cmd/kobo/approve.go`: when the old `kobo-run` pane is found but
  `Interrupt` or `Send` fails, the warning still reads "switching the
  kobo watch pane". Naming the pane the loop actually found would keep
  the message accurate for older work items.
- `internal/herdr/herdr.go`: `PaneStatus` is declared, but no Go code
  uses it. The comment says so. Either drop it, or have a test check
  that `scripts/worktree.sh` labels the status pane with this constant,
  so the two names cannot drift apart.
- `scripts/worktree.sh`: the fake `hc` in `TestWorktreeOpenFourPanes`
  always reports 10×10, so `resize_rows` never steps, and its
  direction logic is untested. The logic covers the status pane
  stepping up, the watch pane stepping down or up, and the "at least
  a quarter of the rows" promise. A fake that changes the sizes after
  each `pane.resize` would test that logic. A failure only prints a
  warning, so this does not block.
- `scripts/worktree.sh`: the header comment of `open` says how
  `kobo status` colors its table and when kobo warns. That is
  behaviour of the Go binary, not of the script, and it will go stale
  there. The docs already cover it in `HERDR.md` and `kobo.md`.
- `scripts/worktree.sh`: the `resize_rows` comment promises that each
  left pane keeps at least a quarter of the rows. No check enforces
  that bound. The code only aims for 34% and 30–37%, so the comment
  should say that.
- `cmd/kobo/run_test.go`: the variadic `noPlanner ...bool` parameter
  of `fakePlannerHerdr` is only there for one test. A plain `bool`
  parameter, or a separate fake, would read more clearly.

The pane lookup through `hc ls --label`, the fallback to the old
`kobo-run` pane, the colored status table and the docs hold together,
and the tests for the changed packages pass. There are no blocking
findings.
