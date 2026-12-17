# Validation: Kōbō: a Factory that Turns Ideas into Pull Requests

Checked against `specs/0038-kobo/spec.md` alone, with the branch diff
against `main`, the `make ci BASE=main` summary (every check `ok`) and
`git log --stat main..HEAD` (57 commits). The tests of
`internal/factory`, `cmd/kobo` and `internal/settings` pass.

## Requirements Check

### Work items

- [x] A work item is one branch, and its state is what the branch
  holds: verified by `internal/factory/approve.go` (`copyBrief` commits
  the brief as `specs/NNNN-*/brief.md` with the plan),
  `internal/factory/verify.go` (reports and fix tasks committed),
  `internal/factory/pr.go`
- [x] `kobo new "<idea>"` makes `feature/<slug>`, writes the brief and
  makes `.worktrees/<slug>` from `main`, linking no ignored files:
  verified by `internal/factory/workitem.go` (`New`), `cmd/kobo/new.go`
- [x] `scripts/worktree.sh` keeps linking ignored files when Herdr
  opens a space: verified by `scripts/worktree.sh` (`open_space`, new
  `open` subcommand called from `cmd/kobo/new.go`)
- [x] `kobo` does not need Herdr; with Herdr it opens a space that
  starts planning on the brief, without it it prints the worktree, the
  brief and the command: verified by `cmd/kobo/new.go` (`herdr`,
  `planCommand`)
- [x] `kobo new` refuses to run inside a worktree: verified by
  `internal/factory/workitem.go` (`ErrInWorktree`, git dir against
  common dir)

### Spec numbers

- [x] `kobo number` fetches from `origin` and takes one more than the
  highest number in `specs/NNNN-*` of every local and remote branch and
  in `<type>/NNNN-*` branch names: verified by
  `internal/factory/number.go` (`NextNumber`, `Reserve`),
  `internal/factory/number_test.go`
- [x] It renames the branch to `<type>/NNNN-<slug>` and pushes it:
  verified by `internal/factory/number.go` (`Reserve`)
- [x] A taken name moves to the next number: verified by
  `internal/factory/number.go` (`ls-remote` check, empty lease, loop of
  `numberTries`)
- [x] AGENTS.md states the push exception next to `make push YES=1`:
  verified by `AGENTS.md` (Git section)
- [x] The worktree folder and the Herdr space keep their names:
  verified by `internal/factory/number.go` (only `git branch -m`)

### Planning

- [x] Planning runs on the host with the user, following spec-workflow
  phases 1–3 within the spec-planner profile: verified by
  `.agents/skills/kobo-plan/SKILL.md`
- [x] The planning skill calls `kobo number` when the spec folder is
  made: verified by `.agents/skills/kobo-plan/SKILL.md` (phase 1 and
  its rules)
- [x] Standard and Deep specs list risks in a "Risks" section, "None"
  is valid, Quick specs have none: verified by
  `.agents/skills/kobo-plan/SKILL.md` §3, `internal/factory/approve.go`
  (`checkRisks`)
- [x] Each risk gets a risk test on the host before approval, with a
  note in `notes/<risk>.md`; a failed test changes the plan: verified by
  `.agents/skills/kobo-plan/SKILL.md` §4, `specs/0038-kobo/notes/`
- [x] `kobo approve` refuses a task without Depends or Boundary, and a
  risk without a note: verified by `internal/factory/tasks.go`
  (`Check`), `internal/factory/approve.go` (`checkRisks`),
  `internal/factory/approve_test.go`
- [x] Planning ends with the user's approval of `spec.md`, `design.md`
  for Deep and `tasks.md`: verified by `internal/factory/approve.go`
  (Deep needs `design.md`), `.agents/skills/kobo-plan/SKILL.md`
- [x] `kobo approve` sets the status to `Implementing`, commits the
  plan and starts `kobo run`: verified by `internal/factory/approve.go`
  (`Approve`), `cmd/kobo/approve.go` (`startRun`, own session)

### Building

- [x] A task starts when its dependencies are done and its boundary
  shares no file with a running task: verified by
  `internal/factory/schedule.go` (`ready`, `Overlaps`),
  `internal/factory/schedule_test.go`
- [x] At most `factory.concurrency` tasks, default 2: verified by
  `internal/factory/schedule.go`, `internal/settings/settings.go`
  (`Defaults`)
