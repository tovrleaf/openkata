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
