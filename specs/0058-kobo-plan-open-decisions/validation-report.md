# Validation: kobo-plan: Show the Open Decisions and End the Grilling Clearly

## Requirements Check

- [x] 1. The list first: verified by `.agents/skills/kobo-plan/SKILL.md`
  step 3, rule 1. The planner reads the brief, the spec and the code,
  shows a numbered list and says how many decisions need the user
- [x] 2. What goes to the user: verified by `SKILL.md` step 3, rule 2.
  It covers what gets built, cost to undo and taste, and always asks
  about format, limit and existing data
- [x] 3. The assumptions together: verified by `SKILL.md` step 3,
  rule 3. One list before the first question, a one-line reason each,
  and the user names the ones to change
- [x] 4. The questions one at a time: verified by `SKILL.md` step 3,
  rule 4. Hardest first, with a recommended answer
- [x] 5. Progress: verified by `SKILL.md` step 3, rule 5. Shows "3 of 7",
  looks for new decisions and gives the new total
- [x] 6. A clear end: verified by `SKILL.md` step 3, rule 7, and the line
  "A pass on the spec ends when no item is `Open.`"
- [x] 7. A check-in: verified by `SKILL.md` step 3, rule 6. It asks once
  after 10 questions to the user (go on, stop or split), and
  assumptions do not count
- [x] 8. Stopping: verified by the paragraph after the rules in
  `SKILL.md` step 3. Open decisions become assumptions shown as one
  list, and the last item says `**The user stopped the pass.**` and
  names them
- [x] 9. Which rules win: verified by `SKILL.md` step 3, intro ("The
  rules below win where that skill differs"), with rule 4 keeping one
  question at a time. The text does not name the list, the
  assumptions, the check-in and the end one by one. The general
  sentence covers them all
- [x] 10. The other passes: verified by the `SKILL.md` step 3 intro. The
  `critical-thinking` passes keep one challenge until it is defended,
  get no list and do not count towards the check-in
- [x] 11. Brevity: the seven rules are short, and `SKILL.md` has 249
  lines (under 500)
- [x] 12. `grilling.md` list and marks: verified by `SKILL.md` "Record
  the grilling". The list is written before the first question and
  updated as items settle. It names the `User:`/`Assumed:`/`Open.`
  marks, says an assumed item gives its reason, and adds new decisions
  as items. The example matches the spec's
- [x] 13. Resume from `Open.` items: verified by `SKILL.md` step 1
  ("go on from the items in `## Spec` marked `Open.`")
- [x] 14. `## Risks` and `## Design` keep their form: verified by
  `SKILL.md` "Record the grilling" ("They carry no mark"). The example
  shows marks only in `## Spec`
- [x] 15. `checkGrilling` refuses an `Open.` item and names it: verified
  by `internal/factory/approve.go` `openItems` and the loop in
  `checkGrilling`. The message quotes the question and says "settle
  it, as the user's answer or as an assumption". It runs only for
  Standard or Deep specs, on the first approval (`approve.go:165-170`)
- [x] 16. All-`Assumed:` and unmarked items are accepted: verified by
  the test cases "assumptions only" and "item with no mark" in
  `internal/factory/approve_test.go`
- [x] 17. Tests cover an open item, assumptions only and no mark:
  verified by `TestApproveGrilling` in `approve_test.go`, plus a case
  for a wrapped question. `go test ./internal/factory/...` passes
- [x] 18. `kobo.md` describes the list, the marks and the refusal:
  verified by `web/docs/architecture/kobo.md` "The path of a keiko",
  step 2
- [x] 19. `kobo-plan` CHANGELOG entries under `## [Unreleased]`:
  verified by `.agents/skills/kobo-plan/CHANGELOG.md`, which has three
  Changed entries and two Added entries
- [x] 20. Changelog fragment: verified by
  `.changes/0058-kobo-plan-open-decisions.md`, which describes the
  `kobo approve` refusal
- [x] Acceptance: `go test ./internal/factory/...` passes, verified by
  running it
- [x] Acceptance: `make ci` passes, verified by `/job/ci.md` (all 11
  checks ok)
- [x] Acceptance: `kobo.md` and the `kobo-plan` CHANGELOG match the
  skill, verified by reading them side by side

## Out of Scope Verified

- Confirmed: `grill-me` and `grill-with-docs` were not changed (no
  files under them in the diff)
- Confirmed: no evals were added for `kobo-plan`
- Confirmed: the grillings of earlier specs (0045 to 0057) were not
  changed
- Confirmed: no hard limit on questions was built. The check-in only
  asks the user

## Issues Found

- `web/docs/architecture/kobo.md:55` is 91 characters long, past the
  72–80 wrap of the markdown-style rule. The line was rewrapped in this
  diff. `make ci` does not check it, and other lines in the file were
  already over 80
- Commit `55d7555` says the writing check ran without `--changed`
  because `main` was missing in the VM. `make ci` later passed the
  `writing` check against the base, so this has no effect

## Beyond the Spec

- `specs/0058-kobo-plan-open-decisions/` planning files (`brief.md`,
  `grilling.md`, `notes/draft-step3.md`, `notes/trial.md`, `spec.md`):
  not checked. Suggest: accept, as planning artifacts
- The `.changes` fragment also says that the Kōbō page describes the
  list and the marks: not checked. Suggest: accept

All 20 requirements and every acceptance criterion pass. Tests and
`make ci` are green.
Only one minor issue: a 91-character line in `kobo.md`.
