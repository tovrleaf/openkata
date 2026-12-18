# Tasks: kobo, the Factory

The risk tests ran before approval, and their notes are in `notes/`.
The tasks come in stages, and each stage leaves something that
works:

- Tasks 1–9 move the sandbox and evals to `internal/` and add
  `kobo eval`. `openkata-eval` goes at the end of this stage
- Tasks 10–14 add `make ci`, put it in the pull request build and
  remove the git hooks
- Tasks 15–19 start and plan work items
- Tasks 20–22 build a work item
- Tasks 23–24 verify and review it
- Tasks 25–28 open the pull request and write the docs
- Tasks 29–33 fix what the verifier and the reviewer found
- Tasks 34–38 fix what the second review found, and fold the agent
  workflow page into the kobo page
- Tasks 39–43 fix what the third review found
- Task 44 gives the kobo-only prompts and profile the `kobo-` prefix
- Task 45 brings the site release steps in `RELEASING.md` up to date
- Task 46 lets the PR writer find the fragment and commit rules through
  `AGENTS.md`
- Task 47 folds the reviewer's profile into the `kobo-review` skill
- Task 48 gives a run that passed its rounds again after the branch
  changes
- Task 49 keeps the approved spec as it was approved
- Task 50 moves three pieces of `internal/factory` to the files they
  belong in
- Task 51 fixes how snapshots are found, built and cleaned up
- Tasks 52–66 fix what the review of the whole branch found

Once task 22 is done, `kobo run` can build the later tasks itself.

## Tasks

### 1. Move the sandbox to `internal/sandbox`
- **Status**: Done
- **Goal**: The harness, token, microsandbox, snapshot and tar code
  live in one package that both `kobo` and `openkata-eval` use
- **Boundary**: `internal/sandbox/` (new), moved from
  `cmd/openkata-eval/`: `harness.go`, `harness_claude.go`,
  `token.go`, `microsandbox.go`, `snapshot.go`, `tarball.go` and
  their tests. `cmd/openkata-eval/` imports them
- **Key files**: `specs/0038-kobo/design.md` (Packages)
- **Depends**: None
- **Done when**: The moved code has the same behavior and tests, and
  `openkata-eval` runs as before. Exported names are the ones the
  design uses
- **Verify**: `go build -o bin/openkata-eval ./cmd/openkata-eval/ &&
  go test ./internal/sandbox/... ./cmd/openkata-eval/...`

### 2. Files with modes and links
- **Status**: Done
- **Goal**: A job's files keep their mode and can be links, both ways
- **Boundary**: `internal/sandbox/tarball.go`,
  `internal/sandbox/microsandbox.go` (`Job.Files`, `Result.Workspace`)
  and their tests. Callers in `cmd/openkata-eval/` change to the new
  types
- **Key files**: `specs/0038-kobo/notes/files.md`
- **Depends**: 1
- **Done when**: Tests pack and unpack an executable file and a link
  and get them back unchanged. A link that points outside the
  workspace is returned as a link, never followed
- **Verify**: `go test ./internal/sandbox/... -run 'Pack|Unpack'`

### 3. Toolchain in snapshots, bundle in jobs
- **Status**: Done
- **Goal**: A snapshot can add a toolchain after the harness, and a
  job can carry a git bundle that the VM clones into `/work`
- **Boundary**: `internal/sandbox/snapshot.go`,
  `internal/sandbox/microsandbox.go` and their tests
- **Key files**: `specs/0038-kobo/notes/toolchain.md`,
  `specs/0038-kobo/notes/files.md`
- **Depends**: 2
- **Done when**: The snapshot name hashes the image, the user and
  both lists of steps. An empty toolchain gives today's name. Every
  job runs with `--tls-intercept` and the toolchain's memory and
  CPUs. A job with a bundle clones it as the job's user, and creates
  a local `main`, before the command
- **Verify**: `go test ./internal/sandbox/... -run 'Snapshot|Bundle'`

### 4. Usage limit and tokens in the harness
- **Status**: Done
- **Goal**: The runner can tell a usage limit from a failure, and
  read the tokens a job used
- **Boundary**: `internal/sandbox/harness.go`,
  `internal/sandbox/harness_claude.go` and their tests
- **Key files**: `specs/0038-kobo/notes/claude-p.md`,
  `specs/0038-kobo/notes/claude-p-result.json`
- **Depends**: 1
- **Done when**: `ParseResult` reads the final text and the tokens
  from the result in the notes, copied to `internal/sandbox/testdata/`.
  `UsageLimit` finds no limit in it, and finds one with its reset
  time in a fixture built from the messages in the note.
  `AgentCommand` asks for JSON output
- **Verify**: `go test ./internal/sandbox/... -run 'Usage|Tokens'`

### 5. Settings in `openkata.yaml`
- **Status**: Done
- **Goal**: One settings file for the factory and evals, with flags
  on top
- **Boundary**: `internal/settings/` (new), `openkata.yaml` (new),
  `internal/sandbox/harness_claude.go` (token path)
- **Key files**: `cmd/openkata-eval/config.go`, spec 0038 (Settings)
- **Depends**: 1
- **Done when**:
  - The file in the spec parses, and a missing key gets its default
  - An unknown harness name is an error that lists the known ones
  - `.openkata-eval.yaml` or an `OPENKATA_EVAL_*` variable gives a
    warning that names the new setting
  - The token comes from the variable, then
    `~/.config/openkata/claude-token`. The old path still works,
    with a hint to move it. The `.gitignore` guard covers the new
    folder
- **Verify**: `go test ./internal/settings/... ./internal/sandbox/...`

### 6. Move evals to `internal/evals`
- **Status**: Done
- **Goal**: The eval runner is a package that `kobo eval` calls
- **Boundary**: `internal/evals/` (new), moved from
  `cmd/openkata-eval/`: `runner.go`, `judge.go`, `scoring.go`,
  `diff.go`, `output.go`, `completer.go`, the scenario code of
  `config.go`, and their tests
- **Key files**: `cmd/openkata-eval/main.go`
- **Depends**: 2, 5
- **Done when**: The tests pass in the new package, and the reports
  it writes are the same as before
- **Verify**: `go test ./internal/evals/...`

### 7. Hash what an eval tested
- **Status**: Done
- **Goal**: A report says which files it tested, and a report can be
  found to be current
- **Boundary**: `internal/measurements/` (`EvalContentHash`,
  `EvalCurrent`), `internal/evals/output.go` (`content_sha256`)
- **Key files**: `internal/measurements/measurements.go`,
  `internal/evalresults/evalresults.go`, spec 0038 (Current eval
  reports)
- **Depends**: 6
- **Done when**: The hash covers the files the spec lists and no
  others. A change to any of them changes it, and a change to a
  result or a changelog does not. The newest report for a model is
  current only when its hash matches. A report without the field is
  never current
- **Verify**: `go test ./internal/measurements/... ./internal/evals/...`

### 8. `kobo eval`
- **Status**: Done
- **Goal**: `kobo eval` replaces `openkata-eval`
- **Boundary**: `cmd/kobo/` (new): `main.go`, `eval.go`. `mk/dev.mk`
  (`eval-local` builds and calls `bin/kobo eval`)
- **Key files**: `cmd/openkata-eval/main.go`
- **Depends**: 3, 4, 7
- **Done when**: `kobo eval <path> --model m` takes the flags of
  `openkata-eval` and reads `openkata.yaml`. `--if-stale` skips a
  current report and says so. `make eval-local` works
- **Verify**: `go build -o bin/kobo ./cmd/kobo/ && go test
  ./cmd/kobo/...` and one real `make eval-local` run on a small skill

### 9. Remove `openkata-eval`
- **Status**: Done
- **Goal**: One eval tool is left
- **Boundary**: `cmd/openkata-eval/` (deleted), references to it in
  `mk/`, `scripts/`, `.gitignore` and `.github/`. Specs 0036 and
  0037 say `kobo eval`. Not the docs pages, which task 28 changes
- **Key files**: `grep -rn openkata-eval`
- **Depends**: 8
- **Done when**: `grep -rn openkata-eval` finds only the changelog,
  older specs and the docs that task 28 rewrites
- **Verify**: `go build ./... && go test ./...`

### 10. `make ci` and `make commit-check`
- **Status**: Done
- **Goal**: One target runs every check that needs no agent
- **Boundary**: `scripts/ci.sh` (new) and its test, `mk/dev.mk`
  (`ci`, `commit-check`), `Makefile` (help lines)
- **Key files**: `.github/workflows/build.yaml`,
  `scripts/githook/`, `.agents/skills/clear-writing/scripts/check.py`
- **Depends**: None
- **Done when**:
  - `make ci BASE=<ref>` runs the checks in the order the spec lists.
    It runs every check, then lists each failed one with its output
    and exits non-zero
  - Commit messages are checked with `--no-merges`
  - The committed `_templ.go` files are compared with what
    `templ generate` writes, with the version `go.mod` names
  - `make commit-check MSG=<file>` checks one message
  - A test runs the script on a temporary repository with one bad
    commit and sees exactly that check fail
- **Verify**: `make ci BASE=main` passes on this branch

### 11. Eval reports in `measure check`
- **Status**: Done
- **Goal**: A skill released in a branch needs a current eval report
- **Boundary**: `cmd/measure/check.go` and its test
- **Key files**: `internal/measurements/`
- **Depends**: 7
- **Done when**: A released skill without a current report for
  `evals.model` fails, with the command to run. A changed skill that
  is not released prints a note and passes. A skill without evals is
  not checked
