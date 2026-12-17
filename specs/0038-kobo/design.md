# Design: kobo, the Factory

## Architecture

`kobo` is one Go binary, `cmd/kobo`. The code it shares with
`kobo eval` moves out of `cmd/openkata-eval` into `internal/`. The
method lives in the `kobo-*` skills. The binary handles state, git,
VMs and GitHub.

```text
kobo new ──► worktree ──► planning session (kobo-plan), in Herdr if running
                                            └─ kobo number
kobo approve ──► kobo run
                   ├─ build:   scheduler ──► builder VM per task
                   │                         └─ apply + check + commit (host)
                   ├─ verify:  make ci VM, kobo eval for stale skills,
                   │           then verifier VM and reviewer VM
                   │           └─ findings ──► fix tasks ──► build again
                   └─ pr:      PR writer VM ──► make push YES=1 ──► gh pr create
kobo status, kobo eval
```

### Packages

| Package | What it holds | Comes from |
|---|---|---|
| `internal/sandbox` | `Harness`, the Claude Code harness, `Secret` and the token, `Sandbox` and microsandbox, snapshots, tar | `cmd/openkata-eval` |
| `internal/evals` | scenarios, runner, judge, scoring, diff, the report | `cmd/openkata-eval` |
| `internal/measurements` | adds `EvalContentHash` and `EvalCurrent` | new, beside `skill_sha256` |
| `internal/settings` | reads `openkata.yaml`, defaults, warnings about old settings | new, replaces `config.go` |
| `internal/factory` | work items, numbers, `tasks.md`, scheduler, apply, verification, the pull request, run state, status | new |
| `cmd/kobo` | flags and the six commands | new |
| `cmd/measure` | `check` also checks eval reports | changed |
| `scripts/ci.sh` | the checks behind `make ci` and `make commit-check` | new |

`cmd/openkata-eval` is deleted once `kobo eval` passes the same tests.
Its tests move with the code they test.

### Sandbox changes

- **Toolchain.** `Snapshots.Ensure(h, tc)` takes a `Toolchain`, a
  list of install steps and domains from `openkata.yaml`. The snapshot
  runs the harness's steps, then the toolchain's. The name hashes the
  image, the user and both lists. `kobo eval` passes an empty
  toolchain, so eval snapshots keep their names
- **Network and size.** Every job runs with `--tls-intercept`, since
  allowed domains work only through msb's TLS proxy. A job without a
  secret, such as `make ci`, has no network otherwise. Jobs get the
  toolchain's `memory` and `cpus`, 4 GB and 4 by default
- **Files in and out.** `Job.Files` becomes a list of entries with a
  path, a mode and either data or a link target. Packing keeps the
  executable bit and writes links as links. The workspace comes back
  the same way. Today both drop the mode, and unpacking skips links
- **Git in the VM.** A job can carry a git bundle. The VM clones it
  into `/work`, so `make ci` has the history it needs. A bundle of
  every branch and tag is 2.7 MB and clones in under a second. The
  clone names branches `origin/<name>`, so the job creates a local
  `main` first. Builders get no bundle and no `.git`
- **Results, tokens and usage limit.** `AgentCommand` adds
  `--output-format json`. `Harness` gains `ParseResult`, which gives
  the final text, the tokens and the error fields. It also gains
  `UsageLimit(Result) (time.Time, bool)`. For Claude Code, a limit
  is `is_error` with a 429 status. A result that matches the CLI's
  own limit pattern, given in `notes/claude-p.md`, is one too. It
  reads a reset time after `resets at` when there is one

### Work items and numbers

- `kobo new "<idea>" [--slug s]` derives the slug from the first words
  of the idea unless one is given. It writes the brief into the
  worktree's git folder, next to the run state
- It runs `git worktree add -b feature/<slug> .worktrees/<slug> main`
  and nothing more. Builders get only the files at `HEAD`, so the
  factory needs no ignored files
- **Herdr is optional.** If `HC_TERMINAL_ID` is set and `herdr-app` is
  on the PATH, `kobo new` runs `scripts/worktree.sh open`, a new
  subcommand that opens the space for an existing worktree. It also
  links in `TODO.md` and `.local`, as `new` does today. Otherwise
  it prints the folder, the brief and the command to start planning.
  The Go code never calls `herdr-app`, and no test needs it