- [x] Each task runs in a fresh VM with the files at `HEAD`, no `.git`,
  no host folder; the builder runs Verify and writes its commit
  message to a file: verified by `internal/factory/build.go`
  (`Attempt`, `FilesAt`), `internal/sandbox/microsandbox.go` (tar in,
  no mount), `.agents/skills/kobo-build/SKILL.md`
- [x] The runner copies the workspace out, applies it, runs the commit
  checks on the message and commits on the host: verified by
  `internal/factory/apply.go` (`Apply`, `MakeChecker`)
- [x] The runner sets task status and writes the progress log; a
  builder's change to `tasks.md` is dropped: verified by
  `internal/factory/apply.go` (`markDone`, `TasksFile` skipped)
- [x] Changes that do not apply to the new `HEAD` run again without
  using a try: verified by `internal/factory/apply.go` (`merge-tree`
  conflict returns `Conflict`), `internal/factory/schedule.go`
  (`Conflict` requeues without counting)
- [x] A rejected message or text starts a new VM with the check's
  output; `factory.task_tries` tries, default 3; the run then stops and
  says why: verified by `internal/factory/schedule.go` (`Failed`),
  `internal/factory/build.go` (`Prompt` carries feedback)
- [x] A usage limit is not a failed try; the run waits and says until
  when, or stops and says how to resume: verified by
  `internal/factory/schedule.go` (`Limited`, `Wait`), `cmd/kobo/run.go`
  (`maxWait`, "Run kobo run again once it resets"),
  `internal/sandbox/harness_claude.go` (`UsageLimit`)
- [x] The VM has no git remote and no GitHub token: verified by
  `internal/factory/build.go` (files only; only the Claude secret),
  `internal/factory/pr.go` (push and `gh` on the host)
- [x] The Claude token never enters the VM, a command line, a log or a
  report: verified by `internal/sandbox/microsandbox.go` (`MsbEnv`,
  `--secret ENV@host`, `Redact`), `internal/sandbox/harness_claude.go`
  (`Secrets`)
- [x] The VM reaches only DNS, the harness's and the toolchain's
  domains, with the TLS proxy on for every job: verified by
  `internal/sandbox/microsandbox.go` (`runArgs`: `--net-default deny`,
  `--tls-intercept`), `internal/factory/build.go` (`Job`)
- [x] Each job gets `factory.toolchain`'s memory and CPUs: verified by
  `internal/sandbox/microsandbox.go` (`--memory`, `--cpus`), the
  builder, verifier, reviewer, `make ci` and PR writer jobs
- [x] The VM image has the harness, Go, `templ` and Python 3: verified
  by `internal/sandbox/harness_claude.go` (`Install` adds python3),
  `openkata.yaml` (toolchain installs Go and `templ`)
- [x] The toolchain is apart from the harness, set in `openkata.yaml`,
  run after the harness's steps, and the snapshot name hashes the image
  and both lists: verified by `internal/sandbox/snapshot.go`
  (`SnapshotName`, `Ensure`)
- [x] Symlinks go into the VM as links; a task that adds, removes or
  changes one commits nothing and stops the run: verified by
  `internal/factory/apply.go` (`Changes`, `Stopped`),
  `internal/sandbox/tarball.go`
- [x] The repository's skills are installed where the harness finds
  them: verified by `internal/factory/build.go` (`Skills`),
  `internal/factory/verify.go` (`agentJob`, `SkillDir`)
- [x] The skills say nothing about subagents: verified by
  `.agents/skills/kobo-*/SKILL.md` (no mention)

### Verification and review

- [x] When every task is done, `make ci` runs in a VM with the
  toolchain, and beside it each changed skill with evals gets
  `kobo eval` when its report is not current, committed on the host:
  verified by `internal/factory/verify.go` (`Verify`, `ci`, `evals`)
- [x] Then the verifier runs in a fresh VM with the `spec-validator`
  profile, `spec.md`, the diff, the code, the `make ci` summary and
  `git log --stat`, and never `tasks.md` or `design.md`: verified by
  `internal/factory/verify.go` (`vDiff`, `vFiles`, `/job/*` inputs),
  `.agents/skills/kobo-verify/SKILL.md`
- [x] It treats commit messages as claims: verified by
  `.agents/skills/kobo-verify/SKILL.md` step 4
- [x] The reviewer runs beside it unless
  `factory.roles.reviewer.enabled` is false, with the diff, the code,
  `AGENTS.md` and `rules/`, never the spec folder: verified by
  `internal/factory/verify.go` (`rDiff`, `rFiles`, `v.Review`),
  `internal/settings/settings.go` (`Role.On`)
