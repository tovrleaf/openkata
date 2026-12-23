# Review

## Findings

### Bug: `kobo board add` exits 0 when it fails for a spec with a worktree

- **Where**: `cmd/kobo/board.go:96`
- **What**: When the spec's work item has a worktree, `boardAdd` calls
  `factory.SyncCard`, which turns every error into a warning line and
  returns nothing. `boardAdd` then returns nil. So when `b.Create` or
  `board.Sync` fails, for example because the Depth field has no
  option that matches, or `gh` times out, `kobo board add NNNN` prints
  a warning and exits 0. It also never prints `Added ...`, so a success
  and a failure end the same way. The other path, for a spec with no
  worktree, returns the error and exits 1.
- **Fix**: Call an error-returning form of `syncCard` here, print
  `Added <title>` when it succeeds, and return its error.

### Bug: `kobo number` and `kobo status` tell the user to run `kobo board add` before `kobo approve`

- **Where**: `internal/factory/card.go:107`, called from
  `cmd/kobo/number.go:61` and `cmd/kobo/status.go:78`
- **What**: Take a work item made with `kobo new "<idea>"`, not with
  `--card`. Right after `kobo number`, `syncBoard(cwd, false, ...)`
  finds no card and prints `no card for NNNN: run kobo board add NNNN`.
  `kobo status` prints the same line for each numbered work item that
  has not been approved, and `--watch` prints it again each minute.
  The docs say that `kobo approve` makes the card, so this advice is
  wrong for the normal flow. A user who follows it creates the card
  early, from a spec folder that may not exist yet.
- **Fix**: Print nothing when a work item with no card has not been
  approved. Keep the hint for approved work items, which should
  already have a card.

### Weak test: the worktree path of `boardAdd` has no test

- **Where**: `cmd/kobo/board_test.go:22`
- **What**: `fakeHistory.worktree` is never set in any test. So
  neither the `--dry-run` preview through `factory.PreviewCard` nor the
  `SyncCard` branch of `boardAdd` runs in a test. This is why the
  exit-0-on-failure bug above is not caught.
- **Fix**: Add tests that set `worktree` to a numbered test worktree:
  one for the dry run, and one where the fake board fails and the
  command must return an error.

## Suggestions

- `cmd/kobo/board.go:191`: `parseSpec` repeats the frontmatter loop of
  `factory.FindSpec` and all of `titleAndReason`. Export one parser
  that takes the text, such as `factory.ParseSpec(dir, text)`, and use
  it in both places so they cannot drift apart.
- `cmd/kobo/run.go:131`: `run.OnSave` runs a full board sync
  synchronously on every `Save`. That is a `gh pr list`, settings
  load, a fresh metadata query, two paginated item reads and the
  writes, each allowed 20 seconds. The scheduler's loop saves after
  each task event, so a slow or unreachable board delays the start of
  the next task. Sync only when the stage changes, or in the
  background.
- `cmd/kobo/status.go:76`: `syncItems` makes `board.Sync` read every
  item again for each work item, and `SyncMerged` reads them once more.
  One `Items` read passed down would cut the calls a lot on a large
  board.
- `cmd/kobo/board.go:139`: when `Create` succeeds and `board.Sync`
  fails before it writes the Spec field, the card has no Spec number.
  A second `kobo board add` cannot find it and makes a duplicate. Set
  the Spec field first, or say in the error which card was left behind.
- `cmd/kobo/new.go:63`: `kobo new --card "x" "some idea"` throws the
  positional idea away without a word. Refuse both together, or
  append the idea to the card's text.
- `cmd/kobo/board.go:121`: a spec on `main` with status Implementing is
  shown as Done even when `MergedPR` finds no merged pull request. A
  comment that explains why would help the reader.

The branch builds, vets and passes its tests. I found two bugs in
`kobo board add` and the no-card hint, and one gap in the tests.
