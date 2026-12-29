Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and
follow it.

The idea, in the user's words, narrowed on 2026-12-29 after PR #75:

critical-thinking: clear endings and one statement of each rule

Give each way a discussion can end its own ending, say what to do when
new evidence defeats only part of the challenge, and settle the rules
that conflict, stating each rule once.

Build this card before "critical-thinking: find the strongest point and
weigh the evidence". Both change the same file.

## Why

The only ending in `skills/critical-thinking/SKILL.md` is "Position
holds." The skill's goal also allows the user to change their position,
and that has no ending. Nor does a discussion the user stops without
settling it.

Several rules conflict, and some are stated more than once:

- Rule 1 asks for an untested assumption before agreeing. Nothing says
  it is the challenge itself, so agents add it to the main one
- Rule 5 ends each exchange with a question. Workflow step 5 allows
  only the Exit Format block. Nothing says which one wins
- Rule 1 names an assumption before agreeing. Rule 4 says to accept an
  obviously correct choice at once
- "One disagreement" stands in Workflow, Tone and NEVER

Settling them is a cleanup that also makes the skill shorter.

## Eval status

PR #75, merged on 2026-12-28, took the skill from 88 on Sonnet 5.5 to
98 on Sonnet 5.6, both judged by `claude-opus-5-5`. That looks like one
run. Its report is not committed, because `SKILL.md` has changed since
v1.0.0, so the criterion that failed is not known.

Fixing the `single-disagreement` and `ends-with-question` failures of
the older reports is no longer a goal of its own. The cleanup must not
bring them back.

## The idea

1. The receipt closes with one of three results: `Position holds.`,
   `Position changed.` with the new position, or `Unresolved.` with the
   open point
2. When new evidence defeats only part of the challenge, say which part
   fell and go on with the part that stands
3. Settle the conflicts above. An untested assumption can be the one
   challenge, never an extra. Each reply has one ending: a question
   while challenging, or the receipt when the discussion is over
4. State each rule once, in the place where the agent acts on it

## Evals to add

- The user changes their position after a challenge
- The user's evidence defeats only part of the challenge

Run the two new scenarios on the current `SKILL.md` first. One that
already passes there shows no gap: tell the user before building on
it.

Change an old criterion only when the new behavior makes it wrong, and
say why in the spec. Never loosen one to make it pass.

## Done when

- The four old scenarios still reach 95 on `claude-sonnet-5-6`, and the
  two new ones do too
- The rules that conflict today no longer do, and each is stated once
- The skill's `CHANGELOG.md` has an entry under `## [Unreleased]`

## Good to know

- `kobo-plan` uses this skill in steps 4, 5 and 6, and records the
  result in `grilling.md`. Check that the new endings fit there
- The skill is distributable: it must not name kobo or this repository
- Run the evals with
  `make eval-local skills/critical-thinking MODEL=claude-sonnet-5-6`.
  `evals.model` in `openkata.yaml` is `claude-sonnet-5-6`. See
  `web/docs/reference/evals.md`
- The release is a separate step after the merge. See
  `web/docs/contributing/release-artifact.md`

## Open questions

- Who calls a discussion unresolved: the user only, or also the agent
  after some number of rounds without new evidence?
- Do the new endings make this a minor or a major version?
