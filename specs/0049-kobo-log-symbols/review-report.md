# Review

## Findings

### Bug: the removed-VMs line uses the pull request symbol

- **Where**: `cmd/kobo/run.go:172`
- **What**: When a stopped run left VMs behind, `kobo run` writes
  `→ Removed 2 VMs a stopped run left.`, and `kobo watch` paints it
  green. `SymNext` in `internal/factory/symbols.go:28` and the table in
  `web/docs/architecture/kobo.md` both say `→` means a pull request
  hand-off. A reader of the log sees a cleanup note marked as a
  pull request step, and the table has no row that explains it. The
  reverse also happens. The "so the pull request is next" line at
  `cmd/kobo/run.go:248` uses `★`, though the `SymNext` comment gives
  `→` to "the pull request that is next".
- **Fix**: Write the removed-VMs line with `SymWarn` or `SymOK`, or with
  no symbol. Then make the `SymNext` comment and the doc table match
  the lines that use `→` and `★`.

## Suggestions

- `cmd/kobo/run.go`: the `● Building …`, `⏸ Waiting for the usage
  limit …`, `⚠` settings warning and removed-VMs lines have no test of
  their text. A small test of `build`'s output, or a helper that
  formats these lines, would keep them from drifting from the table.
- `internal/factory/watch.go`: `kobo watch` on a `run.log` written by
  an older `kobo run` now shows almost every line plain, because the
  old lines have no symbols. That is fine for new runs. A note in the
  changelog fragment would save a confused moment for anyone who
  watches a run that started before the upgrade.
- `cmd/kobo/run_test.go:181`: the planner-message check counts any `!`
  in the message as a symbol. A future result text with an
  exclamation mark would fail this test for no real reason. Checking
  only the first rune, or leaving `SymError` out of `syms`, would be
  tighter.
- `internal/factory/schedule.go:234`: `taskf` scans every task of the
  plan for each line it writes. That is cheap for real plans, but
  working out the width once, when `Schedule` starts, would be
  clearer.
- `web/docs/architecture/kobo.md`: the `✓` row says "a reviewer found
  no problem". The verifier writes that line too. The line for the
  committed changelog fragment also uses `✓`. The row could name all
  three.

One finding: the `→` symbol marks a VM cleanup line, which goes against
its own definition and the documented table. Tests and vet pass.
