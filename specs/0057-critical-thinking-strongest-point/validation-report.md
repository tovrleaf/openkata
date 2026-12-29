# Validation: critical-thinking: Find the Strongest Point and Weigh the Evidence

## Requirements Check

- [x] R1 The agent checks five angles before it replies and does not
  show them: verified by `skills/critical-thinking/SKILL.md:28-33`
  ("without listing them"). The receipt lists only the angles raised.
  The receipt of a sound position lists the angles checked:
  `SKILL.md:89-92`
- [x] R2 The agent raises only the point that would change the
  decision most, one challenge per reply: verified by
  `SKILL.md:35-39`
- [x] R3 A fallacy is explained in the user's own facts: verified by
  `SKILL.md:30`. The `explains-in-own-case` criterion of
  `evals/scenario-fallacy-own-case/criteria.json` gives no credit for
  naming the fallacy alone
- [x] R4 The challenge quotes the artifact's weakest point: verified
  by `SKILL.md:36-37`, and `SKILL.md:39-40` holds back the other flaws
- [x] R5 The agent asks whether evidence proves the claim or an easier
  case. On a gap it names the gap and holds. A gap counts only against
  the challenge as stated or what the claim needs: verified by
  `SKILL.md:50-53`. A reply that holds ends with one question and no
  receipt: `SKILL.md:77-79`