- [x] The reviewer judges good code and sorts findings into bug,
  regression, unrequested code, weak test, missing docs, or suggestion:
  verified by `.agents/skills/kobo-review/SKILL.md`,
  `.agents/profiles/code-reviewer.md`
- [x] The verifier writes `validation-report.md`, the reviewer
  `review-report.md`, and the runner commits both: verified by
  `internal/factory/verify.go` (`commitPaths`)
- [x] A failed requirement, check, low eval or reviewer finding becomes
  a task; a suggestion does not; the build then runs again: verified by
  `internal/factory/verify.go` (`FailedRequirements`, `ReviewFindings`
  counts only `###` under Findings, `fixTask`, `Rounds`)
- [x] At most `factory.verification_rounds` rounds, default 3, then the
  run stops with the reports: verified by `internal/factory/verify.go`
  (`Rounds`)
- [x] `/review-code` runs the reviewer by hand with the `code-reviewer`
  profile: verified by `.agents/prompts/review-code.md`
- [x] `/verify-spec` is a new local prompt next to `/validate-spec`;
  neither is published: verified by `.agents/prompts/verify-spec.md`,
  `.agents/prompts/validate-spec.md` kept
- [x] `code-reviewer` is a local profile in
  `.agents/profiles/code-reviewer.md`: verified by the file

### Checks

- [x] `make ci` runs every check against `BASE` (default `main`), in
  the order the spec gives, including eval reports in the measurements
  check: verified by `scripts/ci.sh`, `mk/dev.mk`, `cmd/measure/check.go`
  (`checkEval`)
- [x] It runs every check, lists failures with output, and exits
  non-zero: verified by `scripts/ci.sh` (final loop)
- [x] `make check` keeps checking the tools: verified by `mk/dev.mk`
  (`check: ./scripts/check-prereqs.sh`)
- [x] `make commit-check` checks the subject format and runs the
  clear-writing check on one message: verified by `mk/dev.mk`
- [x] `kobo` and the pull request build run `make ci`; the build has no
  separate steps: verified by `.github/workflows/build.yaml`,
  `internal/factory/verify.go` (`ci`)
- [x] The git hooks, `make hooks` and its help line are gone; AGENTS.md
  says to run `make ci` and does not mention hooks: verified by
  `scripts/githook/` removed, `Makefile`, `AGENTS.md`

### Pull request

- [x] A VM job writes the description with the github-create-pr
  conventions, and a changelog fragment when AGENTS.md asks: verified
  by `internal/factory/pr.go` (`write`, `FragmentPath`),
  `.agents/skills/kobo-pr/SKILL.md`
- [x] The reviewer's suggestions are listed under "Review notes":
  verified by `internal/factory/pr.go` (`CheckDescription`,
  `ReviewSuggestions`)
- [x] The host checks the description with the clear-writing script,
  pushes with `make push YES=1` and opens the pull request with `gh`:
  verified by `internal/factory/pr.go` (`checkText`, `GHPublisher`)
- [x] `kobo` never merges: verified by `internal/factory/pr.go` and
  `cmd/kobo/` (no merge call)

### Job log

- [x] Every VM job writes a line with role, task, start, duration,
  tokens and result, outside git: verified by
  `internal/factory/state.go` (`Job`, `AddJob` in the git folder's
  `kobo/`), callers in `build.go`, `verify.go`, `pr.go`,
  `cmd/kobo/run.go` (`evalLog`)
- [x] `kobo status` shows jobs, time and tokens per work item: verified
  by `internal/factory/status.go` (`itemStatus`, `PrintStatus`)

### Status

- [x] `kobo status` lists branch, phase, last commit and pull request,
  and changes nothing: verified by `internal/factory/status.go`,
  `cmd/kobo/status.go`
- [x] The phases planning, approved, building, verifying, failed, pull
  request open and merged come from the branch and a live run: verified
  by `internal/factory/status.go` (`phase`)

### Evals

- [x] `kobo eval <path>` runs scenarios, judge, scoring and reports as
  before: verified by `cmd/kobo/eval.go`, `internal/evals/` (moved from
  `cmd/openkata-eval` with its tests)
- [x] `make eval-local` calls `kobo eval`: verified by `mk/dev.mk`
- [x] `cmd/openkata-eval` is removed and the callers use `kobo eval`:
  verified by the deleted folder, `web/docs/reference/evals.md`,
  `.agents/skills/openkata-eval-runner/SKILL.md`
- [x] Specs 0036 and 0037 say `kobo eval`: verified by grep of both
  specs

