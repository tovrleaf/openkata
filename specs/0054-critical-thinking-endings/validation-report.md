# Validation: critical-thinking: Clear Endings and One Statement of Each Rule

## Requirements Check

- [x] R1 Each reply has one ending: a question while the discussion
  goes on, not an order, summary or reassurance, and the receipt alone
  when it is over: verified by `skills/critical-thinking/SKILL.md:66-73`
- [x] R2 The receipt starts with `Tested:` and lists every angle,
  including parts that fell, each with why it failed or held: verified
  by `SKILL.md:80-83` and the examples at `SKILL.md:85-109`
- [x] R3 Three results: `Position holds.`, `Position changed.` plus
  the new position, `Unresolved.` plus the open point: verified by
  `SKILL.md:49-57` and the examples at `SKILL.md:85-109`
- [x] R4 Only the user ends a discussion as unresolved, with no round
  limit: verified by `SKILL.md:63-64`
- [x] R5 No challenge to the new position after `Position changed.`:
  verified by `SKILL.md:71-73` ("the receipt and nothing else", "no
  new challenge")
- [x] R6 Pushback without new evidence keeps the same challenge, which
  may be sharpened. A changed position that leaves the challenge
  standing gets the same challenge: verified by `SKILL.md:40-45`
- [x] R7 Partial defeat says which part fell, goes on with the rest,
  and ends with a question: verified by `SKILL.md:46-47` with
  `SKILL.md:68-69` (a discussion still going on ends with one question)
- [x] R8 An untested assumption can be the one challenge, never an
  extra: verified by `SKILL.md:31-33`
- [x] R9 A sound position gets the receipt alone, ending `Position
  holds.`, with bullets on the angles checked against the user's
  constraints, and no invented challenge: verified by `SKILL.md:71`,
  `SKILL.md:74-76` and `SKILL.md:80-82`
- [x] R10 Naming the user's emotion is the reply's one challenge, and
  the question asks whether it is signal or noise: verified by
  `SKILL.md:35-38`. That the argument waits for the next reply follows
  from the one-challenge rule at `SKILL.md:30` and `SKILL.md:34-35`.
  The file does not say it in so many words
- [x] R11 Each rule stated once. "One challenge" appears once
  (`SKILL.md:30`), quoting the user once (`SKILL.md:33`). The old
  Tone and NEVER copies are gone (diff of `SKILL.md`). No two rules
  conflict: the old Rules 1, 3, 4 and 5 and Workflow step 5 are
  replaced by steps 2–4 and "Every reply ends one way"
- [x] R12 `SKILL.md` has 116 lines (< 117). The Rules, Tone, Exit
  Format and Boundaries sections are gone. Workflow, Receipt and NEVER
  hold rules: verified by `wc -l` and reading the file
- [x] R13 The description adds the closing sentence: verified by
  `SKILL.md:11-13`
- [x] R14 Four new scenarios, each with `task.md`, `criteria.json`
  and `scenario.json`, weights summing to 100, with the behaviour the
  spec describes: verified by reading
  `evals/scenario-{position-changed,partial-defeat,user-stops-unresolved,weak-change}/`
  and summing `max_score` (100 each). They match the drafts in
  `specs/0054-critical-thinking-endings/notes/draft/` with no
  differences
- [x] R15 Old scenarios unchanged, except one sentence added to the
  sound-position task: verified by the diff. The only old-scenario
  hunk is `evals/scenario-sound-position-no-invented-flaws/task.md`,
  adding "The developer asked you to push back on it." No old
  `criteria.json` is in the diff
- [x] R16 Neither `SKILL.md` nor the scenarios name kobo or this
  repository: verified by
  `grep -rniE 'kobo|openkata|open kata'`, with no matches
- [x] R17 `CHANGELOG.md` has an `## [Unreleased]` entry for the
  endings, the partial-defeat rule and the cleanup. Frontmatter
  `version` stays `1.0.0`: verified by `CHANGELOG.md:3-27` and
  `SKILL.md:15`
- [x] Done when: eval report for `claude-sonnet-5-6` over all eight
  scenarios has `pass: true`: verified by
  `evals/results/claude-sonnet-5-6/2026-12-29T133721.json`
  (`overall_percentage` 100, every scenario 100, threshold 95). It is
  the newest report, and `measurements.EvalCurrent` returns true, so
  its `content_sha256` matches the skill's files now
- [x] Done when: `make ci` passes: verified by `/job/ci.md`, where all
  11 checks are ok

## Out of Scope Verified

- Confirmed: `kobo-plan` was not changed (no hunk under
  `.agents/skills/kobo-plan`)
- Confirmed: the "find the strongest point and weigh the evidence"
  card was not built. The skill has no new rule on evidence weighing
- Confirmed: no release. There is no tag, the version is still 1.0.0,
  and `evals/quality`, `evals/tokens` and `evals/security` are not in
  the diff
- Confirmed: no change aimed at fixing `single-disagreement` or
  `ends-with-question` alone. Their criteria did not change

## Issues Found

- None

## Beyond the Spec

- The old SKILL.md lines "Direct, not aggressive", "Specific, not
  abstract" and "NEVER speculate about future requirements the user
  didn't mention" were dropped, not restated. The spec's cleanup
  (R11, R12) neither asks for nor forbids this. Not checked. Suggest:
  accept, or add to the spec
- Four earlier eval reports in `evals/results/claude-sonnet-5-6/`
  (`2026-12-29T120542`, `121135`, `124524`, `132657`) from earlier
  rounds, beside the final one. Not checked. Suggest: accept
- Planning and run files in `specs/0054-critical-thinking-endings/`:
  `brief.md`, `grilling.md`, `notes/`, `review-report.md`,
  `validation-report.md` and `usage.json`. Not checked. Suggest: accept

## Commit Claims

- The claims match the code. Some earlier claims were superseded
  later: `b3db54f` says 115 lines and `10744c6` says 112. The file now
  has 116 after `5bef5ae`. `a391cbf` changed two task files, and
  `fa939ed` then updated the drafts to match

All 17 requirements and both "Done when" checks pass. No issues found.
The eval report is current, at 100 on all eight scenarios, and `make ci` passes.
