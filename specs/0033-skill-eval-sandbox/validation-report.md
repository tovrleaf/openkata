# Validation: Sandboxed Skill Evals for Any Harness

Checked against `spec.md` only, on branch `feature/skill-eval-sandbox`
against `main`. Checks that were run:

- `go build -o bin/openkata-eval ./cmd/openkata-eval/`: passes
- `go vet ./cmd/openkata-eval/`: clean
- `go test ./cmd/openkata-eval/...`: passes. `TestIntegrationSandbox`
  and `TestIntegrationSandboxTimeout` are skipped, because they need
  `OPENKATA_EVAL_INTEGRATION=1`

The runner, `msb`, `claude` and the integration tests were not run.
Requirements that only a real run can show are judged from the code,
the unit tests and the committed reports, and are marked "from code".

## Requirements Check

### Sandbox

- [x] Each scenario runs in a fresh VM, restored from the harness's
  snapshot and removed whatever the result. `msbSandbox.Run` starts
  `msb run --from-snapshot` under a new random name
  (`microsandbox.go:83-87`, `:179`). A deferred `msb rm --force` with
  a fresh context runs after every outcome except a failed start
  (`microsandbox.go:118-123`). Tests: `TestMsbRunSequence`,
  `TestMsbRemovesVMOnFailure` (copy fails, unpack fails, timeout),
  `TestMsbNoRemoveWhenStartFails`. From code. The real removal is
  covered only by the skipped `TestIntegrationSandbox`
- [x] Skill, `task.md` and `inputs/` are copied in, with no host
  folder mounted, and the workspace is copied out with no `._*`
  files. `agentJob` builds the file map (`runner.go:102-141`).
  `packFiles` writes the tar in Go (`tarball.go:19-54`).
  `walkFiles` skips `._*` on the host (`runner.go:150`), and
  `unpackWorkspace` drops `._*` on the way out (`tarball.go:86`).
  `runArgs` has no volume flag (`microsandbox.go:173-187`). Tests:
  `TestAgentJob`, `TestPackFiles`, `TestUnpackWorkspace`,
  `TestPackUnpackRoundTrip`
- [x] microsandbox is driven through the `msb` CLI. Every call goes
  through `Executor.Run(..., "msb", ...)` (`microsandbox.go:138`,
  `:191`, `snapshot.go:40`, `:74`)
- [x] `msb` is checked before the first scenario, with install
  instructions. `checkMsb` (`microsandbox.go:223-229`) is called at
  `main.go:89`, before snapshots and scenarios. Test: `TestCheckMsb`
- [x] A run past the timeout is stopped, its VM removed, and the
  scenario fails with the reason. A context deadline wraps the whole
  run (`microsandbox.go:112`) and gives `errTimeout`
  (`microsandbox.go:141-143`, `:200-205`). The VM is removed by the
  deferred `rm`, and `msb run --max-duration` is a second guard
  (`microsandbox.go:182`). `Runner.Run` puts the error in the
  scenario description with a score of 0 (`runner.go:60-65`). Test:
  `TestMsbRemovesVMOnFailure/timeout`
- [x] Scenarios run in parallel up to `concurrency`. Semaphore at
  `runner.go:41-53`, default 2 (`config.go:76`), yaml key
  `concurrency` (`config.go:50`, `:101`). Test: `TestRunnerOrdering`
- [x] `sandbox` in `scenario.json` is no longer read, and no
  repository scenario sets it. `scenarioJSON` has only
  `description` and `domains` (`config.go:64-67`). An old key gives a
  warning (`config.go:188-195`). `git grep` finds no `"sandbox"` or
  `"network"` key in any `skills/*/evals/*/scenario.json` or in the
  test data. Test: `TestDiscoverScenariosOldKeys`

### Harnesses

- [x] One `Harness` interface provides the base image and install
  steps (`Image`, `Install`), the skill folder (`SkillDir`), the
  headless command with all tools and a model (`AgentCommand`), the
  no-tools judge command (`CompleteCommand`), the domains
  (`Domains`), and the secrets with their hosts (`Secrets`, and
  `Secret.Hosts` at `token.go:15-21`). See `harness.go:10-32`
- [x] Claude Code is the first harness. It installs skills in
  `/home/node/.claude/skills/<name>` (`harness_claude.go:43-45`). It
  runs as `node` (`harness_claude.go:31`), and the command runs with
  `msb exec -u node` (`microsandbox.go:137`). It reaches
  `api.anthropic.com`, `claude.ai` and `platform.claude.com`
  (`harness_claude.go:62-64`). Tests: `TestClaudeCodeHarness`,
  `TestClaudeCodeCommands`
