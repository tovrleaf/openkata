# Validation: Spec Numbers from a Branch, and a Board That kobo Keeps

## Requirements Check

### Spec numbers

- [x] Req 1, `specs-index` holds `spec-numbers.txt`, one line per
  number as `NNNN <branch> <date>`, with no history shared with main:
  verified by `internal/factory/number.go` (`numberEntry.String`,
  `numbersCommit` makes a root commit when there is no parent) and
  `TestParseNumbers`
- [x] Req 2, the next number is one more than the highest, written in a
  new commit on `origin/specs-index` and pushed as the GitHub App, with
  no checkout: verified by `ReserveNumber` and `numbersCommit`
  (hash-object, mktree, commit-tree only), and by `cmd/kobo/number.go`
  (push through `app.Push`). `TestReserve` covers it
- [x] Req 3, a refused push fetches again and tries the next number, up
  to 5 times: verified by `numberTries = 5` and the loop in
  `ReserveNumber`, which stops early when the remote tip did not move.
  `TestReserveRace`, `TestReserveNumberRetries` and
  `TestReserveFailedPush` cover it
- [x] Req 4, a number is never reused and no line is removed: entries
  are only appended (`number.go` `ReserveNumber`).
  `TestReserveDeletedBranch` covers it
- [x] Req 5, the local branch is renamed after the push, and the work
  branch is not pushed. A numbered branch keeps its number: verified by
  `Reserve` (`git branch -m`, no push call) and `TestReserve`
- [x] Req 6, a missing `specs-index` is created from the old scan plus
  the new number: verified by `readNumbers` (`ls-remote` empty, then
  `scanNumbers`) and `TestReserve`
- [x] Req 7, the scan of every branch is used only for the seed:
  `scanNumbers` is called only from `readNumbers` in its missing-branch
  path. `NextNumber` has no caller outside tests

### The board

- [x] Req 8, `factory.board` names owner and number, and without it
  kobo leaves boards alone: verified by `internal/settings/settings.go`
  (`BoardRef`, `Factory.Board`, `ErrNoBoard`), `cmd/kobo/board_client.go`
  (`boardClient` returns nil), `TestBoard`, `TestBoardClientUnset` and
  `TestSyncBoardWithoutBoardRunsNoGH`
- [x] Req 9, the board is read and written with `gh` on the host only:
  verified by `internal/board/gh.go` (`gh api graphql`). No VM or
  harness code calls the board package
- [x] Req 10, one draft card per work item, titled `NNNN · <title>` or
  `NNNN · <slug>`, found by its Spec field: verified by `WantedCard` and
  `TrySyncCard` in `internal/factory/card.go`, `board.Find`, `GH.Create`
  (`addProjectV2DraftIssue`) and `TestWantedCardStatuses`
- [x] Req 11, Status follows the phase table: verified by `cardStatus`
  in `card.go`, `TestWantedCardStatuses` and `TestSyncCardEachPhase`
  with a fake board. A closed pull request is now `failed`
  (`status.go` `phase`)
- [x] Req 12, fields Spec, Branch, Depth, Start date, Pull request,
  Merged, Tokens, Token cost (USD) and Models: verified by `WantedCard`.
  Start date comes from `reservedOn`, and Merged from `PR.MergedAt`
- [x] Req 13, only `kobo number` and `kobo board add` create cards.
  Approve, each `kobo run` save and `kobo status` update it, writing only
  what differs, and print a hint when there is no card: verified by
  `create=true` only in `cmd/kobo/number.go` and `boardAdd`,
  `create=false` in `approve.go`, `run.go` (`run.OnSave`) and
  `status.go`, and by `board.Sync`. `TestSync`, `TestSyncCardCreates`
  (no writes on the second sync) and `TestSyncCardNoCard` cover it
- [x] Req 14, `kobo status` reads the cards in Pull request, including
  those with no worktree. Merged moves to Done with a date, and closed
  moves to Failed. `--watch` syncs at most once a minute: verified by
  `SyncMerged`, `syncItems`, `boardInterval` in `cmd/kobo/status.go`,
  and `TestSyncMerged`
- [x] Req 15, a withdrawn spec's card is archived on the next sync:
  verified by `WantedCard` (`Archived`), `board.Sync` (`Archive`),
  `TestWantedCardStatuses` and `TestBoardAddWithdrawn`
- [x] Req 16, a board that cannot be reached, a missing `gh` or a
  missing field is a warning: verified by `SyncCard` (warning line),
  `boardClient` (warns when `gh` is missing), `GH.SetField` (an error
  for an unknown field), `TestSyncCardWarns`, `TestBoardClientNoGH`,
  `TestStatusSyncsBoardAndSurvivesFailure`,
  `TestSyncBoardWarnsWhenGHFails` and `TestGHMissing`

