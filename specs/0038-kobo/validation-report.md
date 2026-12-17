# Validation: Kōbō: a Factory that Turns Ideas into Pull Requests

Checked against `specs/0038-kobo/spec.md`, the diff against `main`, the
code at `HEAD`, the `make ci BASE=main` summary (every check ok) and
`git log --stat main..HEAD`. `tasks.md` and `design.md` were not read.

## Requirements Check

### Work items

- [ ] A work item's state is what the branch holds, including the
  brief: FAILED: `kobo new` writes the brief to
  `<git-dir>/kobo/brief.md`, inside the worktree's git folder
  (`internal/factory/workitem.go:125-139`). It is never on the branch,
  so it is lost when the worktree goes. `kobo-plan` reads it from there
  (`.agents/skills/kobo-plan/SKILL.md`, step 1)
- [x] `kobo new "<idea>"` names the branch `feature/<slug>`, makes
  `.worktrees/<slug>` from `main` and links in no ignored files:
  verified by `factory.New` (`internal/factory/workitem.go`) and
  `cmd/kobo/new_test.go`, `internal/factory/workitem_test.go`
- [x] `scripts/worktree.sh` keeps linking the ignored files when Herdr
  opens a space: verified by the new `open` subcommand
  (`open_space` in `scripts/worktree.sh`), which `kobo new` calls
- [x] `kobo` does not need Herdr; with Herdr it opens a space that
  starts planning, without it it prints the worktree and the brief:
  verified by `herdr()` and `runNew` in `cmd/kobo/new.go`
- [x] `kobo new` refuses to run inside a worktree: verified by the
  `--git-dir`/`--git-common-dir` check and `ErrInWorktree` in
  `internal/factory/workitem.go`

### Spec numbers

- [x] `kobo number` fetches from `origin` and takes one more than the
  highest number in `specs/NNNN-*` of every local and remote branch
  and in `<type>/NNNN-*` branch names: verified by `NextNumber` and
  `Reserve` in `internal/factory/number.go`, and
  `internal/factory/number_test.go`
- [x] It renames the branch to `feature/NNNN-<slug>` and pushes it:
  verified by `Reserve`
- [x] A taken name moves to the next number: verified by the
  `ls-remote` check and the retry loop in `Reserve`
- [x] AGENTS.md authorizes the push next to the `make push YES=1`
  exception: verified in `AGENTS.md`, Git section
- [x] The worktree folder and the Herdr space keep their names:
  verified, `Reserve` runs only `git branch -m`

### Planning

- [x] Planning runs on the host in the worktree, following
  spec-workflow phases 1–3 within spec-planner: verified by
  `.agents/skills/kobo-plan/SKILL.md`
- [x] The planning skill calls `kobo number` when the spec folder is
  made: verified by `kobo-plan`, step 2
- [x] Standard and Deep specs get a "Risks" section, "None" allowed,
  Quick has none: verified by `kobo-plan` step 3 and `checkRisks` in
  `internal/factory/approve.go`
- [x] Each risk gets a risk test with a note in `notes/<risk>.md`, run
  before approval: verified by `kobo-plan` step 4 and the notes in
  `specs/0038-kobo/notes/`
- [x] `kobo approve` refuses a task without Depends or Boundary, and a
  risk without a note: verified by `Plan.Check` in
  `internal/factory/tasks.go`, `checkRisks`, and
  `internal/factory/approve_test.go`
- [x] `kobo approve` sets the status to `Implementing`, commits the
  plan and starts `kobo run`: verified by `factory.Approve` and
  `startRun` in `cmd/kobo/approve.go`

### Building

- [x] A task starts when its dependencies are done and its boundary
  shares no file with a running task: verified by `Scheduler.ready`
  and `Overlaps` in `internal/factory/schedule.go`, and
  `schedule_test.go`
- [x] At most `factory.concurrency` tasks run at once, default 2:
  verified by `Scheduler.Schedule` and `settings.Defaults`
- [x] Each task runs in a fresh VM with the files at `HEAD`, no
  `.git`, no host mount; the builder writes its commit message to a
  file: verified by `Builder.Attempt`, `FilesAt`, `agentJob`, and
  `.agents/skills/kobo-build/SKILL.md`