- **Verify**: `go test ./cmd/measure/...`

### 12. The pull request build runs `make ci`
- **Status**: Done
- **Goal**: CI and `kobo` run the same checks
- **Boundary**: `.github/workflows/build.yaml`
- **Key files**: `scripts/ci.sh`
- **Depends**: 10, 11
- **Done when**: The workflow installs Go, `templ` and Python, then
  runs `make ci BASE=HEAD^1`. Its separate check steps are gone. The
  "Show the unreleased changes" step stays, since it never fails
- **Verify**: The pull request's own build passes

### 13. Remove the git hooks
- **Status**: Done
- **Goal**: Nothing depends on hooks
- **Boundary**: `scripts/githook/` (deleted), `mk/dev.mk` (`hooks`),
  `Makefile`, `AGENTS.md` (Writing section)
- **Key files**: `AGENTS.md`
- **Depends**: 10
- **Done when**: `grep -rn githook` finds nothing outside the
  changelog and specs. AGENTS.md says to run `make ci` before
  pushing, and still asks agents to use the clear-writing skill
- **Verify**: `make help` lists `ci` and `commit-check`, not `hooks`

### 14. The checks page
- **Status**: Done
- **Goal**: Every check is explained in one place
- **Boundary**: `web/docs/contributing/checks.md` (new),
  `web/docs/contributing/conventions.md`,
  `web/docs/contributing/index.md`, `AGENTS.md` (link)
- **Key files**: spec 0038 (Docs), `scripts/ci.sh`
- **Depends**: 12, 13
- **Done when**: For each check the page gives what it checks and
  why, and its command. It shows a failure, how to fix it, and where
  the check runs. It says how to run one check, how to set `BASE` and how
  to add a check
- **Verify**: `go test ./cmd/openkata-web/...`

### 15. `kobo new`
- **Status**: Done
- **Goal**: A work item starts with one command, with or without
  Herdr
- **Boundary**: `internal/factory/workitem.go` (new) and its test,
  `cmd/kobo/new.go` (new), `scripts/worktree.sh` (`open`)
- **Key files**: `scripts/worktree.sh`, `HERDR.md`
- **Depends**: 8
- **Done when**: `kobo new "<idea>"` makes `feature/<slug>` and
  `.worktrees/<slug>` from `main` and writes the brief. It refuses
  inside a worktree. With Herdr running it calls
  `scripts/worktree.sh open`, which opens the space and links the
  ignored files. Without Herdr it prints the folder and the brief
- **Verify**: `go test ./internal/factory/... -run New`

### 16. `kobo number`
- **Status**: Done
- **Goal**: A spec number no other branch holds, reserved by a push
- **Boundary**: `internal/factory/number.go` (new) and its test,
  `cmd/kobo/number.go` (new)
- **Key files**: `internal/gittest/`
- **Depends**: 15
- **Done when**: Tests with a temporary remote show that the number
  is one above every spec folder and branch number on all branches.
  The branch is renamed and pushed with an empty lease. A taken name
  moves to the next number
- **Verify**: `go test ./internal/factory/... -run Number`

### 17. `tasks.md` and `kobo approve`
- **Status**: Done
- **Goal**: The runner can read a plan and refuse a bad one
- **Boundary**: `internal/factory/tasks.go` (new) and its test,
  `cmd/kobo/approve.go` (new)
- **Key files**: `specs/0033-skill-eval-sandbox/tasks.md`,
  `skills/spec-workflow/references/spec-templates.md`
- **Depends**: 15
- **Done when**: Every `tasks.md` in `specs/` parses. Writing a
  status or a progress line changes only those lines. `approve`
  refuses a missing Depends or Boundary, an unknown task and a loop.
  It refuses a Standard or Deep spec without a Risks section, and a
  listed risk without its note.
  Then it sets the spec to Implementing and commits
- **Verify**: `go test ./internal/factory/... -run 'Tasks|Approve'`

### 18. Run state and `kobo status`
- **Status**: Done
- **Goal**: Every work item's phase and totals at a glance
- **Boundary**: `internal/factory/state.go`,
  `internal/factory/status.go` (new) and their tests,
  `cmd/kobo/status.go` (new)
- **Key files**: spec 0038 (Job log, Status)
- **Depends**: 17
- **Done when**: `run.json` and `jobs.jsonl` are written in the
  worktree's git folder. A second run is refused while the first
  lives. `status` shows each work item's phase, last commit, pull
  request and totals, and changes nothing. `gh` is behind an
  interface in tests
- **Verify**: `go test ./internal/factory/... -run 'State|Status'`

### 19. Skills to start and plan
- **Status**: Done
- **Goal**: The method of the first two stages lives in skills
- **Boundary**: `.agents/skills/kobo-start/` (new),
  `.agents/skills/kobo-plan/` (new)
- **Key files**: `skills/spec-workflow/`, `profiles/spec-planner/`
- **Depends**: 16, 17
- **Done when**: `kobo-start` calls `kobo new`. `kobo-plan` follows
  spec-workflow phases 1–3, and calls `kobo number` when the spec
  folder is made. For a Standard or Deep spec it asks what the plan
  assumes that nobody has seen work. It runs a risk test with the
  user for each answer. It writes Depends and a Boundary for every
  task.
  It ends with `kobo approve` once the user approves
- **Verify**: Read both skills against the spec's Planning section

### 20. The scheduler
- **Status**: Done
- **Goal**: Tasks start in the right order, two at a time
- **Boundary**: `internal/factory/schedule.go` (new) and its test
- **Key files**: spec 0038 (Concurrency, Building)
- **Depends**: 17, 18
- **Done when**: With a fake sandbox, tests show that Depends and
  Boundary conflicts are kept, and that no more than
  `factory.concurrency` jobs run. They show 3 tries a task, and a
  usage limit that is not a try. They show a conflict that runs again
  without a try, and a resumed run that skips Done tasks
- **Verify**: `go test ./internal/factory/... -run Schedule`

### 21. Apply and commit a builder's work
- **Status**: Done
- **Goal**: A builder's changes land as one checked commit
- **Boundary**: `internal/factory/apply.go` (new) and its test
- **Key files**: `specs/0038-kobo/design.md` (Applying a builder's
  work)
- **Depends**: 2, 10, 17
- **Done when**: Tests on temporary repositories show added, changed,
  removed and executable files applied. A change to `tasks.md` is
  dropped, and a link change stops the run. A moved `HEAD` merges or
  conflicts, and a failed check leaves `HEAD` and the worktree as
  they were. A hand edit in the worktree is never overwritten
- **Verify**: `go test ./internal/factory/... -run Apply`

### 22. `kobo run` builds
- **Status**: Done
- **Goal**: A work item builds with no user in the loop
- **Boundary**: `internal/factory/build.go` (new) and its test,
  `cmd/kobo/run.go` (new), `.agents/skills/kobo-build/` (new)
- **Key files**: `internal/evals/runner.go` (`agentJob`)
- **Depends**: 3, 4, 19, 20, 21
- **Done when**: Each task runs in a fresh VM with the files at
  `HEAD`, the repository's skills and no `.git`. The builder writes
  `/job/out/commit-msg`. Each job adds a line to the job log. A real
  run builds a two-task plan on a test branch
- **Verify**: `go test ./internal/factory/...`, then one real run

### 23. The verifier and the reviewer
- **Status**: Done
- **Goal**: Two fresh agents with their own instructions
- **Boundary**: `.agents/profiles/code-reviewer.md` (new),
  `.agents/skills/kobo-verify/` (new),
  `.agents/skills/kobo-review/` (new),
  `.agents/prompts/verify-spec.md` (new),
  `.agents/prompts/review-code.md` (new)
- **Key files**: `profiles/spec-validator/`,
  `.agents/prompts/validate-spec.md`
- **Depends**: None
- **Done when**: The verifier uses `spec-validator`, reads the `make
  ci` summary and the log, and treats messages as claims. The
  reviewer sorts findings as the spec says and has no rule class.
  Neither reads what the spec keeps from it. `/validate-spec` is
  unchanged
- **Verify**: Run `/verify-spec` and `/review-code` on this branch

### 24. `kobo run` verifies
- **Status**: Done
- **Goal**: Checks, evals, verification and review, with fix rounds
- **Boundary**: `internal/factory/verify.go` (new) and its test,
  `cmd/kobo/run.go`
- **Key files**: `specs/0038-kobo/design.md` (Verification)
- **Depends**: 11, 22, 23
- **Done when**: `make ci` runs in a VM from a bundle, and stale
  evals run and commit their reports. Then the verifier and reviewer
  run with the inputs the spec gives each. Each failed source adds
  one fix task, and after 3 rounds the run stops. A disabled
  reviewer is skipped
- **Verify**: `go test ./internal/factory/... -run Verify`

### 25. `kobo run` opens the pull request
- **Status**: Done
- **Goal**: A verified work item ends as a pull request
- **Boundary**: `internal/factory/pr.go` (new) and its test,
  `.agents/skills/kobo-pr/` (new), `cmd/kobo/run.go`