- `kobo number` runs `git fetch --prune origin`, then reads every
  local and remote branch with `git for-each-ref`. For each it lists
  `specs/` with `git ls-tree` and parses branch names. The number is
  one more than the highest
- It renames the branch and pushes with
  `--force-with-lease=refs/heads/<name>:`. The empty expected value
  makes the push fail if the branch already exists on `origin`. Then
  it tries the next number, up to 5 times

### tasks.md

- `internal/factory` parses `tasks.md` into tasks with a number, a
  status, Depends, Boundary, Done when and Verify. It writes back only
  the Status lines and the progress log, so the rest of the file stays
  as the planner wrote it
- Boundary is a list of paths or globs. Two tasks conflict when a path
  of one matches a pattern of the other
- `kobo approve` refuses a plan when a task has no Depends or no
  Boundary. It also refuses one where a Depends names a missing task,
  or where the dependencies form a loop. `None` is a valid Depends

### Scheduler

- One loop owns the run. A task is ready when its Depends are Done and
  its Boundary conflicts with no running task. Ready tasks start in
  number order, up to `factory.concurrency`
- The limit counts jobs that call a model. The `make ci` job does not
  count, and evals use `evals.concurrency`
- A task's status in `tasks.md` changes only when the task commits.
  The task's own commit sets it to Done and adds the progress log
  line. In progress lives in the run state, and `kobo status` shows
  it. So the worktree stays clean during a run

### Applying a builder's work

A builder's VM started from commit `B`. The runner applies its work
one task at a time, under a lock:

1. Compare the workspace with the files sent in. That gives the added,
   changed and removed files. A change to a link stops the run. A
   change to `tasks.md` is dropped
2. Build a tree from `B` and the changes with a temporary index
   (`git read-tree`, `git update-index`, `git write-tree`)
3. If `HEAD` moved past `B`, merge with `git merge-tree --write-tree
   B HEAD <tree>`. A conflict sends the task back to the queue on the
   new `HEAD`. It does not count as a try
4. Add the Status line and the progress log line to the merged tree
5. Move the worktree to the new tree with `git read-tree -m -u`. This
   refuses to overwrite a change made in the worktree by hand
6. Run `make commit-check` on the message, and the clear-writing check
   on the changed lines of text files
7. If the checks pass, commit with the builder's message and the
   `Assisted-by` trailer. If not, move the worktree back to `HEAD`,
   and the next try gets the check's output

### Verification

- The host prepares each job's files from `HEAD`. The verifier gets
  the tree without `tasks.md`, `design.md` and the progress log, and
  `/job/diff.patch`, the diff against the merge base with `main`
  without those files. The reviewer gets the tree without the work
  item's spec folder, and that diff without it
- The `make ci` job and the stale evals run first. The `make ci` job
  gets the bundle, creates a local `main` and runs `make ci
  BASE=main`. Its output goes to the run folder, not to git
- Then the verifier and the reviewer run side by side. The verifier
  also gets the summary of `make ci` and `git log --stat` since the
  merge base, in `/job/ci.md` and `/job/log.txt`
- The reviewer is skipped when `factory.roles.reviewer.enabled` is
  `false`, and the run log says so
- For each skill the work item changed, the runner computes
  `EvalContentHash`. If `EvalCurrent` is false for `evals.model`, it
  runs `kobo eval` in the same process, and commits the report
- **Fix tasks.** Each failed source adds one task to `tasks.md`: the
  verifier, the reviewer, `make ci`, and each skill below the
  threshold. Its Goal names the report, and its Boundary is `*`, so
  fix tasks run one at a time. They are committed with the reports,
  then the build starts again

### The pull request

The PR writer gets the diff, `spec.md` and both reports. It writes
`/job/out/pr.md` and, if needed, a changelog fragment in the
workspace. The fragment is applied like a task. The host checks
`pr.md` with the clear-writing script, runs `make push YES=1`, then
`gh pr create --body-file`.

### Run state and the job log