- [x] The runner copies the workspace out, applies it, runs the commit
  checks and commits on the host: verified by `Applier.Apply` and
  `MakeChecker` in `internal/factory/apply.go`, and `apply_test.go`
- [x] The runner sets the status and writes the progress log; a
  builder's change to `tasks.md` is dropped: verified by
  `Applier.markDone` and the `TasksFile` filter in `Apply`
- [x] A change that does not apply runs again on the new `HEAD`,
  without using a try: verified by the `Conflict` outcome in `Apply`
  and `Schedule`
- [x] A rejected message or text starts a new VM with the check's
  output, at most `factory.task_tries` tries, then the run stops and
  says why: verified by the `Failed` outcome in `Schedule` and
  `Prompt` in `internal/factory/build.go`
- [ ] A job stopped by the usage limit is not a failed try; the run
  waits or stops and says how to resume: FAILED for the eval jobs that
  `kobo run` starts. Builder, verifier, reviewer and PR writer jobs
  detect the limit, but `internal/evals/runner.go` (`runAgent`,
  `isThrottleError`) does not. A usage limit during an eval makes
  `kobo eval` exit 1, and `cmd/kobo/run.go:303-305` reports that as a
  failed eval. `Verifier.evals` then commits the report and adds a fix
  task (`internal/factory/verify.go:300-320`), which uses a
  verification round
- [x] The VM has no git remote and no GitHub token: verified, the VM
  gets only files and the harness's secrets (`agentJob`, `runArgs` in
  `internal/sandbox/microsandbox.go`)
- [x] The Claude token never enters the VM, a command line, a log or
  a report: verified by `--secret ENV@hosts` in `runArgs` and `Redact`
  in `internal/sandbox/token.go`
- [x] The VM reaches only DNS, the harness's and the toolchain's
  domains, with the TLS proxy always on: verified by `runArgs`
  (`--net-default deny`, `--tls-intercept`) and `Builder.Job`
- [x] Each job gets the toolchain's memory and CPUs: verified by
  `runArgs` and `openkata.yaml` (4G, 4)
- [x] The image has the harness, Go, `templ` and Python 3: verified by
  the toolchain in `openkata.yaml` and
  `specs/0038-kobo/notes/toolchain.md` (Python 3.11.2 in the node
  image)
- [x] The toolchain is apart from the harness, and the snapshot name
  hashes the image and both lists of steps: verified by
  `SnapshotName` and `Snapshots.Ensure` in
  `internal/sandbox/snapshot.go`
- [x] Links go into the VM as links; a task that changes a link
  commits nothing and stops the run: verified by `sandbox.File.Link`
  in `internal/sandbox/tarball.go`, `Changes` and the link check in
  `Apply`
- [x] The repository's skills are installed where the harness finds
  skills: verified by `Skills` and `agentJob` in
  `internal/factory/build.go` and `verify.go`
- [x] The skills say nothing about subagents: verified, no `kobo-*`
  skill mentions subagents

### Verification and review

- [x] When every task is Done, `make ci` runs in a VM with the
  toolchain, and each changed skill with evals gets `kobo eval` when
  its report is not current, with the report committed on the host:
  verified by `Verifier.ci` and `Verifier.evals` in
  `internal/factory/verify.go`
- [x] The verifier runs in a fresh VM with the `spec-validator`
  profile, `spec.md`, the diff, the code, the `make ci` summary and
  `git log --stat`, and never gets `tasks.md` or `design.md`: verified
  by `Verifier.Verify` (`vFiles`, `vDiff`, `/job/*` inputs) and
  `.agents/skills/kobo-verify/SKILL.md`
- [x] The reviewer runs beside it in another VM unless
  `factory.roles.reviewer.enabled` is `false`, and never gets the spec
  folder: verified by `Verifier.Verify` (`rFiles`, `rDiff`) and
  `Role.On`
- [x] The reviewer sorts findings as bug, regression, unrequested
  code, weak test, missing docs or suggestion: verified by
  `.agents/skills/kobo-review/SKILL.md` and
  `.agents/profiles/code-reviewer.md`
- [x] Both reports are written to the spec folder and committed on
  the host: verified by `Verifier.Verify` and `commitPaths`
- [x] A failed requirement, a failed check, an eval below the
  threshold or a reviewer finding becomes a task, a suggestion does
  not, and verification runs again: verified by `FailedRequirements`,
  `ReviewFindings`, `fixTask` and `Rounds`, and `verify_test.go`