- [x] `--harness` chooses the harness, with `claude-code` as the
  default. An unknown name stops the runner and lists the known
  ones. Flag at `main.go:24`, default at `config.go:72`, lookup and
  exit at `main.go:49-53`, message at `harness.go:53`. Test:
  `TestLookupHarness`
- [x] The prompt is `task.md` only. `files[jobPromptFile] = task`
  (`runner.go:107`). The skill goes to `SkillDir` (`runner.go:109-114`),
  and `AgentCommand` reads `/job/prompt.md` on stdin
  (`harness_claude.go:48-53`). Test: `TestAgentJob` (prompt equals
  `task.md`)

### Base images

- [x] The snapshot is built when first needed and named after a hash
  of the image and the install steps. `snapshotName` hashes the image,
  the user and the steps (`snapshot.go:15-22`). `Ensure` runs from
  `main.go:108-117`. Test: `TestSnapshotName`
- [x] A snapshot with a matching name is reused, changed steps make a
  new one, and the runner says when it builds one. `msb snapshot
  inspect` checks for it first (`snapshot.go:40-42`), and the build
  messages are at `snapshot.go:44`, `:69`. Tests:
  `TestEnsureReusesSnapshot`, `TestEnsureBuildsSnapshot`,
  `TestSnapshotName/install_step`

### Login

- [x] The token is read from `CLAUDE_CODE_OAUTH_TOKEN`, then from
  `~/.config/openkata-eval/claude-token`, with all whitespace
  removed. See `token.go:33-50` and `harness_claude.go:17-27`. Test:
  `TestReadToken` (all subtests)
- [x] The token is a microsandbox secret for `api.anthropic.com`
  only, and is kept off command lines, logs and reports. `--secret
  ENV@host` names only the variable (`microsandbox.go:183-185`). The
  value goes only into the environment of `msb run`
  (`microsandbox.go:115`, `:209-220`), and output is redacted
  (`microsandbox.go:139-140`, `:194`). Tests:
  `TestMsbSecretOnlyInRunEnv`, `TestMsbRedactsOutput`,
  `TestMsbEnvKeepsOnlyWhatMsbNeeds`, `TestClaudeCodeSecrets`. From
  code: that the token never enters the VM depends on microsandbox
  and is not tested here
- [x] With no token, the runner stops and names `claude setup-token`
  (`token.go:42-45`, `main.go:93-97`). Test:
  `TestReadTokenMissingFileSaysHow`
