---
title: Kōbō
description: The factory that turns an idea into a pull request, with agents in sandboxes.
order: 3
---

# Kōbō

Kōbō (工房, workshop) is the factory of this repository. You give it an
idea and plan the work with an agent. After you approve the plan,
apprentices build it in disposable sandboxes, a sparring partner checks
it against the spec, and a reviewer judges the code. At the end you get
a pull request, opened as a GitHub App. You approve it and turn on
auto-merge.

The binary is `kobo`. It handles state, git, VMs and GitHub. The method
lives in the local skills `kobo-start`, `kobo-plan`, `kobo-build`,
`kobo-verify`, `kobo-review` and `kobo-pr`. [ADR
0013](https://github.com/tovrleaf/openkata/blob/main/docs/adr/0013-adopt-kobo-vocabulary.md)
adds these words to the kata vocabulary:

| Kata word | Plain word | Meaning |
|---|---|---|
| kōbō (工房, workshop) | factory, `kobo` | the whole tool |
| keiko (稽古, practice) | work item | one idea and its branch, until it is merged |
| uchi-deshi (内弟子, apprentice) | builder | an agent that does one task in a VM |
| kumite (組手, sparring) | verification, verifier | checking a built keiko against its spec |

The kata words belong to these docs and the ADR. The settings, the
code, the specs and the commands use the plain words, and `kobo` is the
only kata word outside the docs.

## The path of a keiko

![A keiko starts as an idea. kobo new gives it a branch, you plan it
with an agent and approve the plan. Then kobo run builds, verifies and
opens a pull request, and a failed check goes back to the build as fix
tasks. You approve it and turn on
auto-merge.](kobo/path.svg)

1. **Start.** `kobo new "<idea>"` makes the branch `feature/<slug>`
   and a worktree for it in `.worktrees/<slug>`, from `main`. A keiko
   has its branch before it has a spec, because planning takes time.
2. **Plan.** On the host, you plan with an agent that follows
   `kobo-plan`. It runs the phases of spec-workflow, writes
   `spec.md`, `design.md` and `tasks.md`, and runs the [risk
   tests](#risk-tests). It grills a Standard or Deep spec, and a Deep
   spec's design. In the spec pass, the planner lists the open
   decisions first and asks only what needs you. It settles the rest
   itself and shows them as assumptions. For a Standard or Deep spec it also
   challenges the risk list and each risk test with
   `critical-thinking`. It records all of it in `grilling.md`. It marks
   each item of `## Spec` as `User:`, `Assumed:` or `Open.`.
   `kobo approve` checks the file's sections on the spec and the
   design, and refuses an item marked `Open.`. When it makes the spec
   folder, `kobo number` reserves the spec number. It adds a line to
   `spec-numbers.txt` on the `specs-index` branch and pushes that
   branch as the [GitHub App](#the-github-app). Then it renames the work branch to
   `feature/NNNN-<slug>`. See [Spec numbers](#spec-numbers).
3. **Approve.** `kobo approve` checks the plan and sets the spec's
   status to Implementing. It copies the brief into the spec folder,
   commits the folder and starts `kobo run` in the background. From
   then on the host refuses a builder's change to the spec folder,
   apart from the verifier's and reviewer's reports.
   If you change `spec.md` yourself, `kobo run` stops until you run
   `kobo approve` again, because kumite checks the code against it.
   That commits your edits to the spec folder too.
4. **Build.** Each task of `tasks.md` runs in a fresh VM, where an
   uchi-deshi builds it with `kobo-build`. A task starts when the tasks
   it depends on are done and its files are not being changed by a
   running task. The host checks and commits each task's work.
5. **Verify.** When every task is done, the evals of changed skills
   run when their reports are stale. Then `make ci` runs in a VM and
   checks those reports. Those reports do not show on the site until the
   release. A change only to measurement files does not pick a skill.
   Then kumite and the review run side by side,
   each in its own VM. Each source that fails adds a fix task to `tasks.md`, and the
   build runs again. A keiko gets at most 3 rounds.
6. **Pull request.** A PR writer VM writes the description with
   `kobo-pr`. It lists the reviewer's suggestions under "Review notes",
   and it adds a changelog fragment when AGENTS.md asks for one. The
   host checks the description, pushes the branch as the app and opens
   the pull request as the app.
7. **Approve and merge.** You read the pull request, approve it and
   turn on auto-merge. GitHub merges when the `build` check passes, and
   the merge deploys. `kobo` never merges.

## Syncing with main

`main` moves while a keiko runs. `kobo run` rebases the branch onto
`origin/main` at three points: before the first build, before each
verification round, and before the PR writer. A run that resumes at
stage `verified` builds nothing, so it syncs only before the PR
writer. Each sync fetches `origin main` as you, and fails at once
when git would ask for a password. It stops when the worktree has
changes that are not committed.

Each sync records the hash of `origin/main` it rebased onto. That
hash is the base for the diffs of the verifier, the reviewer and the
PR writer, for the evals and for `make ci`. Nothing in `kobo run`
reads the local `main`, so a later fetch cannot move the base.

When the rebase conflicts, kobo commits the files with their
conflict markers and finishes the rebase. Then it adds a resolve task
to `tasks.md`. Its Boundary is the files that conflicted, and its
Details give the `origin/main` commits that changed them. A builder
removes the markers. kobo does not commit that task while a marker
is left.

Some conflicts have no markers, such as a binary file or a file one
side deleted. For those kobo runs `git rebase --abort`, stops the run
at stage `failed` and names the files. You rebase by hand and run
`kobo run` again.

The sync before the PR writer can find that `main` moved after
verification. When it rebases, `make ci` runs again on the new
`HEAD`. The verifier and the reviewer do not run again. When `make
ci` passes, the PR step goes on. When it fails, kobo adds a fix
task and the run goes back to the rounds. That round counts against
`verification_rounds`. When none is left, the run stops.

When the branch has an open pull request, `kobo run` does not sync.
It says so once, takes the base from the merge base with
`origin/main`, and goes on.

`kobo run` pushes the branch with `--force-with-lease`. The lease is
the hash of `origin/<branch>` as the last fetch left it. With no such
ref, the lease says the branch must not exist on `origin`. When the
branch changed on `origin` since the fetch, git refuses the push and
the run stops. kobo does not retry it. Bring the commits on
`origin/<branch>` into the local branch first, by a rebase onto it or
a merge. A plain `git fetch` is not enough: it moves the lease, so the
next run would overwrite those commits.

`kobo push` pushes without a lease, so git refuses a branch that is
not a fast-forward.

## `kobo status`

`kobo status` prints a title first: `kobo status · 15:04:05` in the
main checkout, and `kobo status · <branch> · 15:04:05` in a work
item's worktree. The branch loses its type and the slash.

In the main checkout, `kobo status` lists every keiko with its branch,
its phase, its pull request, and the jobs, time and tokens it used. In
a work item's worktree, it lists only that item, with the columns
PHASE, JOBS, TIME and TOKENS IN/OUT. Lines from the board sync come
after the table. The phases are planning, approved, building, verifying, verified, failed,
pull request open and merged. Below the table, it says why each failed
run stopped.

![A work item moves from planning to approved, building, verifying,
verified, pull request open and merged. A stopped run is failed, a
side branch of building and verifying. A running build or verification
comes first.](kobo/status.svg)

## Your two decisions

You decide twice: when you approve the plan and when you approve the
pull request and turn on auto-merge. Everything between runs without
you. The merge gate is your approval plus auto-merge.

Approval comes after the risk tests, so a plan you approve has already
met the assumptions it depends on. A run that stops, on a usage limit
or on a task that failed all its tries, says why. Run `kobo run` again
in the worktree to resume it: tasks that are done stay done. A 429 that
names no reset time is a short rate limit, and does not stop a run.
The job runs again after 30 seconds, then after 2 minutes.

## The commands

| Command | What it does |
|---|---|
| `kobo new "<idea>"` | makes the keiko's branch and worktree |
| `kobo number` | reserves the next spec number on `specs-index`, then renames the branch |
| `kobo new --card "<words>"` | starts from the one Backlog card whose title holds the words |
| `kobo board add <NNNN>` | puts one spec on the board; `--dry-run` prints the card and writes nothing |
| `kobo approve` | checks the plan, marks it Implementing, commits the plan, builds `bin/kobo` and starts `kobo run` |
| `kobo run` | builds, verifies and opens the pull request; resumes a stopped run |
| `kobo push` | pushes the current branch as the app, for commits made after the pull request opened |
| `kobo status` | in the main checkout, lists every keiko; in a work item's worktree, lists only that item, without the branch and pull request columns. It shows its phase and totals, and in the main checkout its pull request, in color on a terminal when `NO_COLOR` is empty: the header bold, `failed` red, `building` and `verifying` yellow, `verified` and `pull request open` green, `merged` dim, and a pull request green when open, magenta when merged and red when closed |
| `kobo status --watch` | shows the same table again every 10 seconds |
| `kobo watch` | in a work item's worktree, follows its run in color, as [the run's log](#the-runs-log) says, and exits with its result. In the main checkout, follows every run, each line with its branch, until ctrl+c |
| `kobo eval <skill>` | runs a skill's evals, as on the [evals page](../reference/evals.md) |
| `kobo snapshots` | lists the VM snapshots; `--prune` removes the ones the settings no longer use |

## The run's log

Each line of `kobo run`'s log starts with a symbol, one column wide.
`kobo watch` colors the line by its symbol. A task line gives the
task's number after the symbol, as in `✓ 6   committed`. Lines from
other commands, such as the eval output, have no symbol and stay plain.
Only a line that starts with `error:` is red, and one that starts with
`warning:` is yellow.

| Symbol | Color | Meaning |
|---|---|---|
| `▶` | plain | a try of a task starts |
| `●` | bold | a step starts: the build, a round of `make ci` or of an eval, or the pull request description |
| `↻` | yellow | something runs again: a task after a failed check, a task whose work did not apply to the new HEAD, or a pull request description that failed a check |
| `✓` | green | a task is committed, `make ci` passed, or a reviewer found no problem |
| `✗` | red | a task failed its last try, a check failed, a reviewer found problems, or the run stopped with an error |
| `!` | red | a task's try stopped with an error |
| `⏸` | yellow | a rate limit or the usage limit made the run wait |
| `★` | green | the work is built and verified |
| `→` | green | the pull request is open, or the branch already had one |
| `⚠` | yellow | a warning: the run goes on, such as a run that removed the VMs a stopped run left |

## The GitHub App

kobo pushes and opens its pull requests as a GitHub App, so that you
can approve them. GitHub does not let the author of a pull request
approve it. The ruleset on `main` then requires one approval, and a
push made after your approval needs a new one. The app has no full
login: it holds only the permissions below.

To make the app:

1. Make a GitHub App with the permissions Contents, Pull requests and
   Workflows, each read and write. Give it no webhook.
2. Install it on the repository.
3. Put its private key in `~/.config/openkata/github-app.pem` with mode
   600.
4. Put its ID under `factory.github_app` in `openkata.yaml`.

kobo finds the installation for the repository of `origin` and mints an
installation token when it needs one. The token stays in memory.
It never goes into a VM, a file, a command line, a log or a report.

The code never names the app, so any app ID works.

Every push to a work item's branch must be the app's. A push made with
your own key makes your approval stop counting. So these pushes go
through the app: the push of `kobo number` to `specs-index`, the push of `kobo run`
before it opens the pull request, and `kobo push`. Run `kobo push`
for commits you make after the pull request opened. It pushes only the
current branch, never tags.

kobo pushes to `https://x-access-token@github.com/<owner>/<repo>.git`.
`origin` stays as it is, and the branch tracks `origin/<branch>`. A git
`insteadOf` rule for `https://x-access-token@github.com/` would rewrite
that push to SSH, and it would go out as you. The user name in the URL
keeps the common rule for `https://github.com/` from matching. So kobo checks for such a rule before
it pushes. If it finds one, it stops and names the rule.

When the app is not set up, or the key or the installation is missing,
the command stops and says what is missing. It never falls back to
your login. A `kobo run` that stops this way keeps its verified state.
Run it again to go back to the pull request step.

`infra/protect-main.sh` sets the ruleset on `main`. Run it by hand.

## Spec numbers

![The command reads spec-numbers.txt on origin/specs-index and takes
the highest number plus one. It pushes a new commit as the GitHub App.
A refused push goes back to the next number. After the push it renames
the branch.](kobo/number.svg)

`kobo number` reserves the next spec number. The branch `specs-index`
on `origin` holds one file, `spec-numbers.txt`. It shares no history
with `main` and is never merged. Each line is a number, its branch and
the day it was reserved:

```text
0047 feature/0047-kobo-board 2026-12-23
```

The command takes the highest number plus one. It adds the line in a
new commit on top of `origin/specs-index` and pushes that commit as the
app. It never checks out `specs-index`. If the push is refused,
someone else reserved a number first. The command fetches and tries the
next number, up to 5 times. Only after the push does it rename the
local branch. It does not push the work branch.

The line is the reservation, so no other work item takes the number. A
line stays when its work item is abandoned. A number is never reused.
If `specs-index` does not exist yet, `kobo number` creates it. It lists
every number in use today. It finds them in the specs folders and the
branch names.

## The board

kobo can show every work item as a card on a GitHub Projects board. Set
the board's owner and number under `factory.board` in `openkata.yaml`.
Without that setting, kobo leaves boards alone.

The board's fields and views come from `kobo board setup`, which sets
them up from the layout in `internal/factory/layout.go`. To make a new
board:

1. Make a GitHub project, from the Kanban template or empty
2. Set `factory.board` in `openkata.yaml`
3. Run `kobo board setup`. `--dry-run` shows the changes and writes
   nothing. It asks before it deletes anything
4. Do the web steps it prints, such as the roadmap's dates

Run it again at any time. When the board matches the layout, it says so.

Each work item has one draft card, titled `NNNN · <spec title>`.
`kobo number` and `kobo board add` create cards. Before the spec
folder exists, the card takes the slug as its title. `kobo approve`,
each stage that `kobo run` saves and each `kobo status` update the
card. The card's Status follows the phase that `kobo status` shows:

| Phase | Status |
|---|---|
| planning, approved | Planning |
| building | Building |
| verifying, verified | Verifying |
| failed | Failed |
| pull request open | Pull request |
| merged | Done |

A card also holds the Spec, Branch, Depth, Start date, Pull request,
Merged, Tokens, Token cost (USD), Run time (minutes) and Models
fields. Run time (minutes) is the sum of the jobs' time, as TIME in
`kobo status` shows it. It leaves out planning. A sync writes only
a field whose value differs. A merged pull request moves its card to
Done, and one closed without a merge moves it to Failed. A withdrawn
spec's card is archived. `kobo status --watch` reads and syncs the
board at most once a minute.

The board is written with your `gh` login, not the GitHub App. The app
cannot reach a project that a user owns. No VM touches the board. When
the board cannot be reached, kobo warns and goes on.

`kobo new --card "<words>"` starts from a Backlog card. With exactly one
match, kobo takes the card's title and body as the idea.

`kobo board add <NNNN>` puts an older spec on the board. It adds one
card and fills in its fields. Run again, it finds that card by its
title and makes no second one.

## The figures

`kobo run` writes `specs/NNNN-slug/usage.json` from every job of the
work item, and commits it with the pull request. It holds the jobs,
the time, the tokens by kind, the cost, and the tokens and cost of each
model and each role. The card's Tokens, Token cost and Models fields
come from it.

The cost is at API list prices, not what a subscription pays. It
leaves out the planning session, which is not a job of the run. Eval
jobs count in the tokens but not in the cost.

## The settings

`openkata.yaml` at the root of the repository holds the settings, and
it is committed. It has no secrets. Its `factory` section sets the
roles, the limits and the toolchain:

```yaml
factory:
  concurrency: 2          # tasks that build at once
  task_tries: 3           # tries for each task
  verification_rounds: 3  # rounds of verification
  job_timeout: 30m
  github_app: { app_id: ... }  # the app that pushes
  board: { owner: ..., number: ... }  # optional GitHub Projects board
  roles:
    planner:   { model: claude-opus-5-5 }
    builder:   { harness: claude-code, model: claude-sonnet-5-5 }
    verifier:  { harness: claude-code, model: claude-opus-5-5 }
    reviewer:  { model: claude-opus-5-5, enabled: true }
    pr_writer: { harness: claude-code, model: claude-sonnet-5-5 }
  toolchain:
    install: [...]        # Go and templ, after the harness
    domains: [proxy.golang.org, sum.golang.org]
    memory: 4G
    cpus: 4
```

A flag overrides a value for one run: `kobo run --concurrency 1`, or
`--task-tries` and `--verification-rounds`. Set `enabled: false` on the
reviewer to skip the review. No other role takes `enabled`. The planner
runs on the host, and the reviewer runs in the verifier's VM. So
neither takes a harness. The `evals` section is on the [evals
page](../reference/evals.md).

The Claude token is read from `CLAUDE_CODE_OAUTH_TOKEN`, then from
`~/.config/openkata/claude-token`.

## Concurrency

![Bars for 1, 2, 3 and 5 tasks at once. The steps for 18 specs fall from
135 to 89, 82 and 79, which saves 34%, 39% and 41%.](kobo/concurrency.svg)

Two tasks build at once by default. On 2026-12-14 the tasks of 18
earlier specs went through a simulation. A task started when every task
it depends on was done, and every task took the same time:

| Concurrency | Steps for all 18 specs | Saved |
|---|---|---|
| 1 | 135 | — |
| 2 | 89 | 34% |
| 3 | 82 | 39% |
| 5 | 79 | 41% |

Only three specs ever had more than three tasks ready at once. Tasks
whose files overlap cannot run together, so the real gain is lower.
Each extra VM uses the same Claude subscription and more memory on the
host, so going past 3 gains little.

## What goes into a VM

![The host packs the files at HEAD and sends them to a VM. The builder
works there with no .git and no GitHub token. The VM reaches Claude
through the msb proxy, which adds the token. GitHub gets no token and
no route. The files come back, and the host checks and commits. A
rejected check starts a new VM, up to the task's tries.](kobo/task.svg)

Every job runs in a fresh microsandbox VM.
No host folder is mounted. The host packs the files into a tar, and
copies `/work` and `/job/out` back as a tar when the job ends.

| Role | Gets | Gives back |
|---|---|---|
| uchi-deshi | the files at `HEAD`, the skills and the task | the changed files and `commit-msg` |
| `make ci` | a git bundle of the repository, and no token | its output |
| kumite | the files without `tasks.md` and `design.md`, the diff, the summary of `make ci`, `git log --stat` | `validation-report.md` |
| reviewer | the files without the spec folder, and the diff | `review-report.md` |
| PR writer | the files, the diff, `git log --stat` | `pr.md`, and a changelog fragment when needed |

- **No `.git`.** The history would pass through the VM, and an agent
  could rewrite it. The host compares what it sent with what came back,
  merges it onto `HEAD` and commits. Two tasks that finished at once
  both land, and a conflict sends a task back without using a try.
- **No remote and no GitHub token.** Only the host pushes.
- **No token.** The VM holds a placeholder, and msb's TLS proxy puts
  the token in on requests to the harness's API. The token never
  enters the VM, a command line, a log or a report. The proxy also blocks
  every domain but DNS, the harness's and the toolchain's.
- **The bundle.** `make ci` needs the history to check commit subjects
  since `main`. The host runs `git bundle create --all`, and the VM
  clones it into `/work` and makes a local `main`. On 2026-12-17 the
  bundle of this repository was 3.0 MB, with 95 branches and tags, and
  it clones in under a second.
- **Links and modes.** The tar keeps the executable bit and writes a
  link as a link, both ways. The repository depends on links, such as
  `.agents/skills/*`. If a task adds, removes or changes a link, the
  host commits nothing and stops the run. A link from a VM can then
  never point outside the repository.
- **Checks on the host.** Before a commit, the host runs `make
  commit-check` on the message and the clear-writing check on the
  changed lines of text. A failure starts the task again with the
  output. [Checks](../contributing/checks.md) lists them all.

The image has the harness. The toolchain from `openkata.yaml` adds Go
and `templ` in a snapshot, whose name is a hash of the image and both
lists of steps. A change to a pin builds a new snapshot and leaves the
old one on disk. `kobo snapshots --prune` removes the old ones. It
waits for no build: while `kobo run` runs in any worktree, it refuses.

## Verification and review

![The verifier and the reviewer each start in a fresh VM at the same
time. The verifier gets spec.md, the diff, the code, the make ci
summary and the commit log, and never tasks.md or design.md. It writes
validation-report.md, and each failed requirement becomes a fix task.
The reviewer gets the diff, the code, AGENTS.md and rules, and never
the spec folder. It writes review-report.md, and each finding becomes
a fix task.](kobo/verify.svg)

The verifier and the reviewer start at the same time, each in a fresh
VM.

| | Verifier (kumite) | Reviewer |
|---|---|---|
| Asks | does the code meet the spec? | is the code good on its own merits? |
| Follows | the `spec-validator` profile and `kobo-verify` | the `kobo-review` skill, with no profile |
| Gets | `spec.md`, the diff, the code, the `make ci` summary, the commit log | the diff, the code, `AGENTS.md`, `rules/` |
| Never gets | `tasks.md`, `design.md` | the spec folder |
| Writes | `validation-report.md` | `review-report.md` |
| Becomes a task | each failed requirement | each finding |

Run them by hand with `/kobo-verify-spec` and `/kobo-review-code`.

## The profiles

Two agents follow a profile, which sets what each may read and
change. Each profile names the skills and rules its agent works with.
A skill or rule that no profile names is still open to any agent.

- **spec-planner** plans the keiko with `kobo-plan`. It writes only
  under `specs/` and builds nothing.
  - Skills: `spec-workflow` (phases 1–3), and optionally `grill-me`,
    `grill-with-docs` and `critical-thinking`
  - `critical-thinking` challenges the risk list, each risk test and a
    Deep spec's design
  - Rules: markdown-style, git-naming
- **spec-validator** runs kumite with `kobo-verify`. It reads the spec
  and the code, never the task plan, and writes
  `validation-report.md`.
  - Skills: `spec-workflow` (phase 5)
  - Rules: markdown-style

The reviewer has no profile. Its instructions are all in the
`kobo-review` skill: it reads the diff, the code, `AGENTS.md` and
`rules/`, never the spec folder. Both profiles are published in
`profiles/`, linked into `.agents/profiles/`.

`/validate-spec`, `/kobo-verify-spec` and `/kobo-review-code` run the
same checks by hand, as `AGENTS.md` describes.

## Herdr is optional

`kobo` works without Herdr. Inside the Herdr app, `kobo new` also
opens a space for the worktree, with four panes:

- `planner` on the right: Claude on the brief.
- `kobo status` at the top left: it shows `kobo status --watch`.
- `kobo watch` at the middle left: `kobo approve` starts `kobo watch`
  in it, which follows the run.
- `shell` at the bottom left: a shell for you. kobo never types into it.

Work items made before this change have a `kobo run` pane in place of
the `kobo watch` pane. `kobo approve` uses it.

When a run ends, passed or failed, it sends a message to the `planner`
pane. The message names the spec folder and the result. For a pull
request it gives the URL. For a failure it gives the reason and the
path of `run.log`. A message that cannot be sent is a warning and
changes nothing else.

kobo finds a pane by the labels of its terminal. When it finds no
`planner` pane, `kobo run` warns and sends nothing. When `kobo approve`
finds no `watch` pane, it warns and prints `Follow it with: kobo watch`.
Neither warning changes the run.

Without Herdr, `kobo new` prints the worktree, the brief and the
command to start planning. `kobo approve` then prints `Follow it with:
kobo watch`.

## Risk tests

A risk is an assumption the plan depends on that nobody has seen work.
Standard and Deep specs have a risk test for each one. Quick specs skip
them.

A risk test is a small experiment on the host. It runs during planning,
before you approve the plan, because a failed one changes the plan. Its
note goes in the spec's `notes/` folder, and `kobo approve` refuses a
risk whose note is missing.

The planner then argues against its own work with `critical-thinking`.
It challenges the risk list, most of all a list that says `None`.
It also challenges each result. Does the test prove the assumption, or
only a friendly case of it? It records both in `grilling.md`.

Spec 0038, which built kōbō, had three:

- **The toolchain in a VM.** Go and `templ` install in a snapshot, and
  the build and the tests pass in a VM that reaches only the Go proxy.
  It passed after three changes: every job turns on msb's TLS proxy,
  and a job gets 4 GB and 4 CPUs.
- **Files in and out.** A link and an executable file survive the trip
  into the VM and back, and a git bundle clones in the node image. It
  passed.
- **What `claude -p` reports.** Token counts come with the result, and
  the usage limit and its reset time can be recognized. The tokens
  passed. A usage limit cannot be reached on purpose, so the test
  built one from the messages in the CLI.
