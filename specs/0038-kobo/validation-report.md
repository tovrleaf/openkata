# Validation: Kōbō: a Factory that Turns Ideas into Pull Requests

Checked on 2026-12-17 against `spec.md`, the branch diff against
`main`, the code at `HEAD`, the `make ci BASE=main` summary (every
check `ok`) and `git log --stat main..HEAD` (63 commits).

## Requirements Check

### Work items

- [x] A work item is one branch whose state the branch holds: verified
  by `internal/factory/approve.go:124` (`copyBrief` puts the brief in
  the spec folder with the approved plan) and `verify.go:204-208`
  (reports and fix tasks are committed)
- [x] `kobo new "<idea>"` makes `feature/<slug>`, writes the brief and
  makes `.worktrees/<slug>` from `main`, linking no ignored files:
  verified by `internal/factory/workitem.go:94-141`
- [x] `scripts/worktree.sh` keeps linking ignored files when Herdr
  opens a space: verified by the new `open` command,
  `scripts/worktree.sh` `open_space()`, called from `cmd/kobo/new.go:52`
- [x] `kobo` does not need Herdr. With Herdr it opens a space, without
  it prints the folder, the brief and the command: verified by
  `cmd/kobo/new.go:17-63`
- [x] `kobo new` refuses to run inside a worktree: verified by
  `internal/factory/workitem.go:107-109` (`ErrInWorktree`)

### Spec numbers

- [x] `kobo number` fetches from `origin` and takes one more than the
  highest number in `specs/NNNN-*` on every local and remote branch
  and in `<type>/NNNN-*` branch names: verified by
  `internal/factory/number.go:23-56,78` and `number_test.go`
- [x] It renames the branch to `<type>/NNNN-<slug>` and pushes it:
  verified by `number.go:97-118`
- [x] A taken name makes it try the next number: verified by
  `number.go:108-124`
- [x] AGENTS.md states the push authorization next to the
  `make push YES=1` exception: verified by `AGENTS.md`, section Git
- [x] The worktree folder and Herdr space keep their names: verified
  by `number.go`, which renames only the branch

### Planning

- [x] Planning runs on the host and follows spec-workflow phases 1–3
  with the spec-planner limits: verified by
  `.agents/skills/kobo-plan/SKILL.md`
- [x] The planning skill calls `kobo number` when the spec folder is
  made: verified by `kobo-plan/SKILL.md:39,127`
- [x] For Standard and Deep specs the planner lists risks in a
  "Risks" section, "None" is valid, and a Quick spec has none:
  verified by `kobo-plan/SKILL.md:53-65` and
  `internal/factory/approve.go:94-109,148-200`
- [x] Each risk gets a risk test before approval, with a note in
  `notes/<risk>.md`, and a failed test changes the plan: verified by
  `kobo-plan/SKILL.md:67-82`
- [x] `kobo approve` refuses a task without Depends or Boundary, and a
  risk without a note: verified by `internal/factory/tasks.go:252-276`
  and `approve.go:192-196`, with tests in `approve_test.go`
- [x] Planning ends with the user's approval of `spec.md`, `design.md`
  for Deep, and `tasks.md`: verified by `approve.go:97-101`
- [x] `kobo approve` sets status `Implementing`, commits the plan and
  starts `kobo run`: verified by `approve.go:114-136` and
  `cmd/kobo/approve.go:46-82`

### Building

- [x] A task starts when its dependencies are done and its boundary
  shares no file with a running task: verified by
  `internal/factory/schedule.go:185-210,244-285` and `schedule_test.go`
- [x] At most `factory.concurrency` tasks run at once, default 2:
  verified by `schedule.go:108-110` and
  `internal/settings/settings.go:100`
- [x] Each task runs in a fresh VM with the files of `HEAD`, no
  `.git` and no mounted folder. The builder runs Verify and writes
  its message to a file: verified by `internal/factory/build.go:51-64`,
  `apply.go:38-93` and `.agents/skills/kobo-build/SKILL.md`
- [x] The runner copies the workspace out, applies it, runs the
  commit checks on the message and commits on the host: verified by
  `apply.go:203-304` and `MakeChecker` (`apply.go:145-161`)
