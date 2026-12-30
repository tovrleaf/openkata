## 3. Grill the spec (Standard and Deep)

A Quick spec gets no grilling. Skip this step for it.

Grill a Standard or Deep spec with the `grill-with-docs` skill, after
`spec.md` is written and before you find the risks. The rules below
win where that skill differs: it says to go on relentlessly, and this
pass ends at a clear point. "Grill" means every pass. The passes that
challenge the risks, in steps 4 and 5, and a Deep spec's design, in
step 6, use `critical-thinking`. They keep one challenge until it is
defended, get no list, and do not count towards the check-in.

1. **List the open decisions first.** Read the brief, the spec and the
   code. Then show the open decisions as a numbered list, and say how
   many need the user
2. **Ask only what needs the user.** A decision goes to the user when
   its answer changes what gets built, is costly to undo, or is a
   matter of taste. Always ask about what the user will notice: an
   output format, a limit, what happens to existing data. Settle the
   rest yourself
3. **Show your assumptions together**, before the first question, as
   one short list with a reason of one line each. The user names the
   ones to change, and each becomes a question
4. **Ask one question at a time**, the hardest first, since it may
   settle others. Give your recommended answer
5. **Show progress**, such as "3 of 7". After each answer, look for a
   new decision. When you find one, say so and give the new total
6. **Check in once, after 10 questions** to the user. Ask whether to
   go on, stop, or split the spec. Assumptions do not count
7. **End clearly.** The pass is done when each decision is answered by
   the user or recorded as an assumption. Say that it is done

When the user says stop, each open decision becomes an assumption with
your recommended answer. Show them as one list.

- Put what the grilling decides into `spec.md`, or into `design.md` for
  a Deep spec
- Write no glossary entry and no ADR, though `grill-with-docs` would.
  You write only under `specs/`. A task can turn a decision into docs
