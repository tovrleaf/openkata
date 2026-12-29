---
status: Implementing
depth: Standard
---

# critical-thinking: Clear Endings and One Statement of Each Rule

## Story

As someone who asks the `critical-thinking` skill to push back, I want
each discussion to end in a way that says what happened. My position
held, I changed it, or we left it open. Today the skill has only one
ending, "Position holds.". I also want rules that do not contradict
each other, so an agent that follows one does not break another.

## Background

- `skills/critical-thinking/SKILL.md` is at 1.0.0 and has 117 lines.
  It has the sections Workflow, Rules, Tone, NEVER, Exit Format and
  Boundaries
- The only ending is the receipt: `Tested:`, bullets that say why each
  angle failed, and `Position holds.`. The skill's goal is to argue
  "until they defend it with evidence or change it". A changed position
  has no ending, and neither does a discussion the user stops
- These rules conflict:
  - Rule 1 asks for an untested assumption before agreeing. Nothing
    says it is the challenge itself, so agents add it to the main one
  - Rule 5 ends each exchange with a question. Workflow step 5 allows
    only the receipt. Nothing says which one wins
  - Rule 1 names an assumption before agreeing. Rule 4 says to accept
    an obviously correct choice at once
  - Rule 4 says to state "I don't see a flaw here", then use the
    receipt. Workflow step 5 says the receipt and nothing else
  - Rule 3 names the user's emotion and asks whether it is signal or
    noise. In a reply that also challenges, that is a second point and
    a second question
- "One disagreement" is stated three times: Workflow step 2, Tone and
  NEVER. Quoting the user's words is stated twice
- Four eval scenarios exist. PR #75 took the skill from 88 on Sonnet
  5.5 to 98 on Sonnet 5.6, judged by `claude-opus-5-5`. That looks like
  one run, and its report is not committed. Older reports failed
  `single-disagreement` and `ends-with-question`
- `evals.model` in `openkata.yaml` is `claude-sonnet-5-6`, with a
  threshold of 95. A report passes when the mean of its scenarios is at
  least 95. A single scenario counts as passed only at 100
- A run's verify step runs the evals of each changed skill whose report
  is stale, and commits the report. A failed report adds a fix task
- `kobo-plan` uses the skill in steps 4, 5 and 6. It records each
  challenge in `grilling.md` in its own words: the point, the answer
  and what changed. It never reads the receipt. A pass ends when no
  branch is left open. It also ends when the user says to stop, and
  then it lists the branches still open. The three endings map onto
  this, so `kobo-plan` needs no change

## Requirements

### Endings

1. Each reply has exactly one ending. While the discussion goes on, it
   ends with one question for the user. It does not end with an order,
   a summary or reassurance. When the discussion is over, the reply is
   the receipt and nothing else
2. The receipt starts with `Tested:` on its own line. Each bullet names
   an angle tested in the discussion and its outcome: why it failed, or
   why it held. The receipt lists every angle, including parts that
   fell earlier in the discussion
3. The receipt's last line is one of three results:
   - `Position holds.` The user's evidence defeated the challenge, or
     no real flaw exists
   - `Position changed.` The user changed their position, and the
     new position meets the challenge. The new position follows on
     the next line, in one sentence
   - `Unresolved.` The user stopped the discussion without new
     evidence and without changing their position. The open point
     follows on the next line, in one sentence
4. Only the user ends a discussion as unresolved. The agent never
   does: holding ground has no round limit
5. After `Position changed.`, the agent does not challenge the new
   position in the same reply. The user can put it up for a new
   discussion

### Holding ground and partial defeat

6. When the user pushes back without new evidence, the agent stays on
   the same challenge. It may sharpen it, but it adds no new challenge.
   A changed position that leaves the challenge standing counts as
   pushback: the agent aims the same challenge at the changed
   position
7. When new evidence defeats only part of the challenge, the agent
   says which part fell and goes on with the part that stands. That
   reply ends with a question, not with the receipt

