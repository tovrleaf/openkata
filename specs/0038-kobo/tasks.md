# Tasks: kobo, the Factory

The tasks come in seven stages, and each stage leaves something that
works:

- Tasks 1–3 test the risks with real VMs before any code depends on
  them
- Tasks 4–12 move the sandbox and evals to `internal/` and add
  `kobo eval`. `openkata-eval` goes at the end of this stage
- Tasks 13–17 add `make ci`, put it in the pull request build and
  remove the git hooks
- Tasks 18–22 start and plan work items
- Tasks 23–25 build a work item
- Tasks 26–27 verify and review it
- Tasks 28–31 open the pull request and write the docs

Once task 25 is done, `kobo run` can build the later tasks itself.

## Tasks

### 1. Risk: the toolchain in a VM
- **Status**: Pending
- **Goal**: Know that Go, `templ` and Python install in a snapshot.
  Know that `go build ./...` and `go test ./...` run in a VM that
  reaches only the Go proxy domains
- **Boundary**: `specs/0038-kobo/notes/toolchain.md` (new). A scratch
  program outside the repository may drive `msb` by hand
- **Key files**: `cmd/openkata-eval/snapshot.go`,
  `cmd/openkata-eval/microsandbox.go`
- **Depends**: None
- **Done when**: The note gives the install steps, the domains, the
  snapshot build time and the time of one `go test ./...` run. It
  says whether modules must be fetched on every run
- **Verify**: The note exists and names a passing test run

### 2. Risk: links, modes and a git bundle in a VM
- **Status**: Pending
- **Goal**: Know that a link and an executable file survive the trip
  into the VM and back, and that a bundle clones in the VM
- **Boundary**: `specs/0038-kobo/notes/files.md` (new)
- **Key files**: `cmd/openkata-eval/tarball.go`
- **Depends**: None
- **Done when**: The note shows a link, an executable script and a
  `git bundle create --all` of this repository going in. It shows
  what comes back with `tar`, the bundle's size and that
  `git clone` from it works in the node image
- **Verify**: The note exists

### 3. Risk: usage limit and tokens from `claude -p`
- **Status**: Pending
- **Goal**: Know how `claude -p` reports a usage limit and its reset
  time, and that `--output-format json` gives token counts on a
  subscription
- **Boundary**: `specs/0038-kobo/notes/claude-p.md` (new),
  `internal/sandbox/testdata/` (new): real outputs, with the token
  and account details removed
- **Key files**: `cmd/openkata-eval/harness_claude.go`
- **Depends**: None
- **Done when**: The fixtures hold one normal JSON result and one
  usage limit message. If no limit can be hit on purpose, the note
  says where the message text comes from
- **Verify**: `ls internal/sandbox/testdata/`

### 4. Move the sandbox to `internal/sandbox`
- **Status**: Pending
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

### 5. Files with modes and links
- **Status**: Pending
- **Goal**: A job's files keep their mode and can be links, both ways
- **Boundary**: `internal/sandbox/tarball.go`,
  `internal/sandbox/microsandbox.go` (`Job.Files`, `Result.Workspace`)
  and their tests. Callers in `cmd/openkata-eval/` change to the new
  types
- **Key files**: `specs/0038-kobo/notes/files.md`
- **Depends**: 2, 4
- **Done when**: Tests pack and unpack an executable file and a link
  and get them back unchanged. A link that points outside the
  workspace is returned as a link, never followed
- **Verify**: `go test ./internal/sandbox/... -run 'Pack|Unpack'`

### 6. Toolchain in snapshots, bundle in jobs
- **Status**: Pending
- **Goal**: A snapshot can add a toolchain after the harness, and a
  job can carry a git bundle that the VM clones into `/work`
- **Boundary**: `internal/sandbox/snapshot.go`,
  `internal/sandbox/microsandbox.go` and their tests
- **Key files**: `specs/0038-kobo/notes/toolchain.md`,
  `specs/0038-kobo/notes/files.md`
- **Depends**: 1, 5
- **Done when**: The snapshot name hashes the image, the user and
  both lists of steps. An empty toolchain gives today's name. A job
  with a bundle clones it as the job's user before the command
- **Verify**: `go test ./internal/sandbox/... -run 'Snapshot|Bundle'`

### 7. Usage limit and tokens in the harness
- **Status**: Pending
- **Goal**: The runner can tell a usage limit from a failure, and
  read the tokens a job used
- **Boundary**: `internal/sandbox/harness.go`,
  `internal/sandbox/harness_claude.go` and their tests
- **Key files**: `internal/sandbox/testdata/`
- **Depends**: 3, 4
- **Done when**: `UsageLimit` finds the fixture's limit and its reset
  time, and finds none in the normal result. `AgentCommand` asks for
  JSON output, and a function reads the final text and the tokens
  from it