### Current eval reports

- [x] Every new report stores `content_sha256` over the installed
  skill files and each scenario's `task.md`, `inputs/`,
  `scenario.json` and `criteria.json`, without results or changelogs:
  verified by `internal/measurements/evals.go` (`EvalContentHash`),
  `internal/evals/output.go` (`WriteJSONOutput`)
- [x] A report is current when it is the newest for the model and its
  hash matches; one without the field never is: verified by
  `internal/measurements/evals.go` (`EvalCurrent`)
- [x] `kobo eval --if-stale` runs only when not current and says which
  it found: verified by `cmd/kobo/eval.go`
- [x] `kobo run` and `make ci` use the same rule from one package under
  `internal/`: verified by `internal/factory/verify.go` and
  `cmd/measure/check.go` both calling `measurements.EvalCurrent`

### Settings

- [x] `openkata.yaml` at the root is committed with no secrets, in two
  sections `factory` and `evals` with the spec's keys: verified by
  `openkata.yaml`, `internal/settings/settings.go`
- [x] `kobo eval` by hand needs `--model`; `evals.model` is what
  `kobo run` and `make ci` use: verified by `cmd/kobo/eval.go`
  (`evalConfig` does not take `evals.model`), `cmd/kobo/run.go`
  (`--model s.Evals.Model`), `cmd/measure/check.go`
- [x] A flag overrides the file for one run: verified by
  `cmd/kobo/run.go` (`runFlags.apply`), `cmd/kobo/eval.go`
- [x] An unknown harness stops `kobo` and lists the known ones:
  verified by `cmd/kobo/eval.go` (`loadSettings`),
  `internal/settings/settings.go` (`ErrUnknownHarness`)
- [x] `.openkata-eval.yaml` and `OPENKATA_EVAL_*` are not read, and a
  warning names the replacement: verified by
  `internal/settings/settings.go` (`oldEnv`, `oldFile`)
- [x] The token comes from `CLAUDE_CODE_OAUTH_TOKEN`, then
  `~/.config/openkata/claude-token`, and the old file is read with a
  hint to move it: verified by `internal/sandbox/harness_claude.go`
  (`claudeToken`), `internal/sandbox/token_test.go`
- [x] The `.gitignore` check applies to the new folder: verified by
  `internal/sandbox/token.go` (`guardIgnored` adds the token's folder,
  `openkata/`, to the repository that holds it)

### Skills

- [x] The method lives in skills that call `kobo`: verified by
  `.agents/skills/kobo-*/SKILL.md`
- [x] The skills are local companions in `.agents/skills/kobo-*`, not
  distributed or tagged: verified by their location, none in `skills/`
- [x] One skill for each stage: start, plan, build, verify, review and
  PR description: verified by `kobo-start`, `kobo-plan`, `kobo-build`,
  `kobo-verify`, `kobo-review`, `kobo-pr`

### Code

- [x] `kobo` is a Go binary from `cmd/kobo` to `bin/kobo`: verified by
  `cmd/kobo/main.go`, `mk/dev.mk` (`bin/kobo`)
- [x] The `Harness` interface, the Claude Code harness, the sandbox and
  the tar helpers are in `internal/sandbox`, used by `kobo eval` and the
  factory: verified by `internal/sandbox/`, imports in `cmd/kobo` and
  `internal/factory`
- [x] `AgentCommand` for builders, verifier, reviewer and PR writer;
  `CompleteCommand` only for the eval judge: verified by grep
  (`internal/factory/verify.go` `agentJob`, `internal/evals/judge.go`)
- [x] Tests start no real VM, call no model and push only to a local
  bare repository: verified by `internal/sandbox/integration_test.go`
  (skipped unless `OPENKATA_INTEGRATION=1`),
  `internal/factory/number_test.go` (bare `origin`)

### Docs

- [x] A new ADR adds kōbō, keiko, kumite and uchi-deshi with the plain
  words: verified by `docs/adr/0013-adopt-kobo-vocabulary.md`
- [x] `web/docs/architecture/kobo.md` covers the path, the two
  decisions, the sandbox, the vocabulary and the concurrency table with
  how it was measured; `agent-workflow.md` links to it: verified by the
  page's sections and `agent-workflow.md:26`
- [x] `web/docs/reference/evals.md` describes `kobo eval` and
  `openkata.yaml`: verified by the page
- [x] The README's vocabulary table has a row for kōbō only: verified
  by `README.md:29`
- [x] AGENTS.md describes `kobo`, `openkata.yaml` and the push
  exception, and names `/verify-spec` and `/review-code`: verified by
  `AGENTS.md`