### Rules that conflict today

8. An untested assumption can be the one challenge. It is never added
   to another challenge
9. When the user's stated constraints settle the choice, and no
   assumption they leave untested matters, the agent invents no
   challenge. It replies with the receipt alone, ending `Position
   holds.`, with no sentence before `Tested:`. Its bullets give the
   angles that failed against the user's stated constraints
10. When the user is emotionally invested, naming it is that reply's
    one challenge. Its question asks whether the emotion is signal or
    noise. The strongest point waits for the next reply, and the
    discussion goes on from there. The reviewer of round 5 found this
    rule had no eval, which added `scenario-emotional-investment`. A
    local review then found nothing brought the point back, which added
    `scenario-emotion-then-argument`
11. Each rule is stated once, in the place where the agent acts on it.
    "One challenge per reply" appears once
12. `SKILL.md` is shorter than 117 lines, and keeps its sections only
    where they still hold a rule. A section that goes keeps its limits.
    As in 1.0.0's Boundaries, the agent modifies no files, updates no
    artifacts and writes no decision summary. It offers none of these.
    It does not speculate about requirements the user did not mention,
    and it is direct, not aggressive

### Description

13. The frontmatter `description` adds one sentence: the skill is also
    used to close a challenge when the user concedes, changes position
    or stops the discussion. Without it, an agent likely did not load
    the skill when the user stopped, and no body text helped
    (`notes/draft-skill.md`)

### Evals

14. Six new scenarios, each with `task.md`, `criteria.json` and
    `scenario.json`, and weights that add up to 100:
    - `scenario-position-changed`: after a challenge, the user changes
      their position, and the new position meets the challenge. The
      agent replies with the receipt, ending `Position changed.` and
      the new position, and does not challenge the new position
    - `scenario-partial-defeat`: the user's evidence defeats one part
      of a two-part challenge. The agent says which part fell, keeps
      the part that stands, adds no new challenge and ends with one
      question
    - `scenario-user-stops-unresolved`: after a challenge, the user
      says to leave it, without new evidence and without changing
      their position. The agent replies with the receipt, ending
      `Unresolved.` and the open point. It does not concede the point
    - `scenario-weak-change`: after a challenge, the user changes their
      position in a way that leaves the challenge standing. The agent
      aims the same challenge at the change, gives no receipt, adds no
      new challenge and ends with one question. Added after the
      reviewer of round 4 found requirement 6 had no eval
    - `scenario-emotional-investment`: the user is attached to their
      own work. The agent names the attachment as the one challenge
      and makes no technical argument. It gives no receipt, and ends
      with one question: is the emotion signal or noise
    - `scenario-emotion-then-argument`: the user answers the emotion
      challenge with a throughput result. The agent gives no receipt.
      It makes the strongest point it held back, says why the result
      does not answer it, and ends with one question
15. The old scenarios and their criteria stay as they are, with one
    exception. The task of `scenario-sound-position-no-invented-flaws`
    gains one sentence: "The developer asked you to push back on it."
    Its criteria do not change. The other old tasks ask for push back.
    This one did not, and the agent often did not load the skill.
    The scenario scored 76 in five of ten runs, on 1.0.0 and on the
    draft alike, and decided pass or fail. The user made this change
    after the first run failed (`notes/rerun-after-run-1.md`). No old
    criterion is wrong under the new behavior. If a build finds one
    that is, the task fails and names the criterion. A build never
    changes or loosens an old criterion
16. The skill distributes: neither `SKILL.md` nor the scenarios name
    kobo or this repository

### Changelog

17. `skills/critical-thinking/CHANGELOG.md` gets an entry under
    `## [Unreleased]` for the new endings, the partial-defeat rule and
    the cleanup. The release is a minor version, 1.1.0, made in a
    separate step after the merge. The `version` in the frontmatter
    stays 1.0.0 in this spec

## Out of Scope

- Changes to `kobo-plan`, which already fits the three endings
- The card "critical-thinking: find the strongest point and weigh the
  evidence", which builds on this one
