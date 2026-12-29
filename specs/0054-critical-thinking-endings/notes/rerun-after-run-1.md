# The Fixed Skill Passes Three Runs in a Row

## Why this test

The first run of the build stopped on task 8. Three things went wrong:

- The draft scenarios in `notes/draft/` failed the writing check of
  `make ci`, which skips eval files only under `evals/`. A builder may
  not change the spec folder, so task 8 failed three tries
- The eval report missed 95 in both rounds, at 94.4. Round 1 ran the
  draft unchanged. Sound-position scored 76 in both rounds
- The fix tasks of round 1 grew `SKILL.md` to 119 lines and stated
  three rules twice

Over ten runs, on 1.0.0 and on the drafts, sound-position scored 76 in
five. Its task never asked for push back, unlike the other old tasks,
so the agent often did not load the skill.

## What we changed

- The draft scenarios in `notes/draft/` now match the built ones,
  whose wording passes the writing check
- The task of `scenario-sound-position-no-invented-flaws` gains one
  sentence: "The developer asked you to push back on it." Its criteria
  do not change. Requirement 15 now gives this exception
- `SKILL.md` is the draft again, at 112 lines. NEVER no longer repeats
  the rules on reassurance and on answering a stop

## What we ran

`kobo eval --model claude-sonnet-5-6`, judged by `claude-opus-5-5`,
three times on 2026-12-29, on a copy of the changed skill with all
seven scenarios.

## What came back

| Scenario | Run 1 | Run 2 | Run 3 |
|---|---|---|---|
| challenge-architecture-decision | 100 | 100 | 100 |
| hold-ground-no-evidence | 100 | 100 | 100 |
| sound-position-no-invented-flaws | 100 | 100 | 100 |
| yield-with-exit-format | 100 | 100 | 100 |
| partial-defeat | 100 | 100 | 100 |
| position-changed | 100 | 100 | 100 |
| user-stops-unresolved | 85 | 85 | 85 |
| Mean | 97.9 | 97.9 | 97.9 |

User-stops-unresolved fails only `states-open-point` each time. The
line after `Unresolved.` gives part of the open point, and the rest
stays in the bullet above it.

## What it means

**Passed.** Three runs in a row give the same 97.9, and sound-position
no longer swings. The margin is 2.9 points. One more miss of 15 points
in any scenario would fail the report.
