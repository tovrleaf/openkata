# Review

## Findings

### Unrequested code: `NextNumber` is kept but nothing calls it

- **Where**: `internal/factory/number.go:77`
- **What**: The branch splits the old scan into `scanNumbers` and
  rewrites `NextNumber` on top of it. `Reserve` now gets its number
  from `ReserveNumber`, and `readNumbers` calls `scanNumbers`
  directly. `grep -rn NextNumber` finds no caller outside
  `number_test.go`. The exported function and `TestNextNumber` only
  keep dead code alive. The comment on `readNumbers` also still
  points readers to "the NextNumber scan".
- **Fix**: Remove `NextNumber` and move its test cases to
  `scanNumbers`, which bootstraps `specs-index`. Change the
  `readNumbers` comment to name `scanNumbers`.

## Suggestions

- `cmd/kobo/board.go`: `parseSpec` copies the frontmatter loop of
  `factory.FindSpec` and the whole body of `factory.titleAndReason`.
  Expose a `factory.ParseSpec(dir, num, text)` that `FindSpec`
  also uses, so the two parsers cannot drift apart.
- `cmd/kobo/run.go`: `run.OnSave` runs a full board sync on every
  `Run.Save`, and `Scheduler.save` calls that after every task
  result, even when only `Tries` changed. Each sync makes a new
  `board.GH`, which reloads the project metadata. It reads every
  page of items at least twice, in `TrySyncCard` and in
  `board.Sync`, and runs `gh pr list`. It can also run a
  `git fetch` in `reservedOn`. Every `gh` call blocks the scheduler
  loop for up to 20 seconds. Sync only when `Stage` changes, or
  reuse one client for the whole run.
- `internal/factory/card.go`: `reservedOn` fetches
  `origin/specs-index` whenever the number has no dated line. Lines
  written by the bootstrap are all dated `-`. So each `kobo status`
  fetches once for every open work item from before the index
  existed, and `--watch` does so once a minute. Remember that a fetch was
  tried, or skip the fetch for an entry dated `-`.
- `cmd/kobo/status.go`: `syncItems` calls `board.Sync` once for
  each item and once for each card in Pull request, and each call
  rereads the whole board. Read the items once and pass them in.
  This would also keep the `--watch` redraw from waiting on many
  `gh` calls.
- `internal/board/gh.go`: check whether the `items` connection of
  `ProjectV2` returns archived items. If it does not, `Find` misses
  a withdrawn spec's archived card. A second `kobo board add`, or a
  `kobo number` sync after `ErrNoItem`, would then create a
  duplicate card.
- `internal/factory/status.go`: a closed pull request now makes
  `kobo status` show the item as `failed`, even when the stored run
  is Verified or Done. The `kobo status` section of
  `web/docs/architecture/kobo.md` and `status.svg` still say that
  only a stopped run is failed. No reason appears below the table
  for such an item either.
- `web/docs/architecture/kobo.md`: the command table lists
  `kobo board add` with `--dry-run` only. `--pr N`, which picks the
  pull request when `gh pr list --limit 200` misses an older one, is
  only in the CLI usage.
- `cmd/kobo/board_test.go`: `TestBoardAddFlagAfterNumber` checks
  only the exit code. It would still pass if `--dry-run` or `--pr`
  were dropped after the number. Assert the parsed values, for
  example by splitting the parsing into its own function.
- `cmd/kobo/board.go`: the `case "Withdrawn": card.Status = ""`
  in `boardAdd` repeats what `WantedCard` already does for a
  withdrawn spec.

One finding: dead `NextNumber` code. The board, numbering and usage
changes are otherwise sound, and their tests pass.
