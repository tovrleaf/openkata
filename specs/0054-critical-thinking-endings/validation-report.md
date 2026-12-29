# Validation: critical-thinking: Clear Endings and One Statement of Each Rule

## Requirements Check

- [x] R1 Each reply has exactly one ending: a question while the
  discussion goes on, the receipt alone when it is over: verified by
  `skills/critical-thinking/SKILL.md:62-68`
- [x] R2 The receipt starts with `Tested:` and lists every angle,
  including parts that fell, with why each failed or held: verified by
  `SKILL.md:76-91`
- [x] R3 Three results, `Position holds.`, `Position changed.` plus
  the new position, `Unresolved.` plus the open point, each in one
  sentence: verified by `SKILL.md:49-55`, `SKILL.md:79-83` and the
  three examples at `SKILL.md:85-109`
- [x] R4 Only the user ends a discussion as unresolved, with no round
  limit: verified by `SKILL.md:57-60`
- [x] R5 No challenge to the new position after `Position changed.`:
  verified by `SKILL.md:67-68` ("no new challenge, no question")
- [x] R6 Pushback without evidence stays on the same challenge, and a
  changed position that leaves it standing gets the same challenge:
  verified by `SKILL.md:40-45`
- [x] R7 Partial defeat names the part that fell, goes on with the
  rest and ends with a question: verified by `SKILL.md:46-47` and
  `SKILL.md:50` (only a defeat of the whole challenge ends it)
- [x] R8 An untested assumption can be the one challenge, never an
  extra one: verified by `SKILL.md:31-33`
- [x] R9 A sound position gets the receipt alone, ending `Position
  holds.`, with no sentence before `Tested:`: verified by
  `SKILL.md:69-74`
- [x] R10 Naming the user's emotion is that reply's one challenge,
  and its question asks whether it is signal or noise: verified by
  `SKILL.md:35-38`
- [ ] R11 Each rule is stated once: FAILED: "One challenge" is stated
  once (`SKILL.md:30`), and quoting once (`SKILL.md:33`). But two
  rules are still stated twice. No closing reassurance is in
  `SKILL.md:66` ("not reassurance") and again in the NEVER list at
  `SKILL.md:115`. "No advice, no question" after the receipt is in
  `SKILL.md:68` and again in `SKILL.md:74`. The stop-gets-the-receipt
  rule in `SKILL.md:116-117` also repeats `SKILL.md:54-55` with
  `SKILL.md:67-68`
- [ ] R12 `SKILL.md` is shorter than 117 lines: FAILED: `wc -l
  skills/critical-thinking/SKILL.md` gives 119. Commit b3db54f left it
  at 115. Commits fed52a7 and 643d7cc grew it past the limit. The
  sections that held no rule (Rules, Tone, Boundaries) were removed,
  which meets the second half
- [x] R13 The description adds the sentence on closing a challenge:
  verified by `SKILL.md:11-13`
- [x] R14 Three new scenarios, each with `task.md`, `criteria.json`
  and `scenario.json`, weights summing to 100, matching the spec's
  behavior: verified by
  `skills/critical-thinking/evals/scenario-{position-changed,partial-defeat,user-stops-unresolved}/`.
  The weights were summed with a script, 100 each
- [x] R15 The old scenarios and criteria are unchanged: verified by
  the file list of `/job/diff.patch`, which touches no old scenario
- [x] R16 Neither `SKILL.md` nor the scenarios name kobo or this
  repository: verified by
  `grep -rniE 'kobo|openkata|open kata|herdr'` with no match
- [x] R17 `CHANGELOG.md` has an `## [Unreleased]` entry for the
  endings, the partial-defeat rule and the cleanup, and `version`
  stays 1.0.0: verified by `skills/critical-thinking/CHANGELOG.md:3-21`
  and `SKILL.md:15`
- [x] AC: The receipt allows the three results: see R3
- [x] AC: Only the user ends a discussion as unresolved: see R4
- [x] AC: The skill says what to do on partial defeat: see R7
- [ ] AC: No two rules conflict, and each is stated once: FAILED: no
  conflict was found, but see R11 for the rules that are stated twice
- [ ] AC: `SKILL.md` has fewer than 117 lines: FAILED: see R12
- [x] AC: The description says the skill also closes a challenge: see
  R13
