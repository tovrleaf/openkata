# Validation: Kōbō, a Factory that Turns Ideas into Pull Requests

Checked on 2026-12-18 against `spec.md` at `d463973`, with the whole
diff against `main`. `go test ./...` passes. `make ci BASE=main`
passes all nine checks and leaves the tree clean. Nothing that needs
a real VM, a model or GitHub was run.

**Verdict: PASS with minor issues.** No requirement fails. Two are
partly met, and both are minor.

## Requirements Check

### Work items

- [x] `kobo new "<idea>"` makes `feature/<slug>` and
  `.worktrees/<slug>` from `main`, and writes the brief
  (`internal/factory/workitem.go`)
- [x] It links in no ignored files. `scripts/worktree.sh open` links
  them when Herdr opens a space
- [x] Without Herdr it prints the worktree, the brief and the command
  to start. With Herdr it calls `scripts/worktree.sh open`
  (`cmd/kobo/new.go`)
- [x] It refuses to run inside a worktree (`ErrInWorktree`)

### Spec numbers

- [x] `kobo number` fetches, scans `specs/NNNN-*` on every local and
  remote branch and `<type>/NNNN-*` branch names, renames and pushes
  (`internal/factory/number.go`)
- [x] A taken name makes it try the next number
- [x] AGENTS.md names the push exception next to `make push YES=1`
- [x] The worktree folder keeps its name

### Planning

- [x] `kobo-plan` follows spec-workflow phases 1–3 and calls
  `kobo number` when the spec folder is made
- [x] Standard and Deep specs get a Risks section and a note for
  each risk. "None" is accepted
- [x] `kobo approve` refuses a task without Depends or Boundary, a
  Deep spec without `design.md`, and a risk without a note
  (`internal/factory/approve.go`)
- [x] `kobo approve` sets Implementing, commits the plan and starts
  `kobo run`. It refuses while the run is going
- [x] The host drops a builder's change to `tasks.md`, refuses other
  spec-folder changes, and accepts the two reports
  (`internal/factory/apply.go`)
- [x] `kobo run` and each round stop when `spec.md` changed after
  approval. A second `kobo approve` makes an empty commit

### Building

- [x] Tasks start when their dependencies are done and their
  boundaries do not overlap a running task
  (`internal/factory/schedule.go`)
- [x] `factory.concurrency` limits the tasks, default 2
- [x] Each task gets a fresh VM with the files at `HEAD`, no `.git`
  and no mount
- [x] The host applies the workspace, runs `make commit-check` and
  the clear-writing check, and commits with the builder's message
- [x] The runner sets the status and writes the progress log
- [x] A conflict runs the task again without using a try
- [x] A failed check starts a new VM with the output, up to
  `factory.task_tries`
- [x] A usage limit is not a try. The run waits or stops and says how
  to resume
- [x] The VM has no remote and no GitHub token
- [x] The token stays out of the VM, command lines, logs and reports
  (msb `--secret`, `Redact`)
- [x] Every job turns on `--tls-intercept`, with DNS, harness and
  toolchain domains only
- [x] Each job gets the toolchain's memory and CPUs (4G, 4)
- [x] The image has Go, `templ` and Python 3. Go and `templ` come from
  the toolchain in `openkata.yaml`. Python comes with the harness
  install
- [x] The snapshot name hashes the image and both lists of steps
- [x] A file lock lets one process build a snapshot.
  `kobo snapshots` lists them. `--prune` refuses while any run is going
- [x] Links go in as links. A link change commits nothing and stops
  the run
- [x] The repository's skills are installed in the harness's skill
  folder
- [x] The skills say nothing about subagents

### Verification and review

- [x] Evals run first for changed skills whose report is not current,
  and the reports are committed. Then `make ci` runs in a VM from a
  git bundle (`internal/factory/verify.go`)
- [x] The verifier gets the files without `tasks.md` and `design.md`,
  the diff, the `make ci` summary and `git log --stat`. It uses the
  `spec-validator` profile
- [x] The reviewer runs in its own VM, without the spec folder,
  unless `enabled` is false
- [x] The `kobo-review` skill sorts findings into the six kinds
- [x] Both reports are committed on the host
- [x] Failures become fix tasks, and suggestions do not. See the
  minor issue on how many tasks
- [x] `factory.verification_rounds` limits the rounds, default 3
- [x] `/kobo-verify-spec` and `/kobo-review-code` exist as local
  prompts. `/validate-spec` stays
- [x] The reviewer has no profile

### Checks

