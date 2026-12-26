---
status: Implementing
depth: Deep
---

# Spec Numbers from a Branch, and a Board That kobo Keeps

## Story

As the maintainer, I want spec numbers that never clash and never come
back, without kobo scanning every branch. I also want to see every work item on a Kanban board, the way
GitLab shows issues. A card shows its phase, its pull request and
what its run cost.

So `kobo number` takes the next number from `spec-numbers.txt`. The
file lives on `specs-index`, a branch that is never merged. kobo puts
each work item on the GitHub Projects board "OpenKata" as a card. It
moves the card as the phase changes and fills in its fields. Each run writes its figures to
`usage.json` in the spec folder, so the site can chart them later.

## Background

Checked on 2026-12-23, on branch `feature/0047-kobo-board`:

- `factory.Reserve` in `internal/factory/number.go` fetches first.
  Then `NextNumber` reads every local and remote-tracking branch. It
  looks at the `specs/NNNN-*` folders in each one, and at branch names
  of the form `<type>/NNNN-*`. Reserve renames the branch and pushes it as the
  GitHub App. The pushed branch is the reservation. A number comes back
  when its branch is deleted before the spec reaches main
- The board is the user project <https://github.com/users/tovrleaf/projects/1>,
  number 1, owned by the user `tovrleaf`. It has no items yet. Its
  fields and views are listed in `notes/board-access.md`
- The GitHub App cannot read or write a project that a user owns. The
  user's `gh` login has the `project` scope and can. See
  `notes/board-access.md`
- `kobo status` works out each work item's phase in `factory.Status`
  (`internal/factory/status.go`): planning, approved, building,
  verifying, verified, failed, pull request open, merged. It asks `gh`
  for the pull request
- Every stage change of a run goes through `Run.Save`
  (`internal/factory/state.go`). Each VM job adds a line to
  `jobs.jsonl` in the state folder with its role, time and tokens
- `claude -p --output-format json` prints `total_cost_usd` and, for
  each model, `modelUsage.<model>` with its tokens and `costUSD`. The
  cost has `costBasis: "list"`: it is what the tokens cost at API list
  prices. A subscription is not billed by it. See
  `specs/0038-kobo/notes/claude-p.md`. `ClaudeCode.ParseResult` reads
  only the tokens
- Spec folders 0001 to 0046 are on main. The `status:` in their
  frontmatter does not always match what happened: 0043 says
  Implementing and was merged. Some depths say `Shallow`

## Requirements

### Spec numbers

1. The branch `specs-index` on `origin` holds one file,
   `spec-numbers.txt`. It shares no history with main and is never
   merged. Each line is one reserved number, its branch and the date
   it was reserved, with single spaces between:
   `0047 feature/0047-kobo-board 2026-12-23`
2. `kobo number` reserves the next number: one more than the highest
   number in the file. It adds the line in a new commit on top of
   `origin/specs-index` and pushes that commit as the GitHub App. It
   never checks out `specs-index` and never touches the worktree
3. A push that is refused because `specs-index` moved means someone
   else reserved a number first. Then kobo fetches and tries the next
   number, up to 5 times
4. A number is never reused. A line stays in the file when its work
   item is abandoned, and kobo never removes a line
5. After the push succeeds, kobo renames the local branch to
   `<type>/NNNN-<slug>`. It no longer pushes the work item's branch:
   the line in the file is the reservation. A branch that already has
   a number keeps it, as today
6. When `specs-index` does not exist yet, `kobo number` creates it.
   The first commit lists every number in use today, found the way
   `NextNumber` finds them now, and then the new number
7. `NextNumber`'s scan of every branch is used only by requirement 6

### The board

8. `openkata.yaml` names the board, under `factory.board`, by its
   owner and number. Without that setting, kobo leaves boards alone
9. kobo reads and writes the board with the `gh` CLI on the host. It
   never uses the GitHub App for the board, and no VM touches it
10. Each work item has one card. It is a draft item, with no issue
    behind it, titled `NNNN · <spec title>`. Until the spec has a
    title, the title is `NNNN · <slug>`. kobo finds the card by its
    Spec field
