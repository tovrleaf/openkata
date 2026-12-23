# Validation: Spec Numbers from a Branch, and a Board That kobo Keeps

## Requirements Check

### Spec numbers

- [x] Req 1, `specs-index` holds only `spec-numbers.txt`, one
  `NNNN <branch> <date>` line per number, with no history shared with
  main: verified by `numberEntry.String` and `numbersCommit` in
  `internal/factory/number.go` (a one-file tree, and a root commit when
  there is no parent), and by `TestParseNumbers`
- [x] Req 2, the next number is one more than the highest in the file.
  It is added in a new commit on `origin/specs-index` and pushed as the
  GitHub App, with no checkout: verified by `ReserveNumber` and
  `numbersCommit` (only `hash-object`, `mktree` and `commit-tree`), by
  `cmd/kobo/number.go` (the push goes through `app.Push`) and by
  `TestReserve`
- [x] Req 3, a refused push fetches and tries the next number, up to 5
  times: verified by `numberTries = 5` and the loop in `ReserveNumber`,
  which reads the branch again when the remote tip moved. Covered by
  `TestReserveRace`, `TestReserveNumberRetries` and
  `TestReserveFailedPush`
- [x] Req 4, a number is never reused and no line is removed: entries
  are only appended in `ReserveNumber`. Covered by
  `TestReserveDeletedBranch`
- [x] Req 5, the branch is renamed after the push succeeds, and the work
  branch is not pushed. A numbered branch keeps its number: verified by
  `Reserve` (`git branch -m` after `ReserveNumber`, with no other push)
  and `TestReserve`
- [x] Req 6, a missing `specs-index` is created with every number in use
  and the new one: verified by `readNumbers` (an empty `ls-remote`, then
  `scanNumbers`) and `TestReserve`. Seeded lines carry `-` for the date,
  since the day is unknown
- [x] Req 7, the branch scan is used only to seed the file: the only
  non-test caller of `scanNumbers` is `readNumbers`. `NextNumber` has no
  caller outside tests

### The board

- [x] Req 8, `factory.board` names the owner and number, and without it
  kobo leaves boards alone: verified by `internal/settings/settings.go`,
  `boardClient` in `cmd/kobo/board_client.go` (returns nil),
  `openkata.yaml`, `TestBoard`, `TestBoardClientUnset` and
  `TestSyncBoardWithoutBoardRunsNoGH`
- [x] Req 9, the board is read and written with `gh` on the host, never
  through the app or a VM: verified by `internal/board/gh.go`
  (`gh api graphql`). The board client is built only in `cmd/kobo`
  host commands
- [x] Req 10, one draft card per work item, titled `NNNN · <title>` or
  `NNNN · <slug>`, found by its Spec field: verified by `WantedCard`,
  `wantedFor` and `TrySyncCard` in `internal/factory/card.go`,
  `board.Find`, `GH.Create` (`addProjectV2DraftIssue`) and
  `TestSyncCardWithoutSpecFolder`
- [x] Req 11, the Status follows the phase table: verified by
  `cardStatus` in `card.go` and `TestSyncCardEachPhase`, which uses a
  fake board and covers every row
- [x] Req 12, kobo fills Spec, Branch, Depth, Start date, Pull request,
  Merged, Tokens, Token cost (USD) and Models: verified by `WantedCard`.
  Start date comes from `reservedOn`, and Merged comes from
  `PR.MergedAt`, which `GH.PRFor` now reads (`TestGHPRForReadsMergedAt`)
- [x] Req 13, only `kobo number` and `kobo board add` create a card.
  Approve, each `kobo run` save and `kobo status` update it, writing
  only what differs. A numbered item with no card gets the
  `kobo board add NNNN` hint: verified by `create=true` only in
  `cmd/kobo/number.go` and `boardAdd`, and `create=false` in
  `approve.go`, `run.go` (`run.OnSave`) and `status.go`. Also by
  `board.Sync`, `TestSync`, `TestSyncCardCreates`, `TestSyncCardNoCard`
  and `TestSaveCallsOnSave`
- [x] Req 14, `kobo status` reads the cards in Pull request, including
  those with no worktree. A merged one moves to Done with its date and a
  closed one to Failed. `--watch` redraws every 10 s and syncs at most
  once a minute: verified by `SyncMerged`, `syncItems`, `watchInterval`
  and `boardInterval` in `cmd/kobo/status.go`, and by `TestSyncMerged`
- [x] Req 15, the next sync after a spec is withdrawn archives its card
  and keeps its fields: verified by `WantedCard` (`Archived`, with the
  Status left alone), `board.Sync` (`Archive`, with no field cleared),
  `TestWantedCardStatuses` and `TestBoardAddWithdrawn`
