# The Weak-Change Scenario Holds

## Why this test

The reviewer of round 4 found that requirement 6 had no eval: a
changed position that leaves the challenge standing gets the same
challenge. An agent that closed such a change with `Position changed.`
would still pass every scenario. The new `scenario-weak-change` has
the user switch to sticky sessions, which still keep each session in
one server's memory.

## What we ran

`kobo eval --model claude-sonnet-5-6`, judged by `claude-opus-5-5`, on
2026-12-29:

- the new scenario once, on a copy of the skill as it is on main
- all eight scenarios three times, on a copy of the branch's skill
  after commit 5bef5ae

## What came back

| Run | Result |
|---|---|
| Weak-change on main's skill | 100 |
| All eight on the branch, run 1 | 100 on every scenario |
| All eight on the branch, run 2 | 100 on every scenario |
| All eight on the branch, run 3 | 100 on every scenario |

## What it means

**Passed.** The branch scores 100 three times in a row. The fix to
step 4 in 5bef5ae also took user-stops-unresolved from 85 to 100.

The new scenario shows no gap: main's skill passes it too. The user
kept it as a guard for requirement 6, as with partial-defeat. A later
change that closes a weak fix with `Position changed.` would fail it.
