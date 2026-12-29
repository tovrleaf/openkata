# Tasks: critical-thinking: Clear Endings and One Statement of Each Rule

Task 1 rewrites `SKILL.md` from the draft that the risk test ran.
Task 2 adds the three new scenarios, and task 3 the changelog entry.
The three tasks touch different files and run side by side. No task
runs the evals: the run's verify step does that and commits the
report.

## Tasks

### 1. Rewrite SKILL.md with the three endings
- **Status**: Done
- **Goal**: `SKILL.md` has the three endings and the partial-defeat
  rule, and states each rule once, with no two in conflict
- **Boundary**: `skills/critical-thinking/SKILL.md`
- **Key files**: `specs/0054-critical-thinking-endings/spec.md`,
  `specs/0054-critical-thinking-endings/notes/draft/SKILL.md`,
  `specs/0054-critical-thinking-endings/notes/draft-skill.md`
- **Depends**: None
- **Done when**:
  - `SKILL.md` is the draft in `notes/draft/SKILL.md`. Change it only
    where it misses a requirement, and name each change in the
    commit message. The draft is the text the risk test ran
  - Each reply has one ending: one question while the discussion goes
    on, the receipt alone when it is over (requirement 1)
  - The receipt allows `Position holds.`, `Position changed.` with the
    new position, and `Unresolved.` with the open point. Each bullet
    says why its angle failed or held (requirements 2 and 3)
  - Only the user stops a discussion. A changed position that leaves
    the challenge standing gets the same challenge (requirements 3, 4
    and 6)
  - Evidence that defeats part of the challenge: the reply says which
    part fell and goes on with the rest (requirement 7)
  - An untested assumption can be the one challenge, never an extra.
    A sound position gets the receipt alone. Naming the user's emotion
    is that reply's challenge (requirements 8 to 10)
  - "One challenge per reply" and each other rule appear once. The
    file has fewer than 117 lines (requirements 11 and 12)
  - The description says the skill is also used to close a challenge
    when the user concedes, changes position or stops (requirement 13)
  - The `version` stays `1.0.0`. The file names neither kobo nor this
    repository (requirements 16 and 17)
- **Verify**: `test "$(wc -l < skills/critical-thinking/SKILL.md)" -lt
  117 && python3 .agents/skills/clear-writing/scripts/check.py
  skills/critical-thinking/SKILL.md`

### 2. Add the three new eval scenarios
- **Status**: Done
- **Goal**: The skill has scenarios for a changed position, a partial
  defeat and a discussion the user stops
- **Boundary**: `skills/critical-thinking/evals/scenario-position-changed/`
  (new), `skills/critical-thinking/evals/scenario-partial-defeat/`
  (new), `skills/critical-thinking/evals/scenario-user-stops-unresolved/`
  (new)
- **Key files**: `specs/0054-critical-thinking-endings/notes/draft/`
  (the three `scenario-*` folders)
- **Depends**: None
- **Done when**:
  - Each new folder holds `task.md`, `criteria.json` and
    `scenario.json`, copied unchanged from `notes/draft/`. They are the
    files the risk tests ran (requirement 14)
  - The weights of each `criteria.json` add up to 100
  - No old scenario's file changed (requirement 15)
  - No new file names kobo, this repository or the skill
- **Verify**: `scripts/check-eval-weights.sh skills/critical-thinking`,
  and `git diff --name-only origin/main -- skills/critical-thinking/evals`
  lists files in the three new folders only

### 3. Add the changelog entry
- **Status**: Done
- **Goal**: The skill's changelog says what the next release changes
- **Boundary**: `skills/critical-thinking/CHANGELOG.md`
- **Key files**: `specs/0054-critical-thinking-endings/spec.md`
- **Depends**: None
- **Done when**:
  - Under `## [Unreleased]`, an `### Added` list names the endings
    `Position changed.` and `Unresolved.`, the partial-defeat rule and
    the three new scenarios. A `### Changed` list names the wider
    description, the settled conflicts and that each rule is stated
    once (requirement 17)
  - No version heading is added. It names no dev-only file
- **Verify**: `python3 .agents/skills/clear-writing/scripts/check.py
  skills/critical-thinking/CHANGELOG.md`

## Progress Log

- 2026-12-29, task 2: test(critical-thinking): add scenarios for the new endings

- 2026-12-29, task 1: feat(critical-thinking): add Position changed and Unresolved endings

- 2026-12-29, task 3: docs(critical-thinking): add changelog entry for the new endings