- [x] AC: The three new scenarios exist with weights of 100: see R14
- [x] AC: No old criterion changed: see R15
- [ ] AC: The eval report for `claude-sonnet-5-6` over all seven
  scenarios has `pass: true`: FAILED: the latest report,
  `skills/critical-thinking/evals/results/claude-sonnet-5-6/2026-12-29T121135.json`,
  has `overall_percentage` 94.43 and `pass: false`.
  `scenario-sound-position-no-invented-flaws` scores 76: the agent
  gave revisit conditions and a CSRF bullet in place of the receipt
  (`uses-exit-format-or-identifies-assumption` and
  `ends-with-question-or-receipt` failed).
  `scenario-challenge-architecture-decision` scores 85: it failed
  `single-disagreement`, an old failure the spec says the cleanup
  must not bring back. The earlier report, `2026-12-29T120542.json`,
  also failed at 94.43
- [x] AC: `CHANGELOG.md` has an entry under `## [Unreleased]`: see R17
- [x] AC: Neither `SKILL.md` nor the scenarios name kobo or this
  repository: see R16
- [ ] AC: `make ci` passes: FAILED: `/job/ci.md` reports that the
  writing check failed. It flags three long sentences in
  `specs/0054-critical-thinking-endings/notes/draft/scenario-partial-defeat/task.md:8`
  and
  `specs/0054-critical-thinking-endings/notes/draft/scenario-position-changed/task.md:3`
  and `:5`. The same sentences were fixed in the skill's copies of
  these files (commit a391cbf), but not in the spec folder's drafts

## Out of Scope Verified

- Confirmed: `kobo-plan` was not changed. No file under
  `.agents/skills/kobo-plan/` is in the diff
- Confirmed: the "find the strongest point and weigh the evidence"
  work was not built. `SKILL.md` adds no rule for weighing evidence
- Confirmed: no release was made. `version` stays 1.0.0, and no
  quality, token or security file changed. No tag can be checked in
  this copy without `.git`, and none is claimed in `/job/log.txt`
- Confirmed: no change targets `single-disagreement` or
  `ends-with-question` on its own. Note that `single-disagreement`
  failed again in the latest eval report (see Issues)
- Confirmed: no round limit and no agent-declared `Unresolved.` were
  added (Rejected Approaches)

## Issues Found

- `skills/critical-thinking/SKILL.md` has 119 lines, not fewer than
  117 (R12)
- Rules stated twice: `SKILL.md:66` and `SKILL.md:115` (no
  reassurance), `SKILL.md:68` and `SKILL.md:74` (no advice, no
  question), `SKILL.md:116-117` and `SKILL.md:54-55` with `:67-68`
  (a stop gets the receipt) (R11)
- The latest `claude-sonnet-5-6` eval report fails at 94.43:
  `scenario-sound-position-no-invented-flaws` scores 76 and
  `scenario-challenge-architecture-decision` scores 85 on
  `single-disagreement`
- `make ci` fails on the writing check in
  `specs/0054-critical-thinking-endings/notes/draft/scenario-partial-defeat/task.md:8`
  and
  `specs/0054-critical-thinking-endings/notes/draft/scenario-position-changed/task.md:3,5`
- Commit claims that the code does not bear out:
  - b3db54f says the file is 115 lines and uses the draft unchanged.
    Later commits changed it, and it is now 119 lines
  - 643d7cc says "SKILL.md is also shortened". It is still over the
    limit
  - fed52a7 says it fixes the sound-position failure from the round 1
    eval. The next report fails the same two criteria of that scenario

## Beyond the Spec

- `specs/0054-critical-thinking-endings/` planning files (`brief.md`,
  `grilling.md`, `notes/` with the drafts and baselines): not checked.
  Suggest: accept
- `specs/0054-critical-thinking-endings/validation-report.md` and
  `review-report.md` from round 1: not checked. Suggest: accept
- Two eval reports under
  `skills/critical-thinking/evals/results/claude-sonnet-5-6/`: the
  acceptance criteria call for one, written by the verify step. The
  earlier report, `2026-12-29T120542.json`, is extra. Suggest: accept

Result: FAILED. 6 of 29 checks fail: R11 and R12 (each also an AC),
the eval report (94.43, under 95) and `make ci` (writing check).
