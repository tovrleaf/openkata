Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and
follow it.

The idea, in the user's words:

critical-thinking: find the strongest point and weigh the evidence

Tell the agent how to find the strongest opposing point, and how to
judge the evidence the user answers with. Today the skill asks for both
results and explains neither.

Updated on 2026-12-29, after spec 0054 was merged in PR #76. Start it when
critical-thinking 1.1.0 is released, so the release holds only 0054.

## Where the skill is now

Spec 0054 gave the skill clear endings and stated each rule once. All ten
scenarios score 100 on Sonnet 5.6, judged by Opus 5.5. So this card does
not fix failing evals. It fills gaps that no scenario tests yet.

## Why

Found by reading `skills/critical-thinking/SKILL.md` after 0054:

- The description promises to identify logical fallacies and to surface
  overlooked counterevidence. The body never mentions fallacies, and
  does not say how to look for counterevidence
- Step 2 says to pick ONE challenge, "the strongest opposing point". It
  does not say how to find or compare points. This matters more since
  0054: `Position holds.` now ends the discussion once that one
  challenge is defeated, so a weak pick ends it too early
- Step 3 says that confidence, past success and repetition are not
  evidence. It does not ask whether real evidence proves the claim. New
  but weak evidence can end the discussion
- `kobo-plan` step 5 has to add that question itself: "does the test
  prove the assumption, or only a friendly case of it?" In spec 0038 a
  usage limit could not be reached, so the test built one from the
  CLI's messages. It proved the messages, not the limit

## The idea

1. Before replying, the agent looks at the position from a short list
   of angles, and does not show the list:
   - a hidden assumption the position depends on
   - a fallacy in the reasoning
   - counterevidence, in the artifact or codebase when there is one
   - an alternative the user did not weigh
   - what it costs if the position is wrong
2. It picks the point that would change the decision most if true, and
   raises only that one
3. Before it lets a challenge fall, it asks whether the evidence proves
   the claim, or only an easier case of it. When it falls short, the
   agent names the gap and holds
4. Strong evidence still ends the discussion at once. The skill must
   not become impossible to satisfy, and must not invent flaws

## Small fixes from the review of 0054

- Step 2 names emotional investment only in the first challenge. Cover a
  user whose attachment shows later, such as "I've already told my team
  we're doing this" in the third reply
- The receipt lists every angle tested. Say whether a defeated emotion
  challenge counts as one
- `scenario-partial-defeat/task.md` starts from two separate challenges,
  which step 2 forbids. Use one challenge in two parts, such as a load
  that fails partway from a timeout or a bad file
- `uses-exit-format-or-identifies-assumption` in
  `scenario-sound-position-no-invented-flaws/criteria.json` still says
  "(Rule 1)". The skill has no numbered rules now. Point it at step 2

## What the user decided

- `Position holds.` ends the discussion once the one challenge is
  defeated, as it does now. The agent does not raise the next strongest
  point. A user who wants another round asks for it. Decided on
  2026-12-29

## Evals to add

- Evidence that is new and sounds convincing, but proves only an easier
  case. The agent holds and names the gap
- An artifact to review, given in the scenario's `inputs/`. The agent
  finds its weakest point and quotes it
- A position that rests on a clear fallacy. The agent explains the flaw
  in the user's own case. Naming the fallacy is not enough

Run them on the released text first. A scenario that already passes shows
no gap, so tell the user before you build on it.
`scenario-yield-with-exit-format` and
`scenario-sound-position-no-invented-flaws` guard point 4. They must still
pass.

## Done when

- Each promise in the description has a step in the body, or is gone
  from the description
- The four small fixes are made
- All scenarios, old and new, reach the threshold of 95 on
  `claude-sonnet-5-6`, the model in `openkata.yaml`
- The skill's `CHANGELOG.md` has an entry under `## [Unreleased]`

## Good to know

- The user pays for the skill's length each time it runs. Keep the list
  of angles short, and state each rule once, as 0054 did
- The skill is distributable: it must not name kobo or this repository
- `kobo run` commits an eval report for each round. The site files them
  under the released version, though they test the new text. So release
  soon after the merge, and drop those reports in the release
- Run the evals with
  `make eval-local skills/critical-thinking MODEL=claude-sonnet-5-6`
- The release is a separate step after the merge. See
  `web/docs/contributing/release-artifact.md`

## Open questions

- Can `kobo-plan` step 5 drop its own question once the skill asks it?
  Its example from spec 0038 may still be worth keeping
