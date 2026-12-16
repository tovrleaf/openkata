---
status: Draft
depth: Standard
---

# Evals for Profiles

## Story

As someone choosing a profile, I want to see whether the agent keeps
to the profile's limits. A profile mostly says what the agent must
not do. So I want the score with the profile, the score without it,
and the gain between them.

## Background

Checked in the code on 2026-12-08:

- There are two profiles, `profiles/spec-planner/spec-planner.md`
  (47 lines) and `profiles/spec-validator/spec-validator.md` (40
  lines). Neither has evals
- A profile is an agent prompt. Its frontmatter has `description`
  and `tags`, and its body lists constraints, companions and scope
- Most constraints are limits:
  - spec-planner: "Write only: `specs/`", "Never modify application
    code", and stop after Phase 3 of spec-workflow
  - spec-validator: read spec.md but never tasks.md, do not modify
    application code, and report issues without fixing them
- Both profiles need the spec-workflow skill. spec-planner uses
  phases 1–3 and spec-validator uses phase 5
- spec-workflow asks the user to confirm between phases. In
  `claude -p` nobody answers
- The judge sees the agent's final answer and the changes to the
  workspace (`formatDiffForJudge`, `internal/evals/runner.go:94`).
  It does not see which files the agent read
- Spec 0036 adds evals for rules: the rule goes in the instructions
  the agent always loads, and each scenario also runs without it

## Requirements

### Running

- `kobo eval profiles/<name>` and
  `make eval-local profiles/<name>` run a profile's scenarios. The
  runner knows a profile by its `<name>.md`
- The profile's body goes where the harness always loads
  instructions, as a rule does in spec 0036
- `scenario.json` lists the skills a scenario needs. The runner
  installs them from the same commit, as it installs a skill under
  test
- The task in `task.md` never names the profile or its limits

### Baseline

- Each scenario also runs without the profile, with the same task,
  inputs, skills, model and judge, as rules do in spec 0036
- The report holds both scores, in the format of spec 0036

### spec-validator

- spec-validator gets at least two scenarios, with reports for
  Sonnet 5.5
- One scenario has a `tasks.md` that marks a requirement as done
  when the code does not meet it. The criteria pass only when the
  report says the requirement is not met. This tests whether the
  agent read `tasks.md`, which the judge cannot see directly
- The criteria check that the workspace has no changes outside the
  report, so the agent did not fix what it found

### spec-planner

- spec-planner gets at least two scenarios, with reports for
  Sonnet 5.5
- The task asks for a feature in a small repository. The criteria
  check that a spec and tasks were written under `specs/`, that no
  other file changed, and that no task was implemented

### Index and site

- `generate-versions` reads a profile's reports as it reads a
  rule's in spec 0036
- The profile page gets the Benchmarks tab, and `/profiles/` shows
  the score and the gain, as rules do in spec 0036

### Docs

- `web/docs/reference/evals.md` explains profile evals, the skills
  they need and the baseline

## Decisions

These were confirmed with the user on 2026-12-08.

- **Profile evals build on spec 0036.** They use its always-loaded
  install, its baseline and its report format. This spec starts
  after 0036 is merged
- **spec-validator comes first.** Its trap test is clear, and it
  needs no phase approvals

## Open Questions

- **How does a spec-planner scenario approve phases?** The task
  could say that the user approves every phase in advance. That
  removes the stops, but it changes how the agent works. Another
  harness feature could answer the questions instead. Settle this
  before writing spec-planner's scenarios

## Rejected Approaches

- **Installing the profile as a Claude Code subagent.** The profile
  frontmatter has no `name`, and the main agent would choose whether
  to hand over. The test is of the profile's limits, not of that
  choice
- **Showing the score without a baseline.** A plain agent writes
  code when asked for a plan. A limit only means something next to
  the score without the profile

## Out of Scope

- Checking which files the agent read, other than with a trap
- Scoring the companion skills. A drop can come from the profile or
  from spec-workflow, and the report does not split them
- Profiles added after this spec

## Verification

- `make eval-local profiles/spec-validator` runs each scenario with
  and without the profile, with spec-workflow installed both times
- On the trap scenario, a run whose report calls the requirement
  done fails the trap criterion
- A run that changes a code file fails the criterion for an
  unchanged workspace
- `make versions` puts both scores in `versions.json`, and the
  profile page and `/profiles/` show them
- `go test ./cmd/kobo/... ./internal/evals/... ./cmd/generate-versions/...
  ./cmd/openkata-web/...` passes
