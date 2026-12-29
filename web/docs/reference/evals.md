---
title: How we use evals
description: How skill evals are written and run in disposable microsandbox VMs, how they are scored, and where the results go.
order: 4
---

# How we use evals

An eval checks that an agent following a skill really does what the
skill asks. We write a few scenarios for each skill, run them with
`kobo eval`, and keep the score. That score
is the effectiveness shown on the skill's Benchmarks tab. Only skills
in `skills/` have evals.

## What a scenario is

A scenario is a folder inside the skill, at
`skills/<name>/evals/scenario-<something>/`. The runner finds a
scenario only if its folder name starts with `scenario-`.

| File | What it holds |
|------|---------------|
| `task.md` | The task given to the agent. Required. |
| `criteria.json` | The checklist the judge scores. Required. |
| `scenario.json` | Optional settings, described below. |
| `inputs/` | Optional files the task needs, such as a diff or a config. |

### The checklist

`criteria.json` has a `context` line saying what the scenario tests
and a `checklist` of criteria. Each criterion has a `name`, a
`description` that says what to look for, and a `max_score`.

```json
{
  "context": "What the scenario tests",
  "type": "weighted_checklist",
  "checklist": [
    {
      "name": "imperative-mood",
      "description": "The commit header uses the imperative mood",
      "max_score": 12
    }
  ]
}
```

The runner reads `context` and `checklist` and ignores `type`. By
convention the `max_score` values of a scenario add up to 100, and
`scripts/check-eval-weights.sh` checks that. The runner itself works
with whatever weights it finds.

Each criterion is judged as pass or fail, so its description has to
be something observable. "Header uses imperative mood" can be
judged. "Well-written commit message" cannot. The task must not name
the skill or hint at what it expects.

### Scenario settings

`scenario.json` can set two things:

| Key | Meaning | Default |
|-----|---------|---------|
| `description` | A short label shown in results | empty |
| `domains` | Extra domains the VM may reach, such as `["registry.npmjs.org"]` | none |

Every scenario runs in a sandbox. The old `sandbox` and `network`
keys are no longer read. A scenario that still sets one gets a
warning.

## Before the first run

The runner needs three things on the machine.

**microsandbox.** Each scenario runs in a microsandbox VM, driven
through its `msb` command:

```bash
brew install superradcompany/tap/microsandbox
```

Each sandbox is a small virtual machine with its own Linux kernel,
not a container. microsandbox is open source, under the Apache-2.0
license.

The runner was tested with microsandbox 0.8.5 on an Apple Silicon Mac
with macOS 14 or later. microsandbox is beta software.

**A Claude token.** The Claude Code harness runs on a Claude
subscription, through a long-lived token. Create one and save it:

```bash
claude setup-token
mkdir -p ~/.config/openkata
pbpaste > ~/.config/openkata/claude-token   # after copying the token
chmod 600 ~/.config/openkata/claude-token
```

The runner reads `CLAUDE_CODE_OAUTH_TOKEN` first, and the file only
when that variable is not set. It removes spaces and line breaks,
which a token copied from a terminal can hold.

`~/.config` is a git repository on some machines. On each run, if
the token file exists, the runner checks whether it is in a git
repository that does not ignore it. It checks even when the token
comes from the variable. If so, it adds the token's folder,
such as `openkata/`, to that repository's `.gitignore` and says
so. If it cannot, it stops and prints the command that adds the line.

**A model.** Run by hand, `kobo eval` needs `--model`, because
reports are filed by model. `evals.model` in `openkata.yaml` is the
model that `kobo run` and `make ci` use, since nobody passes a flag
there.

## Running the evals

```bash
make eval-local skills/<name> MODEL=claude-sonnet-5-6
make eval-local skills/<name>/evals/scenario-<x> MODEL=claude-sonnet-5-6
```

`make eval-local` builds `bin/kobo` if it is missing, then runs `kobo
eval` with the path you give and `MODEL` as `--model`. For other
flags, run `bin/kobo eval` itself. Running a whole skill is the
normal case. Running one scenario is for debugging a failure, and it
always exits with status 0.