- **Key files**: `skills/github-create-pr/`, `mk/dev.mk` (`push`)
- **Depends**: 24
- **Done when**: The PR writer writes the description with "Review
  notes" and, when needed, a changelog fragment. The host checks the
  description, runs `make push YES=1` and `gh pr create`. `kobo`
  never merges
- **Verify**: `go test ./internal/factory/... -run PR`

### 26. ADR and the kobo page
- **Status**: Done
- **Goal**: The factory is explained in the kata words
- **Boundary**: `docs/adr/0013-*.md` (new),
  `web/docs/architecture/kobo.md` (new),
  `web/docs/architecture/agent-workflow.md`,
  `web/docs/architecture/index.md`, `README.md` (vocabulary row)
- **Key files**: spec 0038 (Words, Concurrency, Docs),
  `specs/0038-kobo/notes/`
- **Depends**: 25
- **Done when**: The page covers the path of a keiko, the two
  decisions, the settings, the concurrency table and Herdr being
  optional. Its VM section shows each role's files in and out, the
  bundle with its measured size, and links and modes. Its risk test
  section uses this spec's risks as the example. Every diagram on
  the new pages is an SVG file that follows the diagram conventions
  in `web/docs/contributing/conventions.md`, not ASCII
- **Verify**: `go test ./cmd/openkata-web/...`

### 27. AGENTS.md
- **Status**: Done
- **Goal**: Agents know about `kobo`
- **Boundary**: `AGENTS.md`
- **Key files**: spec 0038 (Docs)
- **Depends**: 13, 25
- **Done when**: It describes `kobo`, `openkata.yaml` and the push
  exception for `kobo number`. It names `/verify-spec` and
  `/review-code` next to `/validate-spec`
- **Verify**: Read it against the spec

### 28. The evals page, fragment and badges
- **Status**: Done
- **Goal**: The rest of the docs and the release notes
- **Boundary**: `web/docs/reference/evals.md`, other docs pages that
  name `openkata-eval`, `.changes/0038-kobo.md` (new), `README.md`
  (badges)
- **Key files**: `web/docs/contributing/conventions.md`
- **Depends**: 9, 26
- **Done when**: The evals page describes `kobo eval`, `--if-stale`
  and `openkata.yaml`. The fragment lists the changes, and `make
  badges` leaves `README.md` unchanged
- **Verify**: `make ci BASE=main`

### 29. Stopping a run uses up no tries
- **Status**: Done
- **Goal**: Ctrl-C or SIGTERM stops `kobo run` without counting a
  failed try or a verification round
- **Boundary**: `internal/factory/build.go`,
  `internal/factory/schedule.go`, `internal/factory/verify.go`
  (`Rounds`) and their tests
- **Key files**: `internal/sandbox/microsandbox.go` (a cancelled job
  returns `ErrTimeout`), `specs/0038-kobo/review-report.md`
- **Depends**: None
- **Done when**: A builder job ended by a cancelled context is
  stopped, not failed, and its try is not counted. The scheduler
  starts no attempt once the context is done. A round whose checks
  end in an error does not count, so a resumed run runs it again
- **Verify**: `go test ./internal/factory/... -run 'Cancel|Rounds'`

### 30. The fragment commit keeps the run verified
- **Status**: Done
- **Goal**: A failed push or `gh pr create` after the PR writer
  commits the changelog fragment resumes at the pull request
- **Boundary**: `internal/factory/pr.go` and its test,
  `cmd/kobo/run.go`
- **Key files**: `specs/0038-kobo/review-report.md`
- **Depends**: 25
- **Done when**: Once the fragment is committed, the run records the
  new HEAD as the verified commit before it pushes. A resumed run on
  that HEAD skips the rounds
- **Verify**: `go test ./internal/factory/... -run PR`

### 31. An eval that errors stops the run
- **Status**: Done
- **Goal**: A usage limit or VM error in an eval is not a failed eval
- **Boundary**: `internal/evals/runner.go`, `internal/evals/judge.go`,
  `internal/evals/scoring.go` and their tests, `cmd/kobo/eval.go`,
  `cmd/kobo/run.go`, `internal/factory/verify.go`
- **Key files**: `specs/0038-kobo/validation-report.md`,
  `specs/0038-kobo/review-report.md`
