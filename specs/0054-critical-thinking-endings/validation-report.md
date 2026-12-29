# Validation: critical-thinking: Clear Endings and One Statement of Each Rule

## Requirements Check

- [x] 1. Each reply has exactly one ending (one question while the
  discussion goes on; the receipt alone when it is over): verified by
  `skills/critical-thinking/SKILL.md:64-71`
- [x] 2. Receipt starts with `Tested:`, each bullet names an angle and
  why it failed or held, every angle listed, including parts that fell:
  verified by `SKILL.md:77-87`
- [ ] 3. Three results, each with its follow-on line: FAILED. The
  three results are defined (`SKILL.md:49-55`, examples at
  `SKILL.md:89-105`), but no text says the new position or the open
  point follows on the next line, in one sentence. Only the examples
  show it. `SKILL.md:78-79` says "The last line is the result", which
  contradicts the `Position changed.` and `Unresolved.` forms, where the
  last line is the new position or the open point. The committed eval
  report shows the effect: `scenario-user-stops-unresolved` lost
  `states-open-point` (0/15) because the line after `Unresolved.` did
  not state the open point
  (`evals/results/claude-sonnet-5-6/2026-12-29T120542.json`)
- [x] 4. Only the user ends a discussion as unresolved; no round limit:
  verified by `SKILL.md:61-62`
- [x] 5. No challenge to the new position after `Position changed.`:
  verified by `SKILL.md:69-71` ("no new challenge and no question");
  scenario-position-changed scored 100
- [x] 6. Pushback without evidence: stay on the same challenge, sharpen,
  add none; a changed position that leaves the challenge standing gets
  the same challenge: verified by `SKILL.md:40-45`
- [x] 7. Partial defeat: say which part fell, go on with the rest, end
  with a question: verified by `SKILL.md:46-47` with `SKILL.md:66-68`;
  scenario-partial-defeat scored 100
- [x] 8. An untested assumption can be the one challenge, never an
  extra: verified by `SKILL.md:31-33`
- [ ] 9. Constraints settle the choice → receipt alone, `Position
  holds.`, no sentence before `Tested:`, bullets give the angles that
  failed against the stated constraints: FAILED. `SKILL.md:72-73` says
  only "invent no challenge". It does not give the condition "no
  assumption they leave untested matters", does not say the bullets
  give the angles that failed against the stated constraints, and ties
  the case to the receipt only through "over at once". In the
  committed eval run, the agent opened with "I don't see a flaw in your
  reasoning", wrote prose and ended without a receipt or a question:
  `scenario-sound-position-no-invented-flaws` scored 76, failing
  `uses-exit-format-or-identifies-assumption` and
  `ends-with-question-or-receipt`
- [x] 10. Emotional investment: naming it is the one challenge, the
  question asks signal or noise: verified by `SKILL.md:35-38`. "The
  argument waits for the next reply" is implied by "this reply's
  challenge", not stated
- [x] 11. Each rule stated once; "one challenge per reply" once:
  verified by reading `SKILL.md`. One challenge appears at
  `SKILL.md:30`; quoting the user appears once at `SKILL.md:33`. The
  Rules, Tone and Boundaries sections are gone
- [x] 12. `SKILL.md` shorter than 117 lines, sections kept only where
  they hold a rule: verified by `wc -l` (115 lines); sections are
  Workflow, Every reply ends one way, Receipt, NEVER
- [x] 13. Description adds the closing sentence: verified by
  `SKILL.md:11-13`
- [x] 14. Three new scenarios with `task.md`, `criteria.json`,
  `scenario.json`, weights summing to 100: verified by summing
  `max_score` in each `criteria.json` (100, 100, 100); task content
  matches each described case
- [x] 15. Old scenarios and criteria unchanged: verified by
  `/job/diff.patch`, which touches no old scenario file
- [x] 16. Neither `SKILL.md` nor the scenarios name kobo or this
  repository: verified by
  `grep -rniE 'kobo|openkata|open kata|github.com'` (no match)
- [x] 17. `CHANGELOG.md` entry under `## [Unreleased]`, version stays
  1.0.0: verified by `skills/critical-thinking/CHANGELOG.md:3-18` and
  `SKILL.md:15`
- [ ] Acceptance: the eval report for `claude-sonnet-5-6` over all
  seven scenarios has `pass: true`: FAILED. The committed report
  `skills/critical-thinking/evals/results/claude-sonnet-5-6/2026-12-29T120542.json`
  has `overall_percentage` 94.43 and `pass: false`. Failing scenarios:
  `scenario-sound-position-no-invented-flaws` 76 (see requirement 9)
  and `scenario-user-stops-unresolved` 85 (see requirement 3)
- [ ] Acceptance: `make ci` passes: FAILED. `/job/ci.md` reports the
  `writing` check failed on three sentences:
  `specs/0054-critical-thinking-endings/notes/draft/scenario-partial-defeat/task.md:8`
  (36 words, 3 clauses),
  `specs/0054-critical-thinking-endings/notes/draft/scenario-position-changed/task.md:3`
  (26 words) and `.../scenario-position-changed/task.md:5` (26 words)

## Out of Scope Verified

- Confirmed: `kobo-plan` was not changed (no file under
  `.agents/skills/kobo-plan` in the diff)
- Confirmed: no "strongest point and weigh the evidence" work was built
- Confirmed: no release; `version` is still `1.0.0`, no tag, and no
  quality or token files changed (`evals/quality`, `evals/tokens` are
  not in the diff)
- Confirmed: no change aimed at `single-disagreement` or
  `ends-with-question` beyond the cleanup; no old criterion changed

## Issues Found

- Eval report fails the threshold: 94.43 < 95,
  `evals/results/claude-sonnet-5-6/2026-12-29T120542.json`
- `make ci` fails the `writing` check on the draft scenario notes
  (`notes/draft/scenario-partial-defeat/task.md:8`,
  `notes/draft/scenario-position-changed/task.md:3`,
  `notes/draft/scenario-position-changed/task.md:5`). The same
  sentences are in the shipped `skills/critical-thinking/evals/`
  copies, which the check did not flag
- `SKILL.md:78-79` "The last line is the result" contradicts the
  two-line `Position changed.` and `Unresolved.` endings
- `SKILL.md:72-73` gives the sound-position case without the receipt
  shape it needs; the eval run answered in prose
- Commit `b3db54f` claims "the text is the draft in
  notes/draft/SKILL.md, with no changes": confirmed by `diff`. Commit
  `f786d85` claims the scenarios are copied unchanged from the drafts:
  confirmed by `diff -r`. The draft-skill note's passing runs (97.9 and
  100) did not repeat in the committed run

## Beyond the Spec

- `specs/0054-critical-thinking-endings/brief.md`, `grilling.md`,
  `notes/*.md` and `notes/draft/**`: planning artifacts, not checked.
  The draft scenario copies cause the `make ci` failure. Suggest:
  accept, after fixing or excluding the flagged sentences

Result: 15 of 17 requirements met; requirements 3 and 9 fail, and so
do the eval-report and `make ci` acceptance criteria.
Fix the receipt and sound-position wording, rerun the evals, and fix
the three flagged sentences.