11. The card's Status follows the phase that `kobo status` shows:

    | Phase | Status |
    |---|---|
    | planning, approved | Planning |
    | building | Building |
    | verifying, verified | Verifying |
    | failed | Failed |
    | pull request open | Pull request |
    | merged | Done |

12. kobo fills these fields as it learns them: Spec, Branch, Depth,
    Start date, Pull request, Merged, Tokens, Token cost (USD) and
    Models. Start date is the day the number was reserved. Pull
    request is its URL. Merged is the day the pull request was merged
13. Only `kobo number` and `kobo board add` create a card. Updates
    come from three commands. The approval updates the card, and so
    does each stage that `kobo run` saves. Each time `kobo status` sees
    the phase change, it updates the card too. That is how a merge
    reaches the board. A sync writes only a field whose value differs
    from what the card holds. When a numbered work item has no card,
    `kobo status` says to run `kobo board add NNNN`
14. Each `kobo status` also reads the board's cards in Pull request,
    including those whose worktree is gone. It asks `gh` about the pull
    request in each card's Pull request field. A merged one moves to
    Done with its Merged date. One closed without a merge moves to
    Failed. `kobo status --watch` redraws every 10 seconds, but reads
    and syncs the board at most once a minute
15. When a spec's status is Withdrawn, the next sync archives its
    card. An archived card keeps its fields and leaves the views
16. A board that cannot be reached, a missing `gh` or a missing field
    is a warning. It never stops `kobo number`, `approve`, `run` or
    `status`

### Starting from a Backlog card

17. `kobo new --card "<words>"` finds the Backlog cards whose title
    holds the words, ignoring case. With exactly one, it takes the
    card's title and body as the idea, and the title as the slug unless
    `--slug` is given. With none or more than one, it lists what it
    found and stops
18. kobo keeps the card's ID in the work item's state folder. `kobo
    number` then fills that card and moves it to Planning. It creates
    no other card
19. `--card` needs `factory.board`. Without it, `kobo new` stops with
    an error that says so

### Figures

20. `ParseResult` also reads `total_cost_usd` and, for each model, its
    tokens and cost from `modelUsage`. Each line of `jobs.jsonl` keeps
    them
21. `kobo run` writes `specs/NNNN-slug/usage.json` from every job in
    `jobs.jsonl`, so it covers all the runs of the work item. It writes the file after the PR writer's job and before the push,
    so the file counts the PR writer too. Then it commits the file. A run that
    fails writes and commits it too, and the next push takes it along.
    It holds the jobs, time, tokens by kind, cost in US dollars, and
    tokens and cost for each model and each role. It notes that the cost is at API list prices, not what a
    subscription pays. It also notes that the planning session's
    tokens are not counted
22. Tokens on the card is the sum of input, output, cache write and
    cache read tokens. Token cost (USD) is the run's cost, rounded to
    cents. Models gives each model's share of the cost, largest first,
    rounded to whole percents: `Opus 5.5 64% · Sonnet 5.5 36%`

### History

23. `kobo board add <NNNN>` puts one spec on the board. When a work
    item's worktree has that number, the card follows that work item
    as any card does. Otherwise it is an old spec, and the card gets
    Spec, Branch, Depth, Status and, for a built spec, the Pull request
    and Merged date. The Status comes from the frontmatter on main:

    | Frontmatter status | Status |
    |---|---|
    | Done or Implementing | Done |
    | Draft | Backlog |
    | Withdrawn | none, and the card is archived |

    The Pull request and Merged come from the merged pull request whose
    branch is `<type>/NNNN-*`. With none, they stay empty, unless
    `--pr <number>` names the pull request. The Start date is the day
    of the commit that added its `spec.md`. A `Shallow` depth shows as
    Quick. The body of a withdrawn spec's card is the line under its
    title that says why. It adds one card each time it runs, so the
    user sees each card before the next. It refuses a spec that already
    has a card, and a folder without `spec.md`
24. `--dry-run` prints the card that `kobo board add` would write and
    writes nothing

### Docs

25. The Kōbō page (`web/docs/architecture/kobo.md`) explains the
    numbers branch and the board. It also explains the figures and what
    they leave out. The settings page lists `factory.board`.
    `AGENTS.md` and the `kobo-plan` skill say that `kobo number` pushes
    `specs-index`, not the work item's branch