- **Depends**: 24
- **Done when**: The eval runner detects the usage limit in the
  agent's and the judge's results. When `kobo run` evaluates a skill
  and a scenario ends in an error, no report is written or committed
  and the run stops with that error. A usage limit stops it with
  `ErrLimit` and the reset time, as the verifier's jobs do. `kobo
  eval` by hand keeps writing its report
- **Verify**: `go test ./internal/evals/... ./cmd/kobo/...`

### 32. Eval jobs go in the run log
- **Status**: Done
- **Goal**: `kobo status` totals include the time and tokens of evals
- **Boundary**: `internal/evals/runner.go`, `internal/evals/judge.go`
  and their tests, `cmd/kobo/eval.go`, `cmd/kobo/run.go`
- **Key files**: `internal/factory/state.go` (`AddJob`)
- **Depends**: 31
- **Done when**: Each agent and judge job of an eval that `kobo run`
  starts adds a line to the run log. The line holds its role,
  scenario, time, tokens and result
- **Verify**: `go test ./internal/evals/... ./cmd/kobo/...`

### 33. The brief goes on the branch
- **Status**: Done
- **Goal**: The work item's branch holds its brief, as the spec says
- **Boundary**: `internal/factory/approve.go` and its test,
  `.agents/skills/kobo-plan/SKILL.md`,
  `web/docs/architecture/kobo.md`
- **Key files**: `internal/factory/workitem.go`,
  `specs/0038-kobo/validation-report.md`
- **Depends**: None
- **Done when**: `kobo approve` copies the brief into the spec folder
  as `brief.md` when it is not there, and commits it with the plan.
  The `kobo-plan` skill and the kobo page say where the brief ends up
- **Verify**: `go test ./internal/factory/... -run Approve`

### 34. Ctrl-C stops the evals of a run
- **Status**: Done
- **Goal**: The eval stage of `kobo run` stops with the run, and a
  killed run's eval VMs are removed by the next one
- **Boundary**: `cmd/kobo/eval.go`, `cmd/kobo/run.go` and their tests
- **Key files**: `internal/evals/runner.go`, `internal/evals/judge.go`,
  `internal/sandbox/microsandbox.go` (`NewNamedMsb`)
- **Depends**: 31
- **Done when**: The agent and judge VMs of an eval that `kobo run`
  starts get the run's context and its VM name prefix. A cancel ends
  them, and the eval writes no report
- **Verify**: `go test ./cmd/kobo/...`

### 35. `openkata.yaml` refuses numbers that break a run
- **Status**: Done
- **Goal**: A zero or negative number in the settings is an error,
  not a hang, a panic or an eval that always passes
- **Boundary**: `internal/settings/settings.go` and its test
- **Key files**: `internal/evals/runner.go` (`Run`)
- **Depends**: None
- **Done when**: `settings.Load` refuses a concurrency, try count,
  round count, timeout, CPU count or evals concurrency below 1. It
  also refuses a threshold outside 1–100, naming the key. The
  comment on `factory.concurrency` says it limits builder tasks
- **Verify**: `go test ./internal/settings/...`

### 36. `eval-start.sh` passes a model
- **Status**: Done
- **Goal**: The `openkata-eval-runner` script runs an eval again
- **Boundary**: `.agents/skills/openkata-eval-runner/`
- **Key files**: `mk/dev.mk` (`eval-local`)
- **Depends**: None
- **Done when**: The script takes the model as its second argument,
  passes it to `make eval-local`, and its usage says so
- **Verify**: `bash .agents/skills/openkata-eval-runner/scripts/eval-start.sh`
  without a model prints the usage

### 37. `make ci` runs after the eval reports
- **Status**: Done
- **Goal**: `make ci` checks the eval reports the round just wrote
- **Boundary**: `internal/factory/verify.go` and its test
- **Key files**: `specs/0038-kobo/validation-report.md`
- **Depends**: 31
- **Done when**: A round runs the stale evals and commits their
  reports first. Then it runs `make ci`, on a bundle that holds them
- **Verify**: `go test ./internal/factory/... -run Verify`

### 38. Fold the agent workflow page into the kobo page
- **Status**: Done
- **Goal**: One page explains how agents build a feature
- **Boundary**: `web/docs/architecture/agent-workflow.md` and
  `web/docs/architecture/agent-workflow/` (removed),
  `web/docs/architecture/kobo.md`, `web/docs/architecture/index.md`,
  `web/docs/contributing/conventions.md`, `cmd/openkata-web/` (a
  redirect and tests), `specs/0039-goldfish-spec-review/spec.md`
- **Key files**: `cmd/openkata-web/docs_handler.go`
- **Depends**: 26
- **Done when**: The kobo page lists the skills and rules of the
  `spec-planner` and `spec-validator` profiles. The diagram example in
  the conventions uses a kobo diagram. The old URL redirects to the
  kobo page, and nothing links to the removed page
- **Verify**: `go test ./cmd/openkata-web/...`

### 39. The plan check requires a known status
- **Status**: Done
- **Goal**: `kobo approve` refuses a task the run cannot build
- **Boundary**: `internal/factory/tasks.go` and its test
- **Key files**: `internal/factory/schedule.go` (which statuses run)
- **Depends**: None
- **Done when**: `Plan.Check` reports a task with no Status line, and
  one whose status is not Pending, Done, Deferred or Dropped
- **Verify**: `go test ./internal/factory/... -run Check`

### 40. Planning uses the planner's model
- **Status**: Done
- **Goal**: `factory.roles.planner` sets the model of the planning
  session
- **Boundary**: `cmd/kobo/new.go` and its test, `scripts/worktree.sh`,
  `scripts/scripts_test.go`
- **Key files**: `internal/settings/settings.go`
- **Depends**: None
- **Done when**: `kobo new` reads `openkata.yaml` and passes the
  planner's model to `claude` with `--model`. It does so both in the
  command it prints and in the Herdr space, where `worktree.sh open`
  takes the model as an optional third argument
- **Verify**: `go test ./cmd/kobo/... ./scripts/...`

### 41. A resumed run checks the round limit first
- **Status**: Done
- **Goal**: A run that used its last round builds nothing more
- **Boundary**: `internal/factory/verify.go` (`Rounds`) and its test
- **Key files**: `cmd/kobo/run.go` (`--verification-rounds`)
- **Depends**: 29
- **Done when**: A resumed run whose rounds are used up stops before
  it builds, and says how to allow more rounds
- **Verify**: `go test ./internal/factory/... -run Rounds`

### 42. A new run gives a failed task fresh tries
- **Status**: Done
- **Goal**: No "try 4 of 3", and job-log errors go to the run's output
- **Boundary**: `internal/factory/schedule.go`,
  `internal/factory/build.go` and their tests, `cmd/kobo/run.go`
- **Key files**: `internal/factory/state.go` (`Run.Tries`)
- **Depends**: 29
- **Done when**: When `kobo run` starts again after a task used all
  its tries, that task's tries start from 0 and the run says so. Tries
  of other tasks carry over as before. The builder writes job-log
  errors to its `Out` writer
- **Verify**: `go test ./internal/factory/... -run 'Schedule|Builder'`

### 43. `kobo approve` finds the Draft status line
- **Status**: Done
- **Goal**: The approval changes the status, or fails
- **Boundary**: `internal/factory/approve.go` and its test
- **Key files**: `internal/factory/workitem.go` (`FindSpec`)
- **Depends**: 33
- **Done when**: The status line changes to Implementing with
  trailing spaces or CRLF line endings too. When no line changes,
  `kobo approve` fails and commits nothing
- **Verify**: `go test ./internal/factory/... -run Approve`

### 44. The kobo-only prompts and profile start with `kobo-`
- **Status**: Done
- **Goal**: Every local file that only the factory uses has the
  `kobo-` prefix, as its skills do
- **Boundary**: `.agents/prompts/verify-spec.md` and `review-code.md`
  become `kobo-verify-spec.md` and `kobo-review-code.md`.
  `.agents/profiles/code-reviewer.md` becomes `kobo-code-reviewer.md`.
  The text that names them changes with them
- **Key files**: `AGENTS.md`, `web/docs/architecture/kobo.md`,
  `.agents/skills/kobo-review/SKILL.md`
- **Depends**: 24
- **Done when**: No file outside the reports, the task plan and the
  progress log names the old prompts or the old profile
- **Verify**: `make ci BASE=main`

### 45. `RELEASING.md` describes the automatic site release
- **Status**: Done
- **Goal**: `RELEASING.md` agrees with `AGENTS.md` and the deploy
  workflow on how the site is released
- **Boundary**: The "Releasing the site" section of `RELEASING.md`
- **Key files**: `.github/workflows/deploy.yaml`,
  `web/docs/contributing/release-site.md`
- **Depends**: none
- **Done when**: The section says the deploy workflow tags each
  release and writes its notes. Only `v1.0.0` is tagged by hand. The
  section links to the release page of the docs
- **Verify**: `make ci BASE=main`

### 46. The PR writer finds its rules through `AGENTS.md`
- **Status**: Done
- **Goal**: The `kobo-pr` skill names no file that only this
  repository has
- **Boundary**: Step 4 of `.agents/skills/kobo-pr/SKILL.md`
- **Key files**: `AGENTS.md`
- **Depends**: 25
- **Done when**: Step 4 follows the fragment rules that `AGENTS.md`
  links to, and the commit rules that it names. It names neither
  `conventions.md` nor `rules/git-naming/RULE.md`
- **Verify**: `make ci BASE=main`

### 47. The reviewer's instructions live in one file
- **Status**: Done
- **Goal**: The reviewer's instructions are not split between a
  profile and a skill that repeat each other
- **Boundary**: `.agents/profiles/kobo-code-reviewer.md` is removed,
  and its rules move into `.agents/skills/kobo-review/SKILL.md`. The
  text that names the profile changes with it
- **Key files**: `web/docs/architecture/kobo.md`, `AGENTS.md`, specs
  0038 and 0040
- **Depends**: 44
- **Done when**: Each rule of the profile is in the skill once, and no
  file outside the reports and the progress log names the profile
- **Verify**: `make ci BASE=main`, and `/kobo-review-code` still finds
  what the old reviewer found

### 48. A run that passed gets its rounds again
- **Status**: Done
- **Goal**: A run that passed verification and then changed does not
  stop as if its rounds failed
- **Boundary**: `Rounds` in `internal/factory/verify.go` and its test
- **Key files**: `cmd/kobo/run.go`, `internal/factory/state.go`
- **Depends**: 41
- **Done when**: A run with a passed commit on record starts again
  from round 1 when the branch has changed since. A run whose rounds
  failed still stops before it builds
- **Verify**: `go test ./internal/factory/... -run Rounds`

### 49. The approved spec stays as it was approved
- **Status**: Done
- **Goal**: The verifier checks the code against the spec the user
  approved, not one changed after approval
- **Boundary**: `internal/factory/apply.go`,
  `internal/factory/approve.go`, `internal/factory/verify.go`, their
  tests, `cmd/kobo/run.go`, `cmd/kobo/approve.go`,
  `.agents/skills/kobo-build/SKILL.md`, `web/docs/architecture/kobo.md`
  and `specs/0038-kobo/spec.md`
- **Key files**: `internal/factory/state.go`
- **Depends**: 43
- **Done when**: The host fails a try that changes the spec folder,
  apart from `tasks.md`. `kobo run` and each round stop when `spec.md`
  changed after its approval commit. `kobo approve` approves the
  changed spec again with an empty commit
- **Verify**: `go test ./internal/factory/... ./cmd/kobo/...`

### 50. Each piece of the factory sits in the file it belongs to
- **Status**: Done
- **Goal**: `schedule.go` holds the scheduler, and the code it does not
  own sits where it is used
- **Boundary**: `internal/factory/schedule.go`,
  `internal/factory/state.go`, `internal/factory/tasks.go`,
  `internal/factory/verify.go` and the tests of the scheduler and the
  plan
- **Key files**: none
- **Depends**: 49
- **Done when**: `ErrLimit` is in `state.go`, and `Overlaps` and its
  helpers are in `tasks.go` with their test. `Verify` uses
  `specNumber`. No behaviour changes
- **Verify**: `go test ./internal/factory/... ./cmd/kobo/...`

### 51. Snapshots are found, built and cleaned up safely
- **Status**: Done
- **Goal**: Old snapshots do not pile up, two processes do not build
  one snapshot at once, and a snapshot check fails for the right
  reason
- **Boundary**: `internal/sandbox/snapshot.go`,
  `internal/sandbox/microsandbox.go`, their tests,
  `internal/evals/eval_test.go`, `cmd/kobo/eval.go`,
  `cmd/kobo/main.go`, `cmd/kobo/snapshots.go` (new) and its test,
  `web/docs/architecture/kobo.md`, `web/docs/reference/evals.md` and
  `specs/0038-kobo/spec.md`
- **Key files**: `cmd/kobo/run.go`
- **Depends**: 34
- **Done when**: Ensure reads `msb snapshot list` and reports an msb
  error without building. A file lock lets one process build a
  snapshot while the others wait. `kobo eval` builds its snapshots
  with the run's context. Snapshot and VM names start with
  `openkata-`. `kobo snapshots` lists the snapshots, and `--prune`
  removes the ones the settings no longer use
- **Verify**: `go test ./internal/sandbox/... ./cmd/kobo/...`

### 52. `make ci` fails a check at its first failed command
- **Status**: Done
- **Goal**: A check that fails part way never prints ok
- **Boundary**: `scripts/ci.sh`, `scripts/scripts_test.go`, `mk/dev.mk`
- **Key files**: `web/docs/contributing/checks.md`
- **Depends**: 14
- **Done when**: Each check runs in a subshell with `set -e`, outside
  any `if`. A failed `templ generate` or badges script fails its check.
  `ONLY` allows a space after a comma. `make ci` no longer repeats the
  defaults of `ci.sh`
- **Verify**: `go test ./scripts/...`

### 53. A passed commit resets the round count only once
- **Status**: Done
- **Goal**: The round limit holds after a work item once passed
- **Boundary**: `Rounds` in `internal/factory/verify.go` and its test
- **Key files**: `cmd/kobo/run.go`
- **Depends**: 48
- **Done when**: When `Rounds` starts the count again, it forgets the
  passed commit. Rounds that fail after that count, and a later run
  that used them stops before it builds
- **Verify**: `go test ./internal/factory/... -run Rounds`

### 54. A fix task may explain a finding in a report
- **Status**: Done
- **Goal**: A wrong finding does not use up every try
- **Boundary**: `internal/factory/apply.go` and its test,
  `.agents/skills/kobo-build/SKILL.md`, `web/docs/architecture/kobo.md`
  and `specs/0038-kobo/spec.md`
- **Key files**: `internal/factory/verify.go` (`fixTask`)
- **Depends**: 49
- **Done when**: The host commits a builder's change to
  `validation-report.md` or `review-report.md`. Every other file of
  the spec folder stays refused
- **Verify**: `go test ./internal/factory/... -run Apply`

### 55. A git failure is not taken for a merge conflict
- **Status**: Done
- **Goal**: A broken repository stops the run, and starts no more VMs
- **Boundary**: `internal/factory/apply.go`,
  `internal/factory/workitem.go` and its test
- **Key files**: none
- **Depends**: 21
- **Done when**: `Apply` reads git's exit status. Only status 1 is a
  merge conflict, or no ignored file. Any other status stops the run
- **Verify**: `go test ./internal/factory/...`

### 56. An eval that did not finish is never current
- **Status**: Done
- **Goal**: A report with a scenario that never ran does not count as
  up to date
- **Boundary**: `internal/evals/output.go` and its test,
  `cmd/kobo/eval.go`, `web/docs/reference/evals.md`
- **Key files**: `internal/measurements/evals.go`
- **Depends**: 31
- **Done when**: A report gets its content hash only when every
  scenario finished. `kobo eval` says when a report does not count as
  current
- **Verify**: `go test ./internal/evals/... ./cmd/kobo/...`

### 57. A second `worktree.sh open` works, and `eval-start.sh` goes
- **Status**: Done
- **Goal**: Opening a worktree again after Herdr failed works, and no
  script stays that nothing runs
- **Boundary**: `scripts/worktree.sh`, `scripts/scripts_test.go`,
  `.agents/skills/openkata-eval-runner/scripts/eval-start.sh` (removed)
  and `.agents/skills/openkata-eval-runner/CHANGELOG.md`
- **Key files**: `cmd/kobo/new.go`
- **Depends**: 40
- **Done when**: `open` skips a link that is there already. The
  eval runner's `eval-start.sh` is removed, and its changelog says so
- **Verify**: `go test ./scripts/...`

### 58. A run is held by a lock, not a process ID
- **Status**: Done
- **Goal**: A dead run never blocks the next one
- **Boundary**: `internal/factory/state.go`,
  `internal/factory/status.go` and their test
- **Key files**: `cmd/kobo/run.go`
- **Depends**: 20
- **Done when**: `Start` takes an flock on `run.lock` in the state
  folder and keeps it while the process lives. A second run refuses
  while the lock is held. `kobo status` shows a run as building only
  while its lock is held. A process ID in `run.json` that another
  program now has blocks nothing
- **Verify**: `go test ./internal/factory/...`

### 59. Prune and approve wait for a running build
- **Status**: Done
- **Goal**: Neither command breaks a build that is running
- **Boundary**: `internal/factory/status.go`,
  `internal/factory/approve.go`, their tests, `cmd/kobo/snapshots.go`,
  `web/docs/architecture/kobo.md` and `specs/0038-kobo/spec.md`
- **Key files**: `internal/factory/state.go`
- **Depends**: 58
- **Done when**: `kobo snapshots --prune` refuses while `kobo run` runs
  in any worktree, and names them. `kobo approve` refuses while it runs
  in the work item
- **Verify**: `go test ./internal/factory/... ./cmd/kobo/...`

### 60. An eval hashes what git would commit
- **Status**: Done
- **Goal**: A report made on the host is current in the PR build too
- **Boundary**: `internal/measurements/evals.go`,
  `internal/evals/runner.go`, their tests, `cmd/kobo/eval.go`,
  `.gitignore` and `web/docs/reference/evals.md`
- **Key files**: `cmd/measure/check.go`
- **Depends**: 31
- **Done when**: In a git repository, the eval sends and hashes only
  files git would commit. A file git ignores changes nothing. `kobo
  eval` names the files it reads that are not committed yet
- **Verify**: `go test ./internal/measurements/... ./internal/evals/...`

### 61. A 429 without a reset time is retried
- **Status**: Done
- **Goal**: A short rate limit does not stop an eval or a run
- **Boundary**: `internal/sandbox/harness_claude.go`, its test,
  `internal/evals/runner_test.go` and
  `specs/0038-kobo/notes/claude-p.md`
- **Key files**: `internal/evals/runner.go`
- **Depends**: 31
- **Done when**: `UsageLimit` finds the limit when the CLI's message
  says so, or when a 429 names a reset time. A 429 without one goes
  to the rate-limit retry
- **Verify**: `go test ./internal/sandbox/... ./internal/evals/...`

### 62. Each role takes only the settings it reads
- **Status**: Done
- **Goal**: No setting is accepted that does nothing
- **Boundary**: `internal/settings/settings.go` and its test,
  `cmd/kobo/run.go`, `cmd/kobo/snapshots.go`, `cmd/kobo/new_test.go`,
  `openkata.yaml`, `web/docs/architecture/kobo.md` and
  `specs/0038-kobo/spec.md`
- **Key files**: `cmd/kobo/new.go`
- **Depends**: 36
- **Done when**: The planner takes a model only. The reviewer takes a
  model and `enabled`, and runs on the verifier's harness. No other
  role, nor the judge, takes `enabled`. A key a role does not take
  stops `kobo` as an unknown key
- **Verify**: `go test ./internal/settings/... ./cmd/kobo/...`

### 63. No code for formats and state nothing uses
- **Status**: Done
- **Goal**: The parser reads one format, and `run.json` holds only what
  something reads
- **Boundary**: `internal/factory/tasks.go`,
  `internal/factory/schedule.go`, `internal/factory/state.go`,
  `internal/factory/status.go`, their tests, `cmd/kobo/run.go` and
  `web/docs/architecture/kobo.md`
- **Key files**: `specs/0018-catalog-enhancements/tasks.md`
- **Depends**: 13
- **Done when**: `ParseTasks` reads only `### N.` tasks, and a Boundary
  names only backticked paths. `run.json` has no `running` or `started`.
  `kobo status` says why a failed run stopped