- [ ] `make ci` runs the checks in the spec's order. **Partly met.**
  The eval report check runs inside the measurements check, third,
  not last as the spec lists it (`scripts/ci.sh:15`,
  `cmd/measure/check.go:61`). The check itself is there: a released
  skill needs a current report for `evals.model`, and an unreleased
  one gets a note
- [x] `BASE` sets the base, default `main`
- [x] Every check runs, the failures are listed with output, and the
  exit code is non-zero
- [x] `make check` keeps its job
- [x] `make commit-check` checks the subject and the clear-writing
  rules
- [x] The pull request build calls `make ci BASE=HEAD^1`
- [x] `scripts/githook/`, `make hooks` and its help line are gone.
  AGENTS.md says to run `make ci`

### Pull request

- [x] A PR writer VM writes the description with `kobo-pr`, which
  follows github-create-pr, and adds a fragment when needed
- [x] Suggestions go under "Review notes", and the host checks that
  the section is there
- [x] The host checks the description with clear-writing, runs
  `make push YES=1` and `gh pr create`
- [x] `kobo` never merges

### Job log

- [x] Each job writes role, task, start, seconds, tokens and result
  to `jobs.jsonl` in the git folder, out of git
- [x] `kobo status` shows jobs, time and tokens

### Status

- [x] `kobo status` lists branch, phase, last commit and pull
  request, and changes nothing
- [x] The phases come from the branch and the run state. There is
  one extra phase, "verified". See the minor issues

### Evals

- [x] `kobo eval` replaces `openkata-eval` with the same scenarios,
  judge, scoring and reports
- [x] `make eval-local` calls `kobo eval` (`mk/dev.mk`)
- [x] `cmd/openkata-eval` is removed, and the callers use `kobo eval`
- [x] Specs 0036 and 0037 say `kobo eval`

### Current eval reports

- [x] New reports store `content_sha256` over the files the spec
  lists
- [x] A report is current when it is the newest for the model and
  its hash matches. No hash means not current
- [x] `kobo eval --if-stale` runs only when stale and says which
- [x] `internal/measurements` holds the rule for `kobo run` and
  `cmd/measure check`

### Settings

- [x] `openkata.yaml` is committed, holds no secrets and has the two
  sections with the spec's values
- [x] `kobo eval` by hand needs `--model`. `evals.model` serves
  `kobo run` and `make ci`
- [x] Flags override the file (`--concurrency`, `--task-tries`,
  `--verification-rounds`)
- [x] Only the reviewer takes `enabled`. A key a role does not take
  stops `kobo` (`internal/settings/settings.go`, strict decoding)
- [x] An unknown harness stops `kobo` and lists the known ones
- [x] `.openkata-eval.yaml` and `OPENKATA_EVAL_*` give warnings that
  name the replacement
- [x] The token comes from `CLAUDE_CODE_OAUTH_TOKEN`, then
  `~/.config/openkata/claude-token`. The old file is not read
  (`internal/sandbox/harness_claude.go:35`)
- [x] The `.gitignore` guard works on the token's folder, so it adds
  `openkata/`

### Skills

- [x] The method lives in `kobo-*` skills, which call `kobo`
- [x] They are local in `.agents/skills/kobo-*`, not distributed
- [x] Each stage has a skill: start, plan, build, verify, review and
  pr

### Code

- [x] `kobo` builds from `cmd/kobo` to `bin/kobo`
- [x] The harness, sandbox and tar helpers are in `internal/sandbox`,
  used by `kobo eval` and the factory
- [x] `AgentCommand` serves the builder, verifier, reviewer and PR
  writer. `CompleteCommand` serves only the judge
- [x] Tests use fakes. See the minor issue on the opt-in VM tests

### Docs

- [x] ADR 0013 adds the four words with their plain words
- [x] `web/docs/architecture/kobo.md` covers the path, the two
  decisions, the sandbox, the words, the concurrency table and its
  method, and the profiles. The old URL redirects to it
  (`cmd/openkata-web/docs_handler.go`)
- [x] `web/docs/reference/evals.md` describes `kobo eval` and
  `openkata.yaml`
- [x] The README table has a row for kōbō only
- [x] AGENTS.md describes `kobo`, `openkata.yaml`, the push
  exceptions and both prompts
- [ ] `web/docs/contributing/checks.md` gives, for each check, what,
  why, the command, an example, the fix and where it runs. **Partly
  met.** The badges, build and tests sections have no example output
  (`web/docs/contributing/checks.md:147`, `:158`, `:167`). Where the
  checks run is said once for all of them, at the top, not per check
