# Tasks: kobo-plan: Show the Open Decisions and End the Grilling Clearly

### 1. Rewrite the spec pass in kobo-plan
- **Status**: Done
- **Goal**: `kobo-plan` lists the open decisions, asks only what needs
  the user, and ends the spec pass at a clear point
- **Boundary**: `.agents/skills/kobo-plan/SKILL.md`,
  `.agents/skills/kobo-plan/CHANGELOG.md`
- **Key files**: `specs/0058-kobo-plan-open-decisions/notes/draft-step3.md`,
  `specs/0058-kobo-plan-open-decisions/notes/trial.md`
- **Depends**: None
- **Done when**: Step 3 holds requirements 1 to 10, starting from
  `draft-step3.md`, and adds the stop item of requirement 8. "Record
  the grilling" holds requirements 12 and 14. The planner writes the
  list into `## Spec` before the first question. The example marks
  items `User:`, `Assumed:` and `Open.` in `## Spec` only. It replaces
  "Each pass ends when you have no open branch left", and says that
  `kobo approve` refuses an item marked `Open.`. Step 1 resumes from
  the items marked `Open.` (requirement 13). `CHANGELOG.md` has entries
  under `## [Unreleased]`. `SKILL.md` stays under 500 lines, and passes
  the writing check
- **Verify**: `wc -l .agents/skills/kobo-plan/SKILL.md`, and
  `python3 .agents/skills/clear-writing/scripts/check.py --changed main
  .agents/skills/kobo-plan/SKILL.md .agents/skills/kobo-plan/CHANGELOG.md`

### 2. Refuse an open item in kobo approve
- **Status**: Done
- **Goal**: `kobo approve` refuses a grilling whose `## Spec` section
  still has an item marked `Open.`
- **Boundary**: `internal/factory/approve.go` (`checkGrilling` and its
  helpers), `internal/factory/approve_test.go`
- **Key files**: `internal/factory/approve.go`
- **Depends**: None
- **Done when**: `checkGrilling` finds each list item of `## Spec`,
  joining an item's wrapped lines, since the bold question can wrap.
  An item whose text after the closing `**` of its bold question is
  `Open.` is refused. The message names the item's question and says
  to settle it, as the user's answer or an assumption. A section of
  `Assumed:` items only, and items with no mark, are accepted. The
  check still runs only on the first approval. Tests cover an open
  item on one line, an open item whose question wraps, a section of
  assumptions only, and an item with no mark
- **Verify**: `go test ./internal/factory/...`

### 3. Describe the change in the docs
- **Status**: Done
- **Goal**: The architecture page and the changelog fragment match the
  new grilling
- **Boundary**: `web/docs/architecture/kobo.md`,
  `.changes/0058-kobo-plan-open-decisions.md` (new)
- **Key files**: `.agents/skills/kobo-plan/SKILL.md`,
  `internal/factory/approve.go`, `.changes/0044-kobo-watch.md`
- **Depends**: 1, 2
- **Done when**: In "The path of a keiko", `kobo.md` says that the
  planner lists the open decisions first and asks only what needs the
  user. The planner marks each item of `## Spec` in `grilling.md` as
  `User:`, `Assumed:` or `Open.`. It also says that `kobo approve` refuses an
  item marked `Open.`. The fragment follows the form of the other
  fragments and describes the refusal. Both pass the writing check
- **Verify**: `python3 .agents/skills/clear-writing/scripts/check.py
  --changed main web/docs/architecture/kobo.md
  .changes/0058-kobo-plan-open-decisions.md`

### 4. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0058-kobo-plan-open-decisions/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 5. Fix what the reviewer found in round 2
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 2, in `specs/0058-kobo-plan-open-decisions/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 6. Fix what the reviewer found in round 3
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 3, in `specs/0058-kobo-plan-open-decisions/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 7. Fix what the verifier found in round 4
- **Status**: Done
- **Goal**: Fix what the verifier found in round 4, in `specs/0058-kobo-plan-open-decisions/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 8. Fix what the reviewer found in round 4
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 4, in `specs/0058-kobo-plan-open-decisions/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

## Progress Log

- 2026-12-30, task 1: feat(kobo-plan): list open decisions and end the spec pass clearly

- 2026-12-30, task 2: feat(factory): refuse an open item in kobo approve

- 2026-12-30, task 3: docs(kobo): describe the open decisions list and the Open. refusal

- 2026-12-30, task 4: fix(kobo): refuse open items with text after the mark

- 2026-12-30, task 5: fix(kobo-plan): point steps 4 and 6 at the grilling format

- 2026-12-30, task 6: fix(factory): catch open items whose question has an asterisk

- 2026-12-30, tasks 7 and 8: fixed by hand in c8a80c4, fix(factory): find the open mark without a regex
