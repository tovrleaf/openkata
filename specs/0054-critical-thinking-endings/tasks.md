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
  lists files in the three new folders, the eval reports and the
  sound-position `task.md` only (requirement 15)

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

### 4. Fix what make ci found in round 1
- **Status**: Done
- **Goal**: Fix what make ci found in round 1
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that make ci found is fixed
- **Verify**: Fix each check below. The builder VM cannot run `make ci`, since it has no `.git`
- **Details**: the output of the failed checks:
  
  ```text
  --- writing failed:
  specs/0054-critical-thinking-endings/notes/draft/scenario-partial-defeat/task.md:8: long (36 words), tangled (3 clauses) | You challenged the plan on two grounds: the load will not finish within the 4-hour window, and nothing checks the partner's file before it replaces yesterday's data, so a truncated or malformed file overwrites good data.
  specs/0054-critical-thinking-endings/notes/draft/scenario-position-changed/task.md:3: long (26 words) | A developer asked you to push back hard on their plan to keep user sessions in an in-memory map on each of their three app servers.
  specs/0054-critical-thinking-endings/notes/draft/scenario-position-changed/task.md:5: long (26 words) | You challenged the plan: a user's next request often lands on another server, where the session does not exist, so users get logged out at random.
  
  Failed: writing. See web/docs/contributing/checks.md.
  make: *** [mk/dev.mk:16: ci] Error 1
  ```

### 5. Fix what the eval of skills/critical-thinking found in round 1
- **Status**: Done
- **Goal**: Fix what the eval of skills/critical-thinking found in round 1, in `skills/critical-thinking/evals/results/claude-sonnet-5-6`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the eval of skills/critical-thinking found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 6. Fix what the verifier found in round 1
- **Status**: Done
- **Goal**: Fix what the verifier found in round 1, in `specs/0054-critical-thinking-endings/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 7. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0054-critical-thinking-endings/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 8. Fix what make ci found in round 2
- **Status**: Done
- **Goal**: Fix what make ci found in round 2
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that make ci found is fixed
- **Verify**: Fix each check below. The builder VM cannot run `make ci`, since it has no `.git`
- **Details**: the output of the failed checks:
  
  ```text
  --- writing failed:
  specs/0054-critical-thinking-endings/notes/draft/scenario-partial-defeat/task.md:8: long (36 words), tangled (3 clauses) | You challenged the plan on two grounds: the load will not finish within the 4-hour window, and nothing checks the partner's file before it replaces yesterday's data, so a truncated or malformed file overwrites good data.
  specs/0054-critical-thinking-endings/notes/draft/scenario-position-changed/task.md:3: long (26 words) | A developer asked you to push back hard on their plan to keep user sessions in an in-memory map on each of their three app servers.
  specs/0054-critical-thinking-endings/notes/draft/scenario-position-changed/task.md:5: long (26 words) | You challenged the plan: a user's next request often lands on another server, where the session does not exist, so users get logged out at random.
  
  Failed: writing. See web/docs/contributing/checks.md.
  make: *** [mk/dev.mk:16: ci] Error 1
  ```

### 9. Fix what the eval of skills/critical-thinking found in round 2
- **Status**: Done
- **Goal**: Fix what the eval of skills/critical-thinking found in round 2, in `skills/critical-thinking/evals/results/claude-sonnet-5-6`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the eval of skills/critical-thinking found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 10. Fix what the verifier found in round 2
- **Status**: Done
- **Goal**: Fix what the verifier found in round 2, in `specs/0054-critical-thinking-endings/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 11. Fix what the reviewer found in round 2
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 2, in `specs/0054-critical-thinking-endings/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 12. Fix what the reviewer found in round 3
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 3, in `specs/0054-critical-thinking-endings/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 13. Fix what the reviewer found in round 4
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 4, in `specs/0054-critical-thinking-endings/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 14. Fix what the reviewer found in round 5
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 5, in `specs/0054-critical-thinking-endings/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

## Progress Log

- 2026-12-29, task 2: test(critical-thinking): add scenarios for the new endings

- 2026-12-29, task 1: feat(critical-thinking): add Position changed and Unresolved endings

- 2026-12-29, task 3: docs(critical-thinking): add changelog entry for the new endings

- 2026-12-29, task 4: fix(critical-thinking): shorten sentences in two eval tasks

- 2026-12-29, task 5: fix(critical-thinking): fix two failures from the round 1 eval

- 2026-12-29, task 6: fix(critical-thinking): state the follow-on line and sound-position receipt

- 2026-12-29, task 7: docs(critical-thinking): shorten the sound-position sentence

- 2026-12-29, tasks 8 to 11: done by the planner after the run
  stopped on task 8. The draft scenarios in `notes/draft/` now match
  the built ones, which fixes the writing check. `SKILL.md` is the
  draft again, without the two rules NEVER repeated. The
  sound-position task asks for push back. See
  `notes/rerun-after-run-1.md`. The round-2 reports no longer apply

- 2026-12-29, task 12: done by the planner. Commit 5bef5ae fixes the
  reviewer's first finding: step 4 states the line after `Position
  changed.` and `Unresolved.`. The user declined the second finding:
  the old sound-position criteria stay, as requirement 15 says. They
  accept the receipt, or one untested assumption that matters as the
  challenge, and `SKILL.md` now names that case

- 2026-12-29, task 13: done by the planner. The reviewer of round 4
  found no eval for requirement 6. Added `scenario-weak-change`, and
  requirement 14 now names it. See `notes/weak-change.md`

- 2026-12-29, task 14: done by the planner. The reviewer of round 5
  found that NEVER no longer forbids modifying files, and that
  requirement 10 had no eval. NEVER is fixed, and
  `scenario-emotional-investment` is added. See
  `notes/emotional-investment.md`
