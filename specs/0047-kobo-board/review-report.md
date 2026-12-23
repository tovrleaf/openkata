# Review

## Findings

### Bug: a closed pull request leaves its card in Planning, not Failed

- **Where**: `cmd/kobo/status.go:78` (`syncItems`), with
  `internal/factory/card.go:27` (`cardStatus`) and
  `internal/factory/status.go:182` (`phase`)
- **What**: Suppose a work item's pull request is closed without a
  merge and its worktree still exists. `kobo status` first runs
  `SyncCard` for each item. `phase()` has no case for a `CLOSED` pull
  request. The run is at stage `done` and the spec is Implementing,
  so the phase falls through to `approved`. `SyncCard` therefore
  moves the card from "Pull request" to "Planning". `SyncMerged` runs
  next, but it only looks at cards in "Pull request", so it skips this
  one. The card never reaches Failed, although `web/docs/architecture/kobo.md`
  says a pull request closed without a merge moves its card to Failed.
  I confirmed this with a throwaway test in `internal/factory`. It
  synced a card with an open pull request ("Pull request"), then
  synced again with the pull request closed and ran `SyncMerged`. The
  card ended in "Planning". `TestSyncMerged` tests `SyncMerged` alone,
  so it does not catch this.
- **Fix**: Map a `CLOSED` pull request to Failed in `WantedCard`, or
  give `phase()` a closed case. Add a `TestSyncCardEachPhase` case for
  a closed pull request.

## Suggestions

- `cmd/kobo/run.go:131`: `run.OnSave` calls `syncBoard` on every
  `Run.Save`, and that includes the scheduler's saves in its dispatch
  loop (`internal/factory/schedule.go:220`). Each sync runs several
  `gh` calls, each with a 20-second timeout: `PRFor`, a full `Items`
  read (twice through `board.Sync`) and the writes. When GitHub is
  slow or unreachable, each save can hold up task dispatch for a
  minute or more. Consider syncing in the background, or only when
  the stage changes.
- `cmd/kobo/board.go:187`: `parseSpec` copies the frontmatter loop of
  `factory.FindSpec` and the whole of `factory.titleAndReason`. An
  exported `factory.ParseSpec(dir, text)` that `FindSpec` also used
  would keep the two from drifting apart.
- `internal/factory/number.go:80`: `NextNumber` is now only called by
  its test, since `ReserveNumber` reads `specs-index` and
  `readNumbers` calls `scanNumbers` directly. Remove it, or say why it
  stays.
- `cmd/kobo/board.go:122`: with `--pr N`, an Implementing or Done
  spec gets phase merged and Status Done even if pull request N is
  open or closed. Taking the phase from the pull request's state would
  be safer.
- `internal/factory/card.go:127`: once a card ID is in the state
  folder's `card` file, it is never checked again. If someone deletes
  that card on the board, every later sync warns `board: no item …`
  and never creates or finds a new card. On "no item", it could drop
  the file and fall back to `board.Find`.
- `web/docs/architecture/kobo.md` ("The figures"): it says `kobo run`
  commits `usage.json` with the pull request. `fail()` in
  `cmd/kobo/run.go` also commits it when a run with jobs fails. Say
  so, since that commit appears on the branch.
- `cmd/kobo/status.go:27`: the comment says `kobo status` "changes
  only the board". Through `reservedOn` it can also `git fetch`
  `specs-index`, and it writes the `card` file in each state folder.

One finding: a closed pull request's card goes back to Planning
instead of Failed. The rest of the branch reads well, and its tests pass.
