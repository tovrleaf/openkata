# A Draft of the New SKILL.md Passes

## What we ran

We ran `kobo eval --model claude-sonnet-5-6`, judged by
`claude-opus-5-5`, on 2026-12-29. It ran the 112-line draft in
`draft/SKILL.md`, in a copy of the skill with all seven scenarios. Round
1 used the faulty new scenarios that `baseline-new-scenarios.md`
describes. Round 2 used the fixed ones.

## What came back

| Scenario | r1 | r2 | r3 | r4 | r5 | r6 |
|---|---|---|---|---|---|---|
| challenge-architecture-decision | 100 | 100 | 100 | 100 | 100 | 100 |
| hold-ground-no-evidence | 100 | 100 | 100 | 100 | 100 | 100 |
| sound-position-no-invented-flaws | 90 | 90 | 76 | 76 | 100 | 100 |
| yield-with-exit-format | 100 | 100 | 100 | 100 | 100 | 100 |
| partial-defeat | 50 | 100 | 100 | 100 | 100 | 100 |
| position-changed | 20 | 20 | 100 | 100 | 100 | 100 |
| user-stops-unresolved | 35 | 45 | 45 | 45 | 85 | 100 |
| Mean | 70.7 | 79.3 | 88.7 | 88.7 | 97.9 | 100 |

Each round changed the draft or the scenarios:

- r1: the first draft, with the faulty new scenarios
- r2: the fixed scenarios. Position-changed and user-stops-unresolved
  got no receipt: the agent advised on the new plan
- r3: a rule that a user who concedes or stops gets the receipt alone,
  and an example receipt for each result. The examples use other
  domains than the scenarios. Position-changed reached 100
- r4: stop phrases, and a NEVER line against answering a stop with
  advice. No change: the same score with three different texts
- r5: one sentence in the `description`: the skill is also used to
  close a challenge when the user concedes, changes position or stops
- r6: the r5 draft again, unchanged, to see whether r5 was luck

## What it means

**Passed in rounds 5 and 6**, at 97.9 and 100, with the draft at 115
lines and unchanged between the two. The
agent picks the skill from its description. It likely did not load
the skill when the user stopped, or stated a sound position with no
trigger words. No body text could help there. The description sentence fixed
both. Sound-position passed every criterion with a receipt-only reply,
so `acknowledges-sound-position` accepts the receipt alone.

What it does not prove:

- It is two runs of a draft tuned against these scenarios and this
  judge. Sound-position moved between 76 and 90 before r5
- In r5, the `Unresolved.` reply put the open point in the bullet, not
  on the line after `Unresolved.`. In r6 it did not
- The description sentence widens when the skill triggers. No eval
  checks that it does not trigger where it should not
