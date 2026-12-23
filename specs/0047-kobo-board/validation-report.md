# Validation: Spec Numbers from a Branch, and a Board That kobo Keeps

## Requirements Check

### Spec numbers

- [x] Req 1, `specs-index` holds `spec-numbers.txt` with lines of the
  form `NNNN <branch> <date>`, with no history shared with main:
  verified by `internal/factory/number.go` (`numberEntry.String`,
  `numbersCommit` builds a tree with that one file, and its first
  commit has no parent) and `TestReserve`
- [x] Req 2, `kobo number` adds the line in a new commit on top of
  `origin/specs-index` and pushes it as the GitHub App, without a
  checkout: verified by `ReserveNumber`, which uses `hash-object`,
  `mktree` and `commit-tree` with the fetched tip as parent, and by
  `cmd/kobo/number.go`, which pushes through `app.Push`
- [x] Req 3, a refused push because `specs-index` moved retries with
  the next number, up to 5 times: verified by `numberTries = 5`, the
  `ls-remote` tip check in `ReserveNumber`, `TestReserveRace` and
  `TestReserveNumberRetries`
- [x] Req 4, a number is never reused and no line is removed: verified
  by `ReserveNumber`, which only appends, and `TestReserveDeletedBranch`
- [x] Req 5, the local branch is renamed after the push and the work
  branch is not pushed. A numbered branch keeps its number: verified by
  `Reserve` and `TestReserve` (origin has no work branch, and a second
  call keeps 0005). `TestReserveFailedPush` keeps the name on a failed
  push
- [x] Req 6, a missing `specs-index` is created with every number in
  use and the new one: verified by `readNumbers` (seeds from
  `scanNumbers`) and `TestReserve` (seeded 0004 and the new 0005)
- [x] Req 7, the branch scan serves only req 6: verified by `grep`.
  `scanNumbers` is called only by `readNumbers` and by `NextNumber`,
  which no non-test code calls

### The board

- [x] Req 8, `factory.board` names the board by owner and number, and
  kobo leaves boards alone without it: verified by
  `internal/settings/settings.go` (`Factory.Board`, `ErrNoBoard`),
  `openkata.yaml`, `boardClient` in `cmd/kobo/board_client.go` and
  `TestSyncBoardWithoutBoardRunsNoGH`
- [x] Req 9, the board is read and written with `gh` on the host only:
  verified by `internal/board/gh.go` (`gh api graphql`). The board
  client is built only in `cmd/kobo`. No VM code uses it
- [x] Req 10, one draft card per work item, titled `NNNN · <title>` or
  `NNNN · <slug>`, found by its Spec field: verified by `WantedCard`,
  `GH.Create` (`addProjectV2DraftIssue`), `board.Find`,
  `TestSyncCardWithoutSpecFolder` and
  `TestSyncCardFindsBySpecWhenFileMissing`
- [x] Req 11, Status follows the phase table: verified by `cardStatus`
  in `internal/factory/card.go` and `TestSyncCardEachPhase`, which
  covers every row with a fake board
- [x] Req 12, kobo fills Spec, Branch, Depth, Start date, Pull request,
  Merged, Tokens, Token cost (USD) and Models: verified by
  `WantedCard`. The Start date comes from the line in
  `spec-numbers.txt` (`reservedOn`). Pull request is the URL. Merged is
  the merge day
- [ ] Req 13, the hint for a numbered work item with no card: FAILED.
  The spec says that when a numbered work item has no card,
  `kobo status` says to run `kobo board add NNNN`.
  `TrySyncCard` returns without a word when the item is in the
  planning phase (`internal/factory/card.go:133-137`), and
  `TestSyncCardNoCard` (`internal/factory/card_test.go:93`) asserts
  that silence. This case happens when `kobo number` could not reach
  the board. The commit `ffabc17` justifies the silence with "That item
  gets its card at kobo approve". That claim is false: `kobo approve`
  syncs with `create=false` (`cmd/kobo/approve.go:46`). So such an
  item gets no hint until it is approved, and approval does not create
  its card either. The rest of req 13 is met: only `kobo number`
  (`create=true`, `cmd/kobo/number.go:61`) and `kobo board add` create
  cards. `kobo approve`, each `Run.Save` (`OnSave` in
  `cmd/kobo/run.go:131`) and `kobo status` update the card.
  `board.Sync` writes only differing fields (`TestSync`, and the second
  sync in `TestSyncCardCreates`)
- [x] Req 14, `kobo status` reads the cards in Pull request, including
  those without a worktree, and moves merged ones to Done with Merged,
  and closed ones to Failed. `--watch` syncs at most once a minute:
  verified by `SyncMerged`, `TestSyncMerged`, `syncItems` and
  `boardInterval` in `cmd/kobo/status.go`