- **Verify**: `go test ./internal/sandbox/... -run 'Usage|Tokens'`

### 8. Settings in `openkata.yaml`
- **Status**: Pending
- **Goal**: One settings file for the factory and evals, with flags
  on top
- **Boundary**: `internal/settings/` (new), `openkata.yaml` (new),
  `internal/sandbox/harness_claude.go` (token path)
- **Key files**: `cmd/openkata-eval/config.go`, spec 0038 (Settings)
- **Depends**: 4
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

### 9. Move evals to `internal/evals`
- **Status**: Pending
- **Goal**: The eval runner is a package that `kobo eval` calls
- **Boundary**: `internal/evals/` (new), moved from
  `cmd/openkata-eval/`: `runner.go`, `judge.go`, `scoring.go`,
  `diff.go`, `output.go`, `completer.go`, the scenario code of
  `config.go`, and their tests
- **Key files**: `cmd/openkata-eval/main.go`
- **Depends**: 5, 8
- **Done when**: The tests pass in the new package, and the reports
  it writes are the same as before
- **Verify**: `go test ./internal/evals/...`

### 10. Hash what an eval tested
- **Status**: Pending
- **Goal**: A report says which files it tested, and a report can be
  found to be current
- **Boundary**: `internal/measurements/` (`EvalContentHash`,
  `EvalCurrent`), `internal/evals/output.go` (`content_sha256`)
- **Key files**: `internal/measurements/measurements.go`,
  `internal/evalresults/evalresults.go`, spec 0038 (Current eval
  reports)
- **Depends**: 9
- **Done when**: The hash covers the files the spec lists and no
  others. A change to any of them changes it, and a change to a
  result or a changelog does not. The newest report for a model is
  current only when its hash matches. A report without the field is
  never current
- **Verify**: `go test ./internal/measurements/... ./internal/evals/...`

### 11. `kobo eval`
- **Status**: Pending
- **Goal**: `kobo eval` replaces `openkata-eval`
- **Boundary**: `cmd/kobo/` (new): `main.go`, `eval.go`. `mk/dev.mk`
  (`eval-local` builds and calls `bin/kobo eval`)
- **Key files**: `cmd/openkata-eval/main.go`
- **Depends**: 6, 7, 10
- **Done when**: `kobo eval <path> --model m` takes the flags of
  `openkata-eval` and reads `openkata.yaml`. `--if-stale` skips a
  current report and says so. `make eval-local` works
- **Verify**: `go build -o bin/kobo ./cmd/kobo/ && go test
  ./cmd/kobo/...` and one real `make eval-local` run on a small skill

### 12. Remove `openkata-eval`
- **Status**: Pending
- **Goal**: One eval tool is left
- **Boundary**: `cmd/openkata-eval/` (deleted), references to it in
  `mk/`, `scripts/`, `.gitignore` and `.github/`. Specs 0036 and
  0037 say `kobo eval`. Not the docs pages, which task 31 changes
- **Key files**: `grep -rn openkata-eval`
- **Depends**: 11
- **Done when**: `grep -rn openkata-eval` finds only the changelog,
  older specs and the docs that task 31 rewrites
- **Verify**: `go build ./... && go test ./...`

### 13. `make ci` and `make commit-check`
- **Status**: Pending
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
    `templ generate` writes
  - `make commit-check MSG=<file>` checks one message
  - A test runs the script on a temporary repository with one bad
    commit and sees exactly that check fail
- **Verify**: `make ci BASE=main` passes on this branch

### 14. Eval reports in `measure check`
- **Status**: Pending
- **Goal**: A skill released in a branch needs a current eval report
- **Boundary**: `cmd/measure/check.go` and its test
- **Key files**: `internal/measurements/`
- **Depends**: 10
- **Done when**: A released skill without a current report for
  `evals.model` fails, with the command to run. A changed skill that
  is not released prints a note and passes. A skill without evals is
  not checked
- **Verify**: `go test ./cmd/measure/...`

### 15. The pull request build runs `make ci`
- **Status**: Pending
- **Goal**: CI and `kobo` run the same checks
- **Boundary**: `.github/workflows/build.yaml`
- **Key files**: `scripts/ci.sh`
- **Depends**: 13, 14
- **Done when**: The workflow installs Go, `templ` and Python, then
  runs `make ci BASE=HEAD^1`. Its separate check steps are gone. The
  "Show the unreleased changes" step stays, since it never fails
- **Verify**: The pull request's own build passes

### 16. Remove the git hooks
- **Status**: Pending
- **Goal**: Nothing depends on hooks
- **Boundary**: `scripts/githook/` (deleted), `mk/dev.mk` (`hooks`),
  `Makefile`, `AGENTS.md` (Writing section)
