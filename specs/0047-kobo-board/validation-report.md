# Validation: Spec Numbers from a Branch, and a Board That kobo Keeps

## Requirements Check

- [x] Req 1, `specs-index` holds `spec-numbers.txt`, has no shared
  history and is never merged, one `NNNN <branch> <date>` line each:
  verified by `numbersCommit` and `parseNumbers` in
  `internal/factory/number.go`. The first commit has no parent.
  `TestReserve` and `TestParseNumbers` cover it
- [x] Req 2, the next number is the highest plus one, committed on
  `origin/specs-index` with no checkout and pushed as the GitHub App:
  verified by `ReserveNumber` (`hash-object`, `mktree` and
  `commit-tree`; no worktree change) and `cmd/kobo/number.go`, which
  pushes through `app.Push`
- [x] Req 3, a refused push when the branch moved fetches and tries
  the next number, up to 5 times: verified by `ReserveNumber`
  (`numberTries = 5`, compares the remote tip with the parent).
  `TestReserveRace` and `TestReserveNumberRetries` cover it
- [x] Req 4, a number is never reused and no line is removed: verified
  by `ReserveNumber`, which only appends, and by
  `TestReserveDeletedBranch`
- [x] Req 5, the branch is renamed only after the push, the work
  branch is not pushed, and a numbered branch keeps its number:
  verified by `Reserve`. `TestReserve` checks that origin has no work
  branch, and `TestReserveFailedPush` checks that a failed push leaves
  the name unchanged
- [x] Req 6, a missing `specs-index` is created from the old scan plus
  the new number: verified by `readNumbers` → `scanNumbers` and
  `TestReserve` (seeded 0004, new 0005)
- [x] Req 7, the branch scan is used only for seeding: verified by
  grep. `scanNumbers` is called only from `readNumbers`, plus
  `NextNumber`, which no production code calls any more
- [x] Req 8, `factory.board` with owner and number, and no board
  without it: verified by `internal/settings/settings.go`
  (`Factory.Board`, `ErrNoBoard`), `boardClient` in
  `cmd/kobo/board_client.go`, `TestBoardClientUnset` and
  `TestSyncBoardWithoutBoardRunsNoGH`
- [x] Req 9, the board goes through `gh` on the host only: verified by
  `internal/board/gh.go` (`gh api graphql`). No VM or app code calls
  it
- [ ] Req 10, one draft card per work item, created by `kobo number`:
  FAILED: `syncCard` (`internal/factory/card.go:107-110`) returns with
  no card and no warning when `FindSpec` fails. `FindSpec` needs a
  `specs/NNNN-*` folder with `spec.md`
  (`internal/factory/approve.go:44-51`). The `kobo-plan` skill
  (`.agents/skills/kobo-plan/SKILL.md:39-45`) makes that folder only
  after `kobo number`. So `syncBoard(cwd, true, …)` in
  `cmd/kobo/number.go:59` never creates the card. I confirmed this with
  a scratch test in a copy of the repo: a numbered branch with no spec
  folder gave `cards=0` and printed nothing. After that, approve, run
  and status do not create cards, so in the normal flow a card exists
  only after a manual `kobo board add`. The acceptance criterion "With
  `factory.board` set, `kobo number` creates a draft card titled
  `NNNN · <slug>` in Planning" is not met. The title rule
  (`NNNN · <title>`, else the slug) and finding the card by Spec are
  correct in `WantedCard` and `board.Find`
- [x] Req 11, the Status follows the phase as the table says: verified
  by `cardStatus` in `internal/factory/card.go` and
  `TestWantedCardStatuses`, which covers every row (see Issues on the
  test)
- [ ] Req 12, the fields, with "Start date is the day the number was
  reserved": FAILED: `syncCard` (`internal/factory/card.go:126-130`)
  takes Start date from the date of the commit that added `spec.md`
  (`git log --diff-filter=A`), not from the reservation date in
  `spec-numbers.txt`. Until `spec.md` is committed, the field is empty.
  My scratch test showed no Start date for an uncommitted `spec.md`.
  The date usually differs from the reservation day. The other fields
  are filled by `WantedCard`