- [x] The page says how to run one check, set `BASE` and add a check
- [x] `conventions.md`, AGENTS.md and the `kobo` page link to it
- [x] The `kobo` page has the VM section for each role: files in and
  out, why no `.git`, remote or token, the bundle with its measured
  size, and links and modes
- [x] The `kobo` page says Herdr is optional
- [x] The `kobo` page has the risk tests section, with spec 0038's
  three tests as the example

## Out of Scope Verified

- [x] No Ponytail. Spec 0040 holds it as a draft
- [x] No plan validation. `kobo approve` asks for none. Spec 0039
  holds it as a draft
- [x] Only the Claude Code harness exists
- [x] spec-workflow is unchanged. Risks live in `kobo-plan`
- [x] No CI or Linux run of the factory
- [x] Herdr is used only when present
- [x] `kobo` does not merge or remove worktrees
- [x] Nothing makes the factory work in other repositories
- [x] The `kobo-*` skills have no evals

## Issues Found

No requirement fails. These are minor:

1. **The eval report check is not a separate, last check.**
   `scripts/ci.sh:15` runs it inside `measurements`, the third check.
   The spec lists it last, after clear-writing. The behaviour is
   there, and `checks.md` describes it under measurements.
2. **`checks.md` lacks some examples.** The badges, build and tests
   sections show no failure output. "Where it runs" is given once for
   the whole page.
3. **One fix task per failed source.** The spec says each failed
   requirement, check or finding becomes a task.
   `internal/factory/verify.go:157` adds one task for each failed
   source, which points at its report. This meets the intent, with
   coarser tasks.
4. **An extra status phase.** `internal/factory/status.go:21` adds
   "verified", which the spec's list of phases does not have. The
   `kobo` page lists it.
5. **Opt-in VM tests.** `internal/sandbox/integration_test.go` starts
   real VMs when `OPENKATA_INTEGRATION=1`. They are skipped by
   default, so `go test ./...` and `make ci` start none. The spec says
   no test starts a real VM.
6. **Token tests use the old folder name.**
   `internal/sandbox/token_test.go` tests the `.gitignore` guard with
   an `openkata-eval/` folder. The guard is generic, so `openkata/`
   works, but no test names it.

## Beyond the Spec

These changes are in the diff, and no requirement covers them. They
were not checked against the spec. The spec is Implementing, so the
choices are Split out or Accept.

- **Specs 0039 and 0040** (`specs/0039-goldfish-spec-review/`,
  `specs/0040-ponytail/`). New draft specs. Spec 0038's Out of Scope
  names both. **Accept**: they are plans, not code
- **Spec 0041, Renovate** (`specs/0041-renovate/spec.md`). A new
  draft spec that spec 0038 does not mention. **Split out**
- **`RELEASING.md`**. The site release steps now say the deploy
  workflow tags each release. This is not about the factory.
  **Split out**
- **The infrastructure diagram**
  (`web/docs/architecture/infrastructure-diagram.md` and its new
  SVG). The text diagram becomes an SVG. **Split out**
- **Regenerated `_templ.go` files** with templ v0.3.1020. They follow
  from the new templates check. **Accept**
- **`.gitignore` adds `.DS_Store`**, so evals skip it. **Accept**
- **Eval runner changes:** files chosen through git, so ignored files
  are skipped and uncommitted files are named; the agent's JSON
  result, with only its final text sent to the judge; usage-limit
  detection; cancellation; `--timeout` taking `5m` or seconds;
  checks on `--threshold` and `--timeout`; the version of
  microsandbox in `evals.md` (0.8.5). **Accept**, with a code review
- **Extra `kobo` options and paths:** `kobo approve --no-run` and its
  background run log; `kobo new --slug`; `scripts/worktree.sh open`
  with a model; the brief copied into the spec folder on approval;
  removal of leftover VMs by name; old `okeval-` snapshots counted as
  ours; the "verified" phase and resume; reuse of an open pull
  request; the fragment check through `go run ./cmd/changelog
  check`; git-ignored VM output dropped. **Accept**, with a code
  review
- **Settings checks for numbers** (`checkNumbers` in
  `internal/settings/settings.go`). Zero or negative limits, and
  thresholds outside 1–100, stop `kobo`. **Accept**
- **`make ci` leaves eval fixtures and the two reports out of the
  writing check** (`scripts/ci.sh`). **Accept**
- **The `conventions.md` diagram example** now points at the `kobo`
  page, since the agent workflow page is gone. **Accept**
- **Test data and notes:** `internal/sandbox/testdata/` and the JSON
  result in `specs/0038-kobo/notes/`. **Accept**