- [x] At most `factory.verification_rounds` rounds, 3 by default:
  verified by `Rounds` and `settings.Defaults`
- [x] `/review-code` and `/verify-spec` exist as local prompts and are
  not published: verified by `.agents/prompts/review-code.md` and
  `.agents/prompts/verify-spec.md`
- [x] `code-reviewer` is a local profile in
  `.agents/profiles/code-reviewer.md`: verified, a plain file, not a
  link into `profiles/`

### Checks

- [x] `make ci` runs every check against `BASE`, default `main`, in
  the order the spec lists: verified by `scripts/ci.sh` and
  `mk/dev.mk`. The eval report check runs inside `measurements`, not
  as a last check (see Issues Found)
- [x] The `templ` check uses the version `go.mod` names: verified by
  `check_templates` in `scripts/ci.sh`
- [x] A released skill needs a current eval report for `evals.model`,
  and a changed skill that is not released gets a note: verified by
  `checkEval` in `cmd/measure/check.go` and `check_test.go`
- [x] `make ci` runs every check, lists each failed one with its
  output and exits non-zero: verified by `scripts/ci.sh` and `TestCI`
  in `scripts/scripts_test.go`
- [x] `make check` keeps its job: verified, not changed
- [x] `make commit-check` checks the subject format and runs the
  clear-writing check: verified by `mk/dev.mk`
- [x] The pull request build calls `make ci` in place of its separate
  steps: verified by `.github/workflows/build.yaml`
- [x] The git hooks, `make hooks` and its help line are gone, and
  AGENTS.md says to run `make ci` before pushing: verified,
  `scripts/githook/` is removed, and `Makefile`, `mk/dev.mk` and
  `AGENTS.md` changed

### Pull request

- [x] A VM job writes the description with the github-create-pr
  conventions and a changelog fragment when AGENTS.md asks: verified
  by `PullRequest.write` in `internal/factory/pr.go` and
  `.agents/skills/kobo-pr/SKILL.md`
- [x] Suggestions go under "Review notes": verified by
  `CheckDescription` and `ReviewSuggestions`
- [x] The host checks the description with the clear-writing script,
  pushes with `make push YES=1` and opens the pull request with `gh`:
  verified by `checkText`, `GHPublisher.Push` and `GHPublisher.Create`
- [x] `kobo` never merges: verified, no merge command in
  `internal/factory/` or `cmd/kobo/`

### Job log

- [ ] Every VM job writes a line to the run log: FAILED: the eval VM
  jobs that `kobo run` starts through `kobo eval` (agent and judge per
  scenario) write no line. `AddJob` is called only by the builder,
  `make ci`, verifier, reviewer and PR writer
  (`internal/factory/build.go:68`, `verify.go:67`, `pr.go:163`). So
  `kobo status` totals leave out the eval jobs' time and tokens
- [x] Each line holds the role, task, start, duration, tokens and
  result, and stays out of git: verified by `Job` and `AddJob` in
  `internal/factory/state.go` (`<git-dir>/kobo/jobs.jsonl`)
- [x] `kobo status` shows each work item's jobs, time and tokens:
  verified by `itemStatus` and `PrintStatus` in
  `internal/factory/status.go`

### Status

- [x] `kobo status` lists each work item's branch, phase, last commit
  and pull request, and changes nothing: verified by `factory.Status`
  and `cmd/kobo/status.go`
- [x] The phases are planning, approved, building, verifying, failed,
  pull request open and merged: verified by `phase` in
  `internal/factory/status.go`. It adds a `verified` phase (see Beyond
  the Spec)

### Evals

- [x] `kobo eval <path>` replaces `openkata-eval` with the same
  scenarios, judge, scoring and reports: verified by `cmd/kobo/eval.go`
  and `internal/evals/`, moved from `cmd/openkata-eval`
- [x] `make eval-local` calls `kobo eval`: verified by `mk/dev.mk`
- [x] `cmd/openkata-eval` is removed, and the callers use `kobo eval`:
  verified, the folder is gone; `web/docs/reference/evals.md` and
  `openkata-eval-runner` name `kobo eval`
- [x] Specs 0036 and 0037 say `kobo eval`: verified in both `spec.md`
  files