- [ ] Req 13, `kobo number` and `kobo board add` create cards, and
  approve, run stages and status update them, writing only differing
  fields: FAILED for `kobo number`, as req 10 shows. The rest is
  correct: approve (`cmd/kobo/approve.go:46`), `run.OnSave`
  (`cmd/kobo/run.go:125`) and `syncItems` in `cmd/kobo/status.go` sync
  with `create=false`. `board.Sync` writes only what differs
  (`TestSyncCardCreates` checks the second sync). The "run kobo board
  add NNNN" hint is covered by `TestSyncCardNoCard`
- [x] Req 14, status reads Pull request cards, merged goes to Done
  with Merged and closed to Failed, `--watch` syncs at most once a
  minute: verified by `SyncMerged` in `internal/factory/card.go`,
  `TestSyncMerged` and `boardInterval` in `cmd/kobo/status.go`
- [x] Req 15, a withdrawn spec's card is archived on the next sync with
  its fields kept: verified by `WantedCard` (sets `Archived`) and
  `board.Sync`, which never clears omitted fields.
  `TestWantedCardStatuses` covers it
- [x] Req 16, an unreachable board, a missing `gh` or a missing field
  is a warning: verified by `SyncCard` (any error is one warning line),
  `boardClient` (gh missing), the gh timeout in `internal/board/gh.go`,
  `TestSyncCardWarns`, `TestSyncBoardWarnsWhenGHFails` and
  `TestBoardClientNoGH`
- [x] Req 17, `kobo new --card` matches Backlog titles case-insensitively,
  takes the title and body, slugs the title unless `--slug` is given,
  and lists and stops on zero or several matches: verified by
  `pickCard` in `cmd/kobo/new.go`, `FindCards` and `CardIdea` in
  `internal/factory/workitem.go`, `TestRunNewCard` and
  `TestRunNewCardNoMatch`
- [ ] Req 18, the card ID is kept and `kobo number` then fills that card
  and moves it to Planning: FAILED: `KeepCard` writes the ID, but
  `kobo number` does not sync the card, for the reason given in req 10
  (`internal/factory/card.go:107-110`). The card stays in Backlog,
  unfilled, until approve, which syncs with the kept ID
- [x] Req 19, `--card` without `factory.board` stops with an error:
  verified by `pickCard` and `TestRunNewCardNoBoard`
- [x] Req 20, `ParseResult` reads `total_cost_usd` and per-model tokens
  and cost, and `jobs.jsonl` keeps them: verified by
  `internal/sandbox/harness_claude.go`, `TestClaudeCodeParseResult`
  (testdata is byte-identical to
  `specs/0038-kobo/notes/claude-p-result.json`) and
  `TestVMRunLogsCostAndModels`
- [x] Req 21, `usage.json` covers every job, is written after the PR
  writer and before the push, is committed, is also committed on a
  failed run, and holds the totals, splits and both notes: verified by
  `ComputeUsage` and `CommitUsage` in `internal/factory/usage.go`, the
  `BeforePush` hook in `internal/factory/pr.go` and `cmd/kobo/run.go`,
  `TestPRBeforePush` and `TestCommitUsageOnFailure`
- [ ] Req 22, Tokens is the sum of four kinds, Token cost is rounded to
  cents, and Models is largest first in whole percents: FAILED on the
  rounding: `WantedCard` sets `board.Number(usage.Cost)` unrounded
  (`internal/factory/card.go:74`). A scratch test gave 1.23456 for a
  1.23456 cost. Tokens (`UsageTokens.Sum`) and Models (`ModelsText`,
  where `TestModelsText` checks `Opus 5.5 64% · Sonnet 5.5 36%`) are
  correct
- [x] Req 23, `kobo board add <NNNN>`: follows an open work item, or
  builds an old spec's card. Status comes from the frontmatter on main
  (Done/Implementing → Done, Draft → Backlog, Withdrawn → archived with
  the reason as body). The PR comes from a `<type>/NNNN-*` branch or
  `--pr`. Start date is the commit that added `spec.md`, and Shallow
  shows as Quick. A spec that already has a card, or a folder without
  `spec.md`, is refused. Verified by `boardAdd` and `gitHistory` in
  `cmd/kobo/board.go`, `TestBoardAddDone`,
  `TestBoardAddDraftIsBacklog`, `TestBoardAddWithdrawn` and
  `TestBoardAddRefuses`
- [x] Req 24, `--dry-run` prints the card and writes nothing: verified
  by `boardAdd` and `TestBoardAddDryRun` (see Issues for the worktree
  case)
