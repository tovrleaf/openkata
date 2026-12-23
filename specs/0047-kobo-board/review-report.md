# Review

## Findings

### Bug: `kobo status` panics on a closed pull request without a run

- **Where**: `internal/factory/status.go:192` and
  `internal/factory/status.go:173`
- **What**: `phase` now returns `PhaseFailed` for a pull request in
  state `CLOSED`, even when `run` is nil. `itemStatus` then reads
  `run.Stopped` for every failed phase. `LoadRun` returns nil when
  there is no `run.json`. A work item that was never run, and whose
  branch has a closed pull request, makes `kobo status` panic.
  `kobo status --watch`, `kobo number`, `kobo approve` and the board
  sync panic too, through `wantedFor` → `itemStatus`. `PRFor`
  matches by head branch with `--state all`, so a new
  `feature/<slug>` that reuses the name of an old closed pull
  request is enough. A test that calls `itemStatus` on `syncDir(t)`
  with `fakeGH{"feature/0007-demo": &PR{State: "CLOSED"}}` panics
  with a nil pointer dereference at `status.go:173`.
  `TestSyncCardEachPhase` "closed" misses it because it saves a run
  first.
- **Fix**: Guard the read with `run != nil`, or set `Stopped` only
  when the run itself failed. Add a test for a closed pull request
  with no run.

### Bug: `kobo new --card` takes issue cards that can never sync

- **Where**: `internal/factory/workitem.go:159` (`FindCards`),
  `internal/board/board.go:96` (`Sync`) and
  `internal/board/gh.go` (`SetTitle`)
- **What**: `FindCards` returns any Backlog card, including a card
  for an issue or a pull request. `Items` reads those titles too.
  `kobo new --card` keeps that card's ID. Then `kobo number` builds
  the title `NNNN · <slug>`, which differs from the issue's title, so
  `Sync` calls `SetTitle` first. `GH.SetTitle` fails with "item … is
  not a draft card", and `Sync` returns before it sets Status or any
  field. From then on, every `kobo approve`, `kobo run` save and
  `kobo status` prints the same warning, and the card never moves.
- **Fix**: Make `FindCards` skip cards that are not drafts, which
  needs the content type from `Items`. Or have `Sync` go on to set the
  fields when the title cannot be changed.

## Suggestions

- `cmd/kobo/board.go`: `parseSpec` copies the frontmatter parse of
  `factory.FindSpec` and the `titleAndReason` loop line for line.
  Export a `factory.ParseSpec(dir, num, text)` and use it in both
  places, so a later change to the spec format is made once.
- `internal/board/board.go`: `Sync` reads every item of the board
  (all pages) to find one card. `SyncMerged` and `syncItems` call it
  once per card, after reading the board already. On a large board,
  each `kobo status` makes many paged `gh api graphql` calls. Passing
  the current item in, or reading the board once per sync, would cut
  this down.
- `internal/factory/card.go`: `reservedOn` fetches `specs-index` each
  time a number has no dated line. Numbers seeded by the bootstrap
  are dated `-`, so each `kobo status` fetches once per older work
  item. Skipping the fetch when the line exists with `-` would avoid
  that.
- `internal/factory/card.go`: when the saved card ID points to a card
  that was deleted from the board, `Sync` fails with "no item" on
  every call. It never falls back to `board.Find` or makes a new card.
  A fallback when the ID is unknown would let the card heal.
- `cmd/kobo/run.go`: `run.OnSave` syncs the board on each save, inside
  the run. Every sync starts a new `board.GH`, so it reads the
  project's metadata again. With a slow `gh`, each save can wait up to
  20 seconds per call. Consider one client for the run.
- `cmd/kobo/board.go`: `MergedPR` reads only the last 200 merged pull
  requests. An older spec silently gets no pull request or Merged
  date. Say so in the output, or use `gh pr list --search` on the head
  branch.
- `internal/factory/number.go`: when `branch -m` fails after the push,
  the number stays reserved but the branch keeps its old name. The
  next `kobo number` reserves a second number. The error says so, but
  the command could also print the exact `git branch -m` to run.

Two bugs: `kobo status` panics on a closed pull request with no
run, and `--card` can pick an issue card that never syncs. Apart from
those, the change is sound and well tested.
