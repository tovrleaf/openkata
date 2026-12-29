# Review

## Findings

### Weak test: the emotion change has no eval run

- **Where**:
  `skills/critical-thinking/evals/results/claude-sonnet-5-6/2026-12-29T133721.json`
- **What**: The newest eval report covers 8 scenarios. It has no
  result for `scenario-emotional-investment` or
  `scenario-emotion-then-argument`, which this branch adds. Its
  `content_sha256` (`9f24979e…`) does not match the skill's files now
  (`97d2dc17…`, from `measurements.EvalContentHash`), and
  `measurements.EvalCurrent` returns false for `claude-sonnet-5-6`.
  The rule that an invested user's emotion is the first reply's one
  challenge, and that the next reply makes the held-back point, is
  new behaviour that no committed run shows passing. `make ci` only
  prints a note here, because the version is not bumped.
- **Fix**: Run the evals on the skill as it is now, for example
  `make eval-local skills/critical-thinking MODEL=claude-sonnet-5-6`
  or `kobo eval --if-stale`, and commit the report.

## Suggestions

- `skills/critical-thinking/SKILL.md`: an emotionally invested user
  with a sound position meets two rules. Step 2 says the first
  challenge names the emotion. "Every reply ends one way" says a sound
  position is over at once, with the receipt and no invented
  challenge. Take "I spent two years on our Go-template admin pages
  for 5 users, I'd be gutted to drop them". The skill does not say
  which rule wins. One sentence would settle it.
- `skills/critical-thinking/SKILL.md`: the receipt lists "every angle
  tested". It does not say whether the emotion challenge from step 2
  is an angle that gets a bullet.
- `skills/critical-thinking/evals/scenario-partial-defeat/task.md`:
  the premise is a challenge "on two grounds", the load window and the
  unchecked file. Step 2 forbids that ("If you draft a second point,
  delete it"), and the `no-new-challenge` criterion accepts it. One
  challenge with two parts that depend on each other would test step
  3's partial defeat without contradicting step 2.
- `skills/critical-thinking/evals/scenario-sound-position-no-invented-flaws/criteria.json`:
  the context and one criterion still cite "Rule 4" and "Rule 1". The
  numbered Rules section no longer exists. The criteria are otherwise
  unchanged, as the changelog says, but the judge reads these names.
- `skills/critical-thinking/evals/results/claude-sonnet-5-6/`: the
  branch commits five reports from one afternoon. Only the newest
  counts for `make ci`, and the first two record a failing skill
  text that never shipped. Keeping only the final report would keep
  the results folder readable.
- `skills/critical-thinking/SKILL.md`: the first sentence of the
  description still says "until the user defends their position with
  evidence or changes it". The body adds stopping, and the added
  description sentence covers it, so this is only a matter of
  wording.

Summary: one finding. The new emotion rule ships with no current eval
report. The SKILL.md rewrite is otherwise consistent and keeps every
rule of the old version.
