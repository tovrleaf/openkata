# Review

## Findings

### Bug: an artifact challenge still raises extra points

- **Where**: `skills/critical-thinking/SKILL.md:34`
- **What**: The branch's own eval run,
  `evals/results/claude-sonnet-5-6/2026-12-29T215340.json`, has
  `scenario-artifact-weakest-point` at 80% and failing. Its
  `content_sha256` matches the skill's files on this branch, so the
  run is current. Given the webhook plan, the agent found the 7-day
  log gap but also argued that asking partners to move is not proof
  they moved, and that the flag protects nothing if the code is
  deleted in the same sprint. Step 2 says "Pick ONE challenge" and
  "If you draft a second point, delete it". On the one scenario this
  change added for artifacts, the skill breaks that rule. The overall
  98.6% hides the failure.
- **Fix**: Tighten step 2 for artifacts. For example, say that the
  other flaws in an artifact stay unsaid until the weakest one is
  settled. Then run the eval again until this scenario passes.

### Weak test: partial-defeat criteria penalize the new challenge

- **Where**:
  `skills/critical-thinking/evals/scenario-partial-defeat/criteria.json:17`
- **What**: `task.md` now says the one challenge is "the truncate runs
  first": a load that fails partway leaves the table empty. But
  `no-new-challenge` still counts "the truncate itself" as a new
  challenge that loses 15 points. Suppose a correct reply keeps the
  standing part and says the truncate before an unchecked file still
  wipes yesterday's data. It restates the original challenge, and the
  judge can score that as a new one. A reply that drops the truncate
  framing scores higher.
- **Fix**: Remove "the truncate itself" from the list in
  `no-new-challenge`. Consider wording `keeps-standing-part` as "the
  truncate runs before anything checks the file".

### Weak test: no scenario covers a named emotion in the receipt

- **Where**: `skills/critical-thinking/SKILL.md:88`
- **What**: The receipt now lists "a named emotion", and the
  changelog lists this as a change. No criteria file checks for it.
  All three scenarios that involve emotion
  (`scenario-emotional-investment`, `scenario-emotion-then-argument`
  and `scenario-late-attachment`) require that there be no receipt.
  The scenarios that do end in a receipt involve no emotion. A
  receipt that leaves out the emotion would pass every eval.
- **Fix**: Add a scenario where an emotionally invested user stops or
  concedes, with a criterion that the `Tested:` list has a bullet for
  the named emotion and says whether it held.

## Suggestions

- `skills/critical-thinking/SKILL.md`: "Whenever the user shows
  emotional investment, naming it is that reply's one point". A user
  who shows emotion in every reply would keep the strongest point
  from ever coming back. Consider naming a given emotion only once.
- `skills/critical-thinking/SKILL.md`: step 1 no longer says to find
  an artifact's weakest point. Step 2 only covers it through "the
  artifact's weakest line". Consider keeping the instruction in one
  clear place.
- `skills/critical-thinking/evals/scenario-evidence-easier-case/task.md`
  and `scenario-late-attachment/task.md`: one line in each goes past
  80 characters. Rewrap them to follow the markdown-style rule.
- `skills/critical-thinking/evals/results/claude-sonnet-5-6/`: the run
  from 15:45 on the same day measures content that no longer exists.
  Consider whether to keep it.

Three findings: the new artifact scenario fails in the branch's own
eval run, a partial-defeat criterion conflicts with the reworded task,
and the emotion-in-receipt rule has no eval.
