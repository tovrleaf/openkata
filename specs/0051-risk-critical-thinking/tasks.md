# Tasks: Challenge the Risks and the Risk Tests with critical-thinking

Task 1 changes the `kobo-plan` skill. Task 2 changes the profile and
the docs. They touch different files and run side by side.

## Tasks

### 1. Challenge the risks in kobo-plan
- **Status**: Done
- **Goal**: `kobo-plan` challenges the risk list and each risk test
  with `critical-thinking`, for Standard and Deep specs, and records
  it in `grilling.md`
- **Boundary**: `.agents/skills/kobo-plan/SKILL.md`,
  `.agents/skills/kobo-plan/CHANGELOG.md`
- **Key files**: `skills/critical-thinking/SKILL.md`,
  `internal/factory/approve.go` (`checkGrilling`),
  `specs/0051-risk-critical-thinking/spec.md`
- **Depends**: None
- **Done when**:
  - Step 4 says that the planner challenges the written risk list
    with `critical-thinking`. It argues that the plan assumes something
    the list does not name, most of all when it says `None.`. It goes on until the user defends the list or
    adds the risk, and an added risk gets a risk test (requirement 1)
  - Step 5 says that the planner challenges each written result with
    `critical-thinking`. Does the test prove the assumption, or only a
    friendly case of it? It gives the example of
    spec 0038, where a usage limit was built from the CLI's messages
    because it could not be reached. When the challenge holds, the
    planner runs a stronger test. Or it writes what the test did not
    prove, in the risk's list item and its note (requirement 2)
  - Steps 4 and 5 say both challenges are for Standard and Deep specs
    only (requirement 3)
  - Step 3 says "grill" covers these passes too. "Record the grilling"
    names a `## Risks` section for them and gives an example item. A
    section with no item says `None.` The text on what `kobo approve`
    refuses stays as it is. It does not check `## Risks` (requirement
    4)
  - `CHANGELOG.md` has an entry under `## [Unreleased]` (requirement 5)
  - `SKILL.md` stays under 500 lines
  - The clear-writing check passes on the changed lines
- **Verify**: `wc -l .agents/skills/kobo-plan/SKILL.md`. Then run the
  clear-writing check on both files:
  `python3 .agents/skills/clear-writing/scripts/check.py --changed HEAD
  <files>`

### 2. The profile, the Kōbō page and the changelog fragment
- **Status**: Done
- **Goal**: The `spec-planner` profile and the Kōbō page say what
  `critical-thinking` is for in planning
- **Boundary**: `profiles/spec-planner/spec-planner.md`,
  `profiles/spec-planner/CHANGELOG.md`,
  `web/docs/architecture/kobo.md`,
  `.changes/0051-risk-critical-thinking.md` (new)
- **Key files**: `specs/0051-risk-critical-thinking/spec.md`,
  `.changes/0045-plan-grilling.md`
- **Depends**: None
- **Done when**:
  - The profile keeps `critical-thinking` under Companions as
    optional, and says it challenges the risk list, each risk test and
    a Deep spec's design (requirement 6)
  - The profile's `CHANGELOG.md` has a `### Changed` entry under
    `## [Unreleased]`. No version section and no tag (requirement 7)
  - The Kōbō page says that for a Standard or Deep spec, the planner
    challenges the risk list and each risk test with
    `critical-thinking`. It records them in `grilling.md`. This goes in
    "The path" step 2 or in "Risk tests". "The profiles" gives the
    skill's use (requirement 8)
  - `.changes/0051-risk-critical-thinking.md` has a `### Changed`
    entry for the change (requirement 9)
  - The clear-writing check passes on the changed lines
- **Verify**: run the clear-writing check on the four files:
  `python3 .agents/skills/clear-writing/scripts/check.py --changed HEAD
  <files>`

## Progress Log

- 2026-12-26, task 2: docs(kobo): say what critical-thinking is for in planning

- 2026-12-26, task 1: feat(kobo-plan): challenge the risks with critical-thinking
