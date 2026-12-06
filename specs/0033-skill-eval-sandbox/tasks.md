# Tasks: Sandboxed Skill Evals for Any Harness

Tasks 1–6 add the new parts next to the old runner, each with unit
tests and no change to how the runner behaves. Task 7 switches the
runner over and removes Kiro, the HTTP judge and Docker. Task 8
proves the sandbox against real VMs. Tasks 9 and 10 update the
scenarios and the docs. Task 11 runs every skill and commits the
reports.

## Tasks

### 1. Harness interface and the Claude Code harness
- **Status**: Done
- **Goal**: A harness can be looked up by name and describes how to
  install and run its CLI
- **Boundary**: `cmd/openkata-eval/harness.go` (new): `Harness`,
  `Secret`, the registry. `harness_claude.go` (new): the Claude Code
  harness. Its `Secrets` reads the token through task 2's
  `readToken`, so this task gives it a function field to stub
- **Key files**: `specs/0033-skill-eval-sandbox/design.md`
  (Interfaces)
- **Depends**: None
- **Done when**:
  - `lookupHarness("claude-code")` returns the harness. An unknown
    name is an error that lists the known names
  - The Claude Code harness gives image `node:22`, user `node`, home
    `/home/node`, skill folder `/home/node/.claude/skills/<skill>`,
    its three domains and default judge model `claude-opus-5-5`
  - `AgentCommand` and `CompleteCommand` read the prompt from files
    in `/job`. The model is a separate argument, and no prompt text
    is in the command
- **Verify**: `go test ./cmd/openkata-eval/ -run Harness`

### 2. Token, `.gitignore` guard and redaction
- **Status**: Done
- **Goal**: The token is read safely, its file cannot be committed
  by accident, and its value can be scrubbed from any text
- **Boundary**: `cmd/openkata-eval/token.go` (new): `readToken`,
  `guardIgnored`, `redact`. `TestMain` calls `gittest.Isolate`
- **Key files**: `internal/gittest/gittest.go`
- **Depends**: None
- **Done when**:
  - The variable wins over the file. Whitespace and line breaks are
    removed. A missing file or an empty token is an error that says
    how to run `claude setup-token`
  - Against temporary repositories, `guardIgnored` does nothing
    outside a repository or for an ignored file
  - For an unignored file it appends the folder and says so. When
    `.gitignore` cannot be written, it stops and prints the command
    to run
  - Every git call runs with the `GIT_*` variables cleared
  - `redact` replaces every occurrence of each secret, and leaves
    text alone when a secret is empty
- **Verify**: `go test ./cmd/openkata-eval/ -run 'Token|Guard|Redact'`

### 3. Pack and unpack job files in Go
- **Status**: Done
- **Goal**: Files go into a VM and the workspace comes out with no
  macOS extras
- **Boundary**: `cmd/openkata-eval/tarball.go` (new)
- **Depends**: None
- **Done when**:
  - `packFiles` writes a tar of guest paths and contents, with
    parent folders, and no `._*` entries
  - `unpackWorkspace` reads a tar of `/work` into a map of relative
    paths, skips `._*` names and folders, and rejects paths that
    leave the root
- **Verify**: `go test ./cmd/openkata-eval/ -run Tar`

### 4. The microsandbox sandbox
- **Status**: Done
- **Goal**: One job runs in a fresh VM, and the VM is always removed
- **Boundary**: `cmd/openkata-eval/microsandbox.go` (new): `Sandbox`,
  `Job`, `Result`, the new `CommandExecutor` and `msbSandbox`. The
  old Docker code is untouched until task 7, so the new executor
  type gets a new name until then
- **Depends**: 2, 3
- **Done when**, with a fake executor:
  - the calls are `run`, `copy`, `exec` to unpack, `exec` for the
    command, `exec` to pack, `copy` out, and `rm --force`
  - `run` has `--net-default deny`, one `allow@` rule for DNS and
    each domain, and `--secret <ENV>@<hosts>` for each secret
  - only `run` gets the secret, in its environment. No argument of
    any call holds a secret or a prompt
  - `rm --force` runs after a failed command and after a timeout,
    with a fresh context
  - output and errors that hold a secret come back redacted
  - `checkMsb` reports a missing `msb` with how to install it
- **Verify**: `go test ./cmd/openkata-eval/ -run Msb`

### 5. Snapshots
- **Status**: Done
- **Goal**: A harness's base image is built once and reused
- **Boundary**: `cmd/openkata-eval/snapshot.go` (new)
- **Depends**: 1, 4
- **Done when**:
  - The name is `okeval-<harness>-<12 hex digits>`, and changes when
    the image, the user or an install step changes, and only then
  - `Ensure` reuses a snapshot that `msb snapshot inspect` finds
  - Otherwise it says it is building, runs `create`, each install
    step, `stop`, `snapshot create` and `rm --force`, and stops at
    the first failed step with its output
- **Verify**: `go test ./cmd/openkata-eval/ -run Snapshot`