### Starting from a Backlog card

- [x] Req 17, `kobo new --card` matches Backlog card titles without
  case. One match gives the idea and the slug, and none or several list
  and stop: verified by `FindCards` in `workitem.go`, `pickCard` in
  `cmd/kobo/new.go`, `TestRunNewCard`, `TestRunNewCardNoMatch` and
  `TestFindCards`
- [x] Req 18, the card ID is kept in the state folder, and
  `kobo number` fills that card and creates no other: verified by
  `KeepCard`, and by `TrySyncCard`, which reads the `card` file before
  it would create one. `Sync` sets the Status to Planning
- [x] Req 19, `--card` without `factory.board` stops with an error:
  verified by `pickCard` and `TestRunNewCardNoBoard`

### Figures

- [x] Req 20, `ParseResult` reads `total_cost_usd` and `modelUsage`, and
  `jobs.jsonl` keeps them: verified by `internal/sandbox/harness_claude.go`,
  `Job.Cost` and `Job.Models` in `state.go`, the `vm.go` record, and
  `TestClaudeCodeParseResult`. Its testdata file is the same JSON as
  `specs/0038-kobo/notes/claude-p-result.json`
- [x] Req 21, `usage.json` is written from every job after the PR
  writer and before the push, and committed, on a failed run too, with
  totals per model and per role and the two notes: verified by
  `CommitUsage` and `ComputeUsage` in `usage.go`, `pr.BeforePush` in
  `run.go`, which `PullRequest.Open` calls before `Push`, the `fail`
  closure in `run.go`, `TestCommitUsage` and `TestCommitUsageOnFailure`
- [x] Req 22, Tokens is the sum of the four kinds, cost is rounded to
  cents, and Models is a largest-first percent split: verified by
  `UsageTokens.Sum`, `WantedCard`, `ModelsText`, `TestModelsText` and
  `TestWantedCardRoundsCost`

### History

- [x] Req 23, `kobo board add <NNNN>` follows the work item when a
  worktree has the number. Otherwise it maps the frontmatter status
  (Done or Implementing to Done, Draft to Backlog, Withdrawn to
  archived), finds the PR by branch or `--pr`, takes the Start date from
  the commit that added `spec.md`, shows Shallow as Quick, and refuses a
  spec with a card or with no `spec.md`: verified by `boardAdd`,
  `parseSpec` and `gitHistory` in `cmd/kobo/board.go`, and by
  `TestBoardAddDone`, `TestBoardAddDraftIsBacklog`,
  `TestBoardAddWithdrawn`, `TestBoardAddRefuses` and the
  `TestBoardAddWorktree*` tests
- [x] Req 24, `--dry-run` prints the card and writes nothing: verified
  by `boardAdd` (`printCard`), `TestBoardAddDryRun` and
  `TestBoardAddWorktreeDryRun`

### Docs

