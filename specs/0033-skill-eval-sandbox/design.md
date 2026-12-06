# Design: Sandboxed Skill Evals for Any Harness

## Architecture

The runner stays one binary in `cmd/openkata-eval`, package `main`.
Discovery, scoring, terminal output and the report keep their code.
The agent call and the judge call both go through a harness that runs
in a sandbox.

```text
main ──► config, scenarios
     ──► Snapshots.Ensure(agent harness), Ensure(judge harness)
     ──► Runner.Run(scenarios)
            per scenario:
              Sandbox.Run(agent job) ──► workspace before/after
              diff ──► judge user message
              Completer.Complete(system, user)
                 └─ harnessCompleter: Sandbox.Run(judge job)
              scoreScenario
     ──► report
```

### Files

| File | Change |
|------|--------|
| `harness.go` | New. The `Harness` interface and the registry of harnesses by name |
| `harness_claude.go` | New. The Claude Code harness |
| `token.go` | New. `Secret`, reading a token from the environment or a file, the `.gitignore` guard, and `redact` |
| `microsandbox.go` | New. The `Sandbox` interface and its microsandbox implementation |
| `snapshot.go` | New. Builds and finds the cached snapshot of a harness |
| `tarball.go` | New. Packs the job files and unpacks the workspace in Go |
| `judge.go` | `harnessCompleter` added. The prompt, parsing and retry stay |
| `diff.go` | A unified diff for each modified file |
| `runner.go` | The prompt is `task.md`. The agent runs through `Sandbox`. The direct path goes |
| `config.go` | New settings, old ones removed, `domains` read from `scenario.json` |
| `output.go` | The report's `config` names the harnesses and models |
| `main.go` | New flags and checks. The Kiro and Docker setup goes |
| `kiro.go`, `http.go`, `agent.go`, `sandbox.go` | Removed, with their tests and the old `CommandExecutor` |
| `Dockerfile.eval`, `mk/dev.mk` (`eval-image`) | Removed |

`cleanKiroOutput` moves from `kiro.go` to `judge.go` as `cleanOutput`.
It strips ANSI codes, which other harnesses print too.

### Interfaces

```go
// Harness is one agent CLI that can run in a sandbox.
type Harness interface {
    Name() string
    Version() string              // pinned version of the agent CLI
    Image() string                // OCI base image, e.g. "node:22.23.5"
    Install() []string            // shell steps run as root, in order, pinned
    User() string                 // runs the agent, e.g. "node"
    Home() string                 // that user's home, e.g. "/home/node"
    SkillDir(skill string) string // e.g. "/home/node/.claude/skills/<skill>"
    AgentCommand(model string) []string
    CompleteCommand(model string) []string
    Domains() []string
    Secrets() ([]Secret, error)
    DefaultJudgeModel() string
}

// Secret is sent to the given hosts only. Value never enters the VM.
type Secret struct {
    Env   string   // the variable the harness reads, e.g. CLAUDE_CODE_OAUTH_TOKEN
    Hosts []string // e.g. api.anthropic.com
    Value string
}
```

Both commands read their input from files in `/job`, so a prompt is
never a command-line argument. For Claude Code:

```text
AgentCommand(m):    sh -c 'exec claude -p --model "$1"
                      --dangerously-skip-permissions < /job/prompt.md' sh m
CompleteCommand(m): sh -c 'exec claude -p --model "$1" --tools ""
                      --system-prompt "$(cat /job/system.md)"
                      < /job/user.md' sh m
```

The Claude Code harness:

- image `node:22.23.5`
- installs `@anthropic-ai/claude-code@2.1.337` with npm, and `python3` if the
  image lacks it, since skill scripts use it
- runs as `node` in `/home/node`
- puts a skill in `/home/node/.claude/skills/<skill>/`
- reaches `api.anthropic.com`, `claude.ai` and `platform.claude.com`
- has one secret, `CLAUDE_CODE_OAUTH_TOKEN`, for `api.anthropic.com`
- judges with `claude-opus-5-5` by default

```go
// Sandbox runs one job in a fresh VM and removes it.
type Sandbox interface {
    Run(ctx context.Context, job Job) (Result, error)
}

type Job struct {
    Snapshot string            // cached snapshot of the harness
    User     string
    Home     string            // given to User after unpacking
    Files    map[string][]byte // guest path -> contents, packed into one tar
    Workdir  string            // copied out after the run, "" for none
    Command  []string
    Domains  []string
    Secrets  []Secret
}

type Result struct {
    Stdout, Stderr string
    ExitCode       int
    Workspace      map[string]string // relative path -> contents
}
```

