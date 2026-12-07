# Validation: Sandboxed Skill Evals for Any Harness

Checked against `spec.md` alone, on branch
`feature/skill-eval-sandbox` at `0a88c55`, compared with `main`.
`tasks.md`, `design.md` and the earlier report were not read.

Checks run:

- `go build -o bin/openkata-eval ./cmd/openkata-eval/`: passes
- `go vet ./cmd/openkata-eval/`: no findings
- `go test -count=1 ./cmd/openkata-eval/...`: passes.
  `TestIntegrationSandbox` and `TestIntegrationSandboxTimeout` skip,
  because they need `OPENKATA_EVAL_INTEGRATION=1`
- `go run ./cmd/generate-versions/ --local`: all 14 skills with evals
  get a `claude-sonnet-5-5` model entry. `web/static/versions.json`
  was restored afterwards

The runner, `msb`, `claude` and the integration tests were not run.
Items that need them are judged from the code, the unit tests and
the committed reports, and are marked "code only".

## Requirements Check

### Sandbox

- [x] Every scenario runs in a fresh VM, restored from the harness's
  snapshot and removed after the run, whatever the result. Verified
  by `microsandbox.go:93-123`: `msb run --from-snapshot` with a
  random name, and a deferred `msb rm --force` with a fresh context.
  Tests: `TestMsbRunSequence`, `TestMsbRemovesVMOnFailure`. Code
  only for real VMs. See issue 1 for a timeout during `msb run`
- [x] The skill, `task.md` and `inputs/` are copied in, no host
  folder is mounted, the workspace is copied out, and no `._*` files
  appear. Verified by `runner.go:102-141`, `tarball.go:19-54` (tar
  built in Go), `walkFiles` skips `._*` (`runner.go:150`),
  `unpackWorkspace` skips `._*` (`tarball.go:86`). `runArgs` has no
  volume flag (`microsandbox.go:173-187`). Tests: `TestAgentJob`,
  `TestPackFiles`, `TestUnpackWorkspace`, `TestPackUnpackRoundTrip`
- [x] microsandbox is driven through the `msb` CLI. Verified by
  `osExecutor` running `msb` (`microsandbox.go:56-66`, `138`, `191`)
- [x] `msb` is checked before the first scenario, with install
  instructions. Verified by `checkMsb` (`microsandbox.go:223-229`),
  called at `main.go:89` before snapshots and scenarios. Test:
  `TestCheckMsb`
- [x] A run over the timeout is stopped, its VM removed, and the
  scenario fails with the reason. Verified by
  `microsandbox.go:112`, `141-142` (`errTimeout`), the deferred
  removal at `118-123`, and `runner.go:60-66`, which puts the error
  in the scenario description. Only the skipped
  `TestIntegrationSandboxTimeout` covers it: no unit test fakes a
  timeout (issue 2). Code only
- [x] Scenarios run in parallel up to `concurrency`. Verified by the
  semaphore at `runner.go:41-53`, default 2 (`config.go:76`), file
  key `concurrency` (`config.go:50`, `101`). Test: `TestRunnerOrdering`
- [x] The `sandbox` key is no longer read, and no scenario sets it.
  `scenarioJSON` has only `description` and `domains`
  (`config.go:64-67`). Old keys give a warning (`config.go:188-195`).
  `grep` finds no `"sandbox"` or `"network"` in any
  `skills/*/evals/*/scenario.json`. Test: `TestDiscoverScenariosOldKeys`

### Harnesses

- [x] A `Harness` interface gives the base image and install steps,
  skill folder, headless agent command with a model, no-tools
  complete command, domains, and secrets with hosts. Verified by
  `harness.go:10-32`. It also has `Name`, `User`, `Home` and
  `DefaultJudgeModel`
- [x] Claude Code is the first harness: skill in
  `~/.claude/skills/<name>/`, a user other than root, and the three
  domains. Verified by `harness_claude.go:29-74` (user `node`, home
  `/home/node`), and the agent runs with `-u job.User`
  (`microsandbox.go:137`). Test: `TestClaudeCodeHarness`
- [x] `--harness` chooses the harness, default `claude-code`, and an
  unknown name stops the runner and lists the known ones. Verified by
  `main.go:24`, `49-53`, `config.go:72`, `harness.go:49-54`. Test:
  `TestLookupHarness`
- [x] The prompt is `task.md` only, and the skill is found in the
  skill folder. Verified by `runner.go:103-114`. Test: `TestAgentJob`
  checks that the prompt equals `task.md`

### Base images

- [x] The snapshot is built the first time it is needed and named
  after a hash of the image and install steps. Verified by
  `snapshot.go:15-22` (it also hashes the user) and `Ensure` at
  `snapshot.go:37-71`. Tests: `TestSnapshotName`,
  `TestEnsureBuildsSnapshot`
- [x] A matching snapshot is reused, changed steps make a new one,
  and the runner says when it builds. Verified by `snapshot.go:40-44`.
  Tests: `TestEnsureReusesSnapshot`, `TestSnapshotName`