- Run state lives in the worktree's git folder, `$(git rev-parse
  --git-dir)/kobo/`. It is outside the tracked files, belongs to one
  worktree, and goes when the worktree goes
- `run.json` holds the stage, the round, tries per task, the running
  tasks and the process id. A second `kobo run` refuses while that
  process lives
- `jobs.jsonl` gets one line per VM job: role, task, start, duration,
  tokens and result. Tokens come from `claude -p --output-format
  json`, which reports usage
- **Resuming.** `kobo run` on a work item with a `run.json` removes
  VMs named `kobo-<slug>-*`, keeps the tries, and starts again from
  `tasks.md`. Done tasks stay done

### Status

`kobo status` reads `git worktree list`, each worktree's spec status
and `run.json`, and `gh pr list --state all` for the branch. The phase
follows from them:

| Phase | When |
|---|---|
| planning | no spec, or status Draft |
| approved | Implementing, no run started |
| building, verifying | a run is in that stage |
| failed | the last run stopped on a limit |
| pull request open, merged | from `gh` |

### Checks

`scripts/ci.sh` runs each check in a function, keeps its output, and
prints a summary of the failed checks at the end. `make ci` calls it
with `BASE`, and `make commit-check` calls its message mode.

- Commit messages are checked with `git log --no-merges BASE..HEAD`,
  as `check-commits` already skips merges
- The eval report check is part of `cmd/measure check`, next to the
  quality and token checks. It already finds the skills released
  since the base
- The pull request build installs Go, `templ` and Python, then runs
  `make ci BASE=HEAD^1`. The merge commit is HEAD, so `HEAD^1..HEAD`
  is the pull request

### Skills

| Skill | Runs | Gets |
|---|---|---|
| `kobo-start` | host | the idea; calls `kobo new` |
| `kobo-plan` | host, with the user | spec-workflow phases 1–3; calls `kobo number` and `kobo approve` |
| `kobo-build` | builder VM | one task from `tasks.md`; writes `/job/out/commit-msg` |
| `kobo-verify` | verifier VM | `spec-validator`; writes `validation-report.md` |
| `kobo-review` | reviewer VM | `kobo-code-reviewer`; writes `review-report.md` |
| `kobo-pr` | PR writer VM | github-create-pr; writes `/job/out/pr.md` |

The prompt of a VM job names the skill and gives the task or the
inputs. `/kobo-verify-spec` and `/kobo-review-code` use the same skills on the
host.

### Tests

- A fake `Sandbox` returns a prepared workspace, so the scheduler,
  apply, verification and resume are tested without VMs
- Git tests use temporary repositories, and every package that runs
  git calls `gittest.Isolate` from `TestMain`
- `scripts/ci.sh` is tested by running it on a temporary repository
  with one failing check

## Decisions

- **Apply with git plumbing.** Merging the builder's tree with
  `merge-tree` needs no second worktree, and a conflict is found
  before any file changes
- **Statuses change only on commit.** The worktree stays clean, so
  `read-tree -m -u` can refuse a hand edit instead of losing it
- **Fix tasks run one at a time.** The runner cannot know their files
  in advance. One task per source keeps the history readable
- **`make ci` runs in a VM with a bundle.** It runs the builder's
  tests, which is untrusted code. The bundle gives it the history
  without a remote
- **Eval freshness joins `cmd/measure check`.** That check already
  finds released skills and compares hashes
- **Run state in the git folder.** It needs no ignore rule, and
  removing the worktree removes it

- **Checks first, then the verifier and the reviewer.** The verifier
  reads the result of `make ci` and the commit log, and treats each
  message as a claim. Confirmed on 2026-12-15
- **The reviewer judges and can be turned off.** It has no "broken
  rule" class, since `make ci` checks rules a script can check.
  Confirmed on 2026-12-15
- **Herdr stays optional.** Only `scripts/worktree.sh` talks to it

## Dependencies

- `msb` (microsandbox) on the host, as for evals today
- `git` 2.38 or later, for `merge-tree --write-tree`
- `gh`, logged in, for status and the pull request
- Herdr is not a dependency. With it, `kobo new` opens a space
- Python 3 on the host and in the image, for the clear-writing check
- `gopkg.in/yaml.v3`, already in `go.mod`
- The node image's Debian base has `git`. The toolchain adds Go,
  `templ` and Python

### Risks

The spec's Risks section lists three, and all three ran. The
sandbox changes above come from their notes in `notes/`. The TLS
proxy, memory and CPUs come from `toolchain.md`. Modes, links and the
bundle come from `files.md`, and results and limits from
`claude-p.md`