- **Verify**: `go test ./internal/factory/... ./cmd/kobo/...`

### 64. The eval runner takes the context
- **Status**: Done
- **Goal**: A cancel ends an eval's VMs with no wrapper, by hand too
- **Boundary**: `internal/evals/` and `cmd/kobo/eval.go`, with their
  tests
- **Key files**: `cmd/kobo/run.go`
- **Depends**: 31
- **Done when**: `Runner.Run` and `Completer.Complete` take a context
  and pass it to each VM. A cancel is not retried. `boundSandbox` and
  `bindContext` are gone. `kobo eval` by hand stops its VMs on Ctrl-C
- **Verify**: `go test ./internal/evals/... ./cmd/kobo/...`

### 65. Settings list the known harnesses themselves
- **Status**: Done
- **Goal**: One call loads the settings and names a bad harness
- **Boundary**: `internal/settings/settings.go` and its test,
  `cmd/kobo/` and `cmd/measure/check.go`
- **Key files**: `internal/sandbox/harness.go`
- **Depends**: 62
- **Done when**: `settings.Load` takes the known harness names, or nil
  for any, and its error lists them. `knownHarness`,
  `ErrUnknownHarness` and `loadSettings` are gone
- **Verify**: `go test ./internal/settings/... ./cmd/...`

### 66. kobo run calls the eval, not the command line
- **Status**: Done
- **Goal**: The run passes its settings to the eval in place of flags
- **Boundary**: `cmd/kobo/eval.go`, `cmd/kobo/run.go` and
  `cmd/kobo/eval_test.go`
- **Key files**: `internal/factory/verify.go`
- **Depends**: 64, 65
- **Done when**: `runEval` reads the flags and settings into a
  `skillEval`, whose `run` runs the eval and returns its result or
  why it stopped. `kobo run` builds a `skillEval` from the settings it
  loaded. `evalHooks` and `evalOutcome` are gone
- **Verify**: `go test ./cmd/kobo/...`

### 67. Eval flags get the checks the settings get
- **Status**: Done
- **Goal**: A mistyped eval flag stops `kobo eval` in place of a false
  fail
- **Boundary**: `cmd/kobo/eval.go`, `internal/evals/scenario.go`,
  `cmd/kobo/eval_test.go` and `internal/settings/settings_test.go`
- **Key files**: `internal/settings/settings.go`
- **Depends**: 66
- **Done when**: `--threshold` outside 1–100 and a `--timeout` of 0 or
  less exit 2. The eval timeout stays a duration, so one under a
  second is not 0. `TestLoadRepositoryFile` passes with an old
  variable set
- **Verify**: `go test ./cmd/kobo/... ./internal/settings/...`

### 68. Code nothing uses is gone
- **Status**: Done
- **Goal**: No field, flag or branch that does nothing stays
- **Boundary**: `internal/evals/scenario.go`, `internal/factory/build.go`,
  `internal/sandbox/` with its tests, `cmd/kobo/eval.go`,
  `cmd/kobo/number.go` and `cmd/openkata-web/docs_handler.go`