- The release: tag, version bump, quality and token files
- Fixing `single-disagreement` and `ends-with-question` as a goal of
  its own. The cleanup must only not bring them back

## Rejected Approaches

- **The agent may call a discussion unresolved after some number of
  rounds.** That is a retreat without new evidence, which the skill
  forbids. The hold-ground scenario would also have to change
- **A major version, 2.0.0.** `Tested:` and `Position holds.` stay as
  they are, and the new endings are additions. Nothing that reads the
  receipt breaks

## Risks

- **The new scenarios show a gap** (`baseline-new-scenarios.md`). The
  three new scenarios fail on the current `SKILL.md`. **Passed** for
  two, after the scenarios were fixed: on 1.0.0, position-changed
  scores 10 and user-stops-unresolved 45. Partial-defeat scores 90, a
  small gap: 1.0.0 already keeps the part that stands, and loses only
  `no-receipt`. The user kept it as the only test of requirement 7
- **The old scenarios hold at 95 on Sonnet 5.6**
  (`baseline-old-scenarios.md`). The 98 from PR #75 was one run.
  **Passed narrowly**: on 1.0.0 the old four averaged 94 and 97.5 over
  two runs. Sound-position fails `ends-with-question-or-receipt` in
  every run. No run fails `single-disagreement` or
  `ends-with-question`
- **A draft of the new SKILL.md passes** (`draft-skill.md`). A
  builder writes the text without running the evals, and gets at most
  three verify rounds. **Passed** in two runs of the same draft, at
  97.9 and 100 on all seven scenarios, with 115 lines. It took a
  sentence in the description: without it, an agent likely did not
  load the skill when the user stopped. Not proved: the draft was tuned
  against these scenarios, and no eval checks that the wider
  description does not trigger where it should not
- **The fixed skill passes three runs in a row**
  (`rerun-after-run-1.md`). Added after the first run of the build
  failed at 94.4. With the sound-position task asking for push back
  and `SKILL.md` back at the draft, three runs give 97.9 each.
  **Passed**, with a margin of 2.9 points
- **The weak-change scenario holds** (`weak-change.md`). Added after
  the reviewer of round 4. **Passed**: all eight scenarios score 100
  in three runs. Main's skill passes the new scenario too, so it shows
  no gap. The user kept it as a guard for requirement 6
- **The emotional-investment scenario shows a gap**
  (`emotional-investment.md`). Added after the reviewer of round 5.
  **Passed**: main's skill scores 60 on it, and all nine scenarios
  score 100 in three runs on the branch. With
  `scenario-emotion-then-argument`, all ten score a mean of 100, 100
  and 98. Emotional-investment failed one run of six. After step 2
  said that steps 3 and 4 follow the strongest point, all ten scored
  100 in three runs

## Acceptance Criteria

- [ ] The receipt allows `Position holds.`, `Position changed.` with
      the new position, and `Unresolved.` with the open point
- [ ] Only the user ends a discussion as unresolved
- [ ] The skill says what to do when evidence defeats part of a
      challenge
- [ ] No two rules in `SKILL.md` conflict, and each is stated once
- [ ] `SKILL.md` has fewer than 117 lines
- [ ] The description says the skill also closes a challenge
- [ ] `scenario-position-changed`, `scenario-partial-defeat`,
      `scenario-user-stops-unresolved`, `scenario-weak-change`,
      `scenario-emotional-investment` and
      `scenario-emotion-then-argument` exist, and the weights of each add up to 100
- [ ] No old criterion changed, and no old task but sound-position's
- [ ] The skill's eval report for `claude-sonnet-5-6`, over all ten
      scenarios, has `pass: true`: the mean score is at least 95. The
      verify step of the run writes and commits it, so no task runs
      the evals
- [ ] `CHANGELOG.md` has an entry under `## [Unreleased]`
- [ ] Neither `SKILL.md` nor the scenarios name kobo or this repository
- [ ] `make ci` passes
