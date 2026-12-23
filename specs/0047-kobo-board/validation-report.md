# Validation: Spec Numbers from a Branch, and a Board That kobo Keeps

## Requirements Check

### Spec numbers

- [x] Req 1, `specs-index` holds `spec-numbers.txt` with lines
  `NNNN <branch> <date>` and no shared history: verified by
  `internal/factory/number.go` (`numberEntry.String`, `numbersCommit`
  builds a parentless first commit with only that file),
  `TestReserve`, `TestParseNumbers`
- [x] Req 2, next number is highest + 1, a new commit on
  `origin/specs-index`, pushed as the App, no checkout: verified by
  `ReserveNumber` and `numbersCommit` (hash-object, mktree,
  commit-tree only) in `internal/factory/number.go`, and by the `push`
  closure using `app.Push` in `cmd/kobo/number.go`
- [x] Req 3, a refused push refetches and tries the next number, up
  to 5 times: verified by `numberTries = 5` and the loop in
  `ReserveNumber`, `TestReserveRace`, `TestReserveNumberRetries`
- [x] Req 4, a number is never reused and no line is removed: verified
  by `ReserveNumber`, which only appends, and `TestReserveDeletedBranch`
- [x] Req 5, rename after the push, no push of the work branch, a
  numbered branch keeps its number: verified by `Reserve` and
  `TestReserve` (origin has no work branch, and a second call keeps
  0005)
- [x] Req 6, a missing `specs-index` is seeded with every number in use
  and the new one: verified by `readNumbers`, which calls
  `scanNumbers`, and `TestReserve` (seeded 0004, new 0005)
- [x] Req 7, the branch scan is used only to seed: verified by grep.
  `scanNumbers` is called only from `readNumbers` and from
  `NextNumber`, which no non-test code calls

### The board

- [x] Req 8, `factory.board` with owner and number, no board without
  it: verified by `internal/settings/settings.go` (`Factory.Board`,
  `ErrNoBoard`), `openkata.yaml`, and `boardClient` in
  `cmd/kobo/board_client.go`, which returns nil when unset.
  `TestBoardClientUnset`, `TestSyncBoardWithoutBoardRunsNoGH`
- [x] Req 9, `gh` on the host only, never the App or a VM: verified by
  `internal/board/gh.go` (`gh api graphql`). The callers are host
  commands: number, approve, status, board, new, and `run.OnSave` on
  the host
- [x] Req 10, one draft card titled `NNNN · <title>`, or the slug, found
  by its Spec field: verified by `WantedCard` and `syncCard` in
  `internal/factory/card.go`, `board.Find`, and
  `TestSyncCardFindsBySpecWhenFileMissing`, `TestWantedCardStatuses`
  (slug title)
- [x] Req 11, Status follows the phase table: verified by `cardStatus`
  in `internal/factory/card.go` and `TestWantedCardStatuses`, which
  covers all 8 phases
- [x] Req 12, fields Spec, Branch, Depth, Start date (the day it was
  reserved), Pull request URL, Merged day, Tokens, Token cost, Models:
  verified by `WantedCard`, `reservedOn` and `TestWantedCard`
- [ ] Req 13, "Only `kobo number` and `kobo board add` create a card":
  FAILED. `cmd/kobo/number.go:58` calls `syncBoard(cwd, false, stderr)`,
  so `kobo number` never creates a card. `cmd/kobo/approve.go:47`
  calls `syncBoard(cwd, true, stderr)`, so `kobo approve` creates
  cards, which the spec does not allow. `web/docs/architecture/kobo.md`
  (section "The board") documents this, which also contradicts the
  spec. Commit 9ac9838 says it moved card creation to approve on
  purpose, because the spec folder does not exist at number time.
  `wantedFor` in `internal/factory/card.go` already handles that case,
  and `TestSyncCardWithoutSpecFolder` passes with `create=true`. The
  rest of req 13 is met: run syncs on each `Save` through `OnSave`
  (`cmd/kobo/run.go:131`), status syncs each item, `board.Sync` writes
  only fields that differ (`TestSyncCardCreates`, second sync), and a
  missing card prints `run kobo board add NNNN` (`TestSyncCardNoCard`)
- [x] Req 14, status reads the Pull request cards, moves merged ones to
  Done with the date and closed ones to Failed, and `--watch` syncs at
  most once a minute: verified by `SyncMerged` in
  `internal/factory/card.go`, `TestSyncMerged`, and `boardInterval` in
  `cmd/kobo/status.go`