- **Key files**: `internal/sandbox/snapshot.go`
- **Depends**: 66
- **Done when**: `evals.Config.Warnings`, `Snapshots.LockDir`,
  `NewMsb`, `kobo number --remote` and the `README.md` delete in
  `Skills` are gone. The moved-page lookup in the docs handler is one
  map read
- **Verify**: `go test ./...`

### 69. One VM job runner for every role
- **Status**: Done
- **Goal**: The builder, the verifier and the PR writer run their VM
  jobs the same way, Ctrl-C included
- **Boundary**: `internal/factory/vm.go` (new), `build.go`, `verify.go`,
  `pr.go`, `schedule.go`, `state.go` and their tests in
  `internal/factory/`, `cmd/kobo/run.go` and `cmd/kobo/snapshots.go`
- **Key files**: `internal/sandbox/microsandbox.go`
- **Depends**: 63
- **Done when**: A `VM` holds the harness, snapshot, sandbox and limits,
  and its `run` logs each job. A cancel is "stopped" in every role,
  not "timed out". A usage limit is a `LimitReached` that wraps
  `ErrLimit`. `kobo run` makes each role's VM with one helper
- **Verify**: `go test ./internal/factory/... ./cmd/kobo/...`

### 70. The token is read from one file only
- **Status**: Done
- **Goal**: No code stays for a file that has moved
- **Boundary**: `internal/sandbox/harness_claude.go`,
  `internal/sandbox/harness_test.go`, `web/docs/reference/evals.md`
  and `specs/0038-kobo/spec.md`
- **Key files**: `internal/sandbox/token.go`
- **Depends**: 34
- **Done when**: `NewClaudeCode` reads `CLAUDE_CODE_OAUTH_TOKEN`, then
  `~/.config/openkata/claude-token`. The fallback to the eval runner's
  old file and its test are gone
- **Verify**: `go test ./internal/sandbox/...`

### 71. A failed eval report still fails the round
- **Status**: Done
- **Goal**: A round never passes with a failing eval report committed
- **Boundary**: `internal/factory/verify.go` and its test
- **Key files**: `internal/measurements/evals.go`
- **Depends**: 69
- **Done when**: When a skill's report is current, the verifier does
  not run the eval again, but reads the report. A report that failed
  is a failure of the round, with the report as its source
- **Verify**: `go test ./internal/factory/...`

### 72. Approve takes in plan edits not committed yet
- **Status**: Done
- **Goal**: Approving again approves the plan as it is on disk
- **Boundary**: `internal/factory/approve.go` and its test,
  `cmd/kobo/approve.go`, `web/docs/architecture/kobo.md` and
  `specs/0038-kobo/spec.md`
- **Key files**: `cmd/kobo/run.go`
- **Depends**: 49
- **Done when**: On an Implementing spec, `kobo approve` sees edits to
  the spec folder that are not committed. It commits them in the
  approval commit, and no longer says the plan is approved already
- **Verify**: `go test ./internal/factory/...`

### 73. A test covers resuming at the pull request
- **Status**: Done
- **Goal**: A rerun after verification goes to the pull request, and a
  test says so
- **Boundary**: `cmd/kobo/run.go` and `cmd/kobo/run_test.go`
- **Key files**: `internal/factory/state.go`
- **Depends**: 69
- **Done when**: `verifyAndOpen` holds the skip of a run verified at
  HEAD and the PR step's committed hook. A test checks the skip, the
  rounds at another commit, the hook and a failed round
- **Verify**: `go test ./cmd/kobo/...`

### 74. A factory job waits out a short rate limit
- **Status**: Done
- **Goal**: A 429 with no reset time costs no try and stops no run
- **Boundary**: `internal/factory/vm.go` and its test
- **Key files**: `internal/sandbox/harness_claude.go`
- **Depends**: 61, 69
- **Done when**: `VM.run` runs a job again after 30 seconds, then after
  2 minutes, when its result is an error with status 429. Each refused
  job is logged as rate limited. A cancel ends the wait
- **Verify**: `go test ./internal/factory/...`

### 75. Changes outside spec 0038 go to their own pull requests
- **Status**: Done
- **Goal**: This pull request holds only spec 0038 and what it names
- **Boundary**: `specs/0041-renovate/` (removed), `RELEASING.md` and
  `web/docs/architecture/infrastructure-diagram.md` with its folder
- **Key files**: `specs/0038-kobo/validation-report.md`
- **Depends**: None
- **Done when**: Spec 0041, the `RELEASING.md` fix and the SVG
  infrastructure diagram are as on main here. Each one goes on its own
  branch: `docs/renovate-spec`, `docs/releasing-site` and
  `docs/infrastructure-svg`
- **Verify**: `git diff main -- RELEASING.md specs/0041-renovate web/docs/architecture/infrastructure-diagram*`
  prints nothing

### 76. The second review is on record, with its doc fixes
- **Status**: Done
- **Goal**: The review of the fixes is committed, and the docs say what
  the code does
- **Boundary**: `specs/0038-kobo/review-report.md`,
  `internal/factory/approve.go`, `cmd/kobo/approve.go` and
  `web/docs/architecture/kobo.md`
- **Key files**: `internal/factory/vm.go`
- **Depends**: 71, 72, 73, 74
- **Done when**: The report has the second review. The approve help
  says which changes it approves again. The kobo page says a short
  rate limit does not stop a run
- **Verify**: `go test ./cmd/kobo/... ./internal/factory/...`

## Progress Log

- 2026-12-16, task 1: moved the sandbox and its tests to
  `internal/sandbox`, with the names other packages use exported.
  `cmd/openkata-eval/sandbox.go` holds type aliases until task 6. The
  unit tests and both integration tests against real VMs pass

- 2026-12-16, task 2: job and workspace files are `sandbox.File`, with
  a mode or a link target. Tar keeps both ways, and a link is never
  followed. The eval code keeps today's behavior through
  `sandbox.Text`. The integration test sends a script and a link
  through a real VM

- 2026-12-16, task 3: `sandbox.Toolchain` adds install steps after the
  harness, and an empty one keeps today's snapshot names. Every job
  runs with `--tls-intercept`, and a job can set memory, CPUs and a
  git bundle to clone. A new integration test builds a toolchain
  snapshot and clones a bundle in a real VM

- 2026-12-16, task 4: `AgentCommand` asks for JSON. `ParseResult`
  reads the final text, the error fields and the tokens, and
  `UsageLimit` finds a limit and its reset time. The real result and
  a built limit result are in `internal/sandbox/testdata/`. Beyond
  the boundary, the eval runner now takes the agent's text from the
  JSON, so the judge sees what it saw before

- 2026-12-16, task 5: `internal/settings` reads `openkata.yaml` over
  the defaults, rejects unknown keys and harnesses, and warns about
  the old eval settings. `openkata.yaml` holds the toolchain from the
  risk test, with `templ` at the version `go.mod` names. The token
  moves to `~/.config/openkata/`, and the old file still works with a
  hint. The integration switch is now `OPENKATA_INTEGRATION`

- 2026-12-16, task 6: the runner, judge, scoring, diff, report and
  scenario code moved to `internal/evals` with their tests and test
  data. They use `internal/sandbox` directly, so the aliases are gone.
  `cmd/openkata-eval` keeps only its flags and its old settings file
  until task 9 removes it

- 2026-12-16, task 7: `EvalContentHash` hashes the files the runner
  copies, as `exclude.FromInstall` picks them, plus each scenario's
  task, settings, criteria and inputs. New reports store it as
  `content_sha256`. `EvalCurrent` checks the newest report for a
  model against the files now

- 2026-12-16, task 8: `kobo eval` takes the flags of `openkata-eval`
  and reads `openkata.yaml`. `--timeout` takes seconds or a duration,
  and `--if-stale` skips a current report. `make eval-local` builds
  and calls `bin/kobo`. A real run on `github-create-pr` with Haiku
  scored and wrote a report with `content_sha256`

- 2026-12-16, task 9: `cmd/openkata-eval` is deleted, with its make
  target. The `openkata-eval-runner` local skill and specs 0036 and
  0037 say `kobo eval` and point at the new files. The old name is
  still in the skill's own name and in older specs. The code that
  reads the old token and settings files names it too. So does
  `web/docs/reference/evals.md`, which task 28 rewrites

- 2026-12-16, task 10: `scripts/ci.sh` runs nine named checks against
  the merge base of `BASE` and `HEAD`. `ONLY` picks some of them. It
  builds `changelog` and `measure` from its own repository, so its
  test runs it on throwaway repositories. It runs templ as
  `templ@<version from go.mod>`, since the go.mod copy would need more
  go.sum entries. The committed templates were from v0.3.1001, so
  they are regenerated with v0.3.1020. The only change is where
  `EscapeString` is called

- 2026-12-16, task 11: `measure check` reads `evals.model` from
  `openkata.yaml`. A pending release of a skill with evals needs a
  current report for that model, and the error gives the
  `make eval-local` command. A skill released in base that changed
  since base gets a note when its report is not current. The report
  is compared with the working tree, also for a release tagged on the
  branch. Released means the version differs from the base's. The tag
  `skills/commit-conventions/v1.4.0` sits on `ace2483`, a commit no
  branch holds. So a tag alone would have asked every pull request
  for an eval of that skill