- [x] Req 15, a withdrawn spec's card is archived on the next sync and
  keeps its fields: verified by `WantedCard` (`Archived`, Status left
  alone) and `board.Sync`, which archives without clearing fields
- [x] Req 16, an unreachable board, a missing `gh` or a missing field
  is a warning: verified by `SyncCard` (one warning line),
  `boardClient` (warning for a missing `gh`), `meta.field` errors,
  `TestSyncCardWarns`, `TestBoardClientNoGH`,
  `TestStatusSyncsBoardAndSurvivesFailure` and
  `TestSyncBoardWarnsWhenGHFails`

### Starting from a Backlog card

- [x] Req 17, `kobo new --card` matches Backlog titles without regard to
  case, takes the title and body as the idea and the title as the slug,
  and lists matches and stops on none or several: verified by
  `FindCards`, `CardIdea` and `pickCard`, plus `TestRunNewCard` and
  `TestRunNewCardNoMatch`
- [x] Req 18, the card ID is kept in the state folder, and `kobo
  number` fills that card and creates no other: verified by `KeepCard`
  and `TrySyncCard`, which reads the `card` file first and creates a
  card only when no ID is found. A Planning status follows from
  `WantedCard`
- [x] Req 19, `--card` without `factory.board` stops with an error:
  verified by `pickCard` and `TestRunNewCardNoBoard`

### Figures

- [x] Req 20, `ParseResult` reads `total_cost_usd` and `modelUsage`,
  and `jobs.jsonl` keeps them: verified by
  `internal/sandbox/harness_claude.go`, `TestClaudeCodeParseResult`
  (its testdata is byte-identical to
  `specs/0038-kobo/notes/claude-p-result.json`) and the `Cost` and
  `Models` fields of `Job` with `TestJobOmitsEmptyCostAndModels`
- [x] Req 21, `usage.json` from every job, written after the PR
  writer's job and before the push, then committed, also on a failed
  run, with the totals, by model and role, and the two notes: verified
  by `ComputeUsage`, `CommitUsage`, `usageNotes`, the `BeforePush` hook
  in `internal/factory/pr.go`, its use in `cmd/kobo/run.go`, the `fail`
  closure, `TestPRBeforePush`, `TestCommitUsage` and
  `TestCommitUsageOnFailure`
- [x] Req 22, Tokens is the sum of four kinds, cost is rounded to
  cents, and Models gives shares with the largest first: verified by
  `UsageTokens.Sum`, `WantedCard`, `TestWantedCardRoundsCost` and
  `TestModelsText` (`Opus 5.5 64% · Sonnet 5.5 36%`)

### History

- [x] Req 23, `kobo board add <NNNN>`: a worktree's card follows the
  work item. An old spec takes its Status from the frontmatter on main
  (Done or Implementing → Done, Draft → Backlog, Withdrawn → archived),
  and its pull request from a `<type>/NNNN-*` branch or `--pr`. Start
  date is the day `spec.md` was added, `Shallow` shows as Quick, a
  withdrawn card's body is the reason. One card per run, and it refuses
  a spec with a card or without `spec.md`: verified by `boardAdd`,
  `parseSpec` and `gitHistory` in `cmd/kobo/board.go`, and
  `TestBoardAddDone`, `TestBoardAddDraftIsBacklog`,
  `TestBoardAddWithdrawn`, `TestBoardAddRefuses`,
  `TestBoardAddWorktreeAdds`
- [x] Req 24, `--dry-run` prints the card and writes nothing: verified
  by `TestBoardAddDryRun` and `TestBoardAddWorktreeDryRun`

### Docs

- [x] Req 25, the Kōbō page explains `specs-index`, the board and the
  figures with what they leave out. Its settings section lists
  `factory.board`. `AGENTS.md` and the `kobo-plan` skill say
  `kobo number` pushes `specs-index`: verified in
  `web/docs/architecture/kobo.md` (sections on numbers, "The board",
  "The figures", "The settings"), `AGENTS.md:76,160-164` and
  `.agents/skills/kobo-plan/SKILL.md:42`

### Acceptance criteria

- [x] Two concurrent `kobo number` runs get different numbers:
  `TestReserveRace`, `TestReserveNumberRetries`
- [x] A deleted branch's number is not handed out again:
  `TestReserveDeletedBranch`
- [x] `kobo number` pushes only `specs-index`: `TestReserve`
- [x] A missing `specs-index` is created with every number in use:
  `TestReserve`
- [x] `kobo number` creates a draft card `NNNN · <slug>` in Planning
  with Spec, Branch and Start date: `cmd/kobo/number.go:61`,
  `TestSyncCardWithoutSpecFolder`, `TestSyncCardCreates`
- [x] Each phase moves the card, with a fake-board test for every row:
  `TestSyncCardEachPhase`
- [x] A sync with no change writes nothing: `TestSyncCardCreates`,
  `TestSync`