- [x] Req 15, a withdrawn spec's card is archived on the next sync, and
  its fields stay: verified by `WantedCard` (`Archived` set, Status
  left alone), the archive step of `board.Sync`, and `board_test.go`
  line 76
- [x] Req 16, an unreachable board, a missing `gh` or a missing field
  is a warning: verified by `SyncCard`, which turns each error into a
  warning line, `boardClient` (gh missing), `TestSyncCardWarns`,
  `TestBoardClientNoGH`, `TestSyncBoardWarnsWhenGHFails`, `TestGHMissing`

### Starting from a Backlog card

- [x] Req 17, `--card` matches Backlog titles ignoring case, takes the
  title and body, slugs from the title, and lists and stops when there
  are none or several: verified by `FindCards` and `CardIdea` in
  `internal/factory/workitem.go`, `pickCard` in `cmd/kobo/new.go`,
  `TestRunNewCard`, `TestRunNewCardNoMatch`
- [x] Req 18, the card ID is kept in the state folder, and `kobo
  number` fills that card without creating another: verified by
  `KeepCard`. `syncCard` reads the `card` file first, so a sync with
  `create=false` from number updates it, and the planning phase maps
  to Planning
- [x] Req 19, `--card` without `factory.board` stops with an error:
  verified by `pickCard` and `TestRunNewCardNoBoard`

### Figures

- [x] Req 20, `ParseResult` reads `total_cost_usd` and `modelUsage`,
  and `jobs.jsonl` keeps them: verified by
  `internal/sandbox/harness_claude.go`, `TestClaudeCodeParseResult`
  (testdata `claude-p-result.json`), the `Job.Cost` and `Job.Models`
  fields, and `TestVMRunLogsCostAndModels`
- [x] Req 21, `usage.json` comes from every job, is written and
  committed after the PR writer and before the push, is committed on
  failure too, holds the totals by model and role, and has the notes:
  verified by `ComputeUsage`, `CommitUsage` and `usageNotes` in
  `internal/factory/usage.go`, `PullRequest.BeforePush` in
  `internal/factory/pr.go`, the `fail` closure in `cmd/kobo/run.go`,
  `TestPRBeforePush`, `TestCommitUsageOnFailure`, `TestCommitUsage`
- [x] Req 22, Tokens is the sum of the four kinds, cost is rounded to
  cents, and Models reads `Opus 5.5 64% · Sonnet 5.5 36%`: verified by
  `UsageTokens.Sum`, `WantedCard`, `TestWantedCardRoundsCost`,
  `TestModelsText`

### History

- [x] Req 23, `kobo board add NNNN`. A worktree's item follows the
  work item. An old spec gets Status from its frontmatter (Done or
  Implementing → Done, Draft → Backlog, Withdrawn → archived with the
  reason as body), the PR from a `<type>/NNNN-*` branch or `--pr`, the
  Start date from the commit that added `spec.md`, and Shallow shows
  as Quick. The command refuses an existing card or a missing
  `spec.md`. Verified by `boardAdd` and `gitHistory` in
  `cmd/kobo/board.go`, `TestBoardAddDone`, `TestBoardAddDraftIsBacklog`,
  `TestBoardAddWithdrawn`, `TestBoardAddRefuses`
- [x] Req 24, `--dry-run` prints the card and writes nothing: verified
  by `boardAdd` (both branches) and `TestBoardAddDryRun`

### Docs

- [x] Req 25, the Kōbō page explains the numbers branch, the board and
  the figures and what they leave out, the settings list
  `factory.board`, and AGENTS.md and `kobo-plan` say `kobo number`
  pushes `specs-index`: verified by `web/docs/architecture/kobo.md`
  (sections "The board" and "The figures", and the settings block with
  `board:`), `AGENTS.md:76,160-164`, `.agents/skills/kobo-plan/SKILL.md:42`

### Acceptance criteria

- [x] Two concurrent `kobo number` runs get two numbers: `TestReserveRace`
- [x] A number whose branch was deleted is not handed out again:
  `TestReserveDeletedBranch`
- [x] `kobo number` pushes only `specs-index`: `TestReserve`
- [x] Without `specs-index`, it is created with every number in use:
  `TestReserve`
- [ ] With `factory.board` set, `kobo number` creates a draft card in
  Planning with Spec, Branch and Start date: FAILED. `kobo number`
  syncs with `create=false` (`cmd/kobo/number.go:58`), so it prints
  "no card for NNNN: run kobo board add NNNN" and creates nothing. See
  req 13