- 2026-12-16, task 12: the pull request build sets up Go and Python,
  shows the unreleased changes, then runs `make ci BASE=HEAD^1`. The
  build needs no templ install step, since `make ci` runs it at the go.mod
  version. `make ci BASE=HEAD^1` passed on a merge of this branch into
  `main` in a throwaway worktree

- 2026-12-16, task 13: `scripts/githook/`, `make hooks` and its help
  line are gone. AGENTS.md says to run `make ci` before pushing and
  `make commit-check` before committing. `grep githook` still finds
  `skills/clear-writing/references/git-hooks.md`. That page offers
  hooks to people who install the skill, so it stays

- 2026-12-16, task 14: `web/docs/contributing/checks.md` explains
  each of the nine checks with its command, a real failure and the
  fix. It shows how to set `BASE`, run one check, check a message and
  add a check. Its diagram is an SVG. The examples come from runs on
  throwaway repositories. `conventions.md`, the contributing index and
  AGENTS.md link to it

- 2026-12-16, task 15: `kobo new "<idea>"` makes `feature/<slug>` and
  `.worktrees/<slug>` from `main`. It writes the brief to
  `kobo/brief.md` in the worktree's git folder, so git never sees it.
  The brief names the `kobo-plan` skill by its path, since Claude Code
  has no `.claude/skills` link here. With Herdr it runs the new
  `scripts/worktree.sh open`, and `new` now calls it too. Without Herdr
  it prints the command that starts planning

- 2026-12-16, task 16: `kobo number` fetches and takes one more than
  every `specs/NNNN-*` folder and `<type>/NNNN-*` name on all branches.
  It renames the branch and pushes it with an empty lease. Git skips
  the lease when origin's branch is at the same commit, which is true
  of two new work items at `main`. So `kobo number` also asks origin
  with `ls-remote` before it pushes. AGENTS.md now allows the push,
  ahead of task 27

- 2026-12-16, task 17: `ParseTasks` reads both task formats in
  `specs/`, and all 26 files write back unchanged. `SetStatus` and
  `AddProgress` change only their lines. `kobo approve` finds the spec
  from the number in the branch name. It refuses a plan that fails
  `Check`, a Deep spec without `design.md`, and a missing Risks
  section. Each risk must name its note in backticks, and the note
  must exist. Starting `kobo run` after approval comes with task 20

- 2026-12-16, task 18: `run.json` and `jobs.jsonl` live in `kobo/` in
  the worktree's git folder. `Start` refuses while another live
  process owns the run, and takes over a stopped run with its tries.
  A job line cut off by a crash no longer swallows the next one:
  `AddJob` starts a new line first. `kobo status` reads the worktrees,
  the spec status, the run state and `gh`, and changes nothing. On
  this repository it shows `feature/0038-kobo` as approved

- 2026-12-16, task 19: `kobo-start` checks it is in the main checkout
  and runs `kobo new`. `kobo-plan` reads the brief from the state
  folder and follows spec-workflow phases 1–3. It runs `kobo number`
  when it makes the spec folder. For Standard and Deep specs it asks
  the risk question and runs a risk test with the user for each risk.
  The Risks section names each note in backticks, as `kobo approve`
  checks. It ends with `kobo approve` once the user approves. Starting
  `kobo run` from `approve` waits for task 20

- 2026-12-16, task 20: the scheduler runs tasks through a `Worker`,
  so its tests need no VM. A task starts once its Depends are done and
  its Boundary overlaps no running task. A folder ending in `/` covers
  its files, and `*` overlaps everything. A failed check is a try. A
  conflict and the usage limit are not. On a limit the scheduler lets
  running jobs end, then waits or stops. The tests pass under `-race`

- 2026-12-16, task 21: `Apply` builds the task's tree in a temporary
  index and merges a moved `HEAD` with `merge-tree`. It sets the task
  Done in that tree, then moves the worktree with `read-tree -m -u`.
  It commits with `commit-tree` and `update-ref`, so a change the user
  staged by hand stays staged and out of the commit. `FilesAt` reads a
  commit's files with one `cat-file --batch`. Dropping `-m` from
  `read-tree` makes the hand-edit test fail, so it guards that case

- 2026-12-16, task 22: `Builder.Attempt` sends the files at `HEAD` and
  the local skills, never `.git`, into a fresh VM. It copies
  `/job/out` back through the workspace and logs the job, then calls
  `Apply`. A real `kobo run` built a two-task plan on a local test
  branch. Both tasks ran at once, in 15 and 18 seconds. The second one
  merged onto the moved `HEAD`, and both commits passed the checks. A
  second run skipped the Done tasks. The test branch is deleted.
  `kobo approve` now starts `kobo run` in the background, and `kobo
  status` shows a finished build as built

- 2026-12-17, task 23: the verifier and the reviewer write their
  reports to `/job/out/`, and the runner reads the result from them.
  An unchecked requirement fails the verifier, and a `###` heading
  under Findings fails the reviewer. `/verify-spec` and `/review-code`
  ran on this branch with fresh agents. The verifier passed 64 of 91
  requirements. The failed ones are mostly stages 5 to 7, which are
  not built yet. The reviewer found four problems. Fix tasks follow

- 2026-12-17, task 24: `Verifier.Verify` runs one round. It runs
  `make ci` in a VM from a bundle, with no secrets, and the stale
  evals beside it. The eval reports are committed. Then the verifier
  and the reviewer run side by side, and their reports are committed
  with a fix task for each failed source. A fix task has Boundary
  `*`, and the `make ci` one holds the failed checks' output.
  `Rounds` stops after the last round. The writing check now leaves
  out the agents' reports, so a report cannot fail the next round

- 2026-12-17, task 25: `internal/factory/pr.go` runs the PR writer
  with the new `kobo-pr` skill. The host checks the title, the body and
  any fragment, commits the fragment, pushes with `make push YES=1` and
  opens the pull request with `gh`. An open pull request is left alone.
  The tests use a fake VM and a fake GitHub. `kobo run` takes the flags
  the spec names. Beyond the boundary, `Apply` commits work with no
  task, and `run.json` keeps the verified commit

- 2026-12-17, task 26: ADR 0013 adds the four words. The new page
  `web/docs/architecture/kobo.md` has two SVG diagrams, the path of a
  keiko and what goes into a VM, checked in a browser. The bundle of
  this repository measured 3.0 MB with 95 branches and tags. The README
  has a kōbō row, and `agent-workflow.md` links to the page

- 2026-12-17, task 27: AGENTS.md has a section on the factory and
  `openkata.yaml`, and the build line for `bin/kobo`. It names
  `/verify-spec` and `/review-code` next to `/validate-spec`. Beside
  the `kobo number` exception, it says that `kobo run` pushes once,
  when it opens the pull request

- 2026-12-17, task 28: the evals page describes `kobo eval`,
  `--if-stale` and `openkata.yaml`, and no other docs page names
  `openkata-eval`. `.changes/0038-kobo.md` lists the site changes, and
  `make badges` leaves `README.md` unchanged

- 2026-12-17, task 29: a builder job ended by a cancelled context is
  stopped and logged as stopped. The scheduler starts no attempt after
  a cancel, and a round whose checks end in an error no longer counts.
  Each new test failed before the fix

- 2026-12-17, task 30: the PR writer's `Committed` hook gets the new
  HEAD after the fragment commit and before the push. `kobo run`
  saves it as the verified commit, so a failed push resumes at the
  pull request. The test fails without the hook's call

- 2026-12-17, task 31: the eval runner returns a `LimitError` when
  the agent's or the judge's output shows the usage limit. The judge
  does not retry it. When `kobo run` starts an eval, a scenario that
  did not finish writes no report. The run then stops with its error,
  and a limit wraps `ErrLimit`. By hand, `kobo eval` writes the report
  as before

- 2026-12-17, task 32: the eval runner's `Log` hook gets each agent
  and judge VM job. Each line holds its scenario, time, tokens and
  result. `kobo run` adds them to the run log as `<skill>/<scenario>`,
  one line at a time. The judge's plain output holds no tokens

- 2026-12-17, task 33: `kobo approve` copies the brief from the
  worktree's state folder into the spec folder as `brief.md`. It
  commits the brief with the plan, unless the folder holds one already.
  The `kobo-plan` skill and the kobo page say so. The test failed
  before the fix

- 2026-12-17, task 34: an eval that `kobo run` starts runs its VMs
  with the run's context and its VM name prefix. A cancel ends them,
  so the eval writes no report and the run stops. The next run
  removes eval VMs that a killed run left

- 2026-12-17, task 35: `settings.Load` refuses a count below 1, a
  timeout of 0 or less, and a threshold outside 1–100, naming the key.
  The comment on `factory.concurrency` says it limits builder tasks.
  The test failed before the fix

- 2026-12-17, task 36: `eval-start.sh` takes the model as its second
  argument and passes it to `make eval-local`. Without one it prints
  the usage, and `make -n` shows the model reaching `kobo eval`

- 2026-12-17, task 37: a round runs the stale evals and commits their
  reports, then runs `make ci` on a bundle that holds them. The test
  reads the branch head in the bundle, and it failed before the fix.
  The kobo page and its path diagram give the new order

- 2026-12-17, task 38: the agent workflow page and its diagram are
  removed. The kobo page lists the three profiles, and the conventions
  use its path diagram as the example. `/docs/architecture/agent-workflow/`
  redirects to the kobo page, and the test failed while the page was
  there. The spec's docs line, spec 0039 and the fragment say so