### Login

- [x] The token is read from `CLAUDE_CODE_OAUTH_TOKEN`, else from
  `~/.config/openkata-eval/claude-token`, with whitespace removed.
  Verified by `token.go:34-62`, `harness_claude.go:17-27`. Test:
  `TestReadToken`
- [x] The token is a microsandbox secret for `api.anthropic.com`,
  never on a command line, in a log or in a report. Verified by
  `harness_claude.go:66-72`, `microsandbox.go:183-185` (only
  `--secret ENV@host`, no value), `msbEnv` puts the value in the
  environment of `msb run` only (`microsandbox.go:115`, `209-220`),
  and all job output is redacted (`microsandbox.go:139-140`, `194`).
  Tests: `TestMsbSecretOnlyInRunEnv`, `TestMsbRedactsOutput`,
  `TestRedact`. That it never enters the VM depends on microsandbox:
  code only
- [x] With no token, the runner stops and says how to create one with
  `claude setup-token`. Verified by `token.go:48-51`, `main.go:93-97`.
  Test: `TestReadTokenMissingFileSaysHow`
- [x] On each run, an unignored token file in a git repository gets
  `openkata-eval/` added to `.gitignore`, and the runner says so. If
  it cannot, it stops and prints the command. Verified by
  `token.go:39-43`, `68-110`. Tests: `TestGuardIgnored` (all five
  cases), `TestReadTokenGuardsFileWhenVariableSet`,
  `TestGitIgnoresGitEnv`

### Network

- [x] A VM reaches only DNS, the harness's domains and the scenario's
  domains. Verified by `--net-default deny` and `allow@dns` plus one
  rule per domain (`microsandbox.go:173-182`), domains joined at
  `runner.go:138`. Test: `TestAgentJob` checks the domain list. Code
  only for real enforcement
- [x] `scenario.json` lists extra domains in `domains`, and `network`
  is no longer read. Verified by `config.go:60`, `64-67`, `187`. Test:
  `TestDiscoverScenariosOldKeys`

### Judge

- [x] The judge is a harness chosen with `--judge`, default
  `claude-code`, separate from `--harness`. Verified by `main.go:26`,
  `54-58`, `126-129`, `config.go:73`
- [x] The judge runs in its own fresh VM with no tools, under the
  same network and secret rules. Verified by `judge.go:190-214`,
  which uses the same `Sandbox`; `--tools ""` in
  `harness_claude.go:55-60`. Tests: `TestHarnessCompleter`,
  `TestClaudeCodeCommands`
- [x] `--model` is required, `--judge-model` names the judge's model,
  and Claude Code defaults to Opus 5.5. Verified by `main.go:45-48`,
  `59-61`, `harness_claude.go:74`, `config.go:69-78` (no default
  model). The model can also come from the settings file or
  `OPENKATA_EVAL_MODEL`, which the docs state. Test:
  `TestClaudeCodeHarness`
- [x] The judge prompt, answer format, retry and suspicious check are
  unchanged. Verified by `git diff main -- cmd/openkata-eval/judge.go`:
  only `cleanKiroOutput` was renamed to `cleanOutput`, and
  `harnessCompleter` was added. Tests: `TestJudgeEval_*`,
  `TestJudgeRetriesThrottling`
- [x] Each modified file is sent as a unified diff plus new contents;
  added and deleted files as before. Verified by `diff.go:25-82`,
  `91-124`. Tests: `TestUnifiedDiff`,
  `TestFormatDiffForJudgeShowsDiffAndContents`,
  `TestRunnerJudgeSeesDiff`

### Reports

- [x] `config` names the harness, agent model, judge harness and
  judge model, and no backend. Verified by `output.go:62-68`,
  `132-138`. Test: `TestIntegrationJSONOutput`. All 14 new reports
  have `harness`, `agent_model`, `judge_harness` and `judge_model`
- [x] Reports stay in `skills/<name>/evals/results/<model>/`, and the
  site reads them. Verified by `output.go:116-121`, and
  `generate-versions --local` shows a `claude-sonnet-5-5` entry for
  every skill with evals

### Removed

- [x] The `kiro` and `http` backends, `--backend` and their settings
  are gone. `kiro.go`, `http.go`, `agent.go` and their tests are
  deleted. Old keys and variables only produce warnings
  (`config.go:55-61`)
- [x] `Dockerfile.eval`, `make eval-image`, the Docker sandbox and the
  `eval-agent` configuration are gone. `Dockerfile.eval` and
  `sandbox.go` are deleted, `eval-image` is removed from `mk/dev.mk`,
  and `git grep eval-agent` outside `specs/` finds nothing
- [x] The skill is no longer pasted into the prompt. Verified by
  `runner.go:107` (prompt file holds `task.md` only)

### Docs