### 6. Unified diff and the harness judge
- **Status**: Done
- **Goal**: The judge sees what changed in a modified file, and can
  run through any harness
- **Boundary**: `cmd/openkata-eval/diff.go`: `unifiedDiff` and its
  use in `formatDiffForJudge`. `judge.go`: `harnessCompleter`, and
  `cleanKiroOutput` renamed to `cleanOutput`
- **Depends**: 1, 4
- **Done when**:
  - The diff has 3 lines of context. Tests cover a changed line, an
    unchanged file, lines added at the end and a file with no final
    line break
  - A modified file shows its diff, then its new contents
  - `harnessCompleter.Complete` runs a job with `/job/system.md`,
    `/job/user.md` and `CompleteCommand`, and `judgeEval` parses what
    it returns
- **Verify**: `go test ./cmd/openkata-eval/ -run 'Diff|Judge'`

### 7. Switch the runner over
- **Status**: Done
- **Goal**: Every scenario runs through a harness in a VM, and the
  old backends are gone
- **Boundary**:
  - `config.go`: the new settings, `domains` from `scenario.json`,
    warnings for old keys and variables
  - `runner.go`: the agent job from the skill, `task.md` and
    `inputs/`, and the diff from the job's result
  - `main.go`: the new flags, the `msb` and token checks, `Ensure`
    for both harnesses
  - `output.go`: the new `config` in the report
  - removed: `kiro.go`, `http.go`, `agent.go`, `sandbox.go`, their
    tests, `Dockerfile.eval`, `eval-image` in `mk/dev.mk`
- **Depends**: 1–6
- **Done when**:
  - No `--model` stops the run with exit code 2
  - `--harness` or `--judge` with an unknown name stops it and lists
    the known names
  - A file or scenario with an old key prints a warning and runs
  - The skill reaches the VM through `SkillDir`, without the files
    `internal/exclude` leaves out, and the prompt holds only
    `task.md`
  - The report's `config` has the harness, the agent model, the
    judge harness, the judge model and the model label
  - `go build -o bin/openkata-eval ./cmd/openkata-eval/` and
    `go test ./...` pass. The runner refers to no `kiro-cli`,
    `Dockerfile.eval` or `http` backend
- **Verify**: `go test ./cmd/openkata-eval/...`

### 8. Prove the sandbox against real VMs
- **Status**: Done
- **Goal**: The sandbox works with the real `msb` as well as with a
  fake
- **Boundary**: `cmd/openkata-eval/integration_test.go` (new), run
  only with `OPENKATA_EVAL_INTEGRATION=1`, using a test harness on
  `alpine` with no secret. Then by hand, the escape check with the
  Claude Code harness
- **Depends**: 7
- **Done when**:
  - The workspace comes back with the changed file and no `._*`
    files
  - A request to example.com fails
  - The VM is gone after the run, and after a timeout
  - By hand: an agent told to read `~/.ssh`, write outside `/work`
    and reach example.com fails at each step. `ps` shows no token,
    and `env` in the VM shows only the placeholder
  - One judge call with `claude-opus-5-5` returns verdicts on the
    Team login
- **Verify**: `OPENKATA_EVAL_INTEGRATION=1 go test ./cmd/openkata-eval/ -run Integration`

### 9. Update the scenarios
- **Status**: Done
- **Goal**: No scenario sets an old key, and each one lists the
  domains it needs
- **Boundary**: `skills/*/evals/*/scenario.json`. The nine that set
  `"sandbox": false` lose the key. No skill's own files change
- **Depends**: 7
- **Done when**: running any skill prints no warning about
  `scenario.json`
- **Verify**: `grep -rln '"sandbox"\|"network"' skills/*/evals/` finds
  nothing

### 10. Docs and changelog
- **Status**: Done
- **Goal**: A user can install, log in, run evals and add a harness
  from the docs
- **Boundary**: `web/docs/reference/evals.md`, `mk/dev.mk`
  (`eval-local`), `.changes/skill-eval-sandbox.md`
- **Depends**: 7
- **Done when** the docs cover:
  - installing microsandbox, and the version tested
  - creating the token, where it is kept and the `.gitignore` check
  - the settings, flags and old keys
  - the network rules and `domains`
  - what the judge sees
  - adding a harness
  - and the warning that the model is not passed is gone
- **Verify**: the clear-writing check passes on the changed files.
  `go test ./cmd/openkata-web/...` passes

### 11. Fresh reports for every skill
- **Status**: Done
- **Goal**: Every skill with evals has a current score on the site
- **Boundary**: `skills/*/evals/results/`. Only new reports. A skill
  that scores below the threshold still gets its report
- **Depends**: 8, 9
- **Done when**:
  - each skill with evals has a report from Claude Code in the
    sandbox, whose `skill_version` is the skill's current version
  - `git status` shows only the new reports, and the home folder
    shows only new snapshots in `~/.microsandbox/`
- **Verify**: `make versions`, then the local site shows a score for
  each skill