- [x] Req 25, the Kōbō page explains the numbers branch, the board and
  the figures with what they leave out. The settings section lists
  `factory.board`. `AGENTS.md` and the `kobo-plan` skill say
  `kobo number` pushes `specs-index`: verified by
  `web/docs/architecture/kobo.md` ("Spec numbers", "The board", "The
  figures" and the settings YAML), `AGENTS.md:76` and
  `AGENTS.md:160-164`, and `.agents/skills/kobo-plan/SKILL.md:42`

### Acceptance criteria

- [x] Two runs at once get different numbers and the file lists both:
  `TestReserveRace`
- [x] A number whose branch was deleted is not handed out again:
  `TestReserveDeletedBranch`
- [x] `kobo number` pushes only `specs-index`: `Reserve` and
  `TestReserve`
- [x] A remote without `specs-index` gets it seeded: `TestReserve`
  and `readNumbers`
- [x] With a board, `kobo number` creates a draft `NNNN · <slug>` card
  in Planning, with Spec, Branch and Start date: `TestSyncCardCreates`,
  `TestSyncCardWithoutSpecFolder` and `cmd/kobo/number.go` (`syncBoard`
  with `create=true`)
- [x] Every row of the phase table, with a fake board:
  `TestSyncCardEachPhase`
- [x] A sync with no change writes nothing: `TestSync` and
  `TestSyncCardCreates`
- [x] A Pull request card with no worktree moves to Done with its
  Merged date: `TestSyncMerged`
- [x] `kobo new --card` with one, none or two matches, and
  `kobo number` filling that card: `TestRunNewCard`,
  `TestRunNewCardNoMatch` and `TrySyncCard`
- [x] With `gh` missing or failing, every command finishes with a
  warning: the board tests listed under req 16
- [x] `ParseResult` reads the cost and the models of the 0038 result:
  `TestClaudeCodeParseResult`
- [x] `usage.json` is committed on success and on failure, with every
  job and the notes: `TestCommitUsage`, `TestCommitUsageOnFailure` and
  `pr.BeforePush`
- [x] Models prints `Opus 5.5 64% · Sonnet 5.5 36%`: `TestModelsText`
- [ ] `kobo board add 0043 --dry-run` prints a Done card with its merge
  date and writes nothing: FAILED: the command as the criterion writes
  it exits 2 with the usage text. `cmd/kobo/board.go:51` parses with Go's
  `flag` package, which stops at the first argument that is not a flag.
  `--dry-run` after `0043` is then a second positional argument, and
  `fs.NArg() != 1` at `cmd/kobo/board.go:54` rejects it. Reproduced:
  `kobo board add 0043 --dry-run` gives exit 2, and
  `kobo board add --dry-run 0043` gets past parsing. The usage text and
  the Kōbō page put the flags first, but the spec's example does not
  work. No test runs a dry run of a Done spec with a merge date:
  `TestBoardAddDryRun` uses a Draft spec
- [x] `kobo board add` on a withdrawn spec adds the card and archives
  it, and a sync after withdrawal archives it: `TestBoardAddWithdrawn`
  and `TestWantedCardStatuses`
- [x] No test writes to the real board: the tests use
  `internal/board/boardtest.Fake` or a `gh` script put first on `PATH`
  (`cmd/kobo/board_client_test.go` `fakeGH`,
  `internal/board/gh_test.go` `fakeGH`)

## Out of Scope Verified

- Confirmed: no /stats page or chart of `usage.json` was built. The
  diff changes no templ, web handler or stats code
- Confirmed: the planning session's tokens are not counted.
  `ComputeUsage` reads only `jobs.jsonl`, and the note says so
- Confirmed: no card is made for work with no spec. `wantedFor` returns
  no card for a branch with no number

## Issues Found

- `kobo board add 0043 --dry-run`, the spec's own example, is rejected
  by argument parsing (`cmd/kobo/board.go:51-57`). See the failed
  acceptance criterion
- The lines that seed a new `specs-index` do not follow the req 1
  format exactly. Their date is `-` and their name may be a spec folder
  (`specs/NNNN-slug`) rather than a branch (`number.go:149-157`). The
  spec does not say how to date numbers reserved before the file
  existed, so this is noted, not failed
- `board.Sync` stops at the first failed write
  (`internal/board/board.go:111-134`), and it walks `want.Fields` in map
  order. So when one field is missing from the board, which other fields
  get written that time is random. It is still only a warning, as
  req 16 asks

## Beyond the Spec

- New cards get the body `Spec folder: <dir>` (`card.go`, `board.go`):
  not checked. Suggest: accept
- `card.lock` and `flock` around `TrySyncCard`: not checked. Suggest:
  accept
- A third note in `usage.json`, "Eval jobs count in tokens but not in
  cost_usd": not checked. Suggest: add to the spec
- `ModelsText` falls back to token shares when no cost was recorded:
  not checked. Suggest: accept
- `WantedCard` leaves out Token cost and Models when the cost is 0: not
  checked. Suggest: accept
- The `Linked` flag on `board.Item`, and `FindCards` skips issue and
  pull request cards: not checked. Suggest: add to the spec (req 17)
- A 20-second timeout on each `gh` call (`gh.go` `callTimeout`): not
  checked. Suggest: accept
- `phase()` returns failed for a closed pull request, which changes the
  `kobo status` table as well as the card: not checked. Suggest: add to
  the spec
- A failed run whose head was verified records the usage commit as
  verified (`run.go` `fail`), and `PullRequest.BeforePush` and
  `Committed` were added: not checked. Suggest: accept
- `kobo number` stopped setting an upstream for the work branch.
  `setUpstream` is now used only by `pr.go`: not checked. Suggest:
  accept
- `kobo board add --pr N` reads the PR with `gh pr view` whatever its
  state: not checked. Suggest: accept
- Doc edits beyond req 25: `web/docs/contributing/conventions.md`,
  `kobo/number.svg`, `kobo/path.svg`, the `kobo-plan` CHANGELOG and the
  `.changes/0047-kobo-board.md` fragment: not checked. Suggest: accept

All 25 requirements and 15 of 16 acceptance criteria pass, and make ci passed.
One fails: the `kobo board add 0043 --dry-run` example exits 2.
