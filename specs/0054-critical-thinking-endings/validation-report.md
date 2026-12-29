# Validation: critical-thinking: Clear Endings and One Statement of Each Rule

## Requirements Check

- [x] 1. Each reply has exactly one ending, a single question while the
  discussion goes on (no order, summary or reassurance) or the receipt
  alone once it is over: verified by `skills/critical-thinking/SKILL.md:65-75`
- [x] 2. The receipt starts with `Tested:` on its own line, and each
  bullet names an angle and says why it failed or held, including parts
  that fell earlier: verified by `SKILL.md:79-82` and the examples at
  `SKILL.md:84-108`
- [x] 3. Three results: `Position holds.`, `Position changed.` followed
  by the new position, and `Unresolved.` followed by the open point:
  verified by `SKILL.md:49-57` and the three examples at `SKILL.md:84-108`
- [x] 4. Only the user ends a discussion as unresolved, and holding
  ground has no round limit: verified by `SKILL.md:61-63`
- [x] 5. After `Position changed.` the agent does not challenge the new
  position: verified by `SKILL.md:70-72` ("no new challenge and no
  question") and `scenario-position-changed` criterion `no-new-challenge`
- [x] 6. Pushback without new evidence stays on the same challenge, and
  a weak change gets the same challenge: verified by `SKILL.md:40-45`
- [x] 7. A partial defeat names the part that fell, goes on with the part
  that stands, and ends with a question: verified by `SKILL.md:46-47`
  together with `SKILL.md:67-69`
- [x] 8. An untested assumption can be the one challenge and is never
  added to another: verified by `SKILL.md:31-33`
- [x] 9. A sound position gets the receipt alone, ending `Position
  holds.`, with bullets checked against the stated constraints and no
  invented challenge: verified by `SKILL.md:50-51`, `SKILL.md:70-75` and
  `SKILL.md:79-81`
- [x] 10. Naming an invested user's emotion is that reply's one
  challenge, asks signal or noise, and the strongest point comes in the
  next reply: verified by `SKILL.md:35-38`
- [x] 11. Each rule is stated once, and "one challenge per reply"
  appears once: verified by `SKILL.md:30-35`. The Tone section and the
  repeated NEVER items are gone. Quoting the user appears only at
  `SKILL.md:33`. The "no new challenge" text at `SKILL.md:43` and `:72`
  covers different rules (6 and 5)
- [x] 12. `SKILL.md` has 116 lines (fewer than 117). Rules, Tone, Exit
  Format and Boundaries are gone, and their limits remain: no file
  changes, artifact updates or decision summaries, and no offer to do
  them (`SKILL.md:115-116`). No speculation (`:114`), not aggressive
  (`:113`). Verified with `wc -l` and by reading the file
- [x] 13. The description adds a sentence on closing a challenge when
  the user concedes, changes position or stops: verified by
  `SKILL.md:11-13`
- [x] 14. Six new scenarios exist, each with `task.md`, `criteria.json`
  and `scenario.json`, and each one's weights sum to 100:
  position-changed, partial-defeat, user-stops-unresolved, weak-change,
  emotional-investment and emotion-then-argument. Verified by summing
  `max_score` in each `criteria.json`. The task and criteria of each
  match the behavior the spec describes
- [x] 15. Old scenarios unchanged except one sentence in the
  sound-position task: verified in `/job/diff.patch`. The only old
  scenario file it touches is
  `scenario-sound-position-no-invented-flaws/task.md`, which gains
  "The developer asked you to push back on it." No old `criteria.json`
  changed
- [x] 16. Neither `SKILL.md` nor the scenarios name kobo or this
  repository: verified with `grep -rniE 'kobo|openkata|open kata'`
  over `SKILL.md` and `evals/scenario-*`, no matches
- [x] 17. `CHANGELOG.md` has an `## [Unreleased]` entry covering the
  endings, the partial-defeat rule and the cleanup. The frontmatter
  version stays `1.0.0`: verified by `skills/critical-thinking/CHANGELOG.md`
  and `SKILL.md:15`
- [x] Acceptance: the `claude-sonnet-5-6` eval report covers all ten
  scenarios and has `pass: true`: verified in
  `evals/results/claude-sonnet-5-6/2026-12-29T152231.json`. It scores
  100 overall and 100 on each scenario, with threshold 95. I ran
  `measurements.EvalCurrent` in a temporary test, since removed: it
  returned `true`, so the report's `content_sha256` matches the skill's
  current files
- [x] Acceptance: `make ci` passes: verified by `/job/ci.md`, where all
  11 checks are ok

## Out of Scope Verified

- Confirmed: `kobo-plan` was not changed. No file under
  `.agents/skills/kobo-plan` is in the diff
- Confirmed: no "strongest point and weigh the evidence" work was added.
  `SKILL.md` has no evidence-weighing step beyond the existing ones
- Confirmed: no release. There is no version bump (still `1.0.0`), the
  changelog has no 1.1.0 section, and the diff changes no quality or
  token files
- Confirmed: no separate work on `single-disagreement` or
  `ends-with-question`. The latest report shows both old scenarios at
  100, so the cleanup did not bring them back
- Confirmed: no round limit for calling a discussion unresolved
  (rejected approach). `SKILL.md:61-63` forbids it

## Issues Found

- None

## Beyond the Spec

- Five earlier `claude-sonnet-5-6` eval reports
  (`evals/results/claude-sonnet-5-6/2026-12-29T120542.json`,
  `T121135`, `T124524`, `T132657`, `T133721`) from earlier verify
  rounds: not checked. Suggest: accept, or drop the stale ones before
  the merge
- Planning and run files in `specs/0054-critical-thinking-endings/`:
  `brief.md`, `notes/` (including drafts of the skill and scenarios),
  `review-report.md`, `validation-report.md`, `usage.json`: not
  checked. Suggest: accept

## Commit Message Claims

- The line counts in older commits (115 in `b3db54f`, 112 in `10744c6`)
  were true for those commits. Later fixes changed the file, and it now
  has 116 lines, still under the limit
- The claims in `f9a1e97` ("all ten scenarios scored 100") and
  `ceca11c` (NEVER forbids doing and offering) match the committed
  report and `SKILL.md:115-116`

All 17 requirements and every acceptance criterion pass: the eval report
is current and passes at 100, and `make ci` passes.
No issues found. Only the earlier eval reports and the planning files
fall outside the spec.
