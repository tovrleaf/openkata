# Review

## Findings

### Weak test: TestLayoutHoldsCardSyncNames fails

- **Where**: `internal/factory/layout_test.go:103`
- **What**: The test builds a `Usage` with `Jobs: 1`, and the branch's
  `WantedCard` change now writes `Run time (minutes)` whenever
  `usage.Jobs > 0`. The card therefore has 10 fields, not the 9 the
  test expects, and the comment "every field but Run time" is wrong.
  `go test ./internal/factory/` fails:
  `card writes 10 fields: map[... Run time (minutes):...]`.
- **Fix**: Expect 10 fields and drop the comment, or check the exact
  set of field names, which also catches a field that goes missing.

### Regression: a deleted card no longer tells the user to run kobo board add

- **Where**: `internal/factory/card.go:2097-2101` (the end of
  `TrySyncCard`)
- **What**: Suppose a work item's saved card has been deleted from the
  board, and the sync runs with `create == false`, which is what
  `kobo status` does (`cmd/kobo/status.go:132`). `Sync` returns
  `ErrNoItem`, `Find` finds nothing, and the `cardGone` branch is
  skipped because `create` is false. The code then prints
  "warning: board: card … is not on the board yet; keeping its ID".
  It prints this on every sync, forever: `kobo status --watch`
  repeats it on each redraw. The ID is never dropped. Before the
  branch, this case removed the stale ID and printed
  "no card for NNNN: run kobo board add NNNN", which told the user how
  to fix it. Now the message says the card will show up, which is
  false.
- **Fix**: When the card file is older than `cardGone` and `create` is
  false, print the old "no card … run kobo board add" hint. Remove the
  stale ID file too, or keep it if that is preferred. Print the
  "not on the board yet" warning only while the file is younger than
  `cardGone`.

## Suggestions

- `internal/factory/card.go`: the local closure `make` shadows the
  builtin `make` for the rest of `TrySyncCard`. A name such as
  `create`/`newCard` would be clearer. `create` is already taken by
  the parameter.
- `internal/factory/card.go`: `make()` creates the card with the body
  "Spec folder: …", but then calls `board.Fill`. `Fill` assumes the
  body is `want.Body`, so for a withdrawn spec it never writes the
  reason until a later `Sync` reads the item. `boardAdd` handles this
  by creating with `*card.Body`, and `make()` could do the same.
- `internal/factory/card.go`: `stripControl` checks
  `unicode.IsControl(r) && r < 0x20`, which makes `IsControl`
  redundant. It also leaves DEL (0x7F) and the C1 controls in, although
  the comment says it drops "the control characters". Either drop all
  of `unicode.IsControl` except `\n`/`\t`, or say C0 in the comment.
- `internal/factory/layout.go`: `BoardLayout.Repo` is hard-coded to
  `tovrleaf/openkata`, but `runBoardSetup`, the only user, always
  overwrites it with the `origin` remote. The value is unused and
  misleading, so leave it empty.
- `cmd/kobo/board.go`: the "already has a card" check spells out
  `Value.empty()` field by field. Because `Find` returns a title match
  only when Spec is empty, the check is the same as "matched by Spec".
  A small exported helper, or `Find` reporting how it matched, would
  read better than the long condition.
- `internal/board/setup.go`: `Plan.Apply` is used only by tests.
  `boardSetup` repeats the same loop so it can print each step. Drop
  `Apply`, or give it a callback and use it in `boardSetup`.
- `internal/board/gh_setup.go`: the tests exercise
  `createProjectV2View`, `updateProjectV2View`, `deleteProjectV2View`,
  `configuration:{visibleFieldIds:…}` and option `id`s in
  `updateProjectV2Field` against a fake `gh` only. If nobody has run
  them against the live GitHub GraphQL schema yet, try
  `kobo board setup` on a scratch project before merging. A schema
  mismatch would only show up there.

Summary: two findings. One test fails because of the new Run time
field, and `kobo status` lost the "run kobo board add" hint for a
deleted card. The rest of the setup planner and the card-fill rework
look sound and well tested.