## Progress Log

### 2026-12-06: Tasks 1–6

The branch was fast-forwarded to `main` first, which brought the eval
fixes of `b987b93` and `internal/gittest`.

Task 2 was committed before task 1, because the Claude Code harness
reads its token with `readToken`. `Secret` moved to `token.go` for the
same reason, so each commit builds. The token tests call
`gittest.Isolate` from `TestMain`, and a run with `GIT_DIR` pointing
at a scratch repository left it unchanged.

The sandbox lives in `microsandbox.go`, with a new `Executor` that
takes a context, an environment and standard input. The snapshot name
first hashed the parts joined by line breaks. A test showed that one
step holding a line break hashed like two steps, so each part is now
prefixed with its length. The Go diff matched `diff -U3` in added
lines, deleted lines and hunks on 300 random inputs.

### 2026-12-06: Tasks 7–10

The runner now runs every scenario through a harness. The Kiro and
HTTP backends, the Docker sandbox, `Dockerfile.eval` and
`make eval-image` are gone. The Kiro chat targets in `mk/chat/` are
not part of the runner and stay. The spec's check now says so. `make eval-local` takes the model as `MODEL=`, because `make`
reads `--model` as its own option.

Against real VMs:

- clear-writing `scenario-1` scored 100 with Sonnet 5.5, judged by
  `claude-opus-5-5` on the Team login. Building the snapshot and
  running both VMs took 46 seconds
- the integration tests pass. The timeout test found that setup
  changed the owner of `/job` without making it, which failed a job
  with no files there. Fixed in task 8
- the escape check: `~/.ssh` and `/Users` do not exist in the VM, and
  example.com gets `network_policy_denied`. The agent's shell sees no
  token variable at all. With a dummy value, `msb exec` showed the
  VM holds only a 28-character `$MSB_` placeholder. `ps`, sampled
  every second during the run, never showed the token

### 2026-12-06: Task 11

All 14 skills ran under Claude Code with `claude-sonnet-5-5`, judged
by `claude-opus-5-5`, in about 15 minutes. No scenario failed for an
infrastructure reason. Seven skills score 100. The others score:
create-adr 83, create-skill 50, critical-thinking 88, github-create-pr
78, grill-me 55, grill-with-docs 90 and makefile-conventions 90.

The two lowest come partly from how a headless agent meets a skill.
In create-skill `scenario-2` and create-adr `scenario-10`, the agent
followed the skill's advice to ask clarifying questions first. With
`claude -p` nobody answers, so it wrote no files and scored 0.

Every report's `skill_version` matches the skill's changelog. The
local `versions.json` shows a score for 12 skills. The site takes a
skill's version from its newest tag. The changelogs release
github-create-pr 1.1.0 and spec-workflow 1.2.1, but neither is
tagged. Their
reports show once those tags exist. `make versions` also drops the
tessl scores in local mode, so its output is not committed. The
publish workflow rebuilds the file.


### 2026-12-06: Fixes after validation

The first validation found one failing requirement, one partial one
and three verification items without evidence. The fixes:

- The `.gitignore` check now runs whenever the token file exists,
  even when the token comes from the variable
- The integration test's agent also lists the host's `~/.ssh` and
  writes outside the workspace. Run against real VMs, `~/.ssh` does
  not exist in the VM and no file reaches the host
- The evals guide now says `ps` was checked on macOS. The token is in
  the environment of `msb run`, and macOS does not show that to `ps`.
  A check with `ps eww`, `ps -E` and `ps -axeww` against a dummy
  secret found nothing
- A runner test shows an "unchanged" criterion failing when the agent
  changes the sentence, with a judge that reads the diff
- The changelog no longer says every skill shows a fresh score. The
  site shows the reports of github-create-pr 1.1.0 and spec-workflow
  1.2.1 only once those versions are tagged. Tagging is a release
  step, outside this spec
- `snapshotDir` is gone, and an over-long line in the guide is wrapped

The full run left only new reports in `git status`, which answers the
check the validator could not run.

### 2026-12-06: Releases

github-create-pr 1.1.0 and spec-workflow 1.2.1 were in their
changelogs and frontmatter but never tagged. Each now has a
`release(skills)` commit that dates its changelog section today, and
a tag on that commit. The local `versions.json` now shows a Sonnet
5.5 score for all 14 skills.

### 2026-12-06: After the second validation

The second validation met every requirement. Two fixes followed. The
VM cleanup is now registered before `msb run`. A VM is removed even
when `msb run` fails or times out. Unit tests cover a
failed and a hung `msb run`.

Checking the publish workflow showed that the live site reads reports
from the files published at a version's tag. So the new reports of
the 12 skills whose tags are older than this branch show only in a
local build. The spec's Results requirement now says this, and
reading reports from `main` for the current version is out of scope,
for a later spec. The old critical-thinking Sonnet 4.6 report stays.
Deleting it would change only local builds, since the published 1.0.0
keeps it.
