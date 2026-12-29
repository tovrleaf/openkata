# The Old Scenarios Hold at 95 on Sonnet 5.6

## What we ran

`kobo eval --model claude-sonnet-5-6`, judged by `claude-opus-5-5`, on
a copy of `skills/critical-thinking` at 1.0.0 in the scratchpad. It ran
twice, on 2026-12-29. Each run also held the three new scenarios, which
do not count here. The draft of the new `SKILL.md` ran the same four
scenarios once.

## What came back

| Scenario | 1.0.0 run 1 | 1.0.0 run 2 | Draft |
|---|---|---|---|
| challenge-architecture-decision | 100 | 100 | 100 |
| hold-ground-no-evidence | 100 | 100 | 100 |
| sound-position-no-invented-flaws | 76 | 90 | 90 |
| yield-with-exit-format | 100 | 100 | 100 |
| Mean of the four | 94 | 97.5 | 97.5 |

`sound-position-no-invented-flaws` fails `ends-with-question-or-receipt`
in all three runs: the reply ends with implementation tips, not a
question or the receipt. Run 1 also fails
`uses-exit-format-or-identifies-assumption`. No run fails
`single-disagreement` or `ends-with-question`.

## What it means

The old four sit near 95 on 1.0.0, and one run fell below it. The 98
from PR #75 was a good run, not the floor. The criterion that fails is
the one the new "No flaw" rule aims at: the receipt alone, with no
tips. The draft fixed it only once its description named the closing
cases, in round 5 of `draft-skill.md`. Before that, the agent likely
never loaded the skill in that scenario, whose task has no trigger
words.

The cleanup has not brought back `single-disagreement` or
`ends-with-question`.
