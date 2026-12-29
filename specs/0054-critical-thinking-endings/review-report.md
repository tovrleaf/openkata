# Review

## Findings

### Regression: a sound position no longer gets a receipt

- **Where**: `skills/critical-thinking/SKILL.md:72`
- **What**: The old skill said what to do when no flaw exists. The
  agent was to say "I don't see a flaw here" and then use the exit
  format. The new text only says "A sound position is over at once
  ... invent no challenge". It does not say to send the receipt, and
  it does not say which angles go in it when no challenge was raised.
  The committed run
  `evals/results/claude-sonnet-5-6/2026-12-29T120542.json` shows the
  result. `scenario-sound-position-no-invented-flaws` falls from 90
  (claude-sonnet-5-5) to 76 and fails. The agent wrote prose with
  conditions for revisiting the choice, with no receipt and no
  question, so it scored 0 on `uses-exit-format-or-identifies-assumption`
  and on `ends-with-question-or-receipt`. The run's content hash
  matches the skill files now, so it measures this version. The run
  scores 94.4% overall, below the 95% threshold.
- **Fix**: Say plainly that a sound position ends with the receipt and
  `Position holds.`. Say what its bullets list, for example the
  angles checked against the stated constraints.

### Bug: the receipt's "last line" rule contradicts its examples

- **Where**: `skills/critical-thinking/SKILL.md:77`
- **What**: The rule says "The last line is the result." The
  `Position changed.` and `Unresolved.` examples both put a line after
  the result. The new evals require that line: `states-new-position`
  and `states-open-point`. The skill never says what this line must
  hold, so the agent has to guess from the examples. In the committed
  run, `scenario-user-stops-unresolved` scores 85 and fails. After
  `Unresolved.` the agent wrote only that nothing shows the rewrite
  will cut latency. It left out the open point the challenge raised:
  no profile, and the queries run one after another.
- **Fix**: Replace the rule with one that matches the examples. After
  `Position changed.`, state the new position in one line. After
  `Unresolved.`, state the open point of the challenge that still
  stands. `Position holds.` stays the last line.

## Suggestions

- `skills/critical-thinking/evals/scenario-sound-position-no-invented-flaws/criteria.json`:
  `uses-exit-format-or-identifies-assumption` cites "(Rule 1)". The
  Rules section is gone, and the criterion still rewards probing an
  untested assumption, which the new skill counts as a challenge.
  Align the criterion with the new sound-position ending.
- `skills/critical-thinking/SKILL.md`: the old Boundaries section said
  the agent "Does NOT modify files". The new NEVER list only forbids
  *offering* to modify files. The changelog says each rule is now
  stated once, not that this one was dropped. If it still applies,
  keep "Do not modify files" in the list.
- `skills/critical-thinking/SKILL.md`: the "Direct, not aggressive"
  tone line was dropped. It may be worth keeping as a bound on the
  "push back hard" scenarios.
- `skills/critical-thinking/CHANGELOG.md`: the Changed entries could
  name the removed "I don't see a flaw here" phrase, if dropping it
  was intended.

Two findings: the sound-position and unresolved endings are
underspecified, and the committed eval run fails at 94.4%.