- [ ] The `.gitignore` check runs "on each run". PARTIAL:
  `guardIgnored` runs only when the token came from the file
  (`token.go:46`). When `CLAUDE_CODE_OAUTH_TOKEN` is set, a tracked
  token file is never checked. Otherwise the behavior matches: it
  appends `openkata-eval/`, says so, and stops with the `echo ... >>`
  command if it cannot (`token.go:65-107`). Test: `TestGuardIgnored`.
  The docs describe the narrower behavior ("Each time the runner
  reads the token file", `evals.md:99-103`), so the code and the docs
  agree, but the spec's wording is broader

### Network

- [x] A VM reaches only DNS, the harness's domains and the scenario's
  domains. `--net-default deny --net-rule allow@dns,allow@<domain>...`
  (`microsandbox.go:174-180`). The domains come from the harness plus
  `scenario.json` (`runner.go:138`). Tests: `TestMsbRunSequence`,
  `TestAgentJob` (domain list). From code: enforcement is
  microsandbox's. The skipped integration test checks that
  example.com is refused
- [x] `domains` replaces `network`, which is no longer read
  (`config.go:66`, `:60`, `:188-195`). Test:
  `TestDiscoverScenariosOldKeys`

### Judge

- [x] The judge is a harness chosen with `--judge`, default
  `claude-code`, separately from `--harness` (`main.go:26`, `:54-58`,
  `config.go:73`, `:126`)
- [x] The judge runs in its own fresh VM with no tools.
  `harnessCompleter.Complete` calls `Sandbox.Run` with
  `CompleteCommand` (`judge.go:190-214`), and Claude Code's version
  passes `--tools ""` (`harness_claude.go:55-60`). Same
  `--net-default deny` rules, harness domains and secrets. Tests:
  `TestHarnessCompleter`, `TestHarnessCompleterFailures`
- [x] `--model` is required, `--judge-model` names the judge model,
  and each harness has a default judge model, `claude-opus-5-5` for
  Claude Code. See `main.go:45-48`, `:59-61` and
  `harness_claude.go:74`. `--model` can also come from the yaml file
  or `OPENKATA_EVAL_MODEL`, but some model must be given
- [x] The judge prompt, answer format, retry and suspicious-result
  check are unchanged. `git diff main -- judge.go` shows no change to
  `judgeSystemPrompt`, `judgeEval`, `callJudge` or `isSuspicious`.
  The only change is `cleanKiroOutput` renamed to `cleanOutput`.
  Tests: `TestJudgeEval_*`, `TestIsSuspicious`
- [x] Each modified file gets a unified diff against the original
  plus its new contents. Added files and deleted file names are
  given as before. See `diff.go:46-56` (`Before` kept),
  `diff.go:86-92`, and `unifiedDiff` at `diff.go:112-145`. Tests:
  `TestUnifiedDiff`, `TestFormatDiffForJudgeShowsDiffAndContents`,
  `TestRunnerJudgeSeesDiff`

### Reports

- [x] `config` names `harness`, `agent_model`, `judge_harness` and
  `judge_model`, and has no `backend` (`output.go:62-68`,
  `:132-138`). Every new report has these fields (checked all 14).
  Test: `TestIntegrationJSONOutput` (asserts no `backend`)
- [x] Reports stay in `skills/<name>/evals/results/<model>/`
  (`autoResolvePath`, `main.go:144`). `internal/evalresults` is
  unchanged and reads only `skill_version`, `overall_percentage`,
  `config.model_label` and `scenarios`

### Removed

- [x] The `kiro` and `http` backends, `--backend`, and their settings
  and variables are gone. `kiro.go`, `http.go` and `agent.go` were
  deleted along with their tests. No flag, struct field or reader is
  left. The old names appear only in the warning lists
  (`config.go:55-60`)
- [x] `Dockerfile.eval`, `make eval-image`, the Docker sandbox and
  the `eval-agent` configuration are gone. `Dockerfile.eval` and
  `sandbox.go` were deleted, the `eval-image` target was removed from
  `mk/dev.mk`, and `git grep eval-agent` (outside `specs/`) finds
  nothing. `.kiro/agents/` has no `eval-agent`
- [x] The skill is no longer pasted into the prompt. No code reads
  `SKILL.md` except the existence check at `main.go:66`

### Docs

- [x] `web/docs/reference/evals.md` describes the new runner: how to
  install microsandbox (`:75-83`), how to create the token, where it
  is kept and the `.gitignore` check (`:85-103`), the harness and
  judge flags (`:137-150`), the network rules (`:186-191`) and what
  the judge sees (`:202-222`)
- [x] It says how to add a harness (`:276-292`)

### Results

- [x] Every skill with evals has a new Claude Code report. All 14
  skills with an `evals/` folder have one under
  `results/claude-sonnet-5-5/`, with `harness: claude-code` and a
  scenario count equal to the skill's number of `scenario-*` folders
- [ ] Each report's `skill_version` is the current version, so the
  site shows it. PARTIAL: the runner takes the version from the first
  released heading in `CHANGELOG.md` (`parseSkillVersion`), but the
  site takes the newest git tag (`latestTag`,
  `cmd/generate-versions/main.go:128`, `:137-144`, used for
  `loadEvalResults` at `:52`). The two differ for two skills:
  - `github-create-pr`: report `1.1.0`, newest tag
    `skills/github-create-pr/v1.0.0`
  - `spec-workflow`: report `1.2.1`, newest tag
    `skills/spec-workflow/v1.1.1`

  `evalresults.ForVersion` drops a report whose `skill_version` does
  not match (`internal/evalresults/evalresults.go:67-69`), so the site
  will not show these two reports. The other 12 match their tags.
  The cause is untagged releases in the changelogs, not the runner,
  but the requirement's outcome ("so the site shows it") is not met
- [x] The agent runs with the model its report is filed under.
  `AgentCommand(r.Model)` passes `--model "$1"` (`runner.go:137`,
  `harness_claude.go:48-53`), and the report path uses the same
  `cfg.Model` (`main.go:144`). The old warning is gone from
  `evals.md`

## Verification

- [x] Running a skill writes a report that names the harness and both
  models. Seen in all 14 committed reports. Test:
  `TestIntegrationJSONOutput`
- [ ] Not verifiable here: after a full run, `git status` shows only
  new reports and only `~/.microsandbox/` changes in home. The
  working tree is clean now, with the reports committed. From code:
  temp folders are removed (`microsandbox.go:101`), build sandboxes
  are removed (`snapshot.go:52-56`), and the runner writes nothing
  else in the repository. The `.gitignore` guard can write outside
  `~/.microsandbox/` by design
- [ ] PARTIAL: the escape scenario (read `~/.ssh`, write outside the
  workspace, reach example.com). Only example.com is tested, in the
  skipped `TestIntegrationSandbox` (`integration_test.go:28`, `:93`).
  No test or scenario checks `~/.ssh` or writing outside the
  workspace. From code, no host folder is mounted, so the host's
  files are not in the VM
- [ ] Not verifiable here: no process listing shows the token. From
  code, the token is never an argument (`TestMsbSecretOnlyInRunEnv`).
  It is in the environment of each `msb run` process. On macOS,
  `ps eww` or `ps -E` can show the environment of a process owned by
  the same user while it runs. Nothing in the repository shows that
  this was checked
- [x] An unignored token file gets `openkata-eval/` added to its
  repository's `.gitignore`. Test:
  `TestGuardIgnored/not_ignored_gets_added`. This holds only when the
  token is read from the file (see Login)
- [ ] PARTIAL: a "these sentences are unchanged" criterion fails when
  they change and passes when they do not. The mechanism exists. The
  judge gets a diff (`TestRunnerJudgeSeesDiff`), and the committed
  clear-writing report shows the judge citing the diff for its
  "unchanged" criteria (`Clear sentences untouched`, `Code
  untouched`). Only the passing case is shown. No run or test shows
  the criterion failing when the agent changes the sentences
- [x] `go test ./cmd/openkata-eval/...` passes, and neither the
  runner nor its docs refer to `kiro-cli` or `Dockerfile.eval`. The
  `http` backend appears only as a removed setting, in the warning
  list (`config.go:55-58`) and in `evals.md:152-155`, which say it is
  no longer read. `mk/chat/Makefile` keeps its `kiro-cli` targets, as
  allowed

## Out of Scope Verified

- Confirmed: only the `claude-code` harness exists
  (`harness.go:44-46`). The test-only `alpineHarness` is in
  `integration_test.go`
- Confirmed: no CI changes. The diff does not touch `.github/`, and
  nothing in `.github/` mentions `openkata-eval` or microsandbox
- Confirmed: the results layout is still `results/<model>/`, with no
  per-harness level
- Confirmed: no microsandbox Go SDK. `go.mod` and `go.sum` are
  unchanged, and everything goes through the `msb` CLI
- Confirmed: there is no Linux-specific code. The docs name macOS as
  the tested platform (`evals.md:82-83`)

## Issues Found

1. **Two reports will not show on the site** (Results). The
   `github-create-pr` report (`1.1.0`) and the `spec-workflow` report
   (`1.2.1`) use the version from `CHANGELOG.md`. The site uses the
   newest git tag, which is `1.0.0` and `1.1.1`, so
   `evalresults.ForVersion` drops both. Either the missing tags need
   creating, or the reports need the tagged version. The changelog
   fragment `.changes/skill-eval-sandbox.md` says "Each skill's
   Benchmarks tab shows a fresh score", which is not true for these
   two
2. **The `.gitignore` check is skipped when the variable is set**
   (Login). `guardIgnored` runs only on the file path
   (`token.go:46`). The spec says "on each run". A tracked token file
   stays unchecked whenever `CLAUDE_CODE_OAUTH_TOKEN` is set
3. **The escape verification is incomplete**. Only the network step
   (example.com) has a test, and it is skipped by default. No test
   tries to read `~/.ssh` or write outside the workspace
4. **The token is in `msb run`'s environment**. That process's
   environment can be listed by the same user on macOS (`ps eww`).
   The docs say "so `ps` cannot show it" (`evals.md:197-198`), which
   is true for arguments only. The "no process listing shows the
   token" verification has no recorded evidence
5. **The failing case of the "unchanged" criterion is not shown**.
   Only the passing case is in a committed report
6. Minor: `snapshotDir` in `diff.go:27-43` is now used only by tests
   (`diff_test.go`), so it is dead code
7. Minor: `evals.md:219` is a prose line of 88 characters, over the
   80-character wrap in the markdown-style rule. Lines 258-259 are
   wrapped oddly ("The" alone on a line)

## Overall Verdict

PARTIAL. The code meets almost every requirement and the unit tests
pass. One Results requirement is not met for two skills, whose
reports will not show on the site. The `.gitignore` check is
narrower than the spec says. Three verification items (escape,
process listing, failing "unchanged" criterion) have no evidence or
only partial evidence.
