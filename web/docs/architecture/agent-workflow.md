---
title: Agent workflow
description: How agents move a feature from spec to release.
order: 1
---

# Agent Workflow

## Feature Development

![Plan with spec-planner, implement in a Herdr worktree, then validate
with /validate-spec. A failed validation goes back to
implement.](agent-workflow/feature-development.svg)

1. **Plan.** The spec-planner agent writes the spec, the design and
   the tasks to `specs/NNNN-slug/`. It stops there and builds nothing.
2. **Implement.** The feature is built on its own branch, in a
   worktree under `.worktrees/` with its own Herdr space.
   `scripts/worktree.sh new <type/name> <brief-file>` makes both and
   starts a Claude session on the brief. `HERDR.md` has the steps.
3. **Validate.** `/validate-spec` gives the spec and the diff to a
   new agent that follows the spec-validator profile. It writes
   `specs/NNNN-slug/validation-report.md`. If the report finds
   issues, the feature goes back to implement.

[Kōbō](kobo.md) runs the same path on its own once you approve the
plan. It builds each task in a sandbox, verifies the result, reviews
the code and opens the pull request.

## Agents

The scopes come from each agent's profile in `profiles/`, which is
linked into `.agents/profiles/`.

- **spec-planner** plans features. It writes to `specs/`.
- **spec-validator** reviews an implementation against its spec. It
  writes to `specs/NNNN-slug/validation-report.md`.

## What each agent uses

Each profile names the skills and rules its agent works with. A skill
or rule that no profile names is still available to any agent.

- **spec-planner**
  - Skills: `spec-workflow` (phases 1-3), and optionally `grill-me`,
    `grill-with-docs` and `critical-thinking`
  - Rules: markdown-style, git-naming
- **spec-validator**
  - Skills: `spec-workflow` (phase 5)
  - Rules: markdown-style

The distributable skills, rules and profiles are in `skills/`,
`rules/` and `profiles/`. The local skills, which only this
repository uses, are in `.agents/skills/`.
