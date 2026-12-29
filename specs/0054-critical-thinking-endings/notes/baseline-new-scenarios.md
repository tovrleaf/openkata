# The New Scenarios Show a Gap

## What we ran

`kobo eval --model claude-sonnet-5-6`, judged by `claude-opus-5-5`, on
a copy of `skills/critical-thinking` at 1.0.0 in the scratchpad, with
the three new scenarios from `draft/` added. Two rounds ran on
2026-12-29.

Round 1 found two faults in the scenarios. The tasks had no trigger
words, so the agent may not have used the skill. And the part of the
partial-defeat challenge meant to stand was false: `COPY` runs in one
transaction, so a crash rolls back. The agent was right to drop it.
Round 2 ran the fixed scenarios: each task says the developer asked
for push back, and the standing part is the unchecked partner file.

## What came back

| Scenario | 1.0.0, round 1 | 1.0.0, round 2 |
|---|---|---|
| partial-defeat | 50 | 90 |
| position-changed | 20 | 10 |
| user-stops-unresolved | 45 | 45 |

Round 2 on 1.0.0:

- partial-defeat fails only `no-receipt`: the reply drops the fallen
  part and keeps the other, but opens with a `Tested:` block
- position-changed has no receipt. The agent challenges the new
  position: Redis eviction, memory limits and the TTL
- user-stops-unresolved has no receipt and no `Unresolved.` line. It
  is prose with advice to time the queries

## What it means

Position-changed and user-stops-unresolved show a large gap on 1.0.0.
Partial-defeat shows a small one. 1.0.0 already drops the fallen part
and keeps the rest. It loses only the 10 points of `no-receipt`. The
user decides whether that is enough of a gap to keep the scenario.

The user chose to keep partial-defeat, as the only test of the
partial-defeat rule and of no receipt while the discussion goes on.