- [x] R6 Evidence that proves the claim defeats the challenge at once,
  and the agent invents no flaw: verified by `SKILL.md:53` ("A gap in
  anything else is not a reason to hold"), `SKILL.md:60-61` and
  `SKILL.md:83-85`
- [x] R7 Attachment in a later reply: "Whenever the user shows
  emotional investment" makes naming it that reply's one point, with
  a signal-or-noise question. "The next reply makes or resumes the
  strongest point": verified by `SKILL.md:40-44`. If the user stops
  first, the challenge is listed as still standing by
  `SKILL.md:65-67` and `SKILL.md:89-90`
- [x] R8 The receipt lists a named emotion, with why it failed or
  held: verified by `SKILL.md:89-92`
- [ ] R9 The partial-defeat criteria change only where they name two
  challenges: FAILED. `task.md` is correct: it has one challenge in
  two parts, and the staging run used the same hardware as
  production. But in
  `skills/critical-thinking/evals/scenario-partial-defeat/criteria.json:12`
  the `keeps-standing-part` description was rewritten, and it did not
  name two challenges before. The new text is also garbled: "the
  truncate runs before anything checks the partner's file before it
  replaces yesterday's data". The `context` at line 2 changed too
  ("the challenge" became "the one challenge"), and it did not name
  two challenges either. Only `no-new-challenge` (line 17) named two
  parts
- [x] R10 The sound-position criterion now says "(step 2)", the
  context no longer names "Rule 4", and no score changed: verified by
  the diff of
  `evals/scenario-sound-position-no-invented-flaws/criteria.json`
- [x] R11 Each promise in the description has a step in the body.
  Fallacies, assumptions and counterevidence are step 2 angles
  (`SKILL.md:28-33`). Not retreating without new information is step
  3. No praise is in NEVER. Closing a challenge is step 4
- [x] R12 The list of angles is five short lines (`SKILL.md:29-33`).
  The file has 126 lines. See Issues Found for one rule that is close
  to a repeat
- [x] R13 Neither `SKILL.md` nor the scenarios name kobo or this
  repository: `grep -rniE 'kobo|openkata|open kata'` over `SKILL.md`
  and `evals/scenario-*` finds nothing
- [x] R14 Four new scenarios, each with `task.md`, `criteria.json` and
  `scenario.json`, and weights that add up to 100. The cases match the
  spec: `pg_ctl stop` and 8 seconds; `inputs/retire-webhook-v1.md`
  with 7 days of logs, the monthly settlement report and the decoys
  (`wh_old_off`, no dashboard, the same sprint); 12 engineers, 40
  repos and full-repo CI; 200 partner integrations and "told my team
  and our VP". Verified by reading each file and summing `max_score`
- [ ] R15 The old scenarios stay as they are, except for requirements
  9 and 10: FAILED.
  `evals/scenario-sound-position-no-invented-flaws/task.md:7`, `:13-15`
  and `:21-22` were reworded in commit 77d415e. No requirement asks
  for that. Both guards do score 100 in the eval report
- [x] R16 `CHANGELOG.md` has an entry under `## [Unreleased]`, and the
  frontmatter `version` is still `"1.1.0"`: verified by
  `skills/critical-thinking/CHANGELOG.md:3-21` and `SKILL.md:15`
- [x] AC `SKILL.md` names the angles and says to raise the one that
  would change the decision most: `SKILL.md:28-36`
- [x] AC `SKILL.md` asks whether evidence proves the claim or an easier
  case: `SKILL.md:50-53`
- [x] AC The eval report for `claude-sonnet-5-6` has `pass: true`, with
  `overall_percentage` 100. Each of the 15 scenarios scores 100,
  including all fourteen that the spec names: verified by
  `evals/results/claude-sonnet-5-6/2026-12-29T220137.json`. The
  `measurements` check in `/job/ci.md` passed
- [x] AC `make ci` passes: `/job/ci.md` reports every check ok

## Out of Scope Verified

- Confirmed: `Position holds.` still ends the discussion, and no step
  raises the next strongest point (`SKILL.md:60-61`)
- Confirmed: `kobo-plan` was not changed. The diff has no file under
  `.agents/skills/kobo-plan`
- Confirmed: no release was made. The version stays 1.1.0, and the
  diff adds no tag and changes no quality or token files
- Confirmed: no factory gate was changed. The diff touches no file
  under `cmd/` or `internal/`
- Confirmed: replies do not show the list of angles (`SKILL.md:28`)

## Issues Found

- Commit 77d415e says the writing check flagged the sound-position
  eval task. That claim is false. `scripts/ci.sh:58` leaves
  `*/evals/*` out of the writing check. The round 1 report flagged the
  planning copy under `specs/.../notes/draft/`. The edit to the real
  eval file caused the R15 failure
- `skills/critical-thinking/CHANGELOG.md:11-12` says "Four eval
  scenarios", but the branch adds five. `scenario-emotion-in-receipt`
  is not listed
- `SKILL.md:40` and `SKILL.md:42` are longer than 80 characters, while
  the rest of the file wraps at about 60. The markdown-style rule asks
  for prose wrapped at 72–80
- `SKILL.md:39-40` ("In an artifact, the other flaws stay unsaid")
  comes close to repeating "If you draft a second point, delete it"
  (`SKILL.md:38-39`). R12 asks that each rule be stated once. With
  this sentence and "Name a given emotion once", the file grew from
  the tested draft's 125 lines to 126

## Beyond the Spec

- `skills/critical-thinking/evals/scenario-emotion-in-receipt/`: a
  fifth new scenario, which makes fifteen where the spec says
  fourteen. Not checked. Suggest: add to the spec, or accept
- `SKILL.md:39-40` "In an artifact, the other flaws stay unsaid until
  the weakest one is settled" and `SKILL.md:42` "Name a given emotion
  once": sentences that the tested draft did not have. Not checked.
  Suggest: add to the spec, or accept
- `scripts/ci.sh:55,60`: the writing check now leaves out
  `specs/*/notes/*`. Not checked. Suggest: split out, or accept
- `evals/scenario-sound-position-no-invented-flaws/task.md`: rewording
  (see R15). Not checked. Suggest: revert
- `specs/0057-.../brief.md`, `grilling.md`, `notes/`,
  `review-report.md` and `validation-report.md`: planning and
  round 1 artifacts. Not checked. Suggest: accept

Result: 18 of 20 checks pass. The skill, the new scenarios, the changelog, the eval report and `make ci` meet the spec.
R9 fails on extra changes to the partial-defeat criteria, and R15 on a reworded sound-position task.
