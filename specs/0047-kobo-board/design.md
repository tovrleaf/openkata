# Design: Spec Numbers from a Branch, and a Board That kobo Keeps

## Architecture

Three parts that share nothing but the work item:

```text
kobo number ──► factory.ReserveNumber ──► specs-index (push as the app)
      │
      └──────► card sync ─┐
kobo approve ────────────►│
kobo run (Run.Save) ─────►├─► factory.WantedCard ─► board.Sync ─► gh api graphql
kobo status ─────────────►│                                       (user's login)
kobo board add ──────────►┘

claude -p JSON ─► sandbox.AgentResult{Cost, Models} ─► jobs.jsonl ─► usage.json
                                                                 └─► card fields
```

- **Numbers** live in `internal/factory/number.go`. They are git work,
  like today
- **The board** is a new package, `internal/board`. It knows GitHub
  Projects and nothing of work items. It takes the card a work item
  should have and makes the board match
- **What a card should hold** comes from `factory`, which knows work
  items: `factory.WantedCard` turns an `ItemStatus`, the spec and the
  usage into a `board.Card`. `factory` imports `board`, never the other
  way round
- **Figures** go from `sandbox` through the job log to
  `factory/usage.go`, which writes `usage.json` and gives the card its
  Tokens, Token cost and Models

## Key Components

### `internal/factory/number.go`: the numbers branch

```go
ReserveNumber(g Git, remote string, push PushFunc, branch string,
today string, out io.Writer) (int, error)
```

1. `git fetch -q <remote> +refs/heads/specs-index:refs/remotes/<remote>/specs-index`.
   A missing remote branch is not an error: it is the first run
2. Read `spec-numbers.txt` with `git show <remote>/specs-index:spec-numbers.txt`.
   Parse each line as `NNNN <branch> <date>`. A line that does not
   parse is an error that names the line: kobo never writes over a file
   it cannot read
3. With no branch yet, the lines come from `seedLines(g)`: today's
   `NextNumber` scan, kept for this alone (req 6, 7). Each number gets the name of its numbered branch, on `origin` or
   here. A number with no such branch gets its spec folder,
   `specs/NNNN-slug`. The date is `-`
4. Take `n = highest + 1`. Make the new file, write it with
   `git hash-object -w --stdin`, `git mktree` and `git commit-tree -p
   <remote>/specs-index`, with no parent on the first run. The message
   is `Reserve NNNN for <branch>`
5. `push("-q", <remote>, <commit>:refs/heads/specs-index)`, plain, with
   no force and no lease (`notes/reserve.md`)
6. On a failed push, fetch again. If `<remote>/specs-index` moved,
   someone won: go back to step 2, up to 5 times. If it did not move,
   return the push's error

`Reserve` keeps its signature for `kobo number`: it checks the branch
name as now, calls `ReserveNumber`, then renames the branch. It no
longer pushes the work branch or sets an upstream (req 5). The rename
comes after the push, so a failed push leaves the branch as it was and
nothing needs undoing.

The commits on `specs-index` are made by the user's git identity and
pushed as the app, as work branches are today.

### `internal/board`: the board

```go
type Card struct {
	Title       string
	Body        *string           // nil leaves the body alone
	Status      string            // an option name, "" for none
	Archived    bool
	Fields      map[string]Value  // by field name: Spec, Branch, Depth, ...
}

type Value struct {   // exactly one is set
	Text   *string
	Number *float64
	Date   *string    // YYYY-MM-DD
	Option *string    // a single select option's name
}

type Item struct {
	ID string
	Card
}

type Client interface {
	Items(ctx) ([]Item, error)           // every item, with its values
	Create(ctx, title, body string) (string, error)
	SetTitle(ctx, id, title, body string) error
	SetField(ctx, id, field string, v Value) error
	ClearField(ctx, id, field string) error
	Archive(ctx, id string, archived bool) error
}

func Sync(ctx, c Client, id string, want Card) (wrote int, err error)
func Find(items []Item, spec int) (Item, bool)
```

- `GH` is the `Client` behind `gh api graphql`. It runs `gh` with the
  query in `-f query=` and variables in `-f`/`-F`, as the risk tests
  did, and parses `--jq`-free JSON. On first use it reads the project ID, and each field's ID, type and
  option IDs, by name. It keeps them for the life of the `GH` value. A field or option the board lacks is
  an error that names it (req 16)
