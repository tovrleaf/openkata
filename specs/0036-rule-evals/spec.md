---
status: Draft
depth: Standard
---

# Evals for Rules

## Story

As someone choosing a rule, I want to see whether it changes what an
agent does. A model may follow a convention without being told. So I
want the score with the rule and the score without it, and the gain
between them.

## Background

Checked in the code on 2026-12-08:

- No rule has evals. None of the six folders under `rules/` has an
  `evals/` folder
- `openkata-eval` stops when the path has no SKILL.md
  (`cmd/openkata-eval/main.go:66`)
- The runner copies the skill to the harness's skill folder
  (`agentJob`, `cmd/openkata-eval/runner.go:101`). For Claude Code
  that is `~/.claude/skills/<name>` (`SkillDir`,
  `cmd/openkata-eval/harness_claude.go:50`). A rule is not a skill:
  the agent does not choose to load it, it is always in effect
- The runner runs each scenario only with the skill. There is no
  score without it
- `generate-versions` reads eval reports only for skills, in local
  mode (`loadEvalResults`, `cmd/generate-versions/main.go:253`) and
  in the bucket build (`cmd/generate-versions/bucket.go:71`). The
  `rules` case sets no models
- `versionindex.Artifact` says only skills have models, though its
  `Models` field would hold a rule's models as well
- The scenario format needs nothing that is specific to skills:
  `task.md`, `inputs/`, `scenario.json` and `criteria.json`, judged
  by Opus 5.5

## Requirements

### Running

- `openkata-eval rules/<name>` and `make eval-local rules/<name>`
  run a rule's scenarios. The runner knows a rule by its RULE.md
- The rule goes where the harness always loads instructions. For
  Claude Code, that is `~/.claude/CLAUDE.md`. The harness interface
  gets a method for this, next to `SkillDir`
- The task in `task.md` never names the rule or its conventions.
  The scenario tests whether the rule changes the result unprompted

### Baseline

- For a rule, each scenario also runs once without the rule, with
  the same task, inputs, model and judge
- The report holds both scores for each scenario and overall. The
  score with the rule stays in the fields skills use, so
  `evalresults` reads it unchanged
- Skill evals do not change

### Git

- A scenario can set a flag in `scenario.json` to start in a git
  repository. Its inputs are then the repository's first commit.
  git-naming needs this to judge a branch and a commit

### First rules

- bash-style and git-naming get at least two scenarios each, with
  reports for Sonnet 5.5
- A bash-style task asks for a script without naming any style. The
  criteria check the conventions in its RULE.md, such as
  `set -euo pipefail`, `[[ ]]` and quoted `"${var}"`
- A git-naming task asks for a change to be committed on a new
  branch. The criteria check the branch name, the commit message
  format and the trailer

### Index and site

- `generate-versions` reads a rule's reports the same way as a
  skill's, in local mode and in the bucket build. The rules of
  `evalresults.ForVersion` apply unchanged
- `versions.json` holds each rule model's score with the rule, the
  score without it, and each scenario's two scores
- The rule page gets the Benchmarks tab, with the model, the score
  with the rule, the score without it and the gain
- `/rules/` shows the score with the rule and the gain, in the same
  font as the scores on `/skills/`

### Docs

- `web/docs/reference/evals.md` explains rule evals and the
  baseline
- `web/docs/contributing/` says how to write a scenario for a rule

## Decisions

These were confirmed with the user on 2026-12-08.

- **Rules get the same eval format as skills.** One runner, one
  judge and one report format
- **Rules are scored against a baseline.** A model may already
  follow a convention, so a score alone says little about a rule
- **bash-style and git-naming come first.** Both have clear checks
  and natural tasks

## Rejected Approaches

- **Loading the rule as a skill.** The agent would choose whether to
  load it, which is not how rules are used
- **Checking with linters alone, without a judge.** shellcheck can
  check part of bash-style, but not git-naming or most other rules.
  One scoring method for all rules is simpler

## Out of Scope

- Evals for the other four rules. design-system is the hardest, as
  its result is visual
- A baseline for skill evals
- Evals for profiles. Spec 0037 covers them and builds on this
  spec

## Verification

- `make eval-local rules/bash-style` runs each scenario with and
  without the rule, and writes one report with both scores
- In the sandbox, `~/.claude/CLAUDE.md` holds the rule on the run
  with the rule, and does not exist on the run without it
- A git-naming scenario starts in a git repository with one commit
- `make versions` puts both scores in `versions.json`, and the rule
  page and `/rules/` show them
- `make eval-local skills/clear-writing` gives a report with the
  same fields as before
- `go test ./cmd/openkata-eval/... ./cmd/generate-versions/...
  ./internal/evalresults/... ./cmd/openkata-web/...` passes
