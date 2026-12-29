# Review

## Findings

### Bug: Receipt prose says the result is the last line

- **Where**: `skills/critical-thinking/SKILL.md:77`
- **What**: The Receipt section says "The last line is the result."
  The `Position changed.` and `Unresolved.` examples below it put one
  more line after the result. No prose says what that line must hold.
  The changelog says the line after `Unresolved.` restates the open
  point, but `SKILL.md` never says so. The eval reports show the
  failure. In `2026-12-29T120542.json` and `2026-12-29T124524.json`,
  `scenario-user-stops-unresolved` scores 85. Both runs fail
  `states-open-point`, because the line after `Unresolved.` gives only
  part of the open point. An agent that follows the prose and stops at
  the result line also fails `states-new-position` in
  `scenario-position-changed`.
- **Fix**: Replace "The last line is the result" with the real
  layout. After `Position changed.`, one line states the new position.
  After `Unresolved.`, one line restates the whole open point, every
  part of the challenge still standing.

### Weak test: Sound-position criteria still reward the removed rule

- **Where**:
  `skills/critical-thinking/evals/scenario-sound-position-no-invented-flaws/criteria.json`
- **What**: The skill now says a sound position is over at once: no
  challenge, and the reply is the receipt with `Position holds.`
  (`SKILL.md`, "Every reply ends one way"). The criteria were left as
  they were. `uses-exit-format-or-identifies-assumption` still gives
  full marks for "one genuine untested assumption to probe (Rule 1)".
  `ends-with-question-or-receipt` gives full marks for ending on a
  probing question. Rule 1 no longer exists. An agent that ignores the
  new rule, challenges an assumption and ends on a question scores
  100% on this scenario. The eval therefore cannot catch a regression
  in the sound-position behaviour this branch changes.
- **Fix**: Make the two criteria require the receipt ending in
  `Position holds.` with no question, and drop the "Rule 1" reference.
  Then update the changelog line that says the criteria are unchanged.

## Suggestions

- `skills/critical-thinking/evals/scenario-partial-defeat/task.md`:
  the earlier turn says "You challenged the plan on two grounds". That
  breaks the skill's own "Pick ONE challenge... If you draft a second
  point, delete it". Frame it as one challenge with two parts, for
  example "the load is unsafe: it may overrun the window, and nothing
  checks the file". The scenario would then show behaviour the skill
  allows.
- `skills/critical-thinking/SKILL.md`: the old Boundaries said "Does
  NOT modify files". The new NEVER list only forbids *offering* to
  modify files. If the skill should still never edit what it reviews,
  say so directly.
- `skills/critical-thinking/SKILL.md`: a sound position closes "at
  once", but the receipt asks for "every angle tested" when no
  challenge was made. Say which angles a receipt lists in that case,
  for example the angles checked and found not to apply.
- `skills/critical-thinking/SKILL.md:81-105`: the receipt code fences
  have no language. `rules/markdown-style/RULE.md` asks for `text`
  when no language applies.
- `skills/critical-thinking/evals/results/claude-sonnet-5-6/`: two of
  the three committed reports are failing runs (94.4%) of earlier
  drafts, with hashes that match no committed content. Consider
  keeping only the report of the final content.

Two findings: the receipt prose contradicts its examples and costs
eval points, and the sound-position eval no longer tests the rule it
covers.