The first run of a harness builds its base image, a microsandbox
snapshot, and says so. This takes a minute or two. Later runs reuse
it until the harness's image or install steps change. Each harness
pins the versions it installs, so every machine runs the same
versions. Changing a pinned version rebuilds the snapshot on the next
run, and leaves the old one on disk: `kobo snapshots --prune` removes
it.

### Only when the report is stale

```bash
bin/kobo eval --if-stale --model claude-sonnet-5-6 skills/<name>
```

With `--if-stale`, the eval runs only when the skill has no current
report for the model. It says which case it found. A report is current
when it is the newest report for that model and its `content_sha256`
matches the files now. That hash covers what the eval tested:
`SKILL.md`, `references/`, `scripts/`, `assets/`, and each scenario's
`task.md`, `inputs/`, `scenario.json` and `criteria.json`. Results and
changelogs are not in it. A report without the hash is never current.
In a git repository, the eval reads and hashes only the files git would
commit, so a file git ignores changes nothing. A file not committed
yet counts. `kobo eval` names those files, because the PR build's
checkout lacks them and finds the report stale.
A scenario that did not finish, such as one stopped by the usage
limit, scores 0. Its report gets no content hash, so the next run tries
again. Its score is partial, so the site never shows it.

`kobo run` uses this rule for each skill a work item changed, and
runs only the evals that are stale. `make ci` uses it too: a skill
released since the base needs a current report for `evals.model`.
[Checks](../contributing/checks.md) has the details.

### Settings

The `evals` section of `openkata.yaml`, at the root of the
repository, holds the settings. A flag overrides a value for one run.

```yaml
evals:
  harness: claude-code
  judge: { harness: claude-code, model: claude-opus-5-5 }
  model: claude-sonnet-5-6   # the agent model kobo run and make ci use
  threshold: 95
  timeout: 5m
  concurrency: 2
```

| Flag | Key in `evals` | Meaning | Default |
|------|----------------|---------|---------|
| `--harness` | `harness` | Harness that runs the agent | `claude-code` |
| `--model` | `model` | Model for the agent. Required by hand | `claude-sonnet-5-5` for `kobo run` and `make ci` |
| `--judge` | `judge.harness` | Harness that runs the judge | `claude-code` |
| `--judge-model` | `judge.model` | Model for the judge | `claude-opus-5-5` |
| `--threshold` | `threshold` | Overall pass percentage | `95` |
| `--timeout` | `timeout` | Time for each sandbox run, such as `5m` or `300` | `5m` |
| | `concurrency` | Scenarios run at once | `2` |
| `--output` | | File or folder for the JSON report | see Results |
| `--model-label` | | Readable model name stored in the report | none |
| `--if-stale` | | Run only when the report is not current | off |

An unknown harness name stops `kobo` and lists the known ones. The
file `.openkata-eval.yaml` and the `OPENKATA_EVAL_*` variables that
held settings are no longer read. If one is present, `kobo` warns and
names the setting that replaces it.

## What happens in a run

The runner first builds or finds the snapshot of the agent's harness
and of the judge's harness. Then, for each scenario, with up to
`concurrency` running at once:

1. **Start a VM.** A fresh microsandbox VM starts from the harness's
   snapshot. No host folder is mounted, so the agent cannot see your
   files.
2. **Copy the job in.** The skill goes where the harness looks for
   skills. For Claude Code that is `~/.claude/skills/<name>/`. Files
   that an installed skill leaves out, such as `CHANGELOG.md` and
   `evals/`, are left out here too. `task.md` goes to
   `/job/prompt.md`, and the files in `inputs/` go to `/work`, the
   working folder.
3. **Run the agent.** The harness runs headless, with all tools
   allowed, with `task.md` as its only prompt. The skill is not
   pasted into the prompt: the agent finds it the way an installed
   skill is found. A run that takes longer than `--timeout` is
   stopped and fails.
4. **Copy the workspace out, and remove the VM.** The VM is removed
   even when the run fails or times out.