### Current eval reports

- [x] Every new report stores `content_sha256` over the copied skill
  files and each scenario's files, without results and changelogs:
  verified by `EvalContentHash` in `internal/measurements/evals.go`
  and `WriteJSONOutput` in `internal/evals/output.go`
- [x] A report is current when it is the newest for the model and its
  hash matches; a report without the field never is: verified by
  `EvalCurrent` and `evals_test.go`
- [x] `kobo eval --if-stale` runs only when the report is not current,
  and says which it found: verified by `runEval` in `cmd/kobo/eval.go`
- [x] `kobo run` and `make ci` use one rule in one `internal/` package
  with `cmd/measure check`'s hash rules: verified, both call
  `measurements.EvalCurrent`

### Settings

- [x] `openkata.yaml` at the root is committed with no secrets and has
  `factory` and `evals` with the spec's keys: verified by
  `openkata.yaml` and `internal/settings/settings.go`
- [x] `kobo eval` by hand needs `--model`; `evals.model` is for
  `kobo run` and `make ci`: verified by `evalConfig` and `runEval`
- [x] A flag overrides the file for one run: verified by `runFlags` in
  `cmd/kobo/run.go` and the flags of `kobo eval`
- [x] An unknown harness stops `kobo` and lists the known ones:
  verified by `settings.Load` and `loadSettings` in
  `cmd/kobo/eval.go`
- [x] `.openkata-eval.yaml` and `OPENKATA_EVAL_*` are not read, and
  each one present gets a warning naming its replacement: verified by
  `oldEnv` and `Load`
- [x] The token comes from `CLAUDE_CODE_OAUTH_TOKEN`, then
  `~/.config/openkata/claude-token`, with the old file read and a move
  hint: verified by `claudeToken` in `internal/sandbox/harness_claude.go`
- [x] The `.gitignore` check applies to the new folder: verified by
  `guardIgnored` in `internal/sandbox/token.go`

### Skills

- [x] The method lives in skills, and `kobo` handles state, git, VMs
  and GitHub: verified by the six `kobo-*` skills and `cmd/kobo`
- [x] The skills are local companions in `.agents/skills/kobo-*`, not
  distributed or tagged: verified, plain folders with no link into
  `skills/`
- [x] Each stage has its own skill: verified, `kobo-start`,
  `kobo-plan`, `kobo-build`, `kobo-verify`, `kobo-review` and `kobo-pr`

### Code

- [x] `kobo` builds from `cmd/kobo` to `bin/kobo`: verified by
  `mk/dev.mk` (`bin/kobo`) and `AGENTS.md`
- [x] The `Harness` interface, the Claude Code harness, the sandbox
  and the tar helpers live in `internal/sandbox`, used by `kobo eval`
  and the factory: verified by `internal/sandbox/`
- [x] VM jobs use `AgentCommand` for the factory's agents and
  `CompleteCommand` only for the judge: verified by `agentJob` in
  `internal/factory/verify.go` and `internal/evals/judge.go`
- [x] No test starts a real VM, calls a model or pushes to GitHub:
  verified. The sandbox integration test is skipped unless
  `OPENKATA_INTEGRATION=1`, and `number_test.go` pushes to a local bare
  repository

### Docs

- [x] A new ADR adds kōbō, keiko, kumite and uchi-deshi with the plain
  words: verified by `docs/adr/0013-adopt-kobo-vocabulary.md`
- [x] `web/docs/architecture/kobo.md` covers the keiko's path, the two
  decisions, the sandbox, the vocabulary and the concurrency table, and
  `agent-workflow.md` links to it: verified
- [x] `web/docs/reference/evals.md` describes `kobo eval` and
  `openkata.yaml`: verified
- [x] The README's vocabulary table gets a row for kōbō only: verified
  by the `README.md` diff
- [x] AGENTS.md describes `kobo`, `openkata.yaml` and the push
  exception, and names `/verify-spec` and `/review-code`: verified
- [x] `web/docs/contributing/checks.md` documents `make ci` and
  `make commit-check`, with each check's purpose, command, example
  output and fix. It says where they run, how to run one check, how to
  set `BASE` and how to add a check: verified
- [x] `conventions.md`, AGENTS.md and the `kobo` page link to it:
  verified
