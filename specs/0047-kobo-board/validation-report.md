# Validation: Spec Numbers from a Branch, and a Board That kobo Keeps

## Requirements Check

### Spec numbers

- [x] Req 1, `specs-index` holds only `spec-numbers.txt`, with no shared
  history and lines of the form `NNNN <branch> <date>`: verified by
  `numbersCommit` (`internal/factory/number.go`). It builds a tree with
  only that file, and the first commit has no parent. `numberEntry.String`
  and `numberLine` give the format. `TestReserve` checks the line
  `0005 feature/0005-demo 20…`. See Issues for the seeded lines
- [x] Req 2, reserve highest + 1 in a new commit on top of
  `origin/specs-index`, pushed as the GitHub App, with no checkout:
  verified by `ReserveNumber` and `readNumbers`. They use `hash-object`,
  `mktree` and `commit-tree` with `-p <tracking tip>`, and push
  `commit:refs/heads/specs-index`. `cmd/kobo/number.go` passes a
  `PushFunc` that pushes with `app.Push`
- [x] Req 3, a refused push because the branch moved leads to a fetch
  and the next number, up to 5 times: verified by the `numberTries = 5`
  loop. It checks `ls-remote` against the parent and fetches again in
  `readNumbers`. `TestReserveNumberRetries` and `TestReserveRace` test it
- [x] Req 4, no number is reused and no line is removed: verified by
  reading. Entries are only appended. `TestReserveDeletedBranch` tests it
- [x] Req 5, rename to `<type>/NNNN-<slug>` after the push, no push of
  the work branch, and a numbered branch keeps its number: verified by
  `Reserve`. `TestReserve` checks that origin has no work branch and
  that a second Reserve keeps 5. `TestReserveFailedPush` covers a failed
  push
- [x] Req 6, create `specs-index` with every number in use plus the
  new one: verified by `readNumbers` (`ls-remote` empty → `scanNumbers`).
  `TestReserve` checks the seeded `0004`
- [x] Req 7, the scan of every branch is used only for seeding:
  verified by grep. `scanNumbers` is called only from `readNumbers`'
  missing-branch path and from `NextNumber`. `NextNumber` has no
  non-test caller

### The board

- [x] Req 8, `factory.board` with owner and number, and boards left
  alone without it: verified by `internal/settings/settings.go`
  (`Factory.Board`, `ErrNoBoard`), `openkata.yaml` and `boardClient`
  (`cmd/kobo/board_client.go`), which returns nil. Tested by
  `TestBoardClientUnset` and `TestSyncBoardWithoutBoardRunsNoGH`
- [x] Req 9, `gh` on the host only, never the App or a VM: verified by
  `internal/board/gh.go`, which runs `gh api graphql`. All callers are
  host commands (`number`, `approve`, `run` OnSave, `status`, `board`,
  `new`)
- [x] Req 10, one draft card titled `NNNN · <title>`, or `NNNN · <slug>`
  before the spec has a title, found by Spec: verified by `WantedCard`
  and `wantedFor`, which fall back to a spec made from the branch,
  `GH.Create` (`addProjectV2DraftIssue`) and `board.Find`. Tested by
  `TestWantedCardStatuses`, `TestSyncCardWithoutSpecFolder` and
  `TestSyncCardFindsBySpecWhenFileMissing`
- [x] Req 11, the Status table: verified by `cardStatus` in
  `internal/factory/card.go`. A closed pull request now gives `failed`
  in `phase()` (`internal/factory/status.go`). `TestWantedCardStatuses`
  and `TestSyncCardEachPhase` cover every row with a fake board
- [x] Req 12, the fields Spec, Branch, Depth, Start date, Pull request
  (URL), Merged (day), Tokens, Token cost (USD) and Models: verified by
  `WantedCard`. Start date comes from `reservedOn`, the date on
  `specs-index`. `TestWantedCard` and `TestWantedCardRoundsCost` test it
- [x] Req 13, only `kobo number` and `kobo board add` create cards.
  Approve, each saved run stage and status update the card. Only
  differing fields are written, and status prints a hint when there is
  no card: verified by `syncBoard(…, true)` only in `number.go` and
  `TrySyncCard(…, true)` in `boardAdd`. `approve.go:46` and `run.go:131`
  (`OnSave`) pass false, and so does `syncItems`. `board.Sync` writes
  only what differs. Tested by `TestSync`, `TestSyncCardCreates` (second
  sync, zero writes) and `TestSyncCardNoCard`
- [x] Req 14, status reads the Pull request cards, including those with
  no worktree, and moves them to Done with Merged, or to Failed when
  closed. `--watch` redraws every 10 s and syncs at most once a minute:
  verified by `SyncMerged` and `syncItems`, `watchInterval` and
  `boardInterval` in `cmd/kobo/status.go`. `TestSyncMerged` tests it
