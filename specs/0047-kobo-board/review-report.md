# Review

## Findings

### Bug: `kobo number` never creates the card

- **Where**: `cmd/kobo/number.go:61`, `internal/factory/card.go:103`
- **What**: `kobo number` calls `syncBoard(cwd, true, …)` right after
  it renames the branch. The kobo-plan skill makes `specs/NNNN-<slug>/`
  only after `kobo number` prints the number, so the folder does not
  exist yet. `syncCard` calls `FindSpec`, which fails with "want one
  specs/NNNN-* folder, found 0". Then `syncCard` returns nil and says
  nothing ("no number, no card"). No card is made. Every later sync passes
  `create=false`: `kobo approve`, each `run.Save` through `OnSave`, and
  `kobo status`. Each of them prints "no card for NNNN: run kobo board
  add NNNN". So in the normal flow, a card exists only if the user runs
  `kobo board add` by hand. `web/docs/architecture/kobo.md` says that
  `kobo number` creates the card. It also says that `kobo number`
  "fills" a `--card` card, and it does not do that either.
- **Fix**: Create the card at the first sync that can find the spec,
  for example by passing `create=true` from `kobo approve`. Or have
  `kobo number` make the card from the number and the branch slug,
  without `FindSpec`. Add a test that runs the real order: number
  first, then the spec folder.

### Regression: a failed pull request step makes the next run verify again

- **Where**: `cmd/kobo/run.go:122` (`fail` calls `commitUsage`), with
  `verifyAndOpen` at `cmd/kobo/run.go:268`
- **What**: `verifyAndOpen` skips verification when
  `run.Verified == HEAD`, so a run that stopped after verification goes
  straight to the pull request. Now `fail` commits `usage.json` on
  every failure that has jobs. Suppose the PR writer fails after
  verification passed, for example when its `pr.md` fails the check on
  every try. Its job is recorded, so `usage.json` changes and gets a new
  commit. HEAD is then past `run.Verified`. The next `kobo run` does
  not go to the pull request: it runs all the verification rounds
  again, with their VMs and tokens.
- **Fix**: Take the case where `run.Verified` was HEAD before the
  usage commit. Then set `run.Verified` to the new HEAD after the
  commit, as `BeforePush` does. Or do not commit usage on failure,
  and let `BeforePush` record it.

### Weak test: the board sync of `kobo status` is not tested

- **Where**: `cmd/kobo/board_client_test.go:77`
  (`TestStatusSyncsBoardAndSurvivesFailure`)
- **What**: The test has no numbered work item, never checks the gh
  log (`_ = log`) and checks only the exit code. It still passes if
  `syncItems` is never called or `SyncMerged` is never wired in.
  Nothing else tests `syncItems`, or the once-a-minute limit of
  `--watch`.
- **Fix**: Give the repository a numbered work item with a spec folder.
  Then assert that gh was called, or use a fake board through a seam
  like `newBoard`. Also assert that a gh failure gives a warning and
  exit code 0.

## Suggestions

- `cmd/kobo/board.go`: `parseSpec` copies the frontmatter loop of
  `FindSpec` and all of `titleAndReason` in `internal/factory/approve.go`.
  Export one parser that works on text, and use it in both places.
- `cmd/kobo/run.go`: `OnSave` runs a full card sync on every
  `run.Save`. It reads every page of the board's items, and each gh
  call may take up to 20 s. The build waits for it. Consider syncing in the
  background, or only when the phase changes.
- `cmd/kobo/status.go`: under `--watch`, `syncItems` prints a
  "no card for NNNN" line or a warning each minute for each item. These
  go to stderr in the middle of the redrawn table. Consider printing
  them once, or in the table.
- `cmd/kobo/board.go`: `gitHistory.MergedPR` reads only the last 200
  merged pull requests. For an older spec, the card has no Pull request
  or Merged field, and nothing says so. Warn when nothing matches and
  point to `--pr`.
- `cmd/kobo/new.go`: `pickCard` takes `stdout` and never uses it.
- `internal/factory/usage.go`: in `modelName`, the
  `else if len(version) == 0` branch and the `else` branch do the same
  thing. Join them.
- `AGENTS.md`: the new sentence about the board makes a line much
  longer than 80 characters. Wrap it.

Summary: three findings. `kobo number` never creates a card. A usage
commit after a failed PR step forces verification to run again. The
board sync of `kobo status` has no real test.