- **Key files**: `AGENTS.md`
- **Depends**: 13
- **Done when**: `grep -rn githook` finds nothing outside the
  changelog and specs. AGENTS.md says to run `make ci` before
  pushing, and still asks agents to use the clear-writing skill
- **Verify**: `make help` lists `ci` and `commit-check`, not `hooks`

### 17. The checks page
- **Status**: Pending
- **Goal**: Every check is explained in one place
- **Boundary**: `web/docs/contributing/checks.md` (new),
  `web/docs/contributing/conventions.md`,
  `web/docs/contributing/index.md`, `AGENTS.md` (link)
- **Key files**: spec 0038 (Docs), `scripts/ci.sh`
- **Depends**: 15, 16
- **Done when**: For each check the page gives what it checks and
  why, and its command. It shows a failure, how to fix it, and where
  the check runs. It says how to run one check, how to set `BASE` and how
  to add a check
- **Verify**: `go test ./cmd/openkata-web/...`

### 18. `kobo new`
- **Status**: Pending
- **Goal**: A work item starts with one command, with or without
  Herdr
- **Boundary**: `internal/factory/workitem.go` (new) and its test,
  `cmd/kobo/new.go` (new), `scripts/worktree.sh` (`open`)
- **Key files**: `scripts/worktree.sh`, `HERDR.md`
- **Depends**: 11
- **Done when**: `kobo new "<idea>"` makes `feature/<slug>` and
  `.worktrees/<slug>` from `main` and writes the brief. It refuses
  inside a worktree. With Herdr running it calls
  `scripts/worktree.sh open`, which opens the space and links the
  ignored files. Without Herdr it prints the folder and the brief
- **Verify**: `go test ./internal/factory/... -run New`

### 19. `kobo number`
- **Status**: Pending
- **Goal**: A spec number no other branch holds, reserved by a push
- **Boundary**: `internal/factory/number.go` (new) and its test,
  `cmd/kobo/number.go` (new)
- **Key files**: `internal/gittest/`
- **Depends**: 18
- **Done when**: Tests with a temporary remote show that the number
  is one above every spec folder and branch number on all branches.
  The branch is renamed and pushed with an empty lease. A taken name
  moves to the next number
- **Verify**: `go test ./internal/factory/... -run Number`

### 20. `tasks.md` and `kobo approve`
- **Status**: Pending
- **Goal**: The runner can read a plan and refuse a bad one
- **Boundary**: `internal/factory/tasks.go` (new) and its test,
  `cmd/kobo/approve.go` (new)
- **Key files**: `specs/0033-skill-eval-sandbox/tasks.md`,
  `skills/spec-workflow/references/spec-templates.md`
- **Depends**: 18
- **Done when**: Every `tasks.md` in `specs/` parses. Writing a
  status or a progress line changes only those lines. `approve`
  refuses a missing Depends or Boundary, an unknown task and a loop.
  Then it sets the spec to Implementing and commits
- **Verify**: `go test ./internal/factory/... -run 'Tasks|Approve'`

### 21. Run state and `kobo status`
- **Status**: Pending
- **Goal**: Every work item's phase and totals at a glance
- **Boundary**: `internal/factory/state.go`,
  `internal/factory/status.go` (new) and their tests,
  `cmd/kobo/status.go` (new)
- **Key files**: spec 0038 (Job log, Status)
- **Depends**: 20
- **Done when**: `run.json` and `jobs.jsonl` are written in the
  worktree's git folder. A second run is refused while the first
  lives. `status` shows each work item's phase, last commit, pull
  request and totals, and changes nothing. `gh` is behind an
  interface in tests
- **Verify**: `go test ./internal/factory/... -run 'State|Status'`

### 22. Skills to start and plan
- **Status**: Pending
- **Goal**: The method of the first two stages lives in skills
- **Boundary**: `.agents/skills/kobo-start/` (new),
  `.agents/skills/kobo-plan/` (new)
- **Key files**: `skills/spec-workflow/`, `profiles/spec-planner/`
- **Depends**: 19, 20
- **Done when**: `kobo-start` calls `kobo new`. `kobo-plan` follows
  spec-workflow phases 1–3, and calls `kobo number` when the spec
  folder is made. It writes Depends and a Boundary for every task.
  It ends with `kobo approve` once the user approves
- **Verify**: Read both skills against the spec's Planning section

### 23. The scheduler
- **Status**: Pending
- **Goal**: Tasks start in the right order, two at a time
- **Boundary**: `internal/factory/schedule.go` (new) and its test
- **Key files**: spec 0038 (Concurrency, Building)
- **Depends**: 20, 21
- **Done when**: With a fake sandbox, tests show that Depends and
  Boundary conflicts are kept, and that no more than
  `factory.concurrency` jobs run. They show 3 tries a task, and a
  usage limit that is not a try. They show a conflict that runs again
  without a try, and a resumed run that skips Done tasks
