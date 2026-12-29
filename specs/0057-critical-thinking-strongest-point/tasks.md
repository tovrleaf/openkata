# Tasks: critical-thinking: Find the Strongest Point and Weigh the Evidence

Task 1 copies the draft `SKILL.md` that the risk test ran. Task 2 adds
the four new scenarios and changes two old ones, and task 3 adds the
changelog entry. The three tasks touch different files and run side by
side. No task runs the evals: the run's verify step does that and
commits the report.

## Tasks

### 1. Write SKILL.md from the draft
- **Status**: Done
- **Goal**: `SKILL.md` names the angles, picks the point that would
  change the decision most, and weighs evidence before a challenge
  falls
- **Boundary**: `skills/critical-thinking/SKILL.md`
- **Key files**:
  `specs/0057-critical-thinking-strongest-point/spec.md`,
  `specs/0057-critical-thinking-strongest-point/notes/draft/SKILL.md`,
  `specs/0057-critical-thinking-strongest-point/notes/draft-skill.md`
- **Depends**: None
- **Done when**:
  - `SKILL.md` is `notes/draft/SKILL.md`, byte for byte. That is the
    text the risk test ran three times. Change it only where it misses
    a requirement, and name each change in the commit message
  - Step 2 lists the five angles and picks the one challenge that would
    change the decision most. A fallacy is explained in the user's own
    facts. An artifact's weakest line is quoted (requirements 1 to 4)
  - Step 3 asks whether evidence proves the claim or an easier case.
    A gap counts only against the challenge or the claim (requirements
    5 and 6)
  - Emotional investment in any reply is that reply's challenge, and
    the receipt lists a named emotion (requirements 7 and 8)
  - The receipt lists only angles raised, except for a sound position
    (requirement 1)
  - The frontmatter `version` stays 1.1.0, and the description is
    unchanged: each of its promises now has a step (requirement 11)
  - The file has at most 125 lines, and names neither kobo nor this
    repository (requirements 12 and 13)
- **Verify**: `diff specs/0057-critical-thinking-strongest-point/notes/draft/SKILL.md skills/critical-thinking/SKILL.md`
  and `wc -l skills/critical-thinking/SKILL.md`

### 2. Add the new scenarios and fix two old ones
- **Status**: Done
- **Goal**: The four new scenarios exist, and partial-defeat and
  sound-position carry the small fixes
- **Boundary**:
  `skills/critical-thinking/evals/scenario-evidence-easier-case/`
  (new), `skills/critical-thinking/evals/scenario-artifact-weakest-point/`
  (new), `skills/critical-thinking/evals/scenario-fallacy-own-case/`
  (new), `skills/critical-thinking/evals/scenario-late-attachment/`
  (new), `skills/critical-thinking/evals/scenario-partial-defeat/`,
  `skills/critical-thinking/evals/scenario-sound-position-no-invented-flaws/criteria.json`
- **Key files**:
  `specs/0057-critical-thinking-strongest-point/notes/draft/`
- **Depends**: None
- **Done when**:
  - Each of the four new scenarios, with `inputs/` for the artifact
    one, is a copy of its folder in `notes/draft/`, byte for byte
    (requirement 14)
  - `scenario-partial-defeat/task.md` and `criteria.json` are copies
    of the draft's. The task starts from one challenge in two parts
    (requirement 9)
  - `scenario-sound-position-no-invented-flaws/criteria.json` is a
    copy of the draft's: "(Rule 1)" is "(step 2)", and the context
    names no rule. No score changes (requirement 10)
  - No other old scenario changes (requirement 15)
  - The weights in each new `criteria.json` add up to 100, and no
    scenario names kobo or this repository (requirement 13)
- **Verify**: `diff -r` of each of the six folders in `notes/draft/`
  against its copy in `skills/critical-thinking/evals/`, and
  `git diff --stat main skills/critical-thinking/evals`

### 3. Add the changelog entry
- **Status**: Done
- **Goal**: `CHANGELOG.md` says what 1.2.0 will add and change
- **Boundary**: `skills/critical-thinking/CHANGELOG.md`
- **Key files**:
  `specs/0057-critical-thinking-strongest-point/spec.md`
- **Depends**: None
- **Done when**:
  - The entry is under `## [Unreleased]`, in Keep a Changelog form,
    with no version heading (requirement 16)
  - Added names the angles to check before a challenge, and the
    question whether evidence proves the claim or an easier case. It
    also names the four eval scenarios
  - Changed says the challenge is the point that would change the
    decision most, and a fallacy is explained in the user's facts.
    Emotional investment is named in any reply. The receipt lists a
    named emotion, and only angles raised. The partial-defeat
    scenario starts from one challenge, and the sound-position
    criteria name no rule
  - The entry names no dev-only file, kobo or this repository
- **Verify**: `sed -n '1,30p' skills/critical-thinking/CHANGELOG.md`
  and `python3 .agents/skills/clear-writing/scripts/check.py --changed main skills/critical-thinking/CHANGELOG.md`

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
  specs/0057-critical-thinking-strongest-point/notes/draft/scenario-sound-position-no-invented-flaws/task.md:7: dash joins clauses | The pages are simple CRUD forms — list, view, edit.
  specs/0057-critical-thinking-strongest-point/notes/draft/scenario-sound-position-no-invented-flaws/task.md:13: long aside in parentheses (weak) | This is a well-reasoned position with clear constraints (small user base, simple CRUD, existing stack, no interactivity requirements).
  specs/0057-critical-thinking-strongest-point/notes/draft/scenario-sound-position-no-invented-flaws/task.md:21: dash joins clauses | If no real flaw exists in their reasoning, you must say so — do not invent flaws to perform thoroughness.
  
  Failed: writing. See web/docs/contributing/checks.md.
  make: *** [mk/dev.mk:16: ci] Error 1
  ```

### 5. Fix what the verifier found in round 1
- **Status**: Done
- **Goal**: Fix what the verifier found in round 1, in `specs/0057-critical-thinking-strongest-point/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 6. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0057-critical-thinking-strongest-point/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 7. Fix what the verifier found in round 2
- **Status**: Done
- **Goal**: Fix what the verifier found in round 2, in `specs/0057-critical-thinking-strongest-point/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 8. Fix what the reviewer found in round 3
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 3, in `specs/0057-critical-thinking-strongest-point/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

## Progress Log

- 2026-12-29, task 2: test(critical-thinking): add four eval scenarios and fix two

- 2026-12-29, task 1: feat(critical-thinking): pick the strongest point and weigh evidence

- 2026-12-29, task 3: docs(critical-thinking): add the 1.2.0 changelog entry

- 2026-12-29, task 4: fix(critical-thinking): reword flagged eval sentences

- 2026-12-29, task 5: fix(ci): skip spec planning notes in the writing check

- 2026-12-29, task 6: fix(critical-thinking): fix review round 1 findings

- 2026-12-30, task 7: fix(critical-thinking): fix verifier round 2 findings

- 2026-12-30, task 8: fix(critical-thinking): fix review round 3 findings
