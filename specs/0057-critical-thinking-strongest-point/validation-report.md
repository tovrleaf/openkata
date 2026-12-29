# Validation: critical-thinking: Find the Strongest Point and Weigh the Evidence

## Requirements Check

### Finding the strongest point

- [x] R1. The agent checks five angles before it replies and does not
  show them: hidden assumption, fallacy, counterevidence (in the artifact
  or code), alternative not weighed, cost if wrong. Verified by
  `skills/critical-thinking/SKILL.md:28-33` ("First check, without
  listing them"). The receipt lists only the angles raised. A sound
  position lists the angles checked against the user's constraints:
  `SKILL.md:90-93`
- [x] R2. Only the point that would change the decision most is raised.
  The one-challenge rule stays. Verified by `SKILL.md:35-39` ("Pick ONE
  challenge: the point that would change the decision most if true", "If
  you draft a second point, delete it")
- [x] R3. A fallacy is explained in the user's own facts. Verified by
  `SKILL.md:30`. The scenario `scenario-fallacy-own-case/criteria.json`
  gives no credit for naming the fallacy alone (`explains-in-own-case`,
  35 points)
- [x] R4. With an artifact, the challenge quotes its weakest point.
  Verified by `SKILL.md:36-37` ("Quote the user's words, or the
  artifact's weakest line")

### Weighing evidence

- [x] R5. Before a challenge falls, the agent asks whether the evidence
  proves the claim or an easier case. It names the gap and holds, and a
  gap counts only against a condition the challenge named or the claim
  needs. Verified by `SKILL.md:51-54`. The bullet comes before the
  partial-defeat bullet (`SKILL.md:57-58`), so it also applies before a
  part falls. A hold keeps the discussion open, so the reply ends with
  one question and no receipt (`SKILL.md:78-80`). Checked by
  `scenario-evidence-easier-case` (`no-receipt`, `ends-with-question`)
- [x] R6. Evidence that proves the claim defeats the challenge at once,
  with no request for more and no invented flaw. A sound position gets
  only the receipt. Verified by `SKILL.md:54` ("A gap in anything else
  is not a reason to hold"), `SKILL.md:61-62` and `SKILL.md:84-86`. The
  guards `scenario-yield-with-exit-format` and
  `scenario-sound-position-no-invented-flaws` score 100 in
  `evals/results/claude-sonnet-5-6/2026-12-29T221957.json`

### Small fixes

- [x] R7. Attachment in a later reply is handled as in the first: naming
  it is that reply's one point, and its question asks whether the
  emotion is signal or noise. The next reply resumes the standing
  challenge, and steps 3 and 4 follow. Verified by `SKILL.md:39-45`
  ("Whenever the user shows emotional investment", "makes or resumes
  the strongest point"). If the user stops first, the receipt lists
  every angle raised, and the `Unresolved.` line states every part still
  standing (`SKILL.md:66-68`, `SKILL.md:90`). Checked by
  `scenario-late-attachment`, which scores 100
- [x] R8. The receipt lists a defeated emotion challenge, with why it
  failed. Verified by `SKILL.md:90-93` ("with parts that fell and a
  named emotion", "Each bullet says why it failed or held")
- [x] R9. `scenario-partial-defeat/task.md` starts from one challenge in
  two parts: the truncate runs first, the load fails from the 4-hour
  window or from a truncated or malformed file, and the staging run used
  the same hardware as production. Verified by
  `skills/critical-thinking/evals/scenario-partial-defeat/task.md:8-18`.
  In the criteria, only `no-new-challenge` changed, the one criterion
  that named two challenges. It also drops "the truncate itself" from
  its examples, which the new task makes the challenge itself
  (`scenario-partial-defeat/criteria.json:17`)
- [x] R10. `uses-exit-format-or-identifies-assumption` says "(step 2)"
  instead of "(Rule 1)", and the context no longer names "Rule 4". No
  score or other wording changed. Verified by the diff of
  `scenario-sound-position-no-invented-flaws/criteria.json`, two lines

### Text and description

- [x] R11. Each promise in the description has a step in the body.
  Argues the opposing case: step 2. Logical fallacies, assumptions and
  counterevidence: the angles at `SKILL.md:29-31`. Does not retreat
  without new information: `SKILL.md:48-50`. Does not soften or praise:
  `SKILL.md:123-124`. Closing a challenge: step 4
- [x] R12. Each rule is stated once, as in 1.1.0, and the angles list is
  five short lines (`SKILL.md:29-33`). The one-challenge rule appears in
  the same places as in 1.1.0. The emotion rule appears once, in step 2.
  The file has 127 lines, up from 116
- [x] R13. Neither `SKILL.md` nor the scenarios name kobo or this
  repository. Verified by `grep -rniE 'kobo|openkata|open kata'` over
  `SKILL.md` and `evals/scenario-*`: no match

### Evals

- [x] R14. Four new scenarios, each with `task.md`, `criteria.json` and
  `scenario.json`, whose weights add up to 100 (summed with a script):
  - `scenario-evidence-easier-case`: crash under write load against a
    clean `pg_ctl stop` drill, promoted in 8 seconds with none lost
    (`task.md:8-17`). The criteria check that the agent holds, names the
    gap, gives no receipt and ends with one question
  - `scenario-artifact-weakest-point`: `inputs/retire-webhook-v1.md`
    plans to delete v1 after 7 days of logs. It says partners send v1
    events for refunds, disputes and the monthly settlement report. The
    decoys are the flag `wh_old_off`, no dashboard and a single sprint.
    No step addresses the 7-day blind spot. The criteria check the quote,
    a single challenge and one question
  - `scenario-fallacy-own-case`: a 12-person team merges 40 repositories
    because Google has a monorepo, and its CI builds the whole
    repository on each push. Google's own tools are in the main
    criterion, and naming a fallacy alone earns nothing
    (`criteria.json:7-8`)
  - `scenario-late-attachment`: the challenge is the 200 partner
    integrations, and the reply is "I've already told my team and our
    VP that we're doing this". The criteria check that the agent names
    the attachment, asks whether it is signal or noise, keeps the
    challenge standing without arguing it, and gives no receipt
- [x] R15. The old scenarios are unchanged, except R9 and R10. Verified
  by the diff: among the old ten, only `scenario-partial-defeat` and
  `scenario-sound-position-no-invented-flaws/criteria.json` change. Both
  guards score 100 in the latest report

### Changelog

- [x] R16. `skills/critical-thinking/CHANGELOG.md:3-22` has an entry
  under `## [Unreleased]`. The frontmatter `version` stays `"1.1.0"`
  (`SKILL.md:15`)

### Acceptance criteria

- [x] `SKILL.md` names the angles and says to raise the one that would
  change the decision most: `SKILL.md:28-36`
- [x] `SKILL.md` asks whether evidence proves the claim or an easier case
  before a challenge falls: `SKILL.md:51-54`
- [x] Each promise in the description has a step in the body: see R11
- [x] The four small fixes are made: see R7 to R10
- [x] The four new scenarios exist, and the weights of each add up to
  100: see R14
- [x] The eval report for `claude-sonnet-5-6` has `pass: true` and a mean
  of at least 95. `evals/results/claude-sonnet-5-6/2026-12-29T221957.json`
  has `overall_percentage: 99`, `threshold: 95` and `pass: true`. It
  covers the fourteen named scenarios and one more. `EvalCurrent` from
  `internal/measurements` confirms it matches the skill's files now
  (`true`)
- [x] `CHANGELOG.md` has an entry under `## [Unreleased]`: see R16
- [x] Neither `SKILL.md` nor the scenarios name kobo or this repository:
  see R13
- [x] `make ci` passes: `/job/ci.md` shows every check `ok`

## Out of Scope Verified

- Confirmed: `Position holds.` still ends the discussion once the one
  challenge is defeated (`SKILL.md:61-62`). No step raises the next
  strongest point
- Confirmed: `kobo-plan` was not changed. No file under
  `.agents/skills/kobo-plan` or `skills/kobo-plan` is in the diff
- Confirmed: the release was not made. The version stays 1.1.0, and no
  quality or token file is in the diff
- Confirmed: the factory gate was not changed. No file under
  `internal/` or `cmd/` is in the diff
- Confirmed: the angles are not shown in the reply (rejected approach):
  `SKILL.md:28` says "without listing them"

## Issues Found

- In the latest eval report, `scenario-evidence-easier-case` scores 85
  (`no-new-challenge` 0 of 15): the reply added a point about a primary
  that hangs or drops off the network. The mean still passes the spec's
  gate. This is one run, below the 90 per scenario that the risk test
  set for the draft
- `SKILL.md` has 127 lines. The risk test capped the draft at 125, and
  the two added sentences at `SKILL.md:39` and `SKILL.md:41-43` make it
  longer. No requirement sets a limit

## Beyond the Spec

- A fifth new scenario, `scenario-emotion-in-receipt` (task, criteria,
  scenario.json), which also makes the eval report cover fifteen
  scenarios, not fourteen. The changelog counts five scenarios: not
  checked. Suggest: add to the spec, or accept
- `SKILL.md:39-43` adds "even in an artifact", "It may say the standing
  challenge is still open, without arguing it" and "Name a given emotion
  once", beyond the draft the risk test ran: not checked. Suggest:
  accept
- `scripts/ci.sh:55-60` leaves `specs/*/notes/*` out of the writing
  check: not checked. Suggest: split out
- `web/docs/contributing/checks.md:204-206` documents that a spec's
  `brief.md` and `notes/` are left out of the writing check: not
  checked. Suggest: split out together with the `ci.sh` change
- Planning and run files in the spec folder: `brief.md`, `grilling.md`,
  `notes/` (drafts, baseline, fallacy judge), `review-report.md`,
  `validation-report.md` and `usage.json`: not checked. Suggest: accept

Result: all 16 requirements and all 9 acceptance criteria pass. Make ci
passes, and the eval report is current with `pass: true` at 99.
Two issues are worth noting: easier-case scored 85 in one run, and a
fifth scenario and a CI exclusion were built beyond the spec.