- Each `gh` call has a 20-second timeout, runs with
  `GH_PROMPT_DISABLED=1` and no stdin, so it never waits for input. A
  timeout is an error, which `SyncCard` turns into a warning. A slow
  board costs a run at most 20 seconds a stage change
- `Items` pages through `items(first: 100)` with each item's draft
  title, body, archived flag and field values
- A work item's card sets `Body` only when it creates the card, to a
  line naming the spec folder. A card taken from Backlog keeps the body
  the user wrote. A withdrawn spec's card sets it to the reason
- `Sync` compares `want` with the item as `Items` read it and calls
  only what differs: the title and body, each field, the archived flag.
  A field `want` leaves out is left alone, so a field the user typed by
  hand stays. A sync that finds nothing different makes no call
  (req 13)
- Tests use a fake `Client` that keeps items in memory and counts
  calls. `GH` is tested against a fake `gh` script on `PATH` that
  checks the query it gets and prints a canned answer. No test reaches
  GitHub (acceptance criteria)

### `internal/factory/card.go`: what a work item's card holds

```go
WantedCard(item ItemStatus, spec Spec, title string, usage *Usage,
started string) board.Card
```

- Title `NNNN · <spec title>`, or `NNNN · <slug>` before `spec.md` has
  a title. The spec title is the first `# ` line of `spec.md`. `Spec` gets a
  `Title` field for it
- Status from the phase, by the table of req 11. Withdrawn sets
  `Archived` and no Status (req 15)
- Spec, Branch, Depth, Start date, Pull request and Merged. A
  `Shallow` depth becomes Quick. Merged comes from the pull request's
  `mergedAt`, which `GH.PRFor` now reads too
- Tokens, Token cost (USD) and Models, from `usage` when there is one

`SyncCard(dir string, b board.Client, out io.Writer)` is the one call
every command makes. It:

1. Takes an flock on `card.lock` in the state folder, so `kobo run` and
   `kobo status` never both create a card for one work item
2. Reads the card's item ID from `card` in the state folder. After
   `kobo new --card`, the file holds the Backlog card's ID (req 17).
   Without the file, it looks for the item by Spec and writes the ID it
   finds. With no item, it creates one only when the caller says so:
   `kobo number` and `kobo board add` do. Every other caller prints
   `no card for NNNN: run kobo board add NNNN` and stops there. So a
   card is never made in bulk, nor by a pane nobody watches
3. Reads the item, builds `WantedCard` and calls `board.Sync`
4. Turns every error into one `warning: board: ...` line on `out` and
   returns (req 16)

A work item without a number gets no card: its Spec field would be
empty, and `kobo number` creates the card anyway.

### Where the commands call it

| Command | Call |
|---|---|
| `kobo number` | after the rename, `SyncCard`, which creates the card |
| `kobo approve` | after the approval commit |
| `kobo run` | `Run` gets `OnSave func(*Run)`, not saved to JSON; `Save` calls it after the rename. `build` sets it to `SyncCard` |
| `kobo status` | `SyncCard` for each item, then `SyncMerged` for the cards in Pull request whose worktree is gone. With `--watch`, only when a minute has passed since the last sync (req 14) |
| `kobo board add NNNN` | builds the card from main's spec folder (below) and creates it |
| `kobo new --card` | finds the Backlog card and writes its ID to `card` |

Each command makes its `board.GH` only when `factory.board` is set in
`openkata.yaml` (req 8). Without it, `SyncCard` is never called.

`SyncMerged` reads `Items` once, takes the cards with Status Pull
request, and asks `gh pr view <url> --json state,mergedAt` for each.
MERGED moves the card to Done with its Merged date. CLOSED moves it to
Failed.

### History: `cmd/kobo/board.go`

`kobo board add [--dry-run] [--pr N] NNNN` adds the card of one spec.
When a worktree's branch has the number, the work item is still
open. Then it calls `SyncCard` with create allowed, and the card gets
the live phase and the `card` file. Otherwise it reads `specs/NNNN-*/spec.md`
from `main` with `git show`. For the merged pull request it reads `gh pr list --state merged
--limit 500 --json number,url,headRefName,mergedAt`. It takes the one
whose branch matches `^[a-z]+/NNNN-` (`notes/history.md`). `--pr`
names one instead. GitHub's
`head:` search matches a whole branch name only, so it cannot find
one by its number. The Start date is the day of the commit that added `spec.md`, from
`git log main --diff-filter=A --format=%cs`. It refuses when
`Find` finds a card for that Spec, and when the folder has no
`spec.md`. With `--dry-run` it prints the card as `Field: value` lines
and stops.

