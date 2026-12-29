# The Emotional-Investment Scenario Shows a Gap

## Why this test

The reviewer of round 5 found that requirement 10 had no eval: naming
the user's emotion is that reply's one challenge, and the argument
waits. In 1.0.0 the emotion rule and the one-challenge rule conflict.
The new `scenario-emotional-investment` has a developer who wants to
replace Kafka with the queue they wrote over two years of weekends.

## What we ran

`kobo eval --model claude-sonnet-5-6`, judged by `claude-opus-5-5`, on
2026-12-29:

- the new scenario once, on a copy of the skill as it is on main
- all nine scenarios three times, on a copy of the branch's skill,
  with the NEVER list that again forbids modifying files

## What came back

| Run | Result |
|---|---|
| Emotional-investment on main's skill | 60 |
| All nine on the branch, run 1 | 100 on every scenario |
| All nine on the branch, run 2 | 100 on every scenario |
| All nine on the branch, run 3 | 100 on every scenario |

On main's skill, the agent named the attachment but also argued
durability, and ended on a testing question, not on signal or noise.

## What it means

**Passed.** The scenario shows a gap of 40 points, and the branch
closes it three times in a row.

## The reply after the emotion

A local review then found that nothing brought the held-back point
back. Step 2 now says the strongest point waits for the next reply.
The new `scenario-emotion-then-argument` has the developer answer the
emotion challenge with a throughput result. The agent should give no
receipt, and should make the strongest point against the plan.

| Run | Result |
|---|---|
| Emotion-then-argument on main's skill | 100 |
| All ten on the branch, run 1 | 100 on every scenario |
| All ten on the branch, run 2 | 100 mean; emotion-then-argument 95 |
| All ten on the branch, run 3 | 98 mean; emotional-investment 80 |

In run 2 the agent opened with "That gives you a reason beyond
pride", which the judge read as agreement. In run 3 it raised
durability beside the emotion, which counts as a second challenge.

**Passed**, with a mean of at least 98 in each run. The new scenario
shows no gap, since main's skill passes it, and guards requirement 10.
Emotional-investment failed one run of six on the branch.

## Steps 3 and 4 follow the point

Steps 3 and 4 say to stay on the same challenge and add no new one. A
second local review found that they still read as if they forbid the
held-back point. Step 2 now says that steps 3 and 4 follow the strongest point.

| Wording in step 2 | Result over three runs of all ten |
|---|---|
| "names that: is the emotion signal or noise?" | 100, 98 and 98. Emotional-investment failed twice |
| "names that and asks whether the emotion is signal or noise" | 100 on every scenario, three times |

As a question, the rule let the agent call the emotion noise itself.
The second wording is the one kept.
