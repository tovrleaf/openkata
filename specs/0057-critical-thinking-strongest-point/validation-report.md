# Validation: critical-thinking: Find the Strongest Point and Weigh the Evidence

## Requirements Check

- [x] R1 Angles checked before a reply and not shown: verified by
  `skills/critical-thinking/SKILL.md:28-33`, which lists the five
  angles and says "without listing them". The receipt lists only
  angles raised, and the sound-position exception is covered:
  `SKILL.md:88-91`
- [x] R2 Raise only the point that would change the decision most,
  one challenge per reply: verified by `SKILL.md:35-39`
- [x] R3 A fallacy is explained in the user's own case: verified by
  `SKILL.md:30` ("a fallacy, explained in the user's own facts").
  The `explains-in-own-case` criterion of
  `evals/scenario-fallacy-own-case/criteria.json` gives no credit
  for naming the fallacy alone
- [x] R4 The challenge quotes the artifact's weakest point: verified
  by `SKILL.md:36-37`
- [x] R5 Evidence is weighed against an easier case. A gap means the
  challenge holds. A condition neither side named is not a gap:
  verified by `SKILL.md:49-52`. A held reply ends with one question
  and no receipt: `SKILL.md:76-78`
- [x] R6 Evidence that proves the claim defeats the challenge at
  once, and the agent invents no flaw: verified by `SKILL.md:59-60`
  and `SKILL.md:82-84`. In the eval report, both guards
  (`scenario-yield-with-exit-format` and
  `scenario-sound-position-no-invented-flaws`) score 100
- [x] R7 Attachment in a later reply is that reply's one challenge,
  with a signal-or-noise question, and the standing challenge
  resumes after it: verified by `SKILL.md:39-43`. If the user stops,
  the standing challenge appears in the receipt through
  `SKILL.md:65-66` and `SKILL.md:88`
- [x] R8 The receipt lists a defeated emotion challenge, with why it
  failed: verified by `SKILL.md:88-91`
- [x] R9 `scenario-partial-defeat/task.md` starts from one challenge
  in two parts, with the same hardware as production, and the
  criteria change only where they named two challenges: verified
  in the diff of `evals/scenario-partial-defeat/`
- [x] R10 The sound-position criterion now says "(step 2)" and the
  context no longer names "Rule 4". No scores change: verified in
  the diff of `scenario-sound-position-no-invented-flaws/criteria.json`
- [x] R11 Each promise in the description has a step in the body.
  Fallacies, assumptions and counterevidence are step 2 angles. Not
  retreating without new information is step 3. No praise is in
  NEVER: verified by `SKILL.md:3-13` against `SKILL.md:28-125`
- [x] R12 Each rule is stated once, and the list of angles is five
  short lines. The file has 125 lines: verified by reading `SKILL.md`
- [x] R13 Neither `SKILL.md` nor the scenarios name kobo or this
  repository: verified by
  `grep -rniE "kobo|openkata|open kata"`, with no matches
- [x] R14 Four new scenarios, each with `task.md`, `criteria.json`
  and `scenario.json`. The weights of each add up to 100. The cases
  match the spec: `pg_ctl stop` and 8 seconds; `inputs/retire-webhook-v1.md`
  with the 7-day logs, the monthly settlement report and the decoys;
  12 engineers, 40 repos and full-repo CI; 200 partner integrations
  and "told my team and our VP". Verified by reading each file and by
  summing `max_score`
- [x] R15 The other old scenarios are unchanged: the diff touches
  only `scenario-partial-defeat` and
  `scenario-sound-position-no-invented-flaws`. Both guards score 100
- [x] R16 `CHANGELOG.md` has an entry under `## [Unreleased]`, and
  the frontmatter `version` is still `"1.1.0"`: verified by
  `skills/critical-thinking/CHANGELOG.md:3-21` and `SKILL.md:15`
- [x] AC The eval report for `claude-sonnet-5-6` covers all fourteen
  scenarios and has `pass: true`, with
  `overall_percentage` 98.57: verified by
  `evals/results/claude-sonnet-5-6/2026-12-29T215340.json`
- [ ] AC `make ci` passes: FAILED: `/job/ci.md` reports the writing
  check failed on
  `specs/0057-critical-thinking-strongest-point/notes/draft/scenario-sound-position-no-invented-flaws/task.md:7`,
  `:13` and `:21` (dashes that join clauses, and a long aside in
  parentheses). The file is a planning copy of the old scenario that
  this branch adds under `notes/draft/`

## Out of Scope Verified

- Confirmed: `Position holds.` still ends the discussion, and no step
  raises the next strongest point (`SKILL.md:58-60`)
- Confirmed: `kobo-plan` was not changed. The diff has no file under
  `.agents/skills/kobo-plan`
- Confirmed: no release was made. The version stays 1.1.0, and the
  diff changes no quality or token files and adds no tag
- Confirmed: no factory gate was changed. The diff touches no code
  under `cmd/` or `internal/`
- Confirmed: the angles are not shown in the reply (`SKILL.md:28`)

## Issues Found

- `make ci` fails on the writing check, in
  `specs/0057-critical-thinking-strongest-point/notes/draft/scenario-sound-position-no-invented-flaws/task.md:7`,
  `:13` and `:21`
- In the committed eval report, `scenario-artifact-weakest-point`
  scores 80. The mean still passes, but the spec's risk test on the
  draft required at least 90 for each scenario. The spec's gate is
  only the mean, so this is not a failed requirement

## Beyond the Spec

- `specs/0057-critical-thinking-strongest-point/brief.md`,
  `grilling.md` and `notes/` (baseline, draft skill, draft scenarios,
  fallacy judge): the planning artifacts. Not checked. Suggest:
  accept, and fix or exclude the draft file that fails the writing
  check

Result: 18 of 19 checks pass. The skill, scenarios, changelog and eval report meet the spec.
`make ci` fails on the writing check, in a planning copy under `notes/draft/`.
