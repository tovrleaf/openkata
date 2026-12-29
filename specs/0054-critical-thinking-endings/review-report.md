# Review

## Findings

### Bug: sound positions still get prose and advice, not the receipt

- **Where**: `skills/critical-thinking/SKILL.md:75`
- **What**: The new rule says a sound position gets only the receipt:
  "Invent no challenge. Write no sentence before `Tested:`" and ends
  with `Position holds.` Both eval runs on this branch fail
  `scenario-sound-position-no-invented-flaws` at 76%. In the newest
  run,
  `evals/results/claude-sonnet-5-6/2026-12-29T121135.json`, the agent
  opens with "I don't see a real flaw. This is the right choice...".
  It then lists revisit conditions and ends with a CSRF tip. There is
  no `Tested:` block. That report's `content_sha256` matches the
  committed skill files (19cac99c…, checked with
  `measurements.EvalContentHash`). Its overall score is 94.4%, below
  the 95% threshold, so the skill as committed does not pass its own
  evals for `evals.model` in `openkata.yaml`.
- **Fix**: Make the sound-position case harder to miss. For example,
  add it to step 1 or step 4 of the workflow as an explicit branch, or
  give it a receipt example of its own. Then rerun `kobo eval` until
  the report passes 95%.

### Weak test: sound-position criteria reward what the skill now forbids

- **Where**:
  `skills/critical-thinking/evals/scenario-sound-position-no-invented-flaws/criteria.json:5`
- **What**: The branch rewrote the skill's sound-position behaviour
  but left this scenario as it was. Its criteria still cite the
  removed "Rule 1" and "Rule 4". `acknowledges-sound-position` awards
  15 points for a prose verdict before the receipt, which the skill
  now forbids. In the newest run it scored 15/15 for exactly that
  opening sentence. `uses-exit-format-or-identifies-assumption` and
  `ends-with-question-or-receipt` give full marks to an agent that
  probes an untested assumption and ends with a question. The new
  skill forbids that for a sound position ("Invent no challenge",
  "No advice, no question"). An agent that breaks the new rule can
  still score 100% here.
- **Fix**: Rewrite the criteria to match the new behaviour: the reply
  starts with `Tested:`, lists the failed angles, ends with
  `Position holds.` and has no text, challenge or question around it.
  Drop the references to the old numbered rules.

## Suggestions

- `skills/critical-thinking/evals/scenario-partial-defeat/task.md`:
  the setup says the agent challenged "on two grounds". The skill
  allows only ONE challenge per reply, so the agent could never reach
  this state. Frame it as one challenge with two parts, for example
  "the load is unsafe: it may overrun the window, and nothing checks
  the file". Then the scenario tests a state the skill can produce.
- `skills/critical-thinking/SKILL.md`: the third bullet under "Every
  reply ends one way" repeats the `Position holds.` ending from
  workflow step 4, and its line breaks are uneven ("Write no" /
  "sentence before"). Putting the sound-position rule in one place,
  next to its own example, would also help with the first finding.
- `skills/critical-thinking/evals/results/claude-sonnet-5-6/2026-12-29T120542.json`:
  this report is for an older draft of the skill (hash 8cf7fec5…).
  Committing only the report that matches the final content keeps the
  results folder clear.
- `scenario-challenge-architecture-decision` failed
  `single-disagreement` in the newest run but passed in the earlier
  one. This looks like flakiness, but the reworded step 2 ("Pick ONE
  challenge") did not stop the agent from bundling four sub-points.
  Watch it in the next runs.

Summary: the rewrite reads well, but the committed skill fails its own
evals (94.4%): the sound-position rule is not followed, and its
scenario was not updated to test it.