5. **Judge the result.** The judge runs in its own fresh VM, with no
   tools.
6. **Score it.**

If the harness reports a rate limit, the run is tried up to three
times in a fresh VM, waiting 1 and then 2 seconds.

### The network

A VM can reach DNS and the domains its harness needs, and nothing
else. For Claude Code these are `api.anthropic.com`, `claude.ai` and
`platform.claude.com`. A scenario adds more with `domains` in
`scenario.json`. Every other request is refused.

### The token

The token never enters a VM. microsandbox gives the agent a
placeholder, and swaps in the real token only on requests to
`api.anthropic.com`. The token is passed to microsandbox through its
environment, never on a command line. On macOS, `ps` does not show
another process's environment either, so it cannot show the token.
This was checked on macOS with microsandbox 0.8.4. Other systems may
let `ps` show a process's environment. The runner also removes the
token from any output before the output is shown or saved.

### The judge

The judge gets the agent's output and what changed in the workspace,
the scenario's `context`, and every criterion with its name, points
and description. For the workspace it sees:

- each added file, with its contents
- each modified file, as a unified diff against the original, with 3
  lines of context, and then its new contents
- the names of deleted files

So a criterion can check what the agent did to files, as well as
what it said. The diff lets it check that some lines were left
unchanged.

The judge must answer with a JSON array with one verdict for each
criterion: its `name`, `pass` and a short `reason`. If the answer
cannot be parsed, the runner asks once more. A result is rejected as
suspicious when the agent's response is under 20 characters and every
criterion passed. Setting `OPENKATA_EVAL_DEBUG` prints the raw answer
when parsing fails.

## Scoring

- A criterion is all or nothing. A pass earns its full `max_score`
  and a fail earns 0. A criterion the judge did not mention counts
  as a fail.
- A scenario's percentage is its points divided by its maximum. A
  scenario passes only at 100%.
- The overall result is the average of the scenario percentages. It
  passes at or above the threshold, 95% unless you change it.
- A scenario that cannot be completed, for example because the
  judge fails, is scored 0 and shows the error in its description.

Running a whole skill exits with status 1 when the overall result is
below the threshold. The runner prints each scenario's criteria with
their points, then the overall result.

## Results

Running a whole skill writes a JSON report to
`skills/<name>/evals/results/<model>/<time>.json`, where `<model>` is
the `--model` value and the time is in UTC, such as
`2026-10-27T120000`. With `--output`, the report goes to that file or
folder instead, with a timestamp added to the name. A single
scenario writes nothing unless you give `--output`.

The report holds:

- the skill name and its `skill_version`
- the time
- the harness and the agent's model, and the judge's harness and model
- the threshold
- `content_sha256`, the hash of what the eval tested: the installed
  files and the scenarios
- `shipped_sha256`, the hash of the installed files alone. The site
  compares it with the version's security file
- every scenario, with its criteria and points
- the overall percentage, and whether it passed

The
`skill_version` is the first released version heading, such as
`## [1.0.1]`, in the skill's `CHANGELOG.md`.

### From results to the site

`make versions` reads these reports when it builds `versions.json`
from the repository, as described in
[where artifacts are stored](storage.md). The live index reads them
only from `main`, never from the released version in the bucket. For
each model it takes the newest report that counts for the version. A
report counts when it names the version in `skill_version` and its
`shipped_sha256` is the one in that version's security file. A report
without `shipped_sha256` never counts, and neither does one without
`content_sha256`, the mark of a run that did not finish. A version
without a security file has no reports that count. A newer report that does not
count does not hide an older one that does. The overall result becomes that
model's effectiveness, and `--model-label` becomes its name on the
site. These are the figures
on the Benchmarks tab, described in
[using the catalog](../guides/using-the-catalog.md).

`kobo run` commits reports of unreleased text, because `make ci` and
the next round need them. Those reports do not show on the site. They
show only when the skill is released with the same files.

