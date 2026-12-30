# Grilling: kobo-plan: Show the Open Decisions and End the Grilling Clearly

## Spec

- **Depth: Quick, Standard or Deep?** User: Standard. The changes are
  text and one small check, so no design.md
- **Does `kobo approve` refuse an item marked `Open.`?** User: yes,
  as recommended. Without it a clear end is only the planner's habit.
  Kept requirement 15
- **When the user says stop, do the open decisions become assumptions,
  or stay open?** User: assumptions, with the recommended answers, and
  the record says that the user stopped. Changed requirement 8
- **How does an item in `grilling.md` show who settled it?** User:
  `User:`, `Assumed:` or `Open.` right after the bold question. It
  reads as prose, and approve matches `Open.` there. Kept requirement
  12
- **Check in after 10 questions to the user, counting only those?**
  User: yes, once per pass. The past grillings held about 9 items,
  risks and assumptions included, so 10 real questions is a sign that
  the spec is too big. Changed requirement 7: once
- **Do the passes with `critical-thinking` get a list and count
  towards the check-in?** Assumed: no. They hold one challenge until
  it is defended, so a list does not fit
- **Are the assumptions shown before the questions?** Assumed: yes. A
  correction may change the questions
- **Does `kobo approve` still accept an item with no mark?** Assumed:
  yes. Earlier specs and the end item have none, and the refusal only
  needs to catch `Open.`
- **Does the record keep an "End of the spec pass" item?** Assumed:
  no. A section with no item marked `Open.` shows the end, and the
  planner says so in the session
- **Is the trial on the next work item part of this spec?** Assumed:
  no. The factory cannot check it, so it comes after the merge
- **Does the change need a changelog fragment?** Assumed: yes. It
  changes `internal/factory/`, which the release workflow ships

## Risks

- **The risk list names only the planner's behaviour.** Defended: the
  check in `kobo approve` is code that its tests cover, and writing the
  list into `grilling.md` is plain file writing. Nothing changed
- **The first run put both skills in the system prompt, with
  `kobo-plan` first, on a detailed brief. A real session loads
  `grill-with-docs` later, as the newest instruction.** Agreed: a
  second run on 0052's shorter brief loaded `grill-with-docs` through
  the Skill tool, after the draft. It still opened with the list and
  one question. It missed a limit that the real grilling asked about,
  without assuming it. Changed the risk item and `trial.md`