- [x] Req 16, an unreachable board, a missing `gh` or a missing field
  gives a warning and stops nothing: verified by `SyncCard` (one warning
  line), `boardClient` (warns when `gh` is missing), `meta.field` (error
  for an unknown field), a 20 s `gh` timeout, `TestSyncCardWarns`,
  `TestBoardClientNoGH`, `TestStatusSyncsBoardAndSurvivesFailure`,
  `TestSyncBoardWarnsWhenGHFails`, `TestGHMissing` and `TestGHTimeout`

### Starting from a Backlog card

- [x] Req 17, `kobo new --card` finds Backlog cards whose title holds
  the words, ignoring case. With one match it uses the title and body
  as the idea and the title as the slug unless `--slug` is given. With
  none or several it lists them and stops: verified by `FindCards` and
  `CardIdea` in `internal/factory/workitem.go`, `pickCard` in
  `cmd/kobo/new.go`, `TestFindCards`, `TestRunNewCard` and
  `TestRunNewCardNoMatch`
- [x] Req 18, the card ID is kept in the state folder, and
  `kobo number` fills that card and moves it to Planning without making
  another: verified by `KeepCard` and by reading `TrySyncCard`. With an
  ID in the `card` file it skips the lookup and `Create`, and syncs that
  item to the wanted card (Status Planning). No test runs this
  `kobo new --card`-then-sync path end to end
- [x] Req 19, `--card` without `factory.board` stops with an error that
  says so: verified by `pickCard` and `TestRunNewCardNoBoard`

### Figures

- [ ] Req 20, each line of `jobs.jsonl` keeps the cost and the models:
  FAILED: `ParseResult` reads `total_cost_usd` and `modelUsage`
  (`internal/sandbox/harness_claude.go:72-111`, `TestClaudeCodeParseResult`
  on the `specs/0038-kobo/notes/claude-p-result.json` result), and the
  builder, verifier, reviewer and PR writer jobs keep it
  (`internal/factory/vm.go:133-134`). But the eval-agent jobs that
  `kobo run` adds to `jobs.jsonl` drop it. `internal/evals/runner.go:202-206`
  copies only `parsed.Tokens` into `JobLog`, which has no cost or model
  fields (`internal/evals/joblog.go:12-19`). `evalLog` in
  `cmd/kobo/run.go` writes a `factory.Job` with no `Cost` or `Models`.
  So `usage.json`, the Token cost and the Models on the card all leave
  out the cost of every eval agent job. The code documents this as a
  third note in `usage.json` (`internal/factory/usage.go`,
  `usageNotes`) and in `web/docs/architecture/kobo.md`. The spec does
  not allow that exception
- [x] Req 21, `kobo run` writes `usage.json` from every job in
  `jobs.jsonl`, after the PR writer's job and before the push, and
  commits it. A failed run commits it too. It holds the jobs, time,
  tokens by kind, cost, per-model and per-role figures, and the two
  notes: verified by `ComputeUsage` and `CommitUsage` in
  `internal/factory/usage.go`, `PullRequest.BeforePush` in
  `internal/factory/pr.go:98-102`, `failRun` and `commitUsage` in
  `cmd/kobo/run.go`, `TestUsageTotals`, `TestCommitUsage`,
  `TestPRBeforePush`, `TestCommitUsageOnFailure` and
  `TestFailRunKeepsVerified`. The cost total inherits the eval-job gap
  of req 20
- [x] Req 22, Tokens is the sum of the four kinds, the cost is rounded
  to cents, and Models gives each model's share, largest first, in whole
  percents: verified by `UsageTokens.Sum`, `WantedCard`, `ModelsText`,
  `TestModelsText` (`Opus 5.5 64% · Sonnet 5.5 36%`) and
  `TestWantedCardRoundsCost`

### History

- [x] Req 23, `kobo board add NNNN` adds one card. With a worktree it
  follows that work item. Otherwise the Status comes from the
  frontmatter on main (Done or Implementing to Done, Draft to Backlog,
  Withdrawn to no Status and archived). The Pull request and Merged
  come from the merged `<type>/NNNN-*` pull request or `--pr`. The
  Start date is the commit that added `spec.md`, Shallow shows as Quick,
  and a withdrawn card's body is the reason. It refuses a spec with a
  card and a folder without `spec.md`: verified by `boardAdd`,
  `parseSpec` and `gitHistory` in `cmd/kobo/board.go`, and by
  `TestBoardAddDone`, `TestBoardAddDraftIsBacklog`,
  `TestBoardAddWithdrawn`, `TestBoardAddRefuses`,
  `TestBoardAddWorktreeAdds` and `TestBoardAddFlagAfterNumber`
- [x] Req 24, `--dry-run` prints the card and writes nothing: verified
  by `printCard` and the `dry` branches of `boardAdd`,
  `TestBoardAddDryRun` (no writes) and `TestBoardAddWorktreeDryRun`

### Docs

- [x] Req 25, `web/docs/architecture/kobo.md` explains `specs-index`,
  the board and the figures with what they leave out. Its settings
  section lists `factory.board`. `AGENTS.md` and
  `.agents/skills/kobo-plan/SKILL.md` say that `kobo number` pushes
  `specs-index`: verified by reading those files