- [x] Req 15, a withdrawn spec's card is archived and keeps its fields:
  verified by `WantedCard`, which sets `Archived` and clears Status
  without clearing fields, and by `board.Sync` → `Archive`. Tested by
  `TestWantedCardStatuses` and `TestBoardAddWithdrawn`
- [x] Req 16, an unreachable board, a missing `gh` or a missing field is
  a warning that stops nothing: verified by `SyncCard`, which turns
  every error into one `warning: board:` line, by `boardClient` when
  `gh` is missing, and by `meta.field`, whose error becomes a warning.
  Tested by `TestBoardClientNoGH`, `TestSyncBoardWarnsWhenGHFails`,
  `TestStatusSyncsBoardAndSurvivesFailure` and `TestSyncCardWarns`

### Starting from a Backlog card

- [x] Req 17, `kobo new --card` matches Backlog titles without regard to
  case. With one match it uses title + body as the idea and the title
  as the slug unless `--slug`. With none or several it lists the cards
  and stops: verified by `FindCards`, `CardIdea` and `pickCard`
  (`cmd/kobo/new.go`). Tested by `TestRunNewCard` and
  `TestRunNewCardNoMatch`
- [x] Req 18, the card ID is kept in the state folder, and `kobo number`
  fills that card without making another: verified by `KeepCard`. It
  writes `<git-dir>/kobo/card`, which is per worktree and survives the
  rename. `TrySyncCard` reads that ID before it searches or creates.
  This is checked by reading. No test runs `--card` and then a sync
- [x] Req 19, `--card` without `factory.board` is an error: verified by
  `pickCard` and `TestRunNewCardNoBoard`

### Figures

- [x] Req 20, `ParseResult` reads `total_cost_usd` and the tokens and
  cost of each model, and `jobs.jsonl` keeps them: verified by
  `internal/sandbox/harness_claude.go`, `Job` in `state.go` and
  `vm.go`. `TestClaudeCodeParseResult` uses
  `internal/sandbox/testdata/claude-p-result.json`, which is
  byte-identical to `specs/0038-kobo/notes/claude-p-result.json`
- [x] Req 21, `usage.json` covers every job, is written after the PR
  writer's job and before the push, and is committed, also on failure.
  It has the totals, the splits by model and role, and the notes on list
  prices and planning: verified by `ComputeUsage`, `CommitUsage`,
  `PullRequest.BeforePush` (`internal/factory/pr.go`, before
  `GitHub.Push`), `openPR` and `fail` in `cmd/kobo/run.go`. Tested by
  `TestPRBeforePush`, `TestCommitUsageOnFailure`, `TestCommitUsage` and
  `TestUsageTotals`
- [x] Req 22, Tokens is the sum of four kinds, cost is rounded to cents,
  and Models gives each share, largest first, in whole percents: verified
  by `UsageTokens.Sum`, `math.Round(cost*100)/100` and `ModelsText`.
  `TestModelsText` and `TestWantedCardRoundsCost` test it

### History

- [x] Req 23, `kobo board add <NNNN>`: a worktree item follows its work
  item. An old spec gets Spec, Branch, Depth, Status from the
  frontmatter (Done/Implementing → Done, Draft → Backlog, Withdrawn →
  archived), the pull request from a `<type>/NNNN-*` branch or `--pr`,
  the Start date from the commit that added `spec.md`, Shallow → Quick,
  and the withdrawn reason as the body. It refuses an existing card or
  a missing `spec.md`: verified by `boardAdd` and `gitHistory` in
  `cmd/kobo/board.go`. Tested by `TestBoardAddDone`,
  `TestBoardAddDraftIsBacklog`, `TestBoardAddWithdrawn`,
  `TestBoardAddRefuses` and `TestBoardAddWorktree*`
- [x] Req 24, `--dry-run` prints the card and writes nothing: verified
  by `boardAdd` and `printCard`. Tested by `TestBoardAddDryRun` and
  `TestBoardAddWorktreeDryRun`

### Docs

- [x] Req 25, the Kōbō page explains the numbers branch, the board and
  the figures with what they leave out. The settings section lists
  `factory.board`. `AGENTS.md` and `kobo-plan` say that `kobo number`
  pushes `specs-index`: verified in `web/docs/architecture/kobo.md`
  ("Spec numbers", "The board", "The figures", "The settings"),
  `AGENTS.md:76,160-164` and `.agents/skills/kobo-plan/SKILL.md:42`

### Acceptance criteria and constraints

- [x] Two concurrent reservations get different numbers: verified by
  `TestReserveRace` and `TestReserveNumberRetries`
- [x] A deleted branch's number is not reused: verified by
  `TestReserveDeletedBranch`
- [x] `kobo number` pushes only `specs-index`: verified by `TestReserve`
- [x] Seeding on a remote without `specs-index`: verified by
  `TestReserve`
- [x] `kobo number` creates a Planning draft card with Spec, Branch and
  Start date: verified by `TestSyncCardCreates` and
  `TestSyncCardWithoutSpecFolder`
- [x] Each Status row with a fake board: verified by
  `TestSyncCardEachPhase`
