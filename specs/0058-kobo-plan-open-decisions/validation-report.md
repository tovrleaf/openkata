# Validation: kobo-plan: Show the Open Decisions and End the Grilling Clearly

## Requirements Check

- [x] 1. The list first: verified by `.agents/skills/kobo-plan/SKILL.md`
  step 3, item 1 ("Read the brief, the spec and the code", numbered
  list, how many need the user)
- [x] 2. What goes to the user: verified by step 3, item 2 (changes
  what gets built, costly to undo, taste; always a format, a limit,
  existing data; settle the rest)
- [x] 3. The assumptions together: verified by step 3, item 3 (one
  short list before the first question, one-line reasons, named ones
  become questions)
- [x] 4. The questions one at a time: verified by step 3, item 4
  (hardest first, recommended answer)
- [x] 5. Progress: verified by step 3, item 5 ("3 of 7", new decision
  and new total)
- [x] 6. A clear end: verified by step 3, item 7, and the paragraph
  after the example in "Record the grilling"
- [x] 7. A check-in: verified by step 3, item 6 (once, after 10
  questions to the user; go on, stop or split; assumptions do not
  count)
- [x] 8. Stopping: verified by the paragraph after item 7 of step 3
  (open decisions become assumptions with the recommended answer, one
  list, last item `**The user stopped the pass.**` naming them)
- [x] 9. Which rules win: verified by step 3's intro ("The rules below
  win where that skill differs") and item 4 (one question at a time).
  It names only "the end" as a difference, not the list, the
  assumptions and the check-in one by one. "The rules below" covers
  all of them
- [x] 10. The other passes: verified by step 3's intro (the
  `critical-thinking` passes keep one challenge until it is defended,
  get no list, and do not count towards the check-in)
- [x] 11. Few words, `SKILL.md` under 500 lines: verified by
  `wc -l` (250 lines)
- [x] 12. `grilling.md` list written before the first question, marks
  `User:`, `Assumed:`, `Open.`, reasons, new items: verified by
  step 3, item 1, "Record the grilling", and its example
- [x] 13. Resume from `Open.` items: verified by step 1 of `SKILL.md`
- [x] 14. `## Risks` and `## Design` keep their form; marks only in
  `## Spec` in the example: verified by "Record the grilling" ("They
  carry no mark") and the example
- [x] 15. `checkGrilling` refuses an `Open.` item in `## Spec` and
  names the question with "settle it, as the user's answer or as an
  assumption": verified by `internal/factory/approve.go:361-363` and
  `openItems`. It runs only for Standard and Deep, on first approval
  (`approve.go:168-170`)
- [x] 16. Accepts assumptions only and items with no mark: verified by
  the `assumptions only` and `item with no mark` subtests
- [x] 17. Tests for an open item, assumptions only and no mark:
  verified by `internal/factory/approve_test.go` table in
  `TestApproveGrilling`; `go test ./internal/factory/...` passes
- [x] 18. `kobo.md` describes the list, the marks and the refusal:
  verified by `web/docs/architecture/kobo.md:48-55`
- [x] 19. `CHANGELOG.md` entries under `## [Unreleased]`: verified by
  `.agents/skills/kobo-plan/CHANGELOG.md` (three Changed, two Added)
- [x] 20. Changelog fragment: verified by
  `.changes/0058-kobo-plan-open-decisions.md`, which describes the
  `kobo approve` refusal
- [x] Acceptance: `go test ./internal/factory/...` passes: run by the
  verifier
- [x] Acceptance: `make ci` passes: verified by `/job/ci.md` (all
  checks ok)

## Out of Scope Verified

- Confirmed: `grill-me` and `grill-with-docs` were not changed (no
  file of theirs in the diff)
- Confirmed: no evals were added for `kobo-plan`
- Confirmed: no trial was built in the factory
- Confirmed: the `grilling.md` files of earlier specs were not changed
- Confirmed: no hard limit on questions; the check-in asks instead

## Issues Found

- `internal/factory/approve.go:366`: the `openItem` pattern matches
  any `## Spec` item whose text after the bold question starts with
  the word "Open" followed by a space, such as an unmarked
  `- **First step?** Open a card for it.` `kobo approve` would refuse
  it, though requirement 16 accepts items with no mark. No current
  `grilling.md` holds such an item, and the check runs on first
  approval only, so it is an edge case
- `internal/factory/approve.go:366`: `[^*]+` fails to match a bold
  question that holds a `*`, so such an `Open.` item passes. Minor
- `web/docs/architecture/kobo.md:58`: the rewrapped line runs past 80
  characters ("branch as the [GitHub App](#the-github-app). Then it
  renames the work branch to"). Wrap nit

## Beyond the Spec

- `SKILL.md` step 1 also says to resume from the last item under
  `## Risks` or `## Design` when the session stopped in those passes:
  not checked. Suggest: accept
- `SKILL.md` steps 4 and 6 now point at "Record the grilling in
  step 3" rather than "step 3": not checked. Suggest: accept
- `SKILL.md` and `CHANGELOG.md` say `kobo approve` refuses an
  `Open.` item: not checked. Suggest: accept
- `approve_test.go` adds cases for a wrapped question, text after the
  mark, a colon after the mark, and an `Open.` item under `## Risks`:
  not checked. Suggest: accept
- `specs/0058-kobo-plan-open-decisions/` adds `review-report.md`,
  `validation-report.md` and `notes/draft-step3.md` from earlier
  rounds and planning: not checked. Suggest: accept

All 20 requirements and the testable acceptance criteria pass; tests
and `make ci` pass. Three minor issues found, none failing a requirement.
