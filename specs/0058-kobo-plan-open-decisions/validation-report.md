# Validation: kobo-plan: Show the Open Decisions and End the Grilling Clearly

## Requirements Check

- [x] 1. The list first: verified by `.agents/skills/kobo-plan/SKILL.md`
  step 3 item 1 (read the brief, spec and code, then show a numbered
  list and say how many need the user)
- [x] 2. What goes to the user: verified by step 3 item 2 (what gets
  built, cost to undo, taste; always format, limit, existing data;
  settle the rest)
- [x] 3. The assumptions together: verified by step 3 item 3 (one
  short list before the first question, one-line reason each, the
  user names the ones to change and each becomes a question)
- [x] 4. One question at a time, hardest first, with a recommended
  answer: verified by step 3 item 4
- [x] 5. Progress: verified by step 3 item 5 ("3 of 7", look for new
  decisions after each answer, say so and give the new total)
- [x] 6. A clear end: verified by step 3 item 7 and the paragraph
  after the `grilling.md` example
- [x] 7. Check-in after 10 questions to the user, assumptions not
  counted: verified by step 3 item 6
- [x] 8. Stopping: verified by the paragraph after item 7 (open
  decisions become assumptions with the recommended answer, shown as
  one list, last item says `**The user stopped the pass.**` and names
  them)
- [x] 9. Which rules win: verified by the opening of step 3 ("The
  rules below win where that skill differs"). Item 4 keeps one
  question at a time for the questions to the user
- [x] 10. The other passes: verified by the opening of step 3 (the
  `critical-thinking` passes keep one challenge until defended, get no
  list and do not count towards the check-in)
- [x] 11. Few words, `SKILL.md` under 500 lines: verified with
  `wc -l` (250 lines)
- [x] 12. `grilling.md` list with marks: verified by "Record the
  grilling" (list written before the first question, one item per
  decision, updated as settled, new items added, `User:`/`Assumed:`/
  `Open.` after the bold question, assumed items give a reason) and its
  example, which shows all three marks
- [x] 13. Resume from `Open.` items: verified by step 1 of `SKILL.md`
- [x] 14. `## Risks` and `## Design` keep their form: verified by
  "Record the grilling" ("They carry no mark"). The example marks only
  `## Spec`
- [x] 15. `checkGrilling` refuses an `Open.` item and the message names
  the question and says to settle it: verified by
  `internal/factory/approve.go` `openItems`/`openQuestion` and the
  message in `checkGrilling`. Tested by "open item", "wrapped
  question", "text after the mark" and "star in the question"
- [x] 16. Accepts assumed-only and unmarked items: verified by the
  "assumptions only" and "item with no mark" cases in
  `internal/factory/approve_test.go`
- [x] 17. Tests cover an open item, assumptions only, and no mark:
  verified in `approve_test.go` `TestApproveGrilling`.
  `go test ./internal/factory/...` passes
- [x] 18. `kobo.md` describes the list, the marks and the refusal:
  verified in `web/docs/architecture/kobo.md`, "The path of a keiko"
  item 2
- [x] 19. `kobo-plan` `CHANGELOG.md` entries under `## [Unreleased]`:
  verified (three under Changed, two under Added)
- [x] 20. Changelog fragment `.changes/0058-kobo-plan-open-decisions.md`
  describes the change to `kobo approve`: verified
- [x] Acceptance criterion: `make ci` passes: verified by `/job/ci.md`
  (every check ok)

## Out of Scope Verified

- Confirmed: `grill-me` and `grill-with-docs` were not changed (no
  diff under `skills/grill-*`)
- Confirmed: no evals were added for `kobo-plan`
- Confirmed: the `grilling.md` files of earlier specs were not changed
- Confirmed: no hard limit on questions. The check-in asks once and
  the pass goes on if the user wants it to

## Issues Found

- None that fail a requirement. A small style point:
  `web/docs/architecture/kobo.md:58` is 82 characters, above the
  80-character wrap in the markdown-style rule. `make ci` did not flag
  it

## Beyond the Spec

- `openQuestion` handles extra cases: `Open:` with a colon and an
  unmarked answer that starts with "Open" are not marks, and the check
  ignores a bold span after the question. Tests cover these cases. Not
  checked. Suggest: accept
- `SKILL.md` steps 4 and 6 now point at "Record the grilling" in step
  3, and step 1 resumes from the last `## Risks` or `## Design` item:
  not checked. Suggest: accept
- The fragment also mentions the change to the Kōbō docs page: not
  checked. Suggest: accept
- `specs/0058-kobo-plan-open-decisions/` holds the planning files,
  notes, usage records and earlier-round reports: not checked. Suggest:
  accept

All 20 requirements and the acceptance criteria are met. `go test`
and `make ci` pass, and the out-of-scope items were not built.