`msbSandbox` implements `Sandbox` with an `Executor`, so the tests can
record every call. The Docker code's `CommandExecutor` takes only a
name and arguments. `Executor` also takes a context, an environment
and standard input:

```go
type Executor interface {
    Run(ctx context.Context, env []string, stdin io.Reader,
        name string, args ...string) (stdout, stderr []byte, err error)
}
```

## Data Flow

### One agent run

1. The runner builds the job:
   - `/job/prompt.md` is `task.md`
   - the skill's `SKILL.md`, `references/`, `scripts/` and `assets/`
     go under `SkillDir`, chosen with `internal/exclude` as today
   - each file of `inputs/` goes under `/work/`
2. `msbSandbox.Run`:
   1. Start the VM. The secret's value is in the environment of the
      `msb run` process only. That environment holds `PATH`, `HOME`,
      `MSB_HOME` if set, and the secret. No other `msb` call gets the
      secret:

      ```text
      msb run --from-snapshot <snap> --name <unique> -d
        --secret <ENV>@<hosts> --net-default deny
        --net-rule allow@dns,allow@<domain>,...
        -- sleep <timeout>
      ```
   2. `msb copy <job.tar> <name>:/tmp/job.tar`
   3. `msb exec` as root: unpack the tar at `/` and give `/work` and
      the home folder to the harness user
   4. `msb exec -u <user> -w /work` runs the command. The output is
      collected
   5. `msb exec` as root packs `/work`. `msb copy` brings it out, and
      Go unpacks it into memory, skipping `._*` names
   6. `msb rm --force <name>` runs in a `defer`, with a fresh context,
      so it also runs after a timeout or an error
3. The runner gets the workspace before (the inputs) and after (the
   result), and builds the diff as today.

The job tar is written by `archive/tar` in Go, so it has no macOS
extended attributes and no `._*` files.

### One judge call

`harnessCompleter` implements the existing `Completer` interface, so
`judgeEval` and its retry stay as they are. `Complete(system, user)`
runs a job with `/job/system.md`, `/job/user.md` and the judge
harness's `CompleteCommand`. It has no workspace, and the same network
and secret rules apply.

### The judge's input

For each modified file `formatDiffForJudge` writes a unified diff
against the original, with 3 lines of context, then the new contents.
The diff is computed in Go from the two snapshots, with a
line-based longest common subsequence. Files up to a few hundred lines
are what scenarios use, so a simple algorithm is enough. Added and
deleted files are shown as today.

### Snapshots

The snapshot of a harness is named
`okeval-<harness>-<hash>`. `<hash>` is the first 12 hex digits of the
SHA-256 of the image, the user and the install steps.

`Snapshots.Ensure(h)`:

1. `msb snapshot inspect <name>` succeeds: use it
2. otherwise, say so, then:
   - `msb create <image> --name <name>-build`
   - run each install step with `msb exec` as root, stopping at the
     first failure and showing its output
   - `msb stop`, then `msb snapshot create <name> --sandbox <build>
     --name ready`
   - `msb rm --force <build>`

`main` calls `Ensure` for the agent and judge harnesses before any
scenario starts. So the scenarios running in parallel never build a
snapshot at the same time.

### The token and its guard

`readToken(env, file)`:

1. If the variable is set, use it
2. Otherwise read the file. If it is missing, stop and say how to
   create it with `claude setup-token`
3. Remove all whitespace. An empty result is an error

`guardIgnored(file)` runs only when the token came from the file:

1. `git -C <dir> rev-parse --show-toplevel`. If it fails, the file is
   not in a repository, and the guard is done
2. `git -C <top> check-ignore -q <file>`. Exit 0 means ignored, and
   the guard is done
3. Otherwise append the token folder, relative to `<top>`, to
   `<top>/.gitignore`. For `~/.config` that is `openkata-eval/`.
   Print what was added
4. Run step 2 again. If the file is still not ignored, or the append
   failed, stop and print the command that adds the line

Every `git` call clears the `GIT_*` variables from its environment, so
a hook or a rebase in another repository cannot point it elsewhere.

### Keeping the token out of output

Inside the VM, microsandbox sets the secret's variable to a
placeholder, and replaces it with the value only in requests to the
secret's hosts. So the agent never sees the token.