- 2026-12-17, task 39: `Plan.Check` reports a task with no Status
  line, and one whose status is not Pending, Done, Deferred or
  Dropped. Both new cases failed before the fix

- 2026-12-17, task 40: `kobo new` reads `openkata.yaml` and starts
  planning with the planner's model, both in the command it prints and
  in the Herdr space. `worktree.sh open` takes the model as an optional
  third argument. The test failed before the fix

- 2026-12-17, task 41: `Rounds` checks the round limit before it
  builds. A resumed run that used its rounds stops at once and names
  `--verification-rounds`. The changed test failed before the fix

- 2026-12-17, task 42: a task that used all its tries in an earlier
  run starts again from try 1, and the run says so. Other tries carry
  over. The builder writes job-log errors to its `Out`, which `kobo
  run` sets to its output

- 2026-12-17, task 43: `kobo approve` finds the Draft status line
  with trailing spaces or CRLF endings, and keeps the line's ending.
  With no such line it fails and commits nothing. Both new cases
  failed before the fix

- 2026-12-17, task 44: `/verify-spec` and `/review-code` are now
  `/kobo-verify-spec` and `/kobo-review-code`, and the reviewer's
  profile is `kobo-code-reviewer`. The docs, the specs and the
  `kobo-review` skill use the new names

- 2026-12-17, task 45: the site release section of `RELEASING.md`
  said to tag each release by hand. It now says the deploy workflow
  tags it and writes its notes, and it links to the docs page

- 2026-12-17, task 46: step 4 of `kobo-pr` follows the fragment rules
  that `AGENTS.md` links to, and the commit rules that it names. The
  skill no longer names `conventions.md` or the git-naming rule

- 2026-12-17, task 47: the `kobo-review` skill holds the reviewer's
  rules, and the `kobo-code-reviewer` profile is gone. Each rule of the
  profile is in the skill once. The old and the new reviewer each
  reviewed `3af2019` once. Both found the same approval bug, and both
  reports parse. Neither found the two bugs the third review found

- 2026-12-17, task 48: a run that passed verification and then
  changed starts again from round 1. Before, a pass in the last round
  made the next run stop with "verification failed". The new test
  failed before the fix. Both reviewers in task 47 raised it

- 2026-12-17, task 49: the host fails a try that changes the spec
  folder, apart from `tasks.md`. `kobo run` and each round stop when
  `spec.md` changed after the newest approval commit, and `kobo
  approve` approves a changed spec again with an empty commit. The
  Apply and Verify tests failed with the guards turned off. This
  branch changed `spec.md` after its approval, so a `kobo run` on it
  would now ask for `kobo approve` first

- 2026-12-17, task 50: `ErrLimit` moved to `state.go`, and the
  Boundary overlap rules moved to `tasks.go` with their test. `Verify`
  uses `specNumber` again, not a copy of it. The tests pass unchanged

- 2026-12-17, task 51: Ensure looks for the snapshot in `msb snapshot
  list` and reports an msb error as it is. A file lock lets one
  process build a snapshot while the others wait for it. `kobo eval`
  builds its snapshots with the run's context. Snapshot and VM names
  start with `openkata-`, so each machine builds its snapshots once
  more. `kobo snapshots` lists them, and `--prune` removes the unused
  ones. On this machine it listed five unused snapshots. The context
  change has no test: it would need a real msb

- 2026-12-17, task 52: each check of `ci.sh` runs in a subshell with
  `set -e`, outside any `if`, so its first failed command fails it.
  Before, a failed `templ generate` printed ok. `ONLY` drops spaces.
  The new test passed the old script with exit 0

- 2026-12-17, task 53: `Rounds` forgets the passed commit when it
  starts the count again. Task 48 left it set, so every later run got
  fresh rounds. The new case ran 6 builds before the fix, not 3

- 2026-12-17, task 54: the host accepts a builder's change to the two
  reports of the spec folder. A fix task is done when its report says
  why a finding is not a problem, and task 49 had made that impossible.
  The new test failed with the exception turned off

- 2026-12-17, task 55: `Apply` reads git's exit status with `exitCode`.
  The old check looked for the text "exit status 1", which "exit
  status 128" also holds. A git failure was then a merge conflict,
  which reruns the task without using a try

- 2026-12-17, task 56: a report gets its content hash only when every
  scenario finished. By hand, a scenario that hit the usage limit
  scored 0, and its report still counted as current for `--if-stale`,
  `make ci` and the site

- 2026-12-17, task 57: `worktree.sh open` skips the links a first open
  made. A second open failed on `ln`, or made a link inside the main
  checkout's `.local`. The new test failed on the old script.
  `eval-start.sh` is removed, since the skill runs `make eval-local`

- 2026-12-18, task 58: `Start` takes an flock on `run.lock` and keeps
  it while the process lives. `kobo status` asks the lock too. The
  process ID check took any live process with that ID for the run, so
  a reused ID blocked `kobo run`. The test holds the lock on a file of
  its own, as another kobo would

- 2026-12-18, task 59: `kobo snapshots --prune` refuses while a run
  holds its lock in any worktree. Between two VM jobs, a build uses no
  snapshot, and msb let it go. `kobo approve` refuses while the work
  item's run holds its lock. A hand-run `kobo eval` holds no lock, as
  a shortcut comment says

- 2026-12-18, task 60: `EvalFiles` keeps the files `git ls-files
  --cached --others --exclude-standard` lists, and both the hash and
  the VM use it. A `.DS_Store` gave the host another hash than the PR
  build. The new test failed with the filter off. `kobo eval` warns
  about files not committed yet

- 2026-12-18, task 61: a 429 counts as the usage limit only with a
  reset time. Before, any 429 did, so the rate-limit retry never ran
  and a short limit stopped `kobo run`. The new runner test failed on
  the old rule after one run

- 2026-12-18, task 62: the planner and the reviewer have types of their
  own. `planner.harness` was checked and never used, so `codex` there
  stopped `kobo new`. `enabled` did nothing on any role but the
  reviewer. `reviewer.harness` could only equal the verifier's. The new
  load error cases name each key

- 2026-12-18, task 63: the oldest `## Task` format and bare Boundary
  paths are gone. Only spec 0018 used that format, and kobo never
  builds it. A bare Boundary such as "verification only" passed as a
  path. `run.json` loses `running` and `started`, which nothing read.
  `kobo status` shows `stopped`

- 2026-12-18, task 64: `Runner.Run`, the judge and their retries take
  the context. `cmd/kobo` wrapped the sandbox to put the run's context
  in. By hand, `kobo eval` had no context to cancel. The new tests
  cancel first and see one job end with the cancel

- 2026-12-18, task 65: `settings.Load` takes the list of harness names
  and puts it in its error. A function, an exported error and a wrapper
  in `cmd/kobo` did that before. `cmd/measure` passes nil, since it
  runs no harness

- 2026-12-18, task 66: `kobo run` builds a `skillEval` from its own
  settings and calls `run`. It went through `kobo eval` with made-up
  flags, so it loaded the settings again and checked the report again.
  Errors such as a failed snapshot came back as a bare exit code

- 2026-12-18, task 67: `kobo eval` refuses `--threshold 150` and
  `--timeout -5m`, which it took or ignored. `evals.Config.Timeout` is
  a duration, so 500ms no longer becomes 0. The settings test clears
  the old variables, and passes with `OPENKATA_EVAL_TIMEOUT` set

- 2026-12-18, task 68: six things nothing used are gone. The sandbox
  tests set `TMPDIR` in place of `LockDir`. A standalone `kobo eval`
  names its VMs through `NewNamedMsb`, with the same `run-` prefix
  as before

- 2026-12-18, task 69: `VM` and its `run` replace three copies of the
  job code. Only the builder knew a Ctrl-C from a timeout. Now every
  role logs it as stopped, as `TestVMRunStopped` checks for each role.
  `state.go` gets the `gofmt` that task 63 missed

- 2026-12-18, task 70: the fallback to
  `~/.config/openkata-eval/claude-token` is gone, now that the one
  machine that used it has moved the file

- 2026-12-18, task 71: the verifier reads a current eval report and
  fails the round when it failed. The review of the branch found that
  a fix task that left the skill alone let round 2 pass. The new test
  failed with the check turned off

- 2026-12-18, task 72: `kobo approve` approves again when the spec
  folder has edits not committed yet, and commits them. The review of
  the branch found it said "approved already" and left them out. The
  new test failed on the old code with that message

- 2026-12-18, task 73: `verifyAndOpen` takes the rounds and the PR
  step as functions, so a test runs it with no VM. The review of the
  branch found nothing tested the skip or the hook. Breaking either
  one fails the new test

- 2026-12-18, task 74: `VM.run` waits out a 429 that names no reset
  time, twice, and then returns the job's result. Since task 61, the
  builder lost a try to it, and the other roles stopped the run. The
  new test failed with the retry turned off

- 2026-12-18, task 75: spec 0041, the `RELEASING.md` fix and the SVG
  diagram leave this branch, as the validator suggested. Each has a
  branch and a session of its own. Specs 0039 and 0040 stay, since
  spec 0038 names them

- 2026-12-18, task 76: a second reviewer found nothing wrong in the
  four fixes. Two of its suggestions were about docs. The approve help
  promised more than the code does. The kobo page did not mention the
  rate limit retry. Both are fixed