- [ ] Req 25, the docs: FAILED: the Kōbō page's prose
  (`web/docs/architecture/kobo.md:167-243`) explains `specs-index`, the
  board and the figures, and its settings section lists
  `factory.board`. `AGENTS.md` and `kobo-plan` say that `kobo number`
  pushes `specs-index`. But the page's own "Spec numbers" figure
  contradicts this. `web/docs/architecture/kobo/number.svg` and its alt
  text (`kobo.md:169-171`) still say the command scans the branches,
  renames the branch and pushes it as the GitHub App. Commit `db2ffe6`
  admits this was not done. The page also says the figures leave out
  evals (`kobo.md:242-243`), but `usage.json`'s notes say eval jobs
  count in tokens (`internal/factory/usage.go:67`), and eval jobs do go
  to `jobs.jsonl` (`cmd/kobo/run_test.go:57-67`)

## Out of Scope Verified

- Confirmed: no `/stats` page or chart of `usage.json` was built. The
  diff touches no `.templ` file or stats code
- Confirmed: planning session tokens are not counted. `usage.json`
  counts only `jobs.jsonl` and says so in its notes
- Confirmed: no card is made for work without a spec. `syncCard` needs
  a spec folder, and `kobo board add` needs `spec.md` on main

## Issues Found

- `kobo number` never creates or fills a card in the normal planning
  flow, because the spec folder does not exist yet
  (`internal/factory/card.go:107-110`, `cmd/kobo/number.go:59`). This
  happens silently, with no warning or hint. It breaks req 10, 12, 13
  and 18 and two acceptance criteria. The tests always create
  `spec.md` first (`syncDir`, `TestSyncBoardWarnsWhenGHFails`), so they
  miss it
- Start date comes from the commit of `spec.md`, not the reservation
  date (`internal/factory/card.go:126-130`)
- Token cost is not rounded to cents (`internal/factory/card.go:74`)
- `web/docs/architecture/kobo/number.svg` and its alt text describe the
  old method (`web/docs/architecture/kobo.md:169-171`)
- The docs and `usage.json`'s notes disagree about evals
  (`web/docs/architecture/kobo.md:242-243` against
  `internal/factory/usage.go:67`)
- The seed lines of a new `specs-index` use `-` as the date, and the
  spec folder name in place of a branch when no branch has the number
  (`internal/factory/number.go:150-157`). Req 1 asks for a branch and a
  date on each line
- `kobo board add --dry-run` for a number that has a worktree prints
  "The card follows the work item in …", not the card
  (`cmd/kobo/board.go:96-99`)
- The acceptance criterion asks for "a test with a fake board" for
  every phase row. `TestWantedCardStatuses` checks the mapping in
  `WantedCard` without a board. Only the Planning row goes through a
  fake board, in `TestSyncCardCreates`
- `make ci` passed (`/job/ci.md`)

## Beyond the Spec

- New cards get the body `Spec folder: specs/NNNN-slug`
  (`internal/factory/card.go:151`, `cmd/kobo/board.go:139`): not
  checked. Suggest: add to the spec, or accept
- `card.lock` flock around each card sync
  (`internal/factory/card.go`): not checked. Suggest: accept
- `Run.OnSave` hook and `PullRequest.BeforePush` hook as mechanisms
  (`internal/factory/state.go`, `internal/factory/pr.go`): not checked.
  Suggest: accept
- A third `usage.json` note on eval jobs, and the per-role `jobs`
  count: not checked. Suggest: add to the spec, or accept
- `ModelsText` falls back to token shares when no cost is recorded: not
  checked. Suggest: add to the spec, or accept
- Settings validation that refuses an owner without a number, a number
  without an owner and a negative number
  (`internal/settings/settings.go`): not checked. Suggest: accept
- `openkata.yaml` sets the board to `tovrleaf`, number 1: not checked.
  Suggest: accept
- `web/docs/contributing/conventions.md`, `web/docs/architecture/kobo/path.svg`
  and the `kobo-plan` CHANGELOG edits, and the changelog fragment
  `.changes/0047-kobo-board.md`: not checked. Suggest: accept

Result: 6 of 25 requirements fail. The main gap is that `kobo number`
creates and fills no card in the normal flow, so req 10, 12, 13 and 18
fail. Token cost rounding (req 22) and the docs (req 25) also fail.
The number reservation, the sync, the figures and `kobo board add`
meet the spec, and `make ci` passed.
