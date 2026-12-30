# Validation: kobo-plan: Show the Open Decisions and End the Grilling Clearly

## Requirements Check

### The spec pass in `kobo-plan`

- [x] 1. The list first: verified by `.agents/skills/kobo-plan/SKILL.md`
  step 3, item 1. It reads the brief, spec and code, shows a numbered
  list, and says how many need the user
- [x] 2. What goes to the user: verified by step 3, item 2. It gives the
  three tests and always asks about format, limit and existing data
- [x] 3. The assumptions together: verified by step 3, item 3. One list
  before the first question, a one-line reason each, and the ones the
  user names become questions
- [x] 4. The questions one at a time: verified by step 3, item 4. The
  hardest comes first, with a recommended answer
- [x] 5. Progress: verified by step 3, item 5 ("3 of 7", new decisions
  and a new total)
- [x] 6. A clear end: verified by step 3, item 7, and the line under the
  `grilling.md` example
- [x] 7. A check-in: verified by step 3, item 6. It comes once, after 10
  questions, and assumptions do not count
- [x] 8. Stopping: verified by the paragraph after step 3's list. Open
  decisions become assumptions shown as one list, and the last item says
  `**The user stopped the pass.**` and names them
- [x] 9. Which rules win: verified by step 3's intro ("The rules below
  win where that skill differs"). Item 4 keeps one question at a time.
  The intro names only the end ("relentlessly") as a difference, not
  the list, the assumptions or the check-in one by one. "The rules
  below" covers all of them, so this is accepted
- [x] 10. The other passes: verified by step 3's intro. The
  `critical-thinking` passes "keep one challenge until it is defended,
  get no list, and do not count towards the check-in"
- [x] 11. Few words, under 500 lines: `SKILL.md` has 250 lines (checked
  with `wc -l`)

### `grilling.md`

- [x] 12. The list goes into `## Spec` before the first question, with
  the `User:`, `Assumed:` and `Open.` marks, a reason for each assumed
  item, and new decisions added: verified by "Record the grilling" in
  `SKILL.md` and by its example
- [x] 13. A resumed session goes on from the `Open.` items: verified by
  `SKILL.md` step 1
- [x] 14. `## Risks` and `## Design` keep their form, and the example
  marks only `## Spec`: verified by the example in `SKILL.md` and by
  "They carry no mark"

### `kobo approve`

- [x] 15. `checkGrilling` refuses an `Open.` item in `## Spec`, names its
  question and says to settle it: verified by
  `internal/factory/approve.go:361-363` and `openItems`, and by the
  `open item*` subtests of `TestApproveGrilling`. It runs only for
  Standard or Deep, on the first approval (`approve.go:169`)
- [ ] 16. It accepts a `## Spec` section of `Assumed:` items only, and
  items with no mark: FAILED. The regex at
  `internal/factory/approve.go:367` (`\*\*(.+?)\*\*\s*Open`) lets the
  lazy question run past the question's closing `**`. Any later bold
  span that starts with "Open" then counts as the mark. I ran
  `openItems` on
  `- **Which mode?** Assumed: **Open access**, as now.` and it returned
  `["Which mode?** Assumed: "]`, so `kobo approve` refuses an assumed
  item. A `User:` answer such as `User: **Open mode**` is refused the
  same way. The plain tests pass only because their assumed and unmarked
  items hold no bold text
- [x] 17. Tests cover an open item, assumptions only, and an item with
  no mark: verified by `internal/factory/approve_test.go`
  (`TestApproveGrilling` table: "open item", "assumptions only", "item
  with no mark"). All pass (`go test -run TestApproveGrilling`)

### Docs

- [x] 18. `web/docs/architecture/kobo.md` describes the list, the marks
  and the refusal of an open item: verified in "The path of a keiko",
  step 2
- [x] 19. `.agents/skills/kobo-plan/CHANGELOG.md` has entries under
  `## [Unreleased]`: verified, with three under Changed and two under
  Added
- [x] 20. A changelog fragment
  `.changes/0058-kobo-plan-open-decisions.md` describes the change to
  `kobo approve`: verified

### Acceptance Criteria

- [x] `kobo-plan` step 3 holds requirements 1 to 10: see above
- [x] The `grilling.md` example marks items `User:`, `Assumed:` and
  `Open.`: verified in `SKILL.md`
- [x] Step 1 resumes from the `Open.` items: verified in `SKILL.md`
  step 1
- [ ] `kobo approve` refuses an `Open.` item and accepts a section of
  assumptions only: FAILED. The refusal works, but an assumption with a
  bold span that starts with "Open" is refused (see requirement 16,
  `approve.go:367`)
- [x] `go test ./internal/factory/...` passes: `/job/ci.md` "tests ok",
  and `TestApproveGrilling` passed when I ran it
- [x] `kobo.md` and the `kobo-plan` `CHANGELOG.md` match the skill:
  verified by reading them
- [x] `make ci` passes: `/job/ci.md` reports every check ok

### Commit messages checked as claims

- `01f24e8` says a question with `*` is now caught: true, and the test
  passes. The lazy pattern it brought in causes the requirement 16
  failure
- `c92dcc1` says "the question match no longer crosses bold spans":
  no longer true at HEAD. `01f24e8` replaced `[^*]+` with `.+?`, and
  that pattern does cross bold spans
- `ba2c46a`, `2540c1e`, `55d7555` and `c6ff6c5` match the code and docs
  as described

## Out of Scope Verified

- Confirmed: `skills/grill-me` and `skills/grill-with-docs` are not in
  the diff
- Confirmed: no evals were added for `kobo-plan`
- Confirmed: no trial tooling was built
- Confirmed: no earlier spec's `grilling.md` was changed. The diff
  touches only `specs/0058-*`

## Issues Found

- `internal/factory/approve.go:367`: `openItem` matches a bold span
  starting with "Open" anywhere after the question, which falsely
  refuses `Assumed:` and `User:` items (reproduced above). Matching
  only the first bold span, or a question that does not contain `** `
  followed by more text, would fix it. Add a test with a bold "Open"
  inside an assumed item
- Minor: `openItems` sees only `-` and `*` items, so a numbered item
  `1. **Q?** Open.` is not refused. The spec's format uses `-`, so this
  does not fail a requirement

## Beyond the Spec

- `SKILL.md` step 1 also says to resume from the last `## Risks` or
  `## Design` item when the session stopped there: not checked.
  Suggest: accept
- `SKILL.md` steps 4 and 6 now point at "Record the grilling" in step 3
  rather than "step 3": not checked. Suggest: accept
- `kobo.md` adds "For a Standard or Deep spec" to the risk-challenge
  sentence, and the planner "settles the rest itself and shows them as
  assumptions": not checked. Suggest: accept
- The changelog fragment's second bullet describes the Kōbō page
  change, not only `kobo approve`: not checked. Suggest: accept
- `openItems` also refuses `Open:` and `Open` followed by text, not
  only `Open.`: not checked. Suggest: add to the spec or accept
- Spec-folder files (`brief.md`, `grilling.md`, `notes/`,
  `review-report.md`, `validation-report.md`, `usage.json`) are
  factory records: not checked. Suggest: accept

Result: 19 of 20 requirements pass. Requirement 16 fails: `kobo approve`
refuses an assumed or answered item with a bold span that starts "Open".