- [ ] Each phase of the table moves the card, with a fake-board test
  for every row: FAILED. `TestWantedCardStatuses` checks the mapping
  through `WantedCard` alone, with no fake board. No test syncs a card
  through each phase on `boardtest.Fake`. Commit 6d3499e says "Not
  done: a fake-board test for each phase row."
- [x] A sync that finds nothing changed writes nothing:
  `TestSyncCardCreates` (second sync) and `TestSync`
- [x] A Pull request card with no worktree moves to Done with its
  Merged date: `TestSyncMerged`
- [x] `kobo new --card` with one, none or two matches, and number then
  fills that card: `TestRunNewCard`, `TestRunNewCardNoMatch`, and the
  `syncCard` code path that reads the card file
- [x] With `gh` missing or failing, commands finish with a warning:
  `TestBoardClientNoGH`, `TestSyncBoardWarnsWhenGHFails`,
  `TestStatusSyncsBoardAndSurvivesFailure`
- [x] `ParseResult` reads cost and models from the claude-p result:
  `TestClaudeCodeParseResult`
- [x] usage.json is committed for a PR and for a failed run, with the
  PR writer and the notes: `TestPRBeforePush`, `TestCommitUsageOnFailure`
- [x] Models reads `Opus 5.5 64% · Sonnet 5.5 36%`: `TestModelsText`
- [x] `kobo board add 0043 --dry-run` prints a Done card with its merge
  date and writes nothing: the code path is `boardAdd` with
  `Implementing` mapped to Done and `MergedPR`. `TestBoardAddDone`
  covers 0043 as Done with its merge date, and `TestBoardAddDryRun`
  covers no writes
- [x] `kobo board add` on a withdrawn spec archives the card, and so
  does a sync after a withdrawal: `TestBoardAddWithdrawn`,
  `TestWantedCardStatuses`, and the archive case in `board_test.go`
- [x] No test writes to the real board: the tests use
  `boardtest.Fake`, a fake `gh` script on PATH, or `fakeHistory`

## Out of Scope Verified

- Confirmed: no /stats page chart of `usage.json` was built. The diff
  has no change under `web/` other than docs
- Confirmed: the planning session's tokens are not counted. Only VM
  jobs in `jobs.jsonl` are summed, and a note says so
- Confirmed: no cards are made for work that has no spec. `kobo board
  add` refuses a folder without `spec.md`, and `SyncCard` makes no card
  for a branch without a number

## Issues Found

- `kobo number` does not create the card, and `kobo approve` does,
  against req 13 and its acceptance criterion: `cmd/kobo/number.go:58`
  (`create=false`) and `cmd/kobo/approve.go:47` (`create=true`). The
  Kōbō page, `web/docs/architecture/kobo.md` section "The board",
  documents the approve behaviour, so it contradicts the spec too
- The acceptance criterion's fake-board test for each phase row is
  missing. Only the `WantedCard` mapping is tested:
  `internal/factory/card_test.go:42`
- `make ci` passed with every check ok

## Beyond the Spec

- The `usage.json` note "Eval jobs count in tokens but not in
  cost_usd", in `internal/factory/usage.go`: not checked. Suggest:
  accept, or add to the spec
- `ModelsText` falls back to token shares when no model has a cost:
  not checked. Suggest: accept
- `SyncCard` takes an flock on `card.lock` in the state folder: not
  checked. Suggest: accept
- New cards get the body `Spec folder: <dir>`: not checked. Suggest:
  add to the spec or accept
- `board.Sync` restores an archived card when the wanted card is not
  archived: not checked. Suggest: accept, or add to the spec
- A failed run that had passed verification records the usage commit
  as verified (`cmd/kobo/run.go`, `fail` closure): not checked.
  Suggest: accept
- `settings.Load` refuses an owner without a number, a number without
  an owner, and a negative number: not checked. Suggest: accept
- `kobo board add` drops the Branch field when no merged pull request
  is found: not checked. Suggest: add to the spec
- Diagram updates in `web/docs/architecture/kobo/number.svg` and
  `path.svg`, the edit to `web/docs/contributing/conventions.md`, the
  changelog fragment `.changes/0047-kobo-board.md`, and the `kobo-plan`
  CHANGELOG entry: not checked. Suggest: accept
- `specs/0047-kobo-board/review-report.md` and `validation-report.md`
  from round 1 are committed in the spec folder: not checked. Suggest:
  accept

Result: 2 of the 41 checked items failed. `kobo number` does not
create the card (approve does), and the per-phase fake-board test is
missing. Every other requirement and acceptance criterion is met, and
`make ci` passed.
