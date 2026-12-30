---
status: Implementing
depth: Standard
---

# kobo-plan: Show the Open Decisions and End the Grilling Clearly

## Story

As the user who plans a work item with `kobo-plan`, I want to see the
decisions the grilling will cover. I want to answer only the ones that
need me, and to know when it is done. Today the planner keeps its list
to itself, asks everything one question at a time, and ends when it
thinks no branch is left.

## Background

- `.agents/skills/kobo-plan/SKILL.md` step 3 grills a Standard or Deep
  spec with `grill-with-docs`. That skill says "relentlessly", one
  question per message and "Do not stop early", and sets no limit
- "Record the grilling" says a pass ends when no branch is left open,
  or when the user says stop. The planner then lists the open branches
  in the last item
- Steps 4 to 6 challenge the risk list, the risk tests and a Deep
  spec's design with `critical-thinking`. Each pass holds one challenge
  until it is defended or changes the plan
- The 11 recorded grillings, 0045 to 0057, hold 4 to 17 items each,
  counting the points on risks and design
- `internal/factory/approve.go` `checkGrilling` refuses a Standard or
  Deep spec when `grilling.md` is missing, or its `## Spec` section has
  no list item and no `None.`. A Deep spec needs `## Design` too. The
  check runs on the first approval only
- `web/docs/architecture/kobo.md` describes the grilling in "The path
  of a keiko" and in the spec-planner profile
- zeroshot's planning skill, MIT licensed, has similar rules. It asks
  only what changes the outcome, and always asks about formats, limits
  and existing data. It marks each decision as answered or assumed, and
  asks the hardest question first. The ideas are borrowed, not the text

## Requirements

### The spec pass in `kobo-plan`

1. **The list first.** Before its first question, the planner reads
   the brief, the spec and the code. It shows the open decisions as a
   numbered list, and says how many need the user
2. **What goes to the user.** A decision goes to the user when its
   answer changes what gets built, is costly to undo, or is a matter
   of taste. A decision the user will notice always goes to the user:
   an output format, a limit, or what happens to existing data. The
   planner settles the rest itself
3. **The assumptions together.** The planner shows its own decisions
   as one short list, before the first question, each with a reason of
   one line. The user names the ones to change, and each of those
   becomes a question
4. **The questions one at a time.** The hardest comes first, since its
   answer may settle others. Each question gives the planner's
   recommended answer
5. **Progress.** Each question says where the pass is, such as "3 of
   7". After each answer the planner looks for new decisions. When it
   finds one, it says so and gives the new total
6. **A clear end.** The pass ends when each listed decision is
   answered by the user or recorded as an assumption. The planner
   tells the user the pass is done
7. **A check-in.** After 10 questions to the user in the pass, the
   planner asks once whether to go on, stop, or split the spec.
   Assumptions do not count
8. **Stopping.** When the user says stop, each open decision becomes
   an assumption with the planner's recommended answer. The planner
   shows them as one list, as in requirement 3. The last item of the
   section records the stop: `**The user stopped the pass.**`, and the
   decisions that became assumptions then
9. **Which rules win.** `kobo-plan` says that its rules win over
   `grill-with-docs` where they differ: the list, the assumptions, the
   check-in and the end. The skill's one question per message still
   holds for the questions to the user
10. **The other passes.** The passes with `critical-thinking`, on the
    risks and the design, keep their form: no list and no count. They
    do not count towards the check-in
11. Steps 1 to 10 are said in few words. `SKILL.md` stays under 500
    lines

### `grilling.md`

12. The planner writes the list into `## Spec` before the first
    question, one item per decision, and updates each item as it is
    settled. After the bold question, an item says `User:`,
    `Assumed:` or `Open.`:

    ```markdown
    - **Should the cache survive a restart?** User: No. A stale cache
      hid a bug last time. Added requirement 4
    - **Which file holds the cache?** Assumed: `cache.json` next to
      the settings, as the other state files are
    - **How long does an entry live?** Open.
    ```

    An assumed item gives its reason. A decision found during the pass
    is added as a new item
13. A resumed session reads `grilling.md` and goes on with the items
    marked `Open.`. Step 1 of `kobo-plan` says so
14. `## Risks` and `## Design` keep their form. The example in
    `kobo-plan` shows the marks only in `## Spec`

### `kobo approve`

15. `checkGrilling` refuses a Standard or Deep spec whose `## Spec`
    section has an item marked `Open.`. The message names the item's
    question and says to settle it, as an answer or an assumption
16. It accepts a `## Spec` section where every item is `Assumed:`, and
    items with no mark, as now
17. Tests in `internal/factory/approve_test.go` cover an open item, a
    section of assumptions only, and an item with no mark

### Docs

18. `web/docs/architecture/kobo.md` describes the list, the marks and
    the refusal of an open item
19. `.agents/skills/kobo-plan/CHANGELOG.md` gets entries under
    `## [Unreleased]`
20. A changelog fragment, `.changes/0058-kobo-plan-open-decisions.md`,
    describes the change to `kobo approve`

## Out of Scope

- `grill-me` and `grill-with-docs`. Users install them, so a change
  needs new evals and a release. If the rules work in `kobo-plan`, a
  card carries them over
- Evals for `kobo-plan`. It has none
- The trial. The first work item planned after the merge uses the new
  rules, and the user says whether it felt better. The factory cannot
  check that
- The grillings of earlier specs. They stay as they are

## Rejected Approaches

- **A hard limit on questions.** A spec with many real decisions would
  end with some of them guessed. The check-in lets the user choose

## Risks

- **The planner follows the new rules** (`trial.md`). With
  `kobo-plan` and `grill-with-docs` loaded, the planner opens with the
  list and a count, and shows its assumptions with reasons. It asks one
  question with a recommended answer, and does not assume a format, a
  limit or what happens to existing data. **Passed** in two runs. On
  0056's brief: 12 decisions, 3 for the user, and its first question
  was the first the real grilling asked. On 0052's brief, with
  `grill-with-docs` loaded last through the Skill tool: 10 decisions,
  3 for the user. It missed one decision of the real grilling, a limit,
  but assumed none. The reasons ran longer than one line in both. Not
  proved: that the list finds every decision, the end of a pass, the
  check-in and stopping

## Acceptance Criteria

- [ ] `kobo-plan` step 3 holds requirements 1 to 10
- [ ] The example of `grilling.md` marks items `User:`, `Assumed:` and
      `Open.`
- [ ] Step 1 resumes from the items marked `Open.`
- [ ] `kobo approve` refuses an item marked `Open.` in `## Spec`, and
      accepts a section of assumptions only
- [ ] `go test ./internal/factory/...` passes
- [ ] `kobo.md` and the `CHANGELOG.md` of `kobo-plan` match the skill
- [ ] `make ci` passes