As a second safeguard, `redact(s, secrets)` replaces each secret's
value with `[redacted]`. `msbSandbox.Run` applies it to the command's
output and to every `msb` error before returning them. So the token
cannot reach the terminal, the judge or a report, even if a harness
printed it.

## Settings

| Setting | Flag | File key | Variable | Default |
|---------|------|----------|----------|---------|
| Agent harness | `--harness` | `harness` | `OPENKATA_EVAL_HARNESS` | `claude-code` |
| Agent model | `--model` | `model` | `OPENKATA_EVAL_MODEL` | none, required |
| Judge harness | `--judge` | `judge` | `OPENKATA_EVAL_JUDGE` | `claude-code` |
| Judge model | `--judge-model` | `judge_model` | `OPENKATA_EVAL_JUDGE_MODEL` | the judge harness's default |
| Threshold | `--threshold` | `threshold` | `OPENKATA_EVAL_THRESHOLD` | 95 |
| Timeout per run | `--timeout` | `timeout` | `OPENKATA_EVAL_TIMEOUT` | 300 seconds |
| Concurrency | | `concurrency` | | 2 |
| Report path | `--output` | | | see the evals docs |
| Model label | `--model-label` | | | none |

`backend`, `direct_timeout`, `http.*` and `sandbox.*` are no longer
read. A file that still sets them gets a warning, so an old setting
does not silently stop working.

`scenario.json` keeps `description`, gains `domains`, and no longer
reads `sandbox` or `network`. A scenario that sets either gets a
warning.

The report's `config` becomes:

```json
{
  "harness": "claude-code",
  "harness_version": "2.1.337",
  "agent_model": "claude-sonnet-5-5",
  "judge_harness": "claude-code",
  "judge_harness_version": "2.1.337",
  "judge_model": "claude-opus-5-5",
  "model_label": "Sonnet 5.5"
}
```

`internal/evalresults` reads only `model_label` from `config`, so the
site needs no change.

## Decisions

- **The CLI, not the Go SDK.** The test proved every `msb` call the
  runner needs. The SDK's docs do not show copying files or secrets.
  The CLI is also easy to fake in tests, through `Executor`
- **One VM for each run, kept alive with `sleep`.** Copying in,
  running and copying out are separate `msb exec` calls. One
  `msb run` would mix the agent's output with the tar stream
- **The judge as a `Completer`.** Wrapping a harness in the existing
  interface keeps `judgeEval`, its retry and the suspicious-result
  check unchanged
- **Input in files, never in arguments.** Prompts, system prompts and
  secrets never reach a command line, where `ps` can read them
- **`task.md` outside the workspace.** It goes to `/job/prompt.md`, so
  the diff the judge sees holds only what the agent changed. The old
  sandbox copied it into the workspace
- **Snapshots built up front.** Building them before the scenarios
  needs no lock, and a failed install stops the run before any
  scenario
- **A diff in Go.** It adds no dependency and works the same on every
  host. `diff -u` on the host would do the job, but a missing or
  different `diff` would change what the judge sees
- **Unknown settings warn.** A file with `backend: kiro` keeps
  working, but the user learns it has no effect

## Testing

- Unit tests fake `Executor`. They check:
  - the `msb` arguments for a job
  - that no argument contains a secret or a prompt
  - that only the `msb run` call gets the secret, in its environment
  - that output containing a secret comes back redacted
  - that `rm --force` runs after a failed or timed-out command
- The snapshot name changes when the image, the user or an install
  step changes, and only then
- `readToken` covers the variable, the file, whitespace and a missing
  file
- `guardIgnored` runs against temporary git repositories: not a
  repository, ignored, not ignored, and a `.gitignore` that cannot be
  written. The tests set a clean `GIT_*` environment
- The diff tests cover a changed line, an unchanged file, added lines
  at the end and a file with no final line break
- `harnessCompleter` returns the judge's output to `judgeEval`, which
  parses it as before
- An integration test runs only when `OPENKATA_EVAL_INTEGRATION=1`.
  It uses a test harness on `alpine` with no secret, and checks that:
  - the workspace comes back with a changed file
  - no `._*` file comes back
  - a request to example.com fails
  - the VM is gone afterwards
- The escape check from the spec's Verification runs by hand with
  the Claude Code harness, as the test on 2026-12-05 did

## Dependencies

- microsandbox 0.8.4 or later, with `msb` on the `PATH`. It is beta,
  so the docs name the version the runner was tested with
- An Apple Silicon Mac with macOS 14 or later
- A Claude subscription that allows `claude setup-token`. Team was
  tested
- No new Go modules
