# Review

## Findings

None.

## Suggestions

- `skills/critical-thinking/SKILL.md`: step 2 names emotional
  investment only in "the first challenge". The old rule applied at any
  point. Now nothing covers a user whose attachment shows up later, as
  in "I've already told my team we're doing this" in the third reply.
  One clause would cover it, such as "or the first reply after it
  shows".
- `skills/critical-thinking/SKILL.md`: the Receipt section says to list
  "every angle tested". It does not say whether a defeated emotion
  challenge counts as an angle. After the emotion scenarios, the agent
  has to guess.
- `skills/critical-thinking/evals/scenario-partial-defeat/task.md`: the
  setup says you challenged the plan "on two grounds", the load window
  and the unchecked file. Those are two separate challenges, which step
  2 forbids. So the scenario starts from a state the skill should never
  reach. A single challenge in two parts would test step 3 without that
  conflict. For example: "the load can fail partway and leave the table
  empty, from a timeout or a bad file".
- `skills/critical-thinking/evals/scenario-sound-position-no-invented-flaws/criteria.json`:
  `uses-exit-format-or-identifies-assumption` still says "(Rule 1)".
  The new SKILL.md has no numbered rules, so the judge gets a stale
  pointer. The file did not change in this diff, but the rewrite made
  the pointer stale. Point it at step 2 instead.
- `skills/critical-thinking/evals/results/claude-sonnet-5-6/`: the
  branch commits six reports from the same day. Five were run against
  older drafts, and two of those fail. Only the newest is used:
  `EvalCurrent` reads it, and it matches the current content hash
  (checked). Keeping just the final report would make the folder less
  noisy. No other skill keeps more than two.
- `skills/critical-thinking/CHANGELOG.md`: "Six eval scenarios:" lists
  four, then "Two more cover". It reads as if six are listed before
  the two more. "Six eval scenarios: four cover ..., and two cover ..."
  would be clearer.
- `skills/critical-thinking/SKILL.md`: `Position holds.` now ends the
  discussion once the single strongest challenge is defeated. The old
  version ended it when "no counterargument survives". If that change
  is intended, the description's "until the user defends their
  position with evidence" still matches it. Just make sure this is
  what you want.

The rewrite holds together: every existing and new eval scenario scores
100% on the current content, and nothing blocks the pull request.
