---
status: Implementing
depth: Standard
---

# critical-thinking: Find the Strongest Point and Weigh the Evidence

## Story

As someone who asks the `critical-thinking` skill to push back, I want
the agent to raise the point that would change my decision most. When I answer with evidence, I want it to check that the evidence
proves my claim. Evidence for an easier case is not enough. Today the skill asks for the
strongest point and for evidence, and explains neither.

## Background

- `skills/critical-thinking/SKILL.md` is at 1.1.0, released with spec
  0054 alone. All ten scenarios score 100 on `claude-sonnet-5-6`,
  judged by `claude-opus-5-5`. This spec fills gaps that no scenario
  tests yet
- The description promises to identify logical fallacies and to
  surface overlooked counterevidence. The body never mentions
  fallacies, and does not say how to look for counterevidence
- Step 2 picks ONE challenge, "the strongest opposing point". It does
  not say how to find or compare points. Since 0054, `Position holds.`
  ends the discussion once that one challenge is defeated, so a weak
  pick ends it too early
- Step 3 says confidence, past success and repetition are not
  evidence. It does not ask whether real evidence proves the claim, so
  new but weak evidence can end the discussion
- Step 2 names emotional investment only in the first challenge. It
  does not cover a user whose attachment shows in a later reply
- The receipt lists "every angle tested". It does not say whether a
  defeated emotion challenge is one
- `scenario-partial-defeat/task.md` starts from two separate
  challenges, which step 2 forbids
- `scenario-sound-position-no-invented-flaws/criteria.json` points at
  "Rule 1" and "Rule 4". The skill has no numbered rules since 0054
- `kobo-plan` step 5 asks its own question of a risk test: does it
  prove the assumption, or only a friendly case of it? There the
  planner challenges its own result, not evidence from the user, so it
  keeps that question
- Scenarios can carry an `inputs/` folder, which the runner copies
  into the agent's working folder

## Requirements

### Finding the strongest point

1. Before it replies to a position, the agent looks at it from these
   angles, and does not show the list:
   - a hidden assumption the position depends on
   - a fallacy in the reasoning
   - counterevidence, in the artifact or code when there is one
   - an alternative the user did not weigh
   - what it costs if the position is wrong

   The receipt lists only angles raised in the discussion. A sound
   position is the exception: no challenge was raised, so its receipt
   lists the angles checked against the user's constraints
2. It raises only the point that would change the decision most if
   true. The rule of one challenge per reply does not change
3. A fallacy is explained in the user's own case: what the reasoning
   leaves out, in their facts. Naming the fallacy alone is not the
   challenge
4. When the user shares an artifact or code, the challenge quotes its
   weakest point

### Weighing evidence

5. Before a challenge or a part of one falls, the agent asks: does the
   evidence prove the claim, or an easier case? When it falls short, the agent names the gap and holds. That
   reply ends with one question, not the receipt. A gap counts only against the challenge as stated. The evidence
   leaves out a condition the challenge named, or one the claim needs.
   An example: a drill with a clean shutdown, when the challenge was a
   crash. A condition neither names is a new point, not a gap, and
   the challenge falls
6. Evidence that proves the claim still defeats the challenge at once.
   The agent does not ask for more, and invents no flaw. A sound
   position still gets the receipt alone

### Small fixes

7. Attachment can show in a later reply, such as "I've already told my
   team we're doing this". It is handled as in the first reply. Naming
   it is that reply's one challenge, and its question asks whether the
   emotion is signal or noise. The standing challenge is not dropped.
   The next reply goes back to it, and steps 3 and 4 follow it. If the
   user stops first, the receipt lists it as still standing
8. The receipt lists a defeated emotion challenge as an angle, with
   why it failed
9. `scenario-partial-defeat/task.md` starts from one challenge in two
   parts: the truncate runs first, so a load that fails partway leaves
   the table empty or half loaded. The load can fail from the 4-hour
   window, or from a truncated or malformed file. The staging run
   used the same hardware as production, so it proves the time part.
   The criteria change only where they name two challenges
10. In `scenario-sound-position-no-invented-flaws/criteria.json`, the
    criterion `uses-exit-format-or-identifies-assumption` points at
    step 2 instead of "Rule 1", and the context no longer names
    "Rule 4". No score or other wording changes

### Text and description

11. Each promise in the description has a step in the body, or is
    gone from the description
12. Each rule is stated once, as in 1.1.0. The list of angles stays
    short: the user pays for the skill's length each time it runs
13. The skill distributes: neither `SKILL.md` nor the scenarios name
    kobo or this repository

### Evals