- [x] The runner sets status and the progress log, and drops the
  builder's change to `tasks.md`: verified by `apply.go:223-225` and
  `markDone` (`apply.go:378-396`)
- [x] Changes that do not apply to the new `HEAD` rerun the task with
  no try used: verified by `apply.go:249-263` and `schedule.go:162-164`
- [x] A rejected check starts a new VM with the check's output, at
  most `factory.task_tries` tries (default 3), then the run stops:
  verified by `schedule.go:150-161` and `build.go:174-176`
- [x] A usage limit is not a failed try. The run waits and says until
  when, or stops and says how to resume: verified by
  `schedule.go:165-171,124-130` and `cmd/kobo/run.go:181-192,210-215`
- [x] The VM has no git remote and no GitHub token: verified by
  `sandbox.Job` contents in `build.go:118-123` and `verify.go:366-394`
- [x] The token never enters the VM, a command line, a log or a
  report: verified by `internal/sandbox/microsandbox.go:254-256,280-291`
  (`--secret ENV@host`, value only in msb's environment) and `Redact`
- [x] The VM reaches only DNS, the harness's and the toolchain's
  domains, and every job turns on the TLS proxy: verified by
  `microsandbox.go:235-247`
- [x] Each job gets the memory and CPUs that `factory.toolchain` sets:
  verified by `microsandbox.go:248-253` and `openkata.yaml`
- [x] The VM image has the harness, Go, `templ` and Python 3: verified
  by `openkata.yaml` toolchain steps and `harness_claude.go:69-76`
- [x] The toolchain is apart from the harness, set in `openkata.yaml`,
  and the snapshot name hashes the image and both lists of steps:
  verified by `internal/sandbox/snapshot.go:29-40,76`
- [x] Symlinks go into the VM as links, and a task that changes a
  link commits nothing and stops the run: verified by
  `tarball.go:71-75,130-131` and `apply.go:111-136,216-219`
- [x] The repository's skills are installed where the harness finds
  skills: verified by `build.go:128-167` and `verify.go:371-375`
- [x] The skills say nothing about subagents: verified by a search of
  `.agents/skills/kobo-*/SKILL.md`, which finds no mention

### Verification and review

- [x] After the build, stale eval reports of changed skills are run
  and committed, then `make ci` runs in a VM with the toolchain:
  verified by `internal/factory/verify.go:85-99,214-320`
- [x] The verifier runs in a fresh VM with `spec.md`, the diff, the
  code, the `make ci` summary and `git log --stat`, without
  `tasks.md` or `design.md`: verified by `verify.go:131-140` and
  `.agents/skills/kobo-verify/SKILL.md`
- [x] The reviewer runs in another VM at the same time unless
  `factory.roles.reviewer.enabled` is false. It gets the diff, the
  code, `AGENTS.md` and `rules/`, never the spec folder: verified by
  `verify.go:142-153`
- [x] The reviewer sorts findings into bug, regression, unrequested
  code, weak test, missing docs, or suggestion: verified by
  `.agents/profiles/code-reviewer.md` and
  `.agents/skills/kobo-review/SKILL.md`
- [x] The verifier writes `validation-report.md` and the reviewer
  `review-report.md`, committed on the host: verified by
  `verify.go:156-211`
- [x] A failed requirement, failed check, low eval or finding adds a
  fix task, and a suggestion does not. Verification then runs again:
  verified by `verify.go:183-203,416-458` (`FailedRequirements`,
  `ReviewFindings`, which counts only `### ` headings under
  `## Findings`) and `Rounds` (`verify.go:481-521`)
- [x] At most `factory.verification_rounds` rounds, default 3, then the
  run stops with the reports: verified by `verify.go:491-519`
- [x] `/review-code` runs the reviewer by hand with the
  `code-reviewer` profile: verified by `.agents/prompts/review-code.md`
- [x] `/verify-spec` is a new local prompt. Neither prompt is
  published: verified by `.agents/prompts/verify-spec.md`
- [x] `code-reviewer` is a local profile in `.agents/profiles/`:
  verified by `.agents/profiles/code-reviewer.md`

### Checks

- [x] `make ci` runs every check that needs no agent against `BASE`,
  default `main`, in the order given: verified by `scripts/ci.sh` and
  `Makefile`/`mk/dev.mk` target `ci`. The eval report check runs
  inside the measurements check (`cmd/measure/check.go:57-68,102-122`):
  a released skill needs a current report for `evals.model`, and a
  changed unreleased skill gets a note
- [x] `templ generate` uses the version in `go.mod`, then compares
  the `_templ.go` files: verified by `scripts/ci.sh:68-78`
- [x] Every check runs even when one fails, the failures are listed
  with their output, and the exit is non-zero: verified by
  `scripts/ci.sh:119-143`
- [x] `make check` keeps its job: verified by `mk/dev.mk`
- [x] `make commit-check` checks the subject format and runs the
  clear-writing check on one message: verified by `mk/dev.mk`
- [x] The pull request build calls `make ci` in place of its separate
  steps: verified by `.github/workflows/build.yaml`
- [x] The git hooks are gone, and AGENTS.md says to run `make ci`
  before pushing: verified by the removal of `scripts/githook/`, no
  `hooks` target, and `AGENTS.md` "Before pushing"

### Pull request

- [x] A PR writer VM writes the description with the
  github-create-pr conventions, with a changelog fragment when
  AGENTS.md asks: verified by `internal/factory/pr.go:134-250` and
  `.agents/skills/kobo-pr/SKILL.md:32-41`
- [x] The reviewer's suggestions go under "Review notes": verified by
  `pr.go:289-292,303-312`
- [x] The host checks the description with clear-writing, pushes with
  `make push YES=1` and opens the pull request with `gh`: verified by
  `pr.go:196-199,252-267,367-390`
- [x] `kobo` never merges: verified by a search of `internal/` and
  `cmd/kobo/`, which finds no merge command

### Job log

- [x] Every VM job writes a line with role, task, start, duration,
  tokens and result to a log outside git: verified by
  `internal/factory/state.go:42-149`, `build.go:65-111`,
  `verify.go:238-260,323-349`, `pr.go:164-170` and `cmd/kobo/run.go:330-341`
- [x] `kobo status` shows each work item's jobs, time and tokens:
  verified by `internal/factory/status.go:116-124,163-188`

### Status

- [x] `kobo status` lists every work item with its branch, phase,
  last commit and pull request, and changes nothing: verified by
  `status.go:80-134`
- [x] The phases planning, approved, building, verifying, failed, pull
  request open and merged come from the branch state and whether a run
  is in progress: verified by `status.go:138-160`. See Issues Found on
  the extra "verified" phase

### Evals

- [x] `kobo eval <path>` runs scenarios, judge, scoring and reports
  as `openkata-eval` did: verified by `cmd/kobo/eval.go` and the code
  moved to `internal/evals/`
- [x] `make eval-local` calls `kobo eval`: verified by `mk/dev.mk`
- [x] `cmd/openkata-eval` is removed, and the callers use `kobo eval`:
  verified by the deleted files, `web/docs/reference/evals.md` and
  `.agents/skills/openkata-eval-runner/`
- [x] Specs 0036 and 0037 say `kobo eval`: verified by
  `specs/0036-rule-evals/spec.md:21,44` and
  `specs/0037-profile-evals/spec.md:43`

### Current eval reports

- [x] Every new report stores `content_sha256` over the installed
  skill files and each scenario's `task.md`, `inputs/`,
  `scenario.json` and `criteria.json`, without results or changelogs:
  verified by `internal/measurements/evals.go:27-72` and
  `internal/evals/output.go:132-138`
- [x] A report is current when it is the newest for the model and its
  hash matches. A report without the field never is: verified by
  `evals.go:83-120`
- [x] `kobo eval --if-stale` runs only when the report is not current
  and says which it found: verified by `cmd/kobo/eval.go:210-229`
- [x] `kobo run` and `make ci` use this rule from one package under
  `internal/`: verified by `measurements.EvalCurrent` calls in
  `verify.go:298` and `cmd/measure/check.go:109`

### Settings

- [x] `openkata.yaml` is at the root, committed, with no secrets, in
  sections `factory` and `evals` as the spec shows: verified by
  `openkata.yaml` and `internal/settings/settings.go:23-116`
- [x] `kobo eval` by hand needs `--model`, and `evals.model` is the
  model of `kobo run` and `make ci`: verified by `eval.go:187-190,314`
  and `cmd/measure/check.go:39`
- [x] A flag overrides the file for one run: verified by
  `cmd/kobo/run.go:34-36,81-91` and `evalConfig` (`eval.go:323-350`)
- [x] An unknown harness stops `kobo` and lists the known ones:
  verified by `settings.go:179-183` and `cmd/kobo/eval.go:73-79`
- [x] `.openkata-eval.yaml` and `OPENKATA_EVAL_*` are not read. `kobo`
  warns and names what replaces them: verified by `settings.go:118-177`
- [x] The token is read from `CLAUDE_CODE_OAUTH_TOKEN`, then
  `~/.config/openkata/claude-token`. The old file is read with a note
  on how to move it: verified by `internal/sandbox/harness_claude.go:43-62`
- [x] The `.gitignore` check of spec 0033 applies to the new folder:
  verified by `ReadToken` and `guardIgnored` (`token.go:34-115`)

### Skills

- [x] The method lives in skills, and `kobo` handles state, git, VMs
  and GitHub: verified by `.agents/skills/kobo-*` and `cmd/kobo/main.go`
- [x] The skills are local companions in `.agents/skills/kobo-*`, not
  distributed or tagged: verified by their location, with no
  `skills/kobo-*` folder
- [x] Each stage has its own skill: start, plan, build, verify, review
  and PR: verified by `kobo-start`, `kobo-plan`, `kobo-build`,
  `kobo-verify`, `kobo-review` and `kobo-pr`

### Code

- [x] `kobo` is a Go binary from `cmd/kobo` to `bin/kobo`: verified by
  `cmd/kobo/main.go` and `mk/dev.mk` target `bin/kobo`
- [x] The `Harness` interface, the Claude Code harness, the sandbox
  and the tar helpers are in `internal/sandbox/`, used by `kobo eval`
  and the factory: verified by `internal/sandbox/*.go`
- [x] The factory uses `AgentCommand` for builders, verifier, reviewer
  and PR writer, and `CompleteCommand` only for the judge: verified by
  `verify.go:377` and `internal/evals/judge.go:213`
- [x] No test starts a real VM, calls a model or pushes to GitHub:
  verified by `internal/sandbox/integration_test.go` (skipped unless
  `OPENKATA_INTEGRATION=1`), fakes in `pr_test.go`, and pushes in
  `number_test.go` going to a local bare repository

### Docs

- [x] A new ADR adds kōbō, keiko, kumite and uchi-deshi, with plain
  words: verified by `docs/adr/0013-adopt-kobo-vocabulary.md`
- [x] `web/docs/architecture/kobo.md` covers the path, the two
  decisions, the sandbox, the vocabulary, the concurrency table and
  the profiles. It replaces the agent workflow page, whose URL
  redirects: verified by the page and
  `cmd/openkata-web/docs_handler.go:67`
- [x] `web/docs/reference/evals.md` describes `kobo eval` and
  `openkata.yaml`: verified by the page
- [x] The README vocabulary table has a row for kōbō only: verified
  by `README.md:29`
- [x] AGENTS.md describes `kobo`, `openkata.yaml` and the push
  exception, and names `/verify-spec` and `/review-code`: verified by
  `AGENTS.md`
- [x] `web/docs/contributing/checks.md` documents `make ci` and
  `make commit-check`, each check's purpose, command, example output,
  fix and where it runs, plus `ONLY`, `BASE` and adding a check:
  verified by the page
- [x] `conventions.md`, AGENTS.md and the `kobo` page link to it:
  verified by `conventions.md:55`, `AGENTS.md` and `kobo.md:185`
- [x] The `kobo` page shows what goes into a VM per role, why there is
  no `.git`, remote or token, the bundle with its measured size, and
  how links and modes survive: verified by `kobo.md:144-190`
- [x] The `kobo` page says Herdr is optional: verified by `kobo.md:215`
- [x] The `kobo` page has a risk tests section with spec 0038's tests
  as the example: verified by `kobo.md:222-245`

## Out of Scope Verified

- Confirmed: Ponytail was not built. No code or skill names it
- Confirmed: no plan validation before the build. `kobo approve`
  requires none
- Confirmed: only the `claude-code` harness exists
  (`internal/sandbox/harness.go:77-79`)
- Confirmed: the published spec-workflow skill is unchanged. Risks
  live in `kobo-plan` only
- Confirmed: the factory does not run in CI or target Linux
- Confirmed: Herdr is optional
- Confirmed: `kobo` neither merges nor removes worktrees
- Confirmed: nothing makes the factory work in other repositories
- Confirmed: the `kobo-*` skills have no evals

## Issues Found

- `internal/factory/status.go:21,153-155` adds a "verified" phase that
  the spec's list of phases does not have. `web/docs/architecture/kobo.md:69`
  documents it. Minor: the spec's phases all exist, and this one shows
  a run that stopped between verification and the pull request
- `internal/factory/verify.go:488-493`: after the last allowed round
  fails, the fix tasks it added stay Pending. A resumed `kobo run`
  builds them in VMs, then stops with "verification failed N rounds"
  before it verifies them. The spec says only that the run stops after
  the last failed round, so this is not a failed requirement. A resume
  spends builder jobs whose work is never checked, unless the user
  passes `--verification-rounds`
- `internal/factory/build.go:69` prints a job log write error with
  `fmt.Printf`, not the run's output writer as the other roles do.
  Cosmetic

## Beyond the Spec

- Flags `kobo new --slug`, `kobo approve --no-run` and
  `kobo number --remote`: not checked. Suggest: accept
- `kobo approve` copies the brief into the spec folder as `brief.md`
  (`approve.go:215-234`): not checked. Suggest: add to the spec, since
  it is how the branch holds the brief
- `kobo run` removes VMs a killed run left, by name prefix
  (`cmd/kobo/run.go:163-169`, `sandbox.RemoveNamed`): not checked.
  Suggest: accept
- A wait for a usage limit is capped at 6 hours (`run.go:26`): not
  checked. Suggest: add to the spec
- A builder timeout or a builder error counts as a failed try
  (`build.go:78-97`). A builder that changed no file fails the try
  (`apply.go:231-233`): not checked. Suggest: add to the spec
- Ignored files a builder leaves, such as build output, are dropped
  before applying (`apply.go:306-335`): not checked. Suggest: accept
- `factory.job_timeout` and the checks on settings numbers
  (`settings.go:190-223`): not checked. Suggest: accept
- The reviewer must use the verifier's harness (`run.go:292-295`):
  not checked. Suggest: accept, or note it in the spec
- `make ci ONLY=...` runs a subset of checks: the spec asks for a way
  to run one check alone, so this meets it. Accept
- The PR writer is limited to changing `.changes/`, and a fragment is
  checked with `cmd/changelog check` (`pr.go:205-222,338-350`): not
  checked. Suggest: accept
- `scripts/ci.sh` skips `validation-report.md` and `review-report.md`
  in the writing check: not checked. Suggest: accept
- The infrastructure diagram redrawn as SVG
  (`web/docs/architecture/infrastructure-diagram*`, three commits): not
  checked. Suggest: split out
- `web/docs/contributing/index.md` points to `make ci`: not checked.
  Suggest: accept
- New draft specs `specs/0039-goldfish-spec-review/` and
  `specs/0040-ponytail/`: not checked. Suggest: accept, since the spec
  names them
- `.agents/skills/openkata-eval-runner/scripts/eval-start.sh` passes a
  model: not checked. Suggest: accept

## Summary

Every requirement of spec 0038 is met in the code, the skills and the
docs, and `make ci` passed. Three minor issues are recorded, none of
which fails a requirement.