### Acceptance criteria

- [x] Two concurrent `kobo number` runs get different numbers and the
  file lists both: `TestReserveRace`, `TestReserveNumberRetries`
- [x] A number whose branch was deleted is not handed out again:
  `TestReserveDeletedBranch`
- [x] `kobo number` pushes `specs-index` and nothing else: `Reserve`
  and `TestReserve`
- [x] A remote without `specs-index` gets it with every number in use
  and the new one: `TestReserve`
- [x] With `factory.board` set, `kobo number` makes a draft card
  `NNNN · <slug>` in Planning with Spec, Branch and Start date:
  `TestSyncCardWithoutSpecFolder`, `TestSyncCardCreates`
- [x] Every phase of the req 11 table, with a fake board:
  `TestSyncCardEachPhase`
- [x] A sync with nothing changed writes nothing: `TestSync`,
  `TestSyncCardCreates`
- [x] A Pull request card with no worktree moves to Done with its
  Merged date: `TestSyncMerged`
- [x] `kobo new --card` with one match, no match and two matches:
  `TestRunNewCard`, `TestRunNewCardNoMatch`, `TestRunNewCardNoBoard`.
  Filling the kept card was checked by reading (req 18)
- [x] With `gh` missing or failing, every command finishes with a
  warning: `TestBoardClientNoGH`, `TestSyncBoardWarnsWhenGHFails`,
  `TestStatusSyncsBoardAndSurvivesFailure`, `TestGHMissing`
- [x] `ParseResult` reads the cost and models of
  `claude-p-result.json`: `TestClaudeCodeParseResult`, with a testdata
  file identical to `specs/0038-kobo/notes/claude-p-result.json`
- [x] A run that opens a pull request commits `usage.json`, and so does
  a failed run: `TestPRBeforePush`, `TestCommitUsageOnFailure`
- [x] Models prints `Opus 5.5 64% · Sonnet 5.5 36%`: `TestModelsText`
- [x] `kobo board add 0043 --dry-run` prints a Done card with its merge
  date and writes nothing: `TestBoardAddDone`, `TestBoardAddDryRun` and
  `TestBoardAddFlagAfterNumber`, all with a fake history
- [x] A withdrawn spec's card is added and archived, and a sync after a
  withdrawal archives it: `TestBoardAddWithdrawn`,
  `TestWantedCardStatuses`
- [x] No test writes to the real board: tests use
  `internal/board/boardtest.Fake` or a fake `gh` on `PATH`
  (`internal/board/gh_test.go`)

## Out of Scope Verified

- Confirmed: no /stats page or chart of `usage.json` was built. The
  diff touches no template or site code
- Confirmed: the planning session's tokens are not counted. `usage.json`
  notes this
- Confirmed: no card is made for work with no spec number. `wantedFor`
  returns no card for a branch without a number

## Issues Found

- `internal/evals/runner.go:202-206` and `cmd/kobo/run.go` (`evalLog`):
  eval-agent jobs lose their cost and models before they reach
  `jobs.jsonl` (req 20)
- `internal/factory/usage.go` (`usageNotes`) adds a third note, "Eval
  jobs count in tokens but not in cost_usd", that the spec does not
  list. It documents the gap above rather than closing it
- No test covers req 18 end to end: a card kept by `kobo new --card`
  that `kobo number`'s sync then fills, with no new card made. The code
  reads correctly
- `make ci BASE=main` passed every check (`/job/ci.md`)

## Beyond the Spec

- `kobo status` now shows a work item whose pull request was closed
  without a merge as failed (`phase` in `internal/factory/status.go`),
  and `itemStatus` keeps the failure text only when there is a run: not
  checked. Suggest: add to the spec
- `TrySyncCard` locks `card.lock` with `flock` and, when the stored ID
  is gone from the board, forgets it and looks the card up again by
  Spec: not checked. Suggest: accept
- `ModelsText` falls back to token shares when no model has a cost: not
  checked. Suggest: accept
- `board.Item.Linked`, which keeps issue and pull request cards out of
  `--card` matches: not checked. Suggest: accept
- `kobo board add` accepts flags after the number, and its help lists
  `--pr`: not checked. Suggest: accept
- The diagrams `web/docs/architecture/kobo/number.svg` and `path.svg`,
  and the line in `web/docs/contributing/conventions.md`: not checked.
  Suggest: accept
- `.changes/0047-kobo-board.md` and the `kobo-plan` CHANGELOG entry:
  not checked. Suggest: accept
- `specs/0047-kobo-board/notes/*`, `review-report.md`,
  `validation-report.md` and `usage.json` from earlier rounds: not
  checked. Suggest: accept

Result: 24 of 25 requirements pass. Every acceptance criterion passes,
and `make ci` is green.
Req 20 fails: eval-agent jobs drop their cost and models, so the run's
cost and Models leave them out.
