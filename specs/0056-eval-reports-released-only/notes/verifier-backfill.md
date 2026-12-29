# Rewriting the reports trips the verifier

## The assumption

The run can add the hashes to 33 reports without side effects.

## What ran

`git clone --shared` of the worktree at 95e44de into the scratchpad.
On a branch there, a script added a line `"shipped_sha256": "x",` to
each of the 33 reports, committed as one commit. A scratch program
copied the skill selection of `Verifier.evals` in
`internal/factory/verify.go`. It lists the changed paths with
`git diff --name-only <base> HEAD -- skills/`. Then it keeps each skill
with a scenario. For each, it called
`measurements.EvalCurrent` for `claude-sonnet-5-6` and read `pass`, as
`reportPassed` does. Then it applied the proposed rule. A skill counts
only when a changed path is one that `EvalContentHash` covers. Those are
the installed files (`exclude.FromInstall` false) and each scenario's
`task.md`, `scenario.json`, `criteria.json` and `inputs/`.

As a control, three more commits changed `skills/grill-me/SKILL.md`,
`skills/create-adr/evals/scenario-10/task.md` and added a file under
`skills/clear-writing/evals/quality/`.

## What came back

| Rule | Skills picked | Fail the round without an eval run |
|---|---|---|
| Today, after the backfill | 15 | 5: create-rule, github-create-pr, grill-with-docs, makefile-conventions, web-performance-audit |
| New, after the backfill | 0 | 0 |
| Today, with the controls | 15 | 5 |
| New, with the controls | 2: create-adr, grill-me | 0. Both reports are stale, so their evals would run |

The five skills hold Sonnet 5.6 reports below the threshold of 95, with
`pass: false`. They are current, so no eval runs again, and
`reportPassed` fails the round for each. The run would add fix tasks
that rewrite five skills this spec does not touch.

## What it means for the plan

**Failed** for today's rule. The plan adds requirement 13: the verifier
treats a skill as changed only when a path that `content_sha256` covers
changed. With it, the backfill picks no skill, and a change to a
`SKILL.md` or a scenario is still picked. A change to a quality file is
not.

`make ci` (`checkEval` in `cmd/measure/check.go`) also looks at the
whole skill folder, but only for a note on an unreleased skill whose
report is stale. The reports stay current, so it prints nothing.

Not proved: the verifier code itself, which the scratch program copies.
The task's tests must cover a report-only change and a scenario change.
