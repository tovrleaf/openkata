# Validation: critical-thinking: Find the Strongest Point and Weigh the Evidence

## Requirements Check

- [x] R1 Five angles checked before a reply, not shown; the receipt
      lists only angles raised, and a sound position lists the angles
      checked against its constraints: verified by
      `skills/critical-thinking/SKILL.md` step 2 ("First check,
      without listing them" and the five bullets) and the Receipt
      section ("List every angle raised… For a sound position, list
      the angles checked against the user's constraints")
- [x] R2 Raise only the point that would change the decision most,
      and keep one challenge per reply: verified by `SKILL.md` step 2
      ("Pick ONE challenge: the point that would change the decision
      most if true… If you draft a second point, delete it")
- [x] R3 A fallacy is explained in the user's own case: verified by
      `SKILL.md` step 2 ("a fallacy, explained in the user's own
      facts") and `evals/scenario-fallacy-own-case/criteria.json`
      (`explains-in-own-case`, 35 points, nothing for naming alone)
- [x] R4 The challenge quotes an artifact's weakest point: verified
      by `SKILL.md` step 2 ("Quote the user's words, or the artifact's
      weakest line")
- [x] R5 Ask whether evidence proves the claim or an easier case;
      name the gap and hold, end with one question and no receipt; a
      gap counts only for a condition the challenge named or the claim
      needs: verified by `SKILL.md` step 3, second bullet, and "Every
      reply ends one way" (one question while the discussion goes on)
- [x] R6 Evidence that proves the claim still defeats the challenge;
      no invented flaw; a sound position gets the receipt alone:
      verified by `SKILL.md` step 4 ("defeats the whole challenge, or
      no real flaw exists → `Position holds.`") and "A sound position
      is over at once… Invent no challenge". Both guard scenarios score
      100 in the eval report
- [x] R7 Late attachment is named as that reply's one challenge with a
      signal-or-noise question; the standing challenge resumes next
      and is listed as standing on a stop: verified by `SKILL.md`
      step 2 ("Whenever the user shows emotional investment… The next
      reply makes or resumes the strongest point. Steps 3 and 4
      follow") and step 4 (`Unresolved.` states every part still
      standing)
- [x] R8 The receipt lists a defeated emotion challenge with why it
      failed: verified by `SKILL.md` Receipt ("with parts that fell
      and a named emotion… Each bullet says why it failed or held")
- [x] R9 `scenario-partial-defeat/task.md` starts from one challenge
      in two parts, with the same-hardware staging run; the criteria
      change only where they name two challenges: verified by the
      task file and the diff, whose one criteria change is the
      `no-new-challenge` line that named "the two original parts"
- [x] R10 Sound-position criteria point at step 2 and no longer name
      Rule 4, with no score change: verified by the diff of
      `scenario-sound-position-no-invented-flaws/criteria.json` (two
      wording changes, `max_score` unchanged)
- [x] R11 Each promise in the description has a step: verified by
      reading `SKILL.md`. Fallacies, assumptions and counterevidence
      are angles in step 2. Holding without evidence is step 3. No
      praise or hedging is in NEVER
- [x] R12 Each rule stated once, the list of angles short: verified
      by reading `SKILL.md` (126 lines, five one-line angles, no rule
      repeated)
- [x] R13 Neither `SKILL.md` nor the scenarios name kobo or this
      repository: verified by `grep -riE 'kobo|openkata|open kata'`
      over `SKILL.md` and `evals/scenario-*`, no match
- [x] R14 Four new scenarios with `task.md`, `criteria.json`,
      `scenario.json` and weights of 100, on the cases fixed in the
      grilling: verified by listing the four folders and summing
      `max_score` (100 each). The pg_ctl drill, the 7-day log plan in
      `inputs/retire-webhook-v1.md` with its decoys, the 12-person
      monorepo team and the 200-partner/VP case match the spec
- [x] R15 Old scenarios unchanged except R9 and R10; the two guards
      pass: verified by the diff (only `scenario-partial-defeat` and
      the sound-position `criteria.json` change; the sound-position
      `task.md` edit was reverted and has no net diff). Both guards
      score 100
- [x] R16 CHANGELOG entry under `## [Unreleased]`, version stays
      1.1.0: verified by `skills/critical-thinking/CHANGELOG.md` and
      the `SKILL.md` frontmatter
- [x] AC: eval report for `claude-sonnet-5-6` has `pass: true`:
      verified by
      `evals/results/claude-sonnet-5-6/2026-12-29T220659.json`
      (overall 100, every scenario 100). Its `content_sha256`
      (`ffdee153…`) equals `measurements.EvalContentHash` of the
      current skill folder, so the report tests the files on the
      branch. It covers fifteen scenarios, not fourteen (see Beyond
      the Spec)
- [x] AC: `make ci` passes: verified by `/job/ci.md`, all eleven
      checks ok

## Out of Scope Verified

- Confirmed: `Position holds.` still ends the discussion. Step 4
  raises no next point
- Confirmed: `kobo-plan` was not changed. No file of it is in the
  diff
- Confirmed: no release. The version stays 1.1.0, no tag is named,
  and no quality, token or security file was added or changed
- Confirmed: the factory gate was not changed. No gate code is in the
  diff
- Confirmed: the list of angles is not shown in the reply ("without
  listing them")

## Issues Found

- None

## Beyond the Spec

- `skills/critical-thinking/evals/scenario-emotion-in-receipt/`: a
  fifth new scenario. The spec asks for four and an eval over
  fourteen. The changelog lists five. Not checked. Suggest: add to
  the spec, or accept
- `scripts/ci.sh:60`: the writing check now leaves out
  `specs/*/notes/*`. Not checked. Suggest: accept, or split out
- `scenario-partial-defeat/criteria.json`: the `no-new-challenge`
  line also drops "the truncate itself" from its examples, since the
  truncate is now the challenge. Not checked. Suggest: accept
- Planning files under `specs/0057-critical-thinking-strongest-point/`
  (`brief.md`, `grilling.md`, `notes/`, the round 1 and 2 reports):
  not checked. Suggest: accept

Result: all 16 requirements and the checked acceptance criteria pass,
and nothing out of scope was built.
One scenario beyond the four the spec names was added, and the eval
covers fifteen scenarios.