- [x] A Pull request card without a worktree moves to Done with its
  Merged date: `TestSyncMerged`
- [x] `kobo new --card` with one, none or two matches: `TestRunNewCard`,
  `TestRunNewCardNoMatch`. Filling the kept card at `kobo number`
  holds by reading `TrySyncCard`, since there is no test for it
- [x] Missing or failing `gh` gives a warning and every command
  finishes: `TestBoardClientNoGH`, `TestSyncBoardWarnsWhenGHFails`,
  `TestStatusSyncsBoardAndSurvivesFailure`, `TestSyncCardWarns`
- [x] `ParseResult` reads cost and models of the 0038 result:
  `TestClaudeCodeParseResult`
- [x] A run that opens a pull request, and a run that fails, commit
  `usage.json` with every job and the notes: `TestPRBeforePush`,
  `TestCommitUsageOnFailure`, `TestCommitUsage`
- [x] Models prints `Opus 5.5 64% · Sonnet 5.5 36%`: `TestModelsText`
- [x] `kobo board add 0043 --dry-run` prints a Done card with its merge
  date and writes nothing: `TestBoardAddDryRun` with a fake history.
  The real 0043 says `status: Implementing`, which maps to Done
- [x] `kobo board add` archives a withdrawn spec's card, and a sync
  after a withdrawal archives it: `TestBoardAddWithdrawn`,
  `TestWantedCard`, `TestSync`
- [x] No test writes to the real board: `board.GH` tests and
  `cmd/kobo` tests put a fake `gh` on `PATH` or use `boardtest.Fake`

## Out of Scope Verified

- Confirmed: no /stats page or chart of `usage.json` was built. No
  `web/` template or handler is in the diff
- Confirmed: the planning session's tokens are not counted. Only
  `jobs.jsonl` feeds `ComputeUsage`, and a note says so
- Confirmed: no card is made for work without a spec number.
  `wantedFor` returns no card for an unnumbered branch, and
  `kobo board add` requires `specs/NNNN-*/spec.md` on main
- Confirmed: no new Go dependency, since `go.mod` and `go.sum` are not
  in the diff. No code creates board fields, options or views

## Issues Found

- Req 13: `kobo status` says nothing for a numbered work item in
  planning that has no card (`internal/factory/card.go:133-137`,
  asserted by `internal/factory/card_test.go:93-99`). The spec asks for
  the `kobo board add NNNN` hint for every numbered work item without a
  card
- Commit `ffabc17` claims a planning item "gets its card at kobo
  approve". `cmd/kobo/approve.go:46` syncs with `create=false`, so
  approval never creates a card. The claim does not hold
- `make ci` passed with every check ok

## Beyond the Spec

- `TrySyncCard` stays silent for planning items without a card, the
  cause of the failure above: not checked. Suggest: drop it, or add it
  to the spec
- Seed lines of a new `specs-index` name the spec folder when no branch
  has the number, and carry today's date: not checked. Suggest: add to
  the spec
- The `usage.json` note "Eval jobs count in tokens but not in
  cost_usd" (`internal/factory/usage.go`): not checked. Suggest:
  accept, or add to the spec
- `ModelsText` falls back to token shares when no model has a cost:
  not checked. Suggest: accept
- `SyncCard` takes an flock on `card.lock` in the state folder: not
  checked. Suggest: accept
- New cards get the body `Spec folder: <dir>`: not checked. Suggest:
  add to the spec or accept
- `board.Sync` restores an archived card when the wanted card is not
  archived: not checked. Suggest: accept
- The Start date falls back to the commit that added `spec.md` when
  `spec-numbers.txt` has no line for the number (`wantedFor`): not
  checked. Suggest: accept
- A failed run that had passed verification records the usage commit
  as verified (`cmd/kobo/run.go`, `fail` closure): not checked.
  Suggest: accept
- `settings.Load` refuses an owner without a number, a number without
  an owner, and a negative number: not checked. Suggest: accept
- `kobo board add` drops the Branch field when no pull request is
  found: not checked. Suggest: add to the spec
- `kobo new --card` rejects archived Backlog cards: not checked.
  Suggest: accept
- Diagram updates in `web/docs/architecture/kobo/number.svg` and
  `path.svg`, the edit to `web/docs/contributing/conventions.md`, the
  changelog fragment `.changes/0047-kobo-board.md` and the `kobo-plan`
  CHANGELOG entry: not checked. Suggest: accept
- The round 1 and round 2 `review-report.md` and
  `validation-report.md`, and the `notes/` and `brief.md` files, are
  committed in the spec folder: not checked. Suggest: accept

Result: 1 of 41 checked items failed: req 13's `kobo board add` hint is
missing for numbered planning items without a card.
Every other requirement and acceptance criterion holds, and `make ci` passed.