- **Verify**: `go test ./internal/factory/... -run Schedule`

### 24. Apply and commit a builder's work
- **Status**: Pending
- **Goal**: A builder's changes land as one checked commit
- **Boundary**: `internal/factory/apply.go` (new) and its test
- **Key files**: `specs/0038-kobo/design.md` (Applying a builder's
  work)
- **Depends**: 5, 13, 20
- **Done when**: Tests on temporary repositories show added, changed,
  removed and executable files applied. A change to `tasks.md` is
  dropped, and a link change stops the run. A moved `HEAD` merges or
  conflicts, and a failed check leaves `HEAD` and the worktree as
  they were. A hand edit in the worktree is never overwritten
- **Verify**: `go test ./internal/factory/... -run Apply`

### 25. `kobo run` builds
- **Status**: Pending
- **Goal**: A work item builds with no user in the loop
- **Boundary**: `internal/factory/build.go` (new) and its test,
  `cmd/kobo/run.go` (new), `.agents/skills/kobo-build/` (new)
- **Key files**: `internal/evals/runner.go` (`agentJob`)
- **Depends**: 6, 7, 22, 23, 24
- **Done when**: Each task runs in a fresh VM with the files at
  `HEAD`, the repository's skills and no `.git`. The builder writes
  `/job/out/commit-msg`. Each job adds a line to the job log. A real
  run builds a two-task plan on a test branch
- **Verify**: `go test ./internal/factory/...`, then one real run

### 26. The verifier and the reviewer
- **Status**: Pending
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

### 27. `kobo run` verifies
- **Status**: Pending
- **Goal**: Checks, evals, verification and review, with fix rounds
- **Boundary**: `internal/factory/verify.go` (new) and its test,
  `cmd/kobo/run.go`
- **Key files**: `specs/0038-kobo/design.md` (Verification)
- **Depends**: 14, 25, 26
- **Done when**: `make ci` runs in a VM from a bundle, and stale
  evals run and commit their reports. Then the verifier and reviewer
  run with the inputs the spec gives each. Each failed source adds
  one fix task, and after 3 rounds the run stops. A disabled
  reviewer is skipped
- **Verify**: `go test ./internal/factory/... -run Verify`

### 28. `kobo run` opens the pull request
- **Status**: Pending
- **Goal**: A verified work item ends as a pull request
- **Boundary**: `internal/factory/pr.go` (new) and its test,
  `.agents/skills/kobo-pr/` (new), `cmd/kobo/run.go`
- **Key files**: `skills/github-create-pr/`, `mk/dev.mk` (`push`)
- **Depends**: 27
- **Done when**: The PR writer writes the description with "Review
  notes" and, when needed, a changelog fragment. The host checks the
  description, runs `make push YES=1` and `gh pr create`. `kobo`
  never merges
- **Verify**: `go test ./internal/factory/... -run PR`

### 29. ADR and the kobo page
- **Status**: Pending
- **Goal**: The factory is explained in the kata words
- **Boundary**: `docs/adr/0013-*.md` (new),
  `web/docs/architecture/kobo.md` (new),
  `web/docs/architecture/agent-workflow.md`,
  `web/docs/architecture/index.md`, `README.md` (vocabulary row)
- **Key files**: spec 0038 (Words, Concurrency, Docs),
  `specs/0038-kobo/notes/`
- **Depends**: 2, 28
- **Done when**: The page covers the path of a keiko, the two
  decisions, the settings, the concurrency table and Herdr being
  optional. Its VM section shows each role's files in and out, the
  bundle with its measured size, and links and modes
- **Verify**: `go test ./cmd/openkata-web/...`

### 30. AGENTS.md
- **Status**: Pending
- **Goal**: Agents know about `kobo`
- **Boundary**: `AGENTS.md`
- **Key files**: spec 0038 (Docs)
- **Depends**: 16, 28
- **Done when**: It describes `kobo`, `openkata.yaml` and the push
  exception for `kobo number`. It names `/verify-spec` and
  `/review-code` next to `/validate-spec`
- **Verify**: Read it against the spec

### 31. The evals page, fragment and badges
- **Status**: Pending
- **Goal**: The rest of the docs and the release notes
- **Boundary**: `web/docs/reference/evals.md`, other docs pages that
  name `openkata-eval`, `.changes/0038-kobo.md` (new), `README.md`
  (badges)
- **Key files**: `web/docs/contributing/conventions.md`
- **Depends**: 12, 29
- **Done when**: The evals page describes `kobo eval`, `--if-stale`
  and `openkata.yaml`. The fragment lists the changes, and `make
  badges` leaves `README.md` unchanged
- **Verify**: `make ci BASE=main`

## Progress Log
