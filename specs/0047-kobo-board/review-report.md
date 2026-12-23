# Review

## Findings

### Bug: a card ID whose card is gone is never dropped

- **Where**: `internal/factory/card.go:125`
- **What**: `TrySyncCard` trusts the ID in the state folder's `card`
  file. It looks the card up by its Spec field only when that file is
  empty. Say someone deletes the card on the board, or the board is
  replaced. From then on, every sync of the work item fails with
  `warning: board: board: no item <id>`. That covers `kobo status`,
  each `kobo run` save and `kobo approve`. The card never comes back.
  `kobo board add NNNN` cannot repair it. It sees no card for the
  number, so it goes to the worktree path and `TrySyncCard` fails the
  same way. Shown with a test on the fake board: sync with
  `create=true`, empty `b.Cards`, then sync again with `create=true`.
  The output is `warning: board: board: no item item1`, and the board
  has 0 cards.
- **Fix**: when `board.Sync` reports that the item does not exist,
  remove the `card` file. Then fall back to `board.Find` by Spec, and
  to `Create` when `create` is true.

### Weak test: keeping `Verified` across the usage commit on failure is untested

- **Where**: `cmd/kobo/run.go:122`
- **What**: `fail` now commits `usage.json`, which moves HEAD. It then
  moves `run.Verified` to the new HEAD when the run had passed
  verification at the old HEAD. That way `verifyAndOpen` skips the
  rounds on the next `kobo run`. No test covers this. Suppose
  `verified` were computed after `commitUsage`, or the second `Save`
  were dropped. Every test would still pass. Each run that failed
  after verification, for example while opening the pull request,
  would then run the whole verification again. `TestCommitUsageOnFailure`
  only calls `commitUsage`.
- **Fix**: add a test that saves a run with `Verified` at HEAD, calls
  the failure path with a job recorded, and checks that `Verified`
  equals the new HEAD after the usage commit.

## Suggestions

- `cmd/kobo/board.go:187`: `parseSpec` copies `FindSpec`'s frontmatter
  loop and `titleAndReason` line for line. Export a parser from
  `factory` that takes the text, and use it in both places, so the two
  cannot drift.
- `internal/factory/number.go:80`: `NextNumber` now has no caller
  outside its test, since `ReserveNumber` reads `spec-numbers.txt`.
  Remove it and test `scanNumbers` directly, or say why it stays.
- `cmd/kobo/status.go:68`: `syncItems` calls `SyncCard` for each work
  item. Each call reads every board item again in `board.Sync`, and
  `SyncMerged` reads them once more. It also asks `gh pr list` again
  for each item, though `factory.Status` just did. With many work
  items or a large board, one `kobo status` makes a lot of `gh` calls.
  Read the items once and pass them in.
- `internal/factory/card.go:263`: `reservedOn` runs `git fetch` on
  every sync when the number has no dated line. This holds for every
  number that was seeded with `-` and for work items numbered before
  `specs-index` existed. So `kobo status` and each run stage fetch
  from origin once for each such item.
- `cmd/kobo/run.go`: `run.OnSave` calls `syncBoard`, which loads the
  settings and builds a new `board.GH` on each save. Each save thus
  reads the project's fields again. Build the client once in `build`.
- `cmd/kobo/new.go:65`: `kobo new --card x "an idea"` drops the
  positional idea without a word. Refuse both together, or warn.
- `cmd/kobo/board.go:284`: `MergedPR` looks at only the last 200
  merged pull requests, and `gitHistory.Spec` reads the local `main`,
  which may be stale. The `--pr` flag covers the first case. A line in
  the usage text, or a fetch of `main`, would help.

Two findings: a stale card ID that blocks a work item's board sync for
good, and an untested step that keeps `Verified` after a failure.