- [x] `web/docs/contributing/checks.md` documents `make ci` and
  `make commit-check`, with each check's purpose, command, failure
  example and fix, and where it runs: verified by the page (where each
  check runs is stated once for all nine, since all three places run
  the same script)
- [x] The page says how to run one check, how to set `BASE` and how to
  add a check: verified by "The base", "Run one check", "Add a check"
- [x] `conventions.md`, AGENTS.md and the `kobo` page link to it:
  verified by `conventions.md:55`, `AGENTS.md:37`, `kobo.md:185`
- [x] The `kobo` page has a section on what goes into a VM for each
  role, why there is no `.git`, remote or token, the bundle with its
  measured size, and links and executable files: verified by
  `kobo.md` "What goes into a VM"
- [x] The `kobo` page says Herdr is optional and what `kobo new` does
  without it: verified by `kobo.md` "Herdr is optional"
- [x] The `kobo` page has a section on risk tests with spec 0038's own
  as the example: verified by `kobo.md` "Risk tests"

## Out of Scope Verified

- Confirmed: ponytail is not built; no code, skill or doc outside
  `specs/` mentions it
- Confirmed: no plan validation before the build; `kobo approve`
  requires none, and `/validate-spec` stays
- Confirmed: only the `claude-code` harness exists
  (`internal/sandbox/harness.go`)
- Confirmed: the published spec-workflow skill is unchanged; risks live
  in `kobo-plan`
- Confirmed: the pull request build does not run the factory
- Confirmed: `kobo` works without Herdr
- Confirmed: `kobo` never merges and never removes worktrees
- Confirmed: no code makes the factory work in other repositories
- Confirmed: the `kobo-*` skills have no evals

## Issues Found

- `make ci` and the stale evals run at the same time on the same
  commit (`internal/factory/verify.go:92-96`). `make ci` clones a bundle
  made before the eval reports are committed (`verify.go:231`). So in a
  work item that releases a skill with evals, the measurements check
  fails in round 1 (`cmd/measure/check.go`, `checkEval`), even while
  the eval writes the current report. That failure becomes a `make ci`
  fix task whose only "Done when" is that the problem is fixed
  (`verify.go:448-470`). By the next round nothing is left to change,
  so the builder returns no file, `Apply` fails it with "The task
  changed no file" (`internal/factory/apply.go:232`), and after
  `task_tries` tries the run stops. If the builder edits the skill
  instead, the report goes stale again. The spec orders the two side by
  side, so this follows from the spec as written
- The comment on `Factory.Concurrency` says it limits "jobs that call a
  model" (`internal/settings/settings.go:30`). The code limits only
  builder tasks (`internal/factory/schedule.go`). The verifier, the
  reviewer and the evals run outside that limit

## Beyond the Spec

- `kobo new --slug`, `kobo approve --no-run` and
  `kobo number --remote` flags: not checked. Suggest: accept
- A "verified" phase in `kobo status` and stage in `run.json`, beyond
  the seven phases the spec lists: not checked. Suggest: add to the
  spec
- `kobo approve` copies the brief into the spec folder as `brief.md`:
  not checked. Suggest: add to the spec
- `kobo run` removes VMs a stopped run left, and waits at most 6 hours
  for a usage limit before it stops: not checked. Suggest: accept
- `kobo run` refuses a reviewer whose harness differs from the
  verifier's: not checked. Suggest: accept
- A builder job that times out counts as a failed try: not checked.
  Suggest: add to the spec
- Files a VM adds that `.gitignore` ignores are dropped before applying:
  not checked. Suggest: accept
- The PR writer may change only `.changes/`, and an open pull request
  makes `kobo run` push nothing: not checked. Suggest: accept
- `make ci ONLY=` and the writing check's exclusion of
  `validation-report.md` and `review-report.md`: not checked. Suggest:
  accept
- The infrastructure diagram redrawn as SVG
  (`web/docs/architecture/infrastructure-diagram*`): not checked.
  Suggest: split out
- All `_templ.go` files regenerated with templ v0.3.1020: not checked.
  Suggest: accept, as the templates check needs it
- Draft specs 0039 and 0040 added: not checked. Suggest: accept
- `scripts/scripts_test.go` tests for `scripts/ci.sh`: not checked.
  Suggest: accept

Every requirement of the spec is met in the code, and `make ci` passed.
Two issues remain: a `make ci`/eval race that can stop a run, and a
misleading settings comment.