## Acceptance Criteria

- [ ] Two `kobo number` runs against one remote at the same time get
      two different numbers, and the file lists both (req 1–3)
- [ ] A number whose branch was deleted is not handed out again
      (req 4)
- [ ] `kobo number` pushes `specs-index` and no other branch (req 2, 5)
- [ ] On a remote without `specs-index`, `kobo number` creates it with
      every number in use and the new one (req 6)
- [ ] With `factory.board` set, `kobo number` creates a draft card
      titled `NNNN · <slug>` in Planning, with Spec, Branch and Start
      date (req 8–12)
- [ ] Each phase in the table of requirement 11 moves the card to its
      Status. A test with a fake board covers every row (req 11, 13)
- [ ] A sync that finds nothing changed writes nothing (req 13)
- [ ] A card in Pull request whose worktree is gone moves to Done with
      its Merged date when `kobo status` runs after the merge (req 14)
- [ ] `kobo new --card` with words that match one Backlog card starts
      from its title and body, and `kobo number` then fills that card
      and creates no other. With no match or two matches it stops and
      lists them (req 17–19)
- [ ] With `gh` missing or failing, every command finishes and prints
      a warning (req 16)
- [ ] `ParseResult` reads the cost and the models of the result in
      `specs/0038-kobo/notes/claude-p-result.json` (req 20)
- [ ] A run that opens a pull request commits `usage.json`, and so
      does a run that fails. The file holds the totals of every job so
      far, the PR writer's included, and the notes (req 21)
- [ ] Models prints `Opus 5.5 64% · Sonnet 5.5 36%` for a run whose
      cost was split 64 to 36 (req 22)
- [ ] `kobo board add 0043 --dry-run` prints a Done card with its
      merge date, and writes nothing (req 23, 24)
- [ ] `kobo board add` on a withdrawn spec adds the card and archives
      it. A sync after a spec is withdrawn archives its card (req 15, 23)
- [ ] No test writes to the real board. Tests use a fake `gh` or a
      fake board

## Constraints

- No new Go dependencies. kobo runs `gh` as it does for pull requests
- kobo never creates, moves or deletes cards in bulk. `kobo board add`
  takes one spec. Before each card on the real board, while building,
  testing or adding history, the agent asks the user and creates one
- The user changes the GitHub settings by hand. This work changes no
  app permission and no project setting
- The board's fields, options and views exist already. kobo does not
  create them. It reads their IDs when it needs them

## Out of Scope

- The /stats page charts of `usage.json`
- Counting the planning session's tokens
- Cards for work that has no spec

## Rejected Approaches

- **GitHub issue numbers as spec numbers.** Issues and pull requests
  share one counter, so the spec numbers would have gaps
- **The board hands out numbers.** A project field cannot be set only
  if nobody took the number first, so two runs at once could take the
  same number. A git push that is not a fast-forward is refused, which
  is the check a reservation needs
- **The GitHub App writes the board.** It cannot reach a project that
  a user owns. See `notes/board-access.md`
- **One JSON file of numbers.** Each reservation would rewrite the
  whole file. One line each keeps the diffs and the conflicts small

## Risks

- **Reserving a number** (`reserve.md`). A commit built without a
  checkout and pushed to `specs-index` is refused when another clone
  pushed first. **Passed** on a local bare repository: the stale push
  and a second create were both refused, and the file kept every line.
  No ruleset covers `specs-index`
- **Finding what happened to an old spec** (`history.md`). The pull
  request that brought a spec's folder to main says whether it was
  built. **Failed**: drafts reach main in other pull requests too. The
  Status now comes from the frontmatter, and the pull request from a
  branch named `<type>/NNNN-*` or `--pr` (req 23)
- **Writing a card** (`card.md`). `gh api graphql` creates a draft
  item and sets a single select, a date, a number and a text field.
  **Passed** with the one card for 0047, which stays on the board. The
  same card was archived and restored with its fields kept
- **Who can write to the board** (`board-access.md`). The GitHub App
  writes to the user's project. **Failed**: the app cannot see a
  project a user owns, and no permission fixes that. The user's `gh`
  login reads it. The plan now uses `gh` (req 9)
