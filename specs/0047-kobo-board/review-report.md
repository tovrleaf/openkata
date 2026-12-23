# Review

## Findings

### Bug: seeded spec numbers get today's date as their reservation day

- **Where**: `internal/factory/number.go:146` (`readNumbers`), read by
  `reservedOn` in `internal/factory/card.go:275`
- **What**: When `specs-index` does not exist yet, `readNumbers` seeds
  `spec-numbers.txt` with every number that `scanNumbers` finds, and
  dates each line `today`. `reservedOn` skips only lines dated `-`, so
  it returns that date. `wantedFor` then uses it as the card's Start
  date. Say work item 0045 was numbered in November and is still open
  when the first new-style `kobo number` runs on 2026-12-23. Its card
  shows Start date 2026-12-23, and so does the card of every other
  work item that was open then. The fallback to the `git log` date of
  `spec.md` never runs for them. The docs say the date is "the day it
  was reserved". The tests already write `-` for an unknown date, and
  `reservedOn` already skips `-`, but the seeder never writes it.
- **Fix**: Date seeded lines `-` (or the add date of their `spec.md`)
  so that `reservedOn` falls back to the git date. Add a test that
  seeds a number and checks the card's Start date.

### Weak test: `kobo status` syncing the board is not tested

- **Where**: `cmd/kobo/board_client_test.go:80`
  (`TestStatusSyncsBoardAndSurvivesFailure`)
- **What**: The repository has no numbered work item, so the fake
  `gh` never runs, and the test discards `log` (`_ = log`). It still
  passes if `runStatus` never calls `syncItems`, or if `syncItems`
  stops calling `SyncCard` or `SyncMerged`. No other test covers the
  new `kobo status` behaviour or the `--watch` limit of one sync a
  minute (`boardInterval`). The test's name promises both a sync and
  surviving a failure.
- **Fix**: Make a numbered work item, as `TestSyncBoardWarnsWhenGHFails`
  does. Check that `gh` ran, that a `warning: board:` line was printed
  and that `runStatus` still returns 0. Or rename the test to say
  what it checks.

## Suggestions

- `cmd/kobo/run.go:131`: `run.OnSave` runs a full board sync on the
  scheduler's goroutine at every `Save`. That is several `gh` calls of
  up to 20 seconds each, a `gh pr list`, and in `reservedOn` a
  `git fetch` with no timeout. When the board or network is slow, the
  build stalls between tasks. Run the sync in the background, or skip
  it unless the stage changed.
- `cmd/kobo/status.go:66`: `syncItems` reads the whole board, all
  pages, at least once for each work item in `board.Sync`, then once
  more in `SyncMerged`. Reading the items once and passing them in
  would cut the `gh` calls a lot on a busy board.
- `cmd/kobo/status.go:27`: the comment says `kobo status` "changes
  only the board", but `reservedOn` can also fetch
  `origin/specs-index`. Say so, or skip the fetch on the read path.
- `cmd/kobo/board.go:186`: `parseSpec` repeats the frontmatter parsing
  of `factory.FindSpec` and the logic of `factory.titleAndReason`. A
  `factory.ParseSpec(dir, text)` that both use would keep them from
  drifting apart.
- `cmd/kobo/board.go:121`: with `--pr N` on an open pull request, a
  spec with status Implementing gets phase Merged and the Status Done,
  though the pull request is not merged. Pick the phase from the pull
  request's state when there is one.
- `internal/factory/card.go:268`: `reservedOn` hardcodes `origin`,
  while `Reserve` takes the remote as a parameter.
- `internal/factory/usage.go:117`: `modelName` panics on an empty part
  of the model ID, such as `""` or `claude--x` (`w[:1]` on `""`). A
  harness that reports an odd model name would crash `kobo status`.
  Skip empty parts.
- `cmd/kobo/new_test.go:3`: the import block mixes standard library
  and module imports in one group. `goimports` would split them.

Two findings, a wrong Start date on cards seeded at migration and
an untested `kobo status` sync, plus eight suggestions.