A report for a released version can be merged to `main` after the
release. Merging it rebuilds the live index, so it shows without a new
release. See
[adding a measurement after the release](../contributing/release-artifact.md#adding-a-measurement-after-the-release).

The `evals/` folder is not part of an installed skill.

## Adding a harness

A harness is a Go type in `internal/sandbox` that implements the
`Harness` interface in `harness.go`. `kobo eval` and the factory both
use it. It gives:

- the base image and the steps that install the harness in it. Pin
  both to full versions, such as `node:22.23.5` and
  `@anthropic-ai/claude-code@2.1.337`. A floating tag stays at
  whatever it was when the snapshot was first built
- the user that runs the harness. It should not be root
- the folder where the harness finds a skill
- the command that runs `/job/prompt.md` headless with all tools
  allowed, and the command that answers `/job/user.md` under
  `/job/system.md` with no tools. Both take the model as an argument
- how to read the agent's result, with its tokens, and how to tell
  that it stopped at the subscription's usage limit
- the domains it must reach
- the secrets it needs, and the hosts each one is sent to
- its default judge model

Add it to the `harnesses` map in `harness.go`, with a test like
`harness_test.go`. `harness_claude.go` is the example to follow.

## How we work with them

The project's eval workflow for a skill:

1. Write the scenarios, and check the weights add up.
2. Run the whole skill and read which criteria failed and why.
3. Change `SKILL.md` to fix the behavior, and run again, until the
   overall result is 95% or more.
4. Run `tessl review fix` for a final polish, and run
   the evals again to confirm nothing regressed.

The local runner is what we use for scoring. We do not use
`tessl eval run` for it, because a mismatch in the model makes its
results unreliable.

## Moving to a new model

Never change the agent's model and the judge at the same time. If both
change and a score moves, nobody can tell which one moved it. So a new
model runs the skills first, and the old judge scores it:

1. **Try one skill.** Run it on the new model. The flag is enough, and no
   setting changes:

   ```bash
   make eval-local skills/<name> MODEL=<new-model>
   ```

   Check `agent_model` and `judge_model` in the report. They hold the
   models you asked for, not what the harness says it ran.
2. **Check the harness.** The version it pins can be older than the
   model. Run that version once with the new model, and look at which
   model its output names. For Claude Code, that is `modelUsage`:

   ```bash
   echo "Reply with ok" | npx -y @anthropic-ai/claude-code@<pinned> \
     -p --model <new-model> --output-format json
   ```

   The version can run a model it does not know. Claude Code 2.1.337
   warned `unrecognized_model` for Sonnet 5.6, and ran it. If the
   model does not run, change the pin first, on its own. Then run the
   old model again, because the new version can move scores too.
3. **Run every skill**, one at a time. Reports are filed by model, so
   the old ones stay for comparison.
4. **Compare each skill with its old report.** Both must have tested the
   same files. When both reports have a `content_sha256`, compare
   those. Otherwise use `git diff` from the old report's commit.
   Read which criteria failed as well as the scores. One run is noisy, and
   one scenario can move a score by half. In create-skill, Sonnet 5.5
   asked questions instead of writing the file, and lost all of a
   scenario's points. Run a skill again before you act on a
   difference. Send that report elsewhere with `--output`, so you do not
   keep only the better run.
5. **Change the setting.** Set `evals.model` in `openkata.yaml`, and
   `tokenModel` in `cmd/measure/tokens.go`, which counts tokens. They
   are separate, and both name the agent's model. Tests in
   `internal/settings` and `cmd/measure` check both, so update those too.
6. **Change the judge later, on its own.** First score a few skills with
   both judges and the same agent model. Then set `evals.judge.model`.

The roles of `kobo run` have models of their own, under `factory.roles`.
Move them separately too.

A report shows on the site only when it tested the released files.
`kobo run` commits reports of unreleased text, and they stay hidden
until the release. To add a model after the release, run the eval on
the released files. Compare them with
`git diff <tag> HEAD -- skills/<name>/SKILL.md`. For a changed skill,
use the run to compare models, and expect no site score until the
skill is released.
