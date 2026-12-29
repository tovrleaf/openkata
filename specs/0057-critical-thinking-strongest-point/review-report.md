# Review

## Findings

None.

## Suggestions

- `web/docs/contributing/checks.md:204`: the new sentence says a
  spec's `notes/` folder holds "the planning drafts". The kobo-plan
  skill (`.agents/skills/kobo-plan/SKILL.md:142`) and
  `web/docs/architecture/kobo.md:539` describe it as the risk-test
  notes: what was run, what came back and what it means. Saying "the
  risk-test notes" would match the rest of the docs.
- `skills/critical-thinking/SKILL.md:51`: the new evidence-weighing
  bullet is the one change that the committed eval run does not fully
  back. `scenario-evidence-easier-case` scored 85: the agent named the
  gap but also raised promotion when the primary "hangs or drops off
  the network", which widens the challenge. The run passes overall
  (99%), but the bullet could say that naming the gap must not add a
  new failure mode. That would make "Add no new one" hold for this case
  too.
- `skills/critical-thinking/SKILL.md:42`: a reply that shows emotional
  investment and also brings new evidence gets two conflicting
  instructions. Step 2 says naming the emotion is that reply's only
  point. Step 3 says to weigh the new evidence. One sentence saying
  which comes first would settle it.

No findings: the skill, eval and CI-script changes are consistent, and
the committed eval report is current and passes at 99%.
