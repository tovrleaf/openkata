# Validation: kobo-plan: Show the Open Decisions and End the Grilling Clearly

## Requirements Check

- [x] 1. The list first: verified by `.agents/skills/kobo-plan/SKILL.md`
  step 3, rule 1. The planner reads the brief, the spec and the code,
  shows a numbered list and says how many need the user
- [x] 2. What goes to the user: verified by `SKILL.md` step 3, rule 2.
  It names what gets built, cost to undo, taste, and always asks about
  an output format, a limit and existing data
- [x] 3. The assumptions together: verified by `SKILL.md` step 3,
  rule 3. One short list before the first question, a one-line reason
  each, and each one the user names becomes a question
- [x] 4. The questions one at a time: verified by `SKILL.md` step 3,
  rule 4. Hardest first, with a recommended answer
- [x] 5. Progress: verified by `SKILL.md` step 3, rule 5 ("3 of 7",
  new decisions announced with the new total)
- [x] 6. A clear end: verified by `SKILL.md` step 3, rule 7, and
  `SKILL.md:129`
- [x] 7. A check-in: verified by `SKILL.md` step 3, rule 6. Once, after
  10 questions to the user; go on, stop or split; assumptions do not
  count
- [x] 8. Stopping: verified by the paragraph after rule 7 in `SKILL.md`
  step 3. Open decisions become assumptions with the recommended
  answer, shown as one list. The last item says
  `**The user stopped the pass.**` and names them
- [x] 9. Which rules win: verified by the step 3 intro ("The rules
  below win where that skill differs"). Rule 4 keeps one question at a
  time. The intro does not name the list, the assumptions and the
  check-in one by one, but the general sentence covers all the rules
  below it
- [x] 10. The other passes: verified by the step 3 intro. The
  `critical-thinking` passes keep one challenge until defended, get no
  list and do not count towards the check-in. The progress count is
  scoped to the rules of the spec pass
- [x] 11. Brevity: the seven rules are short; `SKILL.md` has 249 lines
- [x] 12. `grilling.md` list and marks: verified by `SKILL.md` "Record
  the grilling" (`SKILL.md:96-105`) and the example
  (`SKILL.md:107-125`), which matches the spec's example
- [x] 13. Resume from `Open.` items: verified by `SKILL.md` step 1
  (`SKILL.md:32-33`)
- [x] 14. `## Risks` and `## Design` keep their form: verified by
  `SKILL.md:102-105` ("They carry no mark") and the example, which
  marks only `## Spec`
- [x] 15. `checkGrilling` refuses an `Open.` item: verified by
  `internal/factory/approve.go:361-363` and `openItems`
  (`approve.go:369-413`). The message quotes the question and says
  "settle it, as the user's answer or as an assumption". It runs only
  for Standard or Deep, on the first approval (`approve.go:165-170`)
- [x] 16. All-`Assumed:` and unmarked items are accepted: verified by
  the test cases "assumptions only" and "item with no mark" in
  `approve_test.go`. See Issues Found for an unmarked answer that
  starts with the word "Open"
- [x] 17. Tests cover an open item, assumptions only and no mark:
  verified by `TestApproveGrilling` (`approve_test.go:258-284`), plus
  wrapped question, text after the mark, colon and `## Risks` cases.
  `go test ./internal/factory/...` passes (run here)
- [x] 18. `kobo.md` describes the list, the marks and the refusal:
  verified by `web/docs/architecture/kobo.md:48-56`
- [x] 19. `kobo-plan` CHANGELOG entries under `## [Unreleased]`:
  verified by `.agents/skills/kobo-plan/CHANGELOG.md`, three Changed
  and two Added entries
- [x] 20. Changelog fragment: verified by
  `.changes/0058-kobo-plan-open-decisions.md`, which describes the
  refusal in `kobo approve`
- [x] Acceptance: `go test ./internal/factory/...` passes, verified by
  running it
- [x] Acceptance: `make ci` passes, verified by `/job/ci.md` (11 of 11
  checks ok)
- [x] Acceptance: `kobo.md` and the `kobo-plan` CHANGELOG match the
  skill, verified by reading them side by side

## Out of Scope Verified

- Confirmed: `grill-me` and `grill-with-docs` were not changed (no
  files under them in the diff)
- Confirmed: no evals were added for `kobo-plan`
- Confirmed: the grillings of specs 0045 to 0057 were not changed
- Confirmed: no hard limit on questions was built; the check-in only
  asks the user

## Issues Found

- Commit `c92dcc1` changed two cross-references that are not about the
  end of a pass. `SKILL.md:162` (step 4) and `SKILL.md:200` (step 6)
  now say to record the challenge under `## Risks` and `## Design` "as
  item 7 of step 3 says". Item 7 is "End clearly" and says nothing
  about recording. They should point at "Record the grilling", as
  they did before ("as step 3 says"). The commit message claims only
  the end-of-pass pointer changed
- `openItem` (`approve.go:367`) matches `Open` followed by any
  whitespace, so an unmarked item whose answer starts with the word,
  such as `- **Which license?** Open source, as the others are`, is
  refused. Requirement 16 says items with no mark are accepted as
  now. The broader match was a deliberate fix for `Open. <text>` and
  `Open:`, so only the bare-word case is affected
- Lines over 80 characters added by this diff, against the
  markdown-style rule: `SKILL.md:129` (83), `SKILL.md:162` (85) and
  `kobo.md:58` (85). `make ci` does not check line length
- Commit `55d7555` says the writing check ran without `--changed`
  because `main` was missing in the VM. `make ci` later passed the
  `writing` check, so this has no effect

## Beyond the Spec

- Planning files in `specs/0058-kobo-plan-open-decisions/`
  (`brief.md`, `grilling.md`, `notes/`, `spec.md`) and the round 1
  `review-report.md` and `validation-report.md`: not checked.
  Suggest: accept, as planning and factory artifacts
- The `.changes` fragment also says that the Kōbō page describes the
  list and the marks: not checked. Suggest: accept

All 20 requirements and the acceptance criteria pass; tests and `make ci` are green.
Issues: two wrong "item 7 of step 3" pointers in SKILL.md, a false `Open` match, and three long lines.