An old spec has no worktree, so it gets no `card` file.

### Figures: `sandbox` and `factory/usage.go`

- `claudeResult` reads `total_cost_usd` and `modelUsage`. `AgentResult`
  gets `Cost float64` and `Models map[string]ModelUsage`, where
  `ModelUsage` holds `Tokens` and `Cost`
- `Job` gets `Cost float64 \`json:"cost_usd,omitempty"\`` and `Models
  map[string]sandbox.ModelUsage \`json:"models,omitempty"\``. Old lines
  without them read as zero
- The eval jobs that `kobo run` logs have tokens but no cost, since
  the eval runner does not read it. They count in tokens and add 0 to
  the cost, and `usage.json` says that eval costs are not counted
- `Usage` is computed from `Jobs(state)`: totals, by role, by model. It
  is written as:

```json
{
  "spec": 47,
  "jobs": 23,
  "seconds": 5123.4,
  "tokens": {"input": 120, "output": 81000, "cache_write": 410000, "cache_read": 9800000},
  "cost_usd": 12.34,
  "models": {"claude-opus-5-5": {"tokens": {...}, "cost_usd": 7.9}},
  "roles": {"builder": {"jobs": 14, "tokens": {...}, "cost_usd": 8.1}},
  "notes": [
    "cost_usd is what the tokens would cost at API list prices. A subscription is not billed by it.",
    "The planning session runs on the host and is not counted.",
    "Eval jobs count in tokens but not in cost_usd."
  ]
}
```

- `ModelsText(u Usage) string` gives `Opus 5.5 64% · Sonnet 5.5 36%`:
  each model's share of `cost_usd`, largest first, rounded to whole
  percents. The name drops `claude-` and an 8-digit date, capitalizes
  the family, and joins the version digits with dots. With no cost at
  all, the share is of tokens
- `CommitUsage(root, specDir, state)` writes the file and commits
  `-- specs/NNNN-slug/usage.json` alone, with the subject
  `chore(specs): record the usage of NNNN`. It commits only when the
  file changed. `CheckApproved` looks only at `spec.md`, so this commit
  does not undo the approval
- The pull request step calls it after the PR writer's job and before
  the push, through a new `PullRequest.BeforePush func() error`. The
  new HEAD becomes `run.Verified`, as the fragment's commit does, since
  the file changes nothing that was checked. `build`'s `fail` calls it
  too, so a failed run keeps its figures (req 21)

## Data Flow

A work item from start to merge, with the card at each step:

1. `kobo new --card "pane rows"` finds the Backlog card and writes its
   ID to `card`. Without `--card`, nothing touches the board
2. `kobo number` pushes `0048 feature/0048-kobo-pane-rows 2026-12-24` to
   `specs-index`, renames the branch, and syncs: the card gets the
   title `0048 · kobo-pane-rows`, Planning, Spec, Branch and Start date
3. `kobo approve` syncs: the spec's title and Depth
4. `kobo run` saves `building`, then `verifying`: the card follows.
   Before the push it commits `usage.json`. After the pull request it
   saves `done`, and the card goes to Pull request with its URL,
   Tokens, Token cost and Models
5. The user merges. The next `kobo status` sees MERGED and moves the
   card to Done with the Merged date. If the worktree is gone by then,
   `SyncMerged` does it

## Trade-offs

- **`gh` and not the GitHub App for the board.** The app cannot reach
  a project a user owns (`notes/board-access.md`). The cost: the board needs the user's `gh` login, with the `project`
  scope. `kobo status` needs that login already, for pull requests
- **One `card` file per work item, and a lock.** Finding the card by
  Spec on every sync would cost a full `Items` read each time and race
  on create. The file makes the common sync one item read and a few
  writes. The lock is on the host, where every writer runs
- **Sync writes only what differs, and leaves out unknown fields.** The
  user can type into a field kobo does not fill, and kobo never clears
  it. The cost: a field kobo once filled can go stale. A pull request that
  was closed and replaced keeps its old URL until the new one arrives
- **A board failure is a warning.** The board is a view. A run that
  stopped because GitHub Projects was down would cost more than a card
  that is late
- **`usage.json` is committed by the host, outside a task.** The spec
  folder is frozen for builders, not for the host, which already
  commits the approval and the reports there