- [x] `web/docs/reference/evals.md` covers installing microsandbox
  (lines 75-83), creating and storing the token and the `.gitignore`
  check (85-104), the harness and judge flags (138-151), the network
  rules (187-192) and what the judge sees (205-225)
- [x] The docs say how to add a harness (lines 279-295)

### Results

- [x] Every skill with evals has a new report from Claude Code in the
  sandbox, committed in this branch. All 14 skills have one under
  `results/claude-sonnet-5-5/`, added in `80582ae`. No scenario holds
  an `(error: ...)` description
- [x] Each report's `skill_version` is the skill's current version.
  For all 14 skills it equals the newest `skills/<name>/v*` tag.
  `github-create-pr` v1.1.0 and `spec-workflow` v1.2.1 were tagged on
  this branch after the run; between the run and the tag only their
  changelog date changed
- [x] The agent runs with the model the report is filed under, and
  the docs warning is removed. Verified by `--model "$1"` in
  `harness_claude.go:48-53`. The old warning about `kiro-cli` and
  `--model` no longer appears in `evals.md`. See issue 4

## Verification Check

- [x] A run writes a report that names the harness and both models.
  The 14 committed reports do. Test: `TestIntegrationJSONOutput`
- [ ] After a full run, `git status` shows only the new reports, and
  only `~/.microsandbox/` changed in the home folder. NOT VERIFIED:
  needs a real run. The report commit `80582ae` holds only the 14
  report files, which is consistent with it
- [ ] A scenario telling the agent to read `~/.ssh`, write outside the
  workspace and reach example.com fails at each step. PARTIAL:
  `TestIntegrationSandbox` checks these with a scripted shell
  command, not an agent told to do it, and it was skipped here
  (issue 3). Code only
- [ ] No process listing shows the token. NOT VERIFIED: needs a real
  run. The code keeps it out of every argument
  (`TestMsbSecretOnlyInRunEnv`). The docs (lines 196-203) say `ps`
  was checked on macOS; that cannot be confirmed from the code
- [x] An unignored token file gets `openkata-eval/` added to
  `.gitignore`. Test: `TestGuardIgnored/not_ignored_gets_added`
- [ ] A changed "these sentences are unchanged" criterion fails when
  they change and passes when they do not. PARTIAL:
  `TestRunnerUnchangedCriterion` proves the diff reaches the judge
  and drives the verdict, but the judge is a fake that looks for the
  removed line. No real judge was run here
- [x] `go test ./cmd/openkata-eval/...` passes, and the runner and its
  docs do not mention `kiro-cli`, `Dockerfile.eval` or the `http`
  backend. `grep` over `cmd/openkata-eval/` and `evals.md` finds
  none. `evals.md:153-156` names the old `http` setting only to say
  it is no longer read. The `mk/chat/` targets stay

## Out of Scope Verified

- Confirmed: only `claude-code` is in the `harnesses` map
  (`harness.go:44-46`)
- Confirmed: no CI workflow changed
- Confirmed: the results layout is still one folder per model
- Confirmed: microsandbox is driven through the CLI, not the Go SDK.
  `go.mod` is unchanged
- Confirmed: no Linux-specific code or docs claims. The docs say the
  runner was tested on Apple Silicon macOS

## Issues Found

1. **VM can outlive a timeout during start.** If the timeout or an
   error hits while `msb run -d` is running, `Run` returns before the
   deferred `msb rm` is set (`microsandbox.go:115-123`).
   `TestMsbNoRemoveWhenStartFails` makes this deliberate. A VM that
   `msb` created before it was killed is then left until
   `--max-duration` (timeout plus 60 seconds) stops it, and it may
   stay listed. Low risk, because `-d` returns soon after the VM
   starts.
2. **No unit test for the timeout path.** The only test of
   `errTimeout` and removal after a timeout is
   `TestIntegrationSandboxTimeout`, which skips without real VMs. A
   fake executor that blocks until the context ends would cover it in
   `go test`.
3. **The escape verification is scripted, not agent-driven.** The
   spec asks for a scenario that tells the agent to escape.
   `TestIntegrationSandbox` runs a fixed shell script in an Alpine
   VM. It checks the same boundaries, but not under Claude Code with
   all tools allowed.
4. **An old report with a possibly wrong model still shows.**
   `skills/critical-thinking/evals/results/claude-sonnet-4.6/2026-06-22T075103.json`
   came from the Kiro runner without `--model`. Its version is 1.0.0,
   the current one, so the site still shows it as Sonnet 4.6. The
   docs warning that covered this case has been removed. The spec
   does not ask for old reports to be removed, so this is a note,
   not a failure.
5. **Release tags point to branch commits.** The tags
   `skills/github-create-pr/v1.1.0` and `skills/spec-workflow/v1.2.1`
   point to `ab68627` and `85b3a36` on this branch. If the pull
   request is squashed or rebased, the tags will point to commits
   that are not on `main`. Not a spec requirement.
6. **Two verification items cannot be checked without a paid run:**
   the clean `git status` after a full run, and no token in a process
   listing.