- [x] A sync with nothing changed writes nothing: verified by `TestSync`
  and `TestSyncCardCreates`
- [x] A Pull request card with no worktree moves to Done with Merged:
  verified by `TestSyncMerged`
- [x] `kobo new --card` with one match, no match and two matches:
  verified by `TestRunNewCard*`. That `kobo number` then fills the card
  is checked by reading only (see Issues)
- [x] Missing or failing `gh` gives warnings and commands finish:
  verified by the `board_client_test.go` tests
- [x] `ParseResult` reads cost and models from the 0038 result: verified
  by `TestClaudeCodeParseResult`
- [x] `usage.json` is committed on a PR run and on a failed run:
  verified by `TestPRBeforePush` and `TestCommitUsageOnFailure`
- [x] `Opus 5.5 64% · Sonnet 5.5 36%`: verified by `TestModelsText`
- [x] `kobo board add 0043 --dry-run` prints a Done card with its merge
  date and writes nothing: verified by reading. The dry run prints the
  same card that `TestBoardAddDone` (0043, Done, merged) writes.
  `TestBoardAddDryRun` checks that a dry run makes no writes
- [x] A withdrawn spec is added and archived, and a sync archives a
  withdrawn card: verified by `TestBoardAddWithdrawn` and
  `TestWantedCardStatuses` with `board.Sync`
- [x] No test writes to the real board: verified by reading. Tests use
  `boardtest.Fake` or a fake `gh` on `PATH` (`fakeGH`, `gh_test.go`).
  Test repositories write their own `openkata.yaml`
- [x] No new Go dependencies: `go.mod` and `go.sum` are not in the diff
- [x] `make ci BASE=main` passed every check (`/job/ci.md`)

## Out of Scope Verified

- Confirmed: no /stats page or chart of `usage.json` was built. No
  `web/` template or handler reads it
- Confirmed: the planning session's tokens are not counted.
  `usage.json` notes that they are left out
- Confirmed: no card is made for work without a spec. Cards come only
  from numbered branches or from `specs/NNNN-*` folders
- Confirmed: kobo creates no board fields, options or views. `GH.load`
  only reads their IDs, and a missing one is an error

## Issues Found

- Seeded lines in `spec-numbers.txt` do not match the format in req 1.
  `readNumbers` (`internal/factory/number.go:150-156`) writes
  `0004 specs/0004-other -`: a spec folder instead of a branch when no
  branch has the number, and `-` instead of a date. The spec gives no
  format for numbers whose day is unknown. This is ambiguous, not a
  failure
- `gitHistory.MergedPR` (`cmd/kobo/board.go`) reads only the last 200
  merged pull requests (`--limit 200`). An older spec's pull request
  past that limit is not found, and the card gets no Pull request or
  Merged unless `--pr` is given
- `reservedOn` (`internal/factory/card.go`) runs `git fetch` of
  `specs-index` each time a number's line is missing or dated `-`. For
  seeded numbers, each `kobo status` then makes one fetch per such work
  item
- No test runs `kobo new --card` followed by a sync. The claim that
  `kobo number` fills the kept card and creates no other rests on
  reading `TrySyncCard`
- The withdrawn reason is read only from a paragraph that starts with
  "Withdrawn" (`titleAndReason` in `internal/factory/approve.go`,
  `parseSpec` in `cmd/kobo/board.go`). `AGENTS.md` asks only for "one
  line under the title that gives the date and the reason". Spec 0022
  starts with "Withdrawn", so it works today

## Beyond the Spec

- `phase()` now returns `failed` for a pull request closed without a
  merge (`internal/factory/status.go`). This changes the `kobo status`
  table as well as the card: not checked. Suggest: add to the spec, or
  accept
- `usage.json` has a third note, "Eval jobs count in tokens but not in
  cost_usd", and the Kōbō page repeats it: not checked. Suggest: accept
- A new card's body is `Spec folder: <dir>`, set by `TrySyncCard` and
  `boardAdd`: not checked. Suggest: accept
- `board.GH` gives each `gh` call a 20-second timeout, sets
  `GH_PROMPT_DISABLED=1` and passes no stdin: not checked. Suggest:
  accept
- `settings.Load` refuses an owner without a number, a number without
  an owner and a negative number: not checked. Suggest: accept
- A failed run that had passed verification records the usage commit
  as verified (`fail` in `cmd/kobo/run.go`): not checked. Suggest:
  accept
- `web/docs/architecture/kobo/path.svg`, `number.svg`,
  `web/docs/contributing/conventions.md`, the `kobo-plan` CHANGELOG and
  `.changes/0047-kobo-board.md` were updated: not checked. Suggest:
  accept
- `specs/0047-kobo-board/usage.json`, `review-report.md`,
  `validation-report.md`, `brief.md` and `notes/` were committed by the
  factory: not checked. Suggest: accept

All 25 requirements and every acceptance criterion pass, and make ci passed.
Five minor issues remain, none of them a requirement failure.
