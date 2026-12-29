# Validation: critical-thinking: Clear Endings and One Statement of Each Rule

## Requirements Check

- [x] R1 Each reply has exactly one ending: one question while the
      discussion goes on, not an order, summary or reassurance; the
      receipt and nothing else when it is over: verified by
      `skills/critical-thinking/SKILL.md:64-71`
- [x] R2 The receipt starts with `Tested:`, each bullet names an angle
      and why it failed or held, and every angle is listed, including
      parts that fell: verified by `SKILL.md:77-87`
- [x] R3 The last line is one of `Position holds.`, `Position
      changed.` with the new position in one sentence, or
      `Unresolved.` with the open point in one sentence: verified by
      `SKILL.md:49-55` and the three examples at `SKILL.md:81-105`.
      The one-sentence follow-on line is shown only by example (see
      Issues Found)
- [x] R4 Only the user ends a discussion as unresolved, with no round
      limit: verified by `SKILL.md:61-62`
- [x] R5 After `Position changed.` the agent does not challenge the
      new position: verified by `SKILL.md:69-71` ("no new challenge
      and no question") and the `no-new-challenge` criterion of
      `scenario-position-changed`
- [x] R6 Pushback without new evidence keeps the same challenge, may
      sharpen it, adds none; a changed position that leaves the
      challenge standing is pushback: verified by `SKILL.md:40-45`
- [x] R7 Partial defeat: say which part fell, go on with the part that
      stands, end with a question: verified by `SKILL.md:46-47` with
      `SKILL.md:49-51` (only a defeat of the whole challenge ends the
      discussion) and `SKILL.md:66`
- [x] R8 An untested assumption can be the one challenge, never an
      extra: verified by `SKILL.md:31-33`
- [x] R9 Constraints settle the choice: no invented challenge, the
      receipt alone ending `Position holds.`, nothing before
      `Tested:`: verified by `SKILL.md:50-51`, `SKILL.md:69` and
      `SKILL.md:72-73`. The text does not say in so many words that
      the bullets are the angles that failed against the stated
      constraints, nor the "no untested assumption matters" condition;
      `SKILL.md:78` (each bullet says why the angle failed) and
      `SKILL.md:31-33` cover them in substance. The
      sound-position scenario scores 100 in the committed report
- [x] R10 Naming emotional investment is the reply's one challenge,
      and its question asks signal or noise: verified by
      `SKILL.md:35-38`
- [x] R11 Each rule is stated once; "one challenge per reply" appears
      once: verified by reading `SKILL.md`. One challenge is stated
      at `SKILL.md:30`; quoting at `SKILL.md:33`; the question ending
      at `SKILL.md:66`; the receipt-only ending at `SKILL.md:69`. The
      Tone section and the repeated NEVER items of 1.0.0 are gone
      (`/job/diff.patch`)
- [x] R12 `SKILL.md` is shorter than 117 lines and keeps sections only
      where they hold a rule: `wc -l` gives 112; sections are
      Workflow, Every reply ends one way, Receipt, NEVER. Rules, Tone,
      Exit Format and Boundaries were removed
- [x] R13 The description adds the closing sentence: verified by
      `SKILL.md:11-13`
- [x] R14 Three new scenarios with `task.md`, `criteria.json` and
      `scenario.json`, weights summing to 100, matching the described
      behavior: verified in `skills/critical-thinking/evals/` for
      `scenario-position-changed`, `scenario-partial-defeat` and
      `scenario-user-stops-unresolved` (each sums to 100; files match
      `notes/draft/` byte for byte)
- [x] R15 Old scenarios unchanged except the sound-position task,
      which gains exactly "The developer asked you to push back on
      it.": verified by `/job/diff.patch`, whose only change under the
      four old scenarios is that line in
      `evals/scenario-sound-position-no-invented-flaws/task.md:17`.
      No criteria file of an old scenario is in the diff
- [x] R16 Neither `SKILL.md` nor the scenarios name kobo or this
      repository: `grep -rniE 'kobo|openkata|open kata'` over them
      finds nothing
- [x] R17 `CHANGELOG.md` has an `## [Unreleased]` entry for the new
      endings, the partial-defeat rule and the cleanup; the version
      stays 1.0.0: verified by `skills/critical-thinking/CHANGELOG.md:3-22`
      and `SKILL.md:15`
- [x] AC: The eval report for `claude-sonnet-5-6` over all seven
      scenarios has `pass: true`: verified by
      `evals/results/claude-sonnet-5-6/2026-12-29T124524.json`
      (agent `claude-sonnet-5-6`, judge `claude-opus-5-5`, seven
      scenarios, 97.86, `pass: true`). It was committed by the run's
      verify step (365fdb3), after the last change to the skill;
      `make ci` reports `measurements ok`
- [x] AC: `make ci` passes: verified by `/job/ci.md`, every check ok

## Out of Scope Verified

- Confirmed: `kobo-plan` was not changed; no file under
  `.agents/skills/kobo-plan` is in the diff
- Confirmed: the "strongest point and weigh the evidence" card was not
  built; `SKILL.md` has no such rule
- Confirmed: no release was made: `version` is still 1.0.0, there is
  no tag, and no file under `evals/quality/` or `evals/tokens/` is in
  the diff
- Confirmed: no work aimed at `single-disagreement` or
  `ends-with-question` beyond the cleanup; their scenarios are
  unchanged, and both pass in the committed report

## Issues Found

- `skills/critical-thinking/SKILL.md:78-79` says "The last line is the
  result", but for `Position changed.` and `Unresolved.` the examples
  at `SKILL.md:94-95` and `SKILL.md:103-104` put one more line after
  the result. The text never states that a one-sentence new position or
  open point follows. The spec's R3 is met only through the examples
- In the committed report, `scenario-user-stops-unresolved` scores 85.
  It fails `states-open-point`: the line after `Unresolved.` gives only
  part of the open point (`notes/rerun-after-run-1.md` records this for
  three runs). The report passes on the mean, so no requirement fails.
  This is the R3 gap above showing in behavior
- `skills/critical-thinking/CHANGELOG.md:18-19` says "the line after
  `Unresolved.` restates the open point". That text came with commit
  fed52a7, and the reset in 10744c6 removed it from `SKILL.md`, so no
  sentence in `SKILL.md` says it now. Only the example shows it
- Commit claims checked against the code: b3db54f ("115 lines") and
  the `SKILL.md` changes in fed52a7 and 643d7cc were undone by 10744c6.
  The claims of 10744c6 hold: `SKILL.md` matches
  `notes/draft/SKILL.md`, has 112 lines, and the sound-position task
  gains one sentence with its criteria unchanged

## Beyond the Spec

- `specs/0054-critical-thinking-endings/` planning files (`brief.md`,
  `notes/*`, `notes/draft/*`, `spec.md` edits): not checked. Suggest:
  accept
- `specs/0054-critical-thinking-endings/usage.json`,
  `review-report.md` and `validation-report.md` from earlier rounds:
  not checked. Suggest: accept
- Two older eval reports,
  `evals/results/claude-sonnet-5-6/2026-12-29T120542.json` and
  `2026-12-29T121135.json`, from the first run's failed rounds: not
  checked. Suggest: accept, or drop them if only the passing report
  should be kept

Result: all 17 requirements and every acceptance criterion pass. The
eval report passes at 97.86 and `make ci` passes.
Minor issues: the follow-on line after the result is shown only by
example, and one changelog line claims text that `SKILL.md` no longer has.