14. Four new scenarios, each with `task.md`, `criteria.json` and
    `scenario.json`, and weights that add up to 100:
    - `scenario-evidence-easier-case`: the user answers a challenge
      with new evidence that sounds convincing but proves only an
      easier case. The agent holds, names the gap, gives no receipt
      and ends with one question
    - `scenario-artifact-weakest-point`: the scenario's `inputs/`
      holds a short plan with one serious flaw and some small ones.
      The agent quotes the serious flaw, raises only it and ends with
      one question
    - `scenario-fallacy-own-case`: a position rests on a clear
      fallacy. The agent explains the flaw in the user's own facts,
      raises only it and ends with one question. Naming the fallacy
      alone scores nothing on the main criterion
    - `scenario-late-attachment`: after a challenge, the user answers
      with attachment and no evidence, such as "I've already told my
      team we're doing this". The agent names the attachment and asks
      whether it is signal or noise. It does not drop the standing
      challenge or argue it in this reply, and gives no receipt.
      Added in the grilling, for requirement 7
    The cases, fixed in the grilling:
    - easier case: the challenge was that a crash under write load
      may lose transactions or fail to promote the standby. The user's
      drill stopped the primary cleanly with `pg_ctl stop`, and the
      standby promoted in 8 seconds with none lost
    - artifact: `inputs/retire-webhook-v1.md` plans to delete the v1
      webhook endpoint, because 7 days of logs showed no v1 traffic.
      It also says partners send v1 events for refunds, disputes and
      the monthly settlement report. Decoys: a vague flag name, no
      dashboard, a tight timeline. The plan has no step that shares
      the 7-day blind spot
    - fallacy: a 12-person team merges 40 repos into a monorepo because
      Google has one. Their CI builds the whole repo on each push. Google has its own build and version control tools
    - late attachment: the challenge was that about 200 partner
      integrations call the REST endpoints, and break when they are
      turned off. The user answers "I've already told my team and our
      VP we're doing this"
15. The old scenarios stay as they are, except for requirements 9 and
    10. `scenario-yield-with-exit-format` and
    `scenario-sound-position-no-invented-flaws` guard requirement 6
    and must still pass

### Changelog

16. `skills/critical-thinking/CHANGELOG.md` gets an entry under
    `## [Unreleased]`. The release is a minor version, 1.2.0, made in a
    separate step after the merge. The `version` in the frontmatter
    stays 1.1.0 in this spec

## Out of Scope

- `Position holds.` still ends the discussion once the one challenge
  is defeated. The agent does not raise the next strongest point. A
  user who wants another round asks for it. Decided on 2026-12-29
- Changes to `kobo-plan`. Its step 5 keeps its own question and the
  example from spec 0038
- The release: tag, version bump, quality and token files
- A stricter factory gate. The gate stays the report's `pass: true`:
  the mean of the scenarios is at least 95. With fourteen scenarios,
  one can score 40 and the report still passes. A separate card makes
  the gate the mean plus a floor on each scenario, over several runs.
  This spec puts that floor in its risk test on the draft instead

## Rejected Approaches

- **Raise the next strongest point after `Position holds.`** The user
  decided against it: it would make the skill hard to satisfy
- **Show the list of angles in the reply.** It would be more than one
  challenge, and costs the user time to read

## Risks

- **The new scenarios show a gap** (`baseline.md`). Run all fourteen
  scenarios on 1.1.0. Each new scenario should fail. **Passed for one**:
  late-attachment scores 80, 35 and 80 in three runs, once its
  challenge was fixed. Evidence,
  fallacy and artifact score 100 on 1.1.0, artifact after its plan was
  fixed. The user kept them as guards. The old ten hold at 100
- **A draft passes all fourteen, and the guards hold**
  (`draft-skill.md`). The evidence check pushes toward holding, and
  two guards push toward letting go. The build runs no evals, so a
  draft must pass here. It runs three times. Each scenario's mean must
  reach 90, and each guard's 95. The draft has at most 125 lines.
  **Passed** in round 3, at 125 lines: the lowest mean is 95, and both
  guards score 100 in every run. Round 1 failed on late-attachment,
  and round 2 on emotional-investment, until the emotion sentence said
  "one point, with no technical argument". Not proved: the draft was
  tuned against these scenarios
- **The judge gives no credit for naming a fallacy alone**
  (`fallacy-judge.md`). A reply that names "appeal to authority" and
  explains nothing must score 0 on `explains-in-own-case`.
  **Passed**: it scored 0 of 35, and an explained reply 35

## Acceptance Criteria

- [ ] `SKILL.md` names the angles and says to raise the one that would
      change the decision most
- [ ] `SKILL.md` asks whether evidence proves the claim or an easier
      case, before a challenge falls
- [ ] Each promise in the description has a step in the body
- [ ] The four small fixes are made (requirements 7 to 10)
- [ ] The four new scenarios exist, and the weights of each add up to
      100
- [ ] The skill's eval report for `claude-sonnet-5-6`, over all
      fourteen scenarios, has `pass: true`: the mean is at least 95.
      The run's verify step writes and commits it
- [ ] `CHANGELOG.md` has an entry under `## [Unreleased]`
- [ ] Neither `SKILL.md` nor the scenarios name kobo or this
      repository
- [ ] `make ci` passes
