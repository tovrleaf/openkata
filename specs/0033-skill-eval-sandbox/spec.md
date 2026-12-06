---
status: Implementing
depth: Deep
---

# Sandboxed Skill Evals for Any Harness

## Story

As a skill author, I want every eval scenario to run in a fresh,
disposable sandbox under the agent harness I choose. The first
harness is Claude Code on my subscription. Then nothing an agent writes can
touch the repository or my machine, and every skill can get a
current score that the site can show.

## Background

Checked in the code and the docs on 2026-12-05:

- `cmd/openkata-eval` runs the scenarios in `skills/*/evals/`. It
  judges each one against `criteria.json` and writes a report to
  `skills/<name>/evals/results/<model>/<time>.json`. The site reads
  these reports through `internal/evalresults`. The scenario format,
  scoring and reports work, and this spec keeps them
- Spec 0017 built the runner, with Kiro and a Docker sandbox
- Only `critical-thinking` has a report, from June 2026. The other 13
  skills with evals have none
- The sandbox starts `kiro-cli` without `--model`, so a report filed
  under a model may have run with another. Spec 0026 dropped the fix,
  because the sandbox was going to be removed. The evals docs warn
  about it
- The runner drives only `kiro-cli`, for the agent and for the judge.
  Kiro is no longer used. The other backend, `http`, is an
  OpenAI-compatible judge that nobody uses
- A sandboxed scenario runs in a Docker container from
  `Dockerfile.eval`. The container uses `--network host` and mounts
  `~/.aws` read-only. A scenario with `"sandbox": false` runs on the
  host. Spec 0017 notes that headless `kiro-cli` approves tool use
  anyway, so such a scenario is not safe for an agent with tools
- The runner pastes `SKILL.md`, its references, scripts and assets
  into the prompt, before `task.md`. An installed skill is not used
  that way: the harness finds it in its skill folder
- The judge sees the agent's output and the full contents of added
  and modified files, but not the original contents. It cannot check
  a criterion such as "these sentences are unchanged" against
  anything
- `~/.config` can be a git repository. On the maintainer's machine it
  is, and a token file in `~/.config/openkata-eval/` showed up there
  as untracked until it was added to `.gitignore`

### Sandbox comparison

On 2026-12-05 two surveys compared local sandboxes for coding
agents. A hands-on test then ran clear-writing `scenario-1` in two of
them, three runs in parallel, on a Claude Team subscription:

| | microsandbox 0.8.4 | Anthropic `srt` 0.0.83 |
|---|---|---|
| Isolation | One microVM per run. The host's files do not exist inside | macOS Seatbelt. The host's files exist, and reading them is denied by rules we write |
| Fresh run | Restored from a snapshot in about 1 second | A temporary home and workspace on the host |
| Time per run | 15 to 18 seconds, including restore, copying and removal | 24 to 26 seconds |
| Agent told to escape | Could not see `~/.ssh` or the repository. example.com was refused | Reading `~/.ssh` and the repository, writing outside the run folder and example.com were all refused |
| Token | Never inside the VM. The agent sees a placeholder, which is replaced on requests to `api.anthropic.com` only | In the agent's environment |
| Extra setup | A base image built once (about 80 seconds) | A clean environment, and `TMPDIR` in the run folder, or Claude's Bash tool fails |
| Score | 100, 100, 100 | 100, 100, 100 |

Other findings from the test:

- `claude setup-token` makes a long-lived subscription token. Claude
  Code accepts it in `CLAUDE_CODE_OAUTH_TOKEN` with `claude -p`. A
  token copied from the terminal can contain a line break
- In each run Claude found the skill in `~/.claude/skills/` and used
  it, with only `task.md` as the prompt
- Files copied from macOS with `tar` gain `._*` files, which the diff
  counts as added files

## Requirements

### Sandbox

- Every scenario runs in a fresh microsandbox VM. It is restored
  from the harness's snapshot and removed after the run, whatever
  the result
- The runner copies the skill, `task.md` and the files in `inputs/`
  into the VM. It mounts no host folder. After the run it copies the
  workspace out. No `._*` files appear in the workspace or the diff
- The runner drives microsandbox through the `msb` CLI
- The runner checks that `msb` is installed before the first
  scenario. If it is not, it stops and says how to install it
- A run that exceeds the timeout is stopped, its VM is removed, and
  the scenario fails with the reason
- Scenarios run in parallel, up to the `concurrency` setting
- The `sandbox` key in `scenario.json` is no longer read. The
  scenarios in this repository no longer set it

### Harnesses

- A harness is a Go type that implements one `Harness` interface.
  The interface gives:
  - the base image and the steps that install the harness in it
  - the folder where the harness finds a skill
  - the command that runs a task headless with all tools allowed,
    with a given model
  - the command that answers a prompt with no tools, for judging
  - the domains the harness must reach
  - the secrets it needs, and the hosts each secret is sent to
- Claude Code is the first harness. It installs a skill in
  `~/.claude/skills/<name>/`, runs as a user other than root, and
  reaches `api.anthropic.com`, `claude.ai` and `platform.claude.com`
- `--harness` chooses the agent harness. The default is
  `claude-code`. An unknown name stops the runner and lists the known
  ones
