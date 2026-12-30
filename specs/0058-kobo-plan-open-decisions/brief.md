Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and
follow it.

The idea, in the user's words:

kobo-plan: show the open decisions and end the grilling clearly

Make the grilling in `kobo-plan` show its open decisions, ask only what
needs the user, and end at a clear point. Asked for by the user on
2026-12-30.

## Why

The user asked how to know when the grilling is done, and how to avoid 40
questions in a row. Today nobody can tell:

- A pass "ends when you have no open branch left". Only the planner knows
  the branches, and it never shows them
- The grilling uses `grill-with-docs`, which says "relentlessly", "do not
  stop early" and one question per message. Nothing limits the number
- The user gets small choices one at a time, next to the big ones

It has not gone wrong yet. The 11 recorded grillings, from spec 0045 to
0057, hold 4 to 17 items each, usually about 9. That count includes the
points on risks and design.

## The idea

1. **Show the list first.** The planner reads the brief, the spec and the
   code. Then it lists the open decisions, and says how many need the user
2. **Ask only what matters.** A question goes to the user when the answer
   changes what gets built, is costly to undo, or is a matter of taste.
   The planner decides the rest itself
3. **Confirm the rest together.** The planner shows its own decisions as
   one list of assumptions. The user names the ones to change. Never
   assume something the user will notice, such as an output format, a limit,
   or what happens to existing data. Always ask about those
4. **Ask the real ones one at a time.** The hardest comes first, because it
   may settle others. Each has a recommended answer, as now
5. **Show progress**, such as "3 of 7". When an answer opens a new
   decision, the planner says so and gives the new total. It looks for such
   new decisions after each answer
6. **End clearly.** The pass is done when each listed decision is settled
   by the user or recorded as an assumption. The planner says that it is
   done
7. **Check in after about 10 questions.** The planner asks whether to go
   on, stop, or split the spec. So many questions suggest that the spec is
   too big

## What exists now

- `.agents/skills/kobo-plan/SKILL.md` step 3 grills the spec with
  `grill-with-docs`. "Record the grilling" says how a pass ends and what
  `grilling.md` holds. Steps 4 to 6 challenge the risks and the design
  with `critical-thinking`
- `internal/factory/approve.go` refuses a Standard or Deep spec when the
  `## Spec` section of `grilling.md` is missing or empty. A Deep spec also
  needs `## Design`
- `web/docs/architecture/kobo.md` describes the grilling
- The user can say "stop" today. The planner then lists the branches still
  open

## Done when

- `kobo-plan` holds the seven points above, in few words
- `grilling.md` marks each item as the user's answer or the planner's
  assumption
- A resumed session can see from `grilling.md` which decisions are still
  open
- `kobo approve` accepts a grilling where every item is an assumption
- `kobo.md` and the `CHANGELOG.md` of `kobo-plan` match
- The next work item is planned this way, and the user says whether it
  felt better

## Out of scope

- `grill-me` and `grill-with-docs`. Users install them, so a change needs
  new evals and a release. Try the rules in `kobo-plan` first, then make a
  card for them if it works

## Good to know

- `kobo-plan` has no evals. A trial in a real planning session is the test
- `kobo-plan` is a local skill, so it needs no release
- `grill-with-docs` says "Do not stop early". `kobo-plan` must say that its
  own rules win, or the planner gets two orders that conflict
- A wrong assumption that nobody notices is the main danger. So the list
  of assumptions must be short and easy to scan, and give a reason for
  each one

## Sources

zeroshot, an MIT-licensed engine for agent workflows, has a planning skill
with similar rules. It sets no limit on questions, and proposes a split when
answers keep raising new ones. Borrow the ideas, and do not copy the text.

- Site: https://zeroshot.sh/
- Code: https://github.com/the-open-engine/zeroshot
- Its planning skill, "Ask only what changes the outcome":
  https://github.com/the-open-engine/zeroshot/blob/437fcf0fa339e464bce6f4f49bca3c36a03d9964/plugins/zeroshot-claude/skills/zeroshot-plan/SKILL.md
- Its planning guide: https://github.com/the-open-engine/zeroshot/blob/437fcf0fa339e464bce6f4f49bca3c36a03d9964/docs/guides/planning.md

## Open questions

- Is 10 the right number for the check-in?
- Do the passes with `critical-thinking` count towards the total? They
  raise one challenge and stay on it, so they may not need a list
- Does the planner show the assumptions before the questions or after?
  Suggested: before, since a correction may change the questions