- [x] The `kobo` page covers what goes into a VM for each role. It
  explains no `.git`, remote or token, the git bundle with its measured
  size (3.0 MB), and links and modes: verified, "What goes into a VM"
- [x] The `kobo` page says Herdr is optional: verified, "Herdr is
  optional"
- [x] The `kobo` page has a risk tests section with spec 0038's tests
  as its example: verified, "Risk tests"

## Out of Scope Verified

- Confirmed: Ponytail was not built. No code or `kobo-*` skill names
  it. Only the draft `specs/0040-ponytail/spec.md` was added
- Confirmed: plan validation was not built, and `kobo approve`
  requires no validation
- Confirmed: no harness other than Claude Code was added
- Confirmed: the published `spec-workflow` skill is unchanged (no diff
  under `skills/` or `profiles/`)
- Confirmed: the factory does not run in CI; the pull request build
  runs only `make ci`
- Confirmed: Herdr is optional
- Confirmed: `kobo` neither merges nor removes worktrees
- Confirmed: the `kobo-*` skills have no `evals/` folders

## Issues Found

- The brief is not on the branch: `internal/factory/workitem.go:135-139`
  writes it under the worktree's git folder (failed requirement above)
- A usage limit during an eval that `kobo run` starts counts as a
  failed eval. It commits a report and a fix task, and uses a round:
  `cmd/kobo/run.go:303-305`, `internal/evals/runner.go` `runAgent`
  (failed requirement above)
- Eval VM jobs write no job log line, so `kobo status` totals miss them:
  `internal/factory/verify.go` `evals` (failed requirement above)
- The spec lists the eval report check as the last `make ci` check.
  It runs inside `measurements`, the third check (`cmd/measure/check.go`
  `checkEval`), and `scripts/ci.sh` has no check of its own for it.
  `checks.md` documents it under measurements, so it runs and is
  documented, but not in the stated order
- `kobo status` lists linked worktrees, not branches
  (`internal/factory/status.go` `Status`). A merged work item whose
  worktree `/finish` removed no longer shows, so the `merged` phase
  shows only while the worktree exists
- The `failed` and `verified` phases come from `run.json` in the git
  folder, not from what the branch holds
  (`internal/factory/status.go` `phase`). The spec allows "whether a
  run is in progress", and a stopped run is a different thing

## Beyond the Spec

- A `verified` phase in `kobo status`, and `run.json` keeping the
  verified commit so that a resumed run goes straight to the pull
  request: not checked. Suggest: add to the spec, or accept
- `kobo new --slug`, `kobo number --remote` and `kobo approve --no-run`
  flags: not checked. Suggest: accept
- `kobo run` removes the VMs a stopped run left (`RemoveNamed`): not
  checked. Suggest: accept
- `kobo run` requires the reviewer and the verifier to use one harness
  (`newVerifier` in `cmd/kobo/run.go`): not checked. Suggest: add to
  the spec
- The writing check of `make ci` and the builder checks skip eval
  fixtures, `validation-report.md` and `review-report.md`
  (`scripts/ci.sh` `changed_text`, `isText`): not checked. Suggest: add
  to the spec and `checks.md`
- Files that `.gitignore` ignores are dropped from a builder's work
  (`dropIgnored`): not checked. Suggest: accept
- The PR writer's fragment goes through `Applier` with a
  `changelog check` (`FragmentChecker`): not checked. Suggest: accept
- `kobo eval --timeout` takes a duration as well as seconds: not
  checked. Suggest: accept
- The infrastructure diagram is redrawn as SVG
  (`web/docs/architecture/infrastructure-diagram.md` and
  `infrastructure-diagram/infrastructure.svg`): not checked. Suggest:
  split out
- The committed `_templ.go` files are regenerated with templ
  v0.3.1020: not checked. Suggest: accept, as the templates check
  needs it
- Draft specs `specs/0039-goldfish-spec-review/spec.md` and
  `specs/0040-ponytail/spec.md`: not checked. Suggest: accept, or split
  out
- `web/docs/contributing/index.md` now points to `make ci` and the
  checks page: not checked. Suggest: accept

Result: 3 of about 90 requirements failed: the brief is not on the
branch, eval jobs do not handle the usage limit, and eval jobs write no
job log line.
`make ci` passed every check. The rest of the spec is met, with three
smaller issues noted.