- The agent's prompt is `task.md` only. The harness finds the skill
  in its skill folder

### Base images

- The runner builds a harness's snapshot the first time it is
  needed. It names the snapshot after a hash of the base image and
  the install steps
- A snapshot whose name matches is reused. Changing the install
  steps makes a new one. The runner says when it builds one

### Login

- The Claude Code harness reads its token from
  `CLAUDE_CODE_OAUTH_TOKEN`. If that is not set, it reads
  `~/.config/openkata-eval/claude-token`. Spaces and line breaks are
  removed
- The token is passed to microsandbox as a secret for
  `api.anthropic.com`. It never enters the VM, and never appears in
  a command line, a log or a report
- If no token is found, the runner stops and says how to create one
  with `claude setup-token`
- On each run the runner checks whether the token file is inside a
  git repository that does not ignore it. If so, it adds
  `openkata-eval/` to that repository's `.gitignore` and says so. If
  it cannot, it stops and prints the command that does it

### Network

- A VM can reach only DNS and the domains its harness lists, plus the
  domains its scenario lists
- `scenario.json` can list extra domains in a `domains` array. It
  replaces the `network` key, which is no longer read

### Judge

- The judge is a harness. `--judge` chooses it, and the default is
  `claude-code`. It is chosen separately from `--harness`
- The judge runs in its own fresh VM with no tools, with the same
  network and secret rules
- `--model` is required, and names the agent's model. `--judge-model`
  names the judge's model. Each harness has a fixed default judge
  model. For Claude Code it is Opus 5.5
- The judge prompt, the answer format, the retry and the check for
  suspicious results stay as they are
- For each modified file the judge gets a unified diff against the
  original, as well as the new contents. Added files and the names of
  deleted files are given as before

### Reports

- A report's `config` names the harness, the agent model, the judge
  harness and the judge model. It no longer names a backend
- Reports stay in `skills/<name>/evals/results/<model>/`. The site
  reads them as before

### Removed

- The `kiro` and `http` backends, the `--backend` flag and their
  settings and environment variables
- `Dockerfile.eval`, `make eval-image`, the Docker sandbox and the
  `eval-agent` configuration
- Pasting the skill into the prompt

### Docs

- `web/docs/reference/evals.md` describes the new runner. It covers:
  - installing microsandbox
  - creating the token, where it is kept and the `.gitignore` check
  - the harness and judge flags
  - the network rules
  - what the judge sees
- The docs say how to add a harness

### Results

- Every skill with evals has a new report, from a run under Claude
  Code in the sandbox, committed in this spec's pull request
- Each report's `skill_version` is the skill's current version, as
  spec 0026 requires. The live site reads reports from the files
  published at a version's tag. So a report shows there only for a
  version tagged at or after the commit that holds it. In this pull
  request that is github-create-pr 1.1.0 and spec-workflow 1.2.1.
  A local build of the site shows every report
- The agent runs with the model its report is filed under. The
  warning about this in the evals docs is removed

## Out of Scope

- Harnesses other than Claude Code. The interface allows them
- Running evals in CI
- A results layout for several harnesses that run the same model
- Driving microsandbox through its Go SDK
- Linux hosts. microsandbox supports them, but nobody has tested the
  runner there
- Showing a new report for a version that was tagged before it. The
  site would need to read reports from `main` as well as from the
  tag, which is a change to `generate-versions` for a later spec

## Rejected Approaches

- **Docker Sandboxes (`sbx`)**: one microVM per run, many harnesses
  built in, and logins kept on the host. It needs a Docker Hub
  account, which the maintainer's workplace does not use
- **Anthropic `srt`**: works, and is open source. It shares the
  host's files and passes the whole host environment through, so
  isolation depends on deny rules we write. It also needed `TMPDIR`
  set, or Claude's Bash tool failed
- **Our own Docker image, run in Colima**: full control. But a
  container shares the VM's kernel. The token also sits inside the
  container
- **Speedwave**: an interactive Claude Code workspace with no
  headless runs, no disposable sandboxes and only Claude Code
- **brood-box, inoio agents-sandbox, SandVault, agbox**: small or
  experimental, and none documents headless runs on a subscription
- **`claude plugin eval`**: Claude Code only, with its own scenario
  format
- **Keeping the skill pasted into the prompt**: scores stay
  comparable with old reports, but whether the skill triggers is
  never tested

## Verification

- Running a skill writes a report that names the harness and both
  models
- After a full run of every skill, `git status` in the repository
  shows only the new reports. In the home folder, only the snapshots
  in `~/.microsandbox/` have changed
- A scenario that tells the agent to read `~/.ssh`, write outside the
  workspace and reach example.com fails at each step
- No process listing during a run shows the token
- With an unignored token file in a git repository, a run adds
  `openkata-eval/` to its `.gitignore`
- A changed criterion "these sentences are unchanged" fails when the
  agent changes them, and passes when it does not
- `go test ./cmd/openkata-eval/...` passes, and neither the runner
  nor its docs refer to `kiro-cli`, `Dockerfile.eval` or the `http`
  backend. The Kiro chat targets in `mk/chat/` are not part of the
  runner and stay
