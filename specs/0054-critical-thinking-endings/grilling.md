# Grilling: critical-thinking: Clear Endings and One Statement of Each Rule

## Spec

- **`Unresolved.` is a new ending, but the brief adds no scenario for
  it.** Add one. Added `scenario-user-stops-unresolved` to
  requirement 13 and the acceptance criteria, and took it out of Out
  of Scope
- **Rule 3 adds a second point and a second question when it names
  the user's emotion.** Naming the emotion is that reply's one
  challenge, and its question asks whether it is signal or noise.
  Added the conflict to Background and requirement 10
- **For a sound position, may "I don't see a flaw here." come before
  the receipt?** No: the receipt alone, so one ending per reply has no
  exception. Requirement 9 says so. Whether the judge still passes
  `acknowledges-sound-position` becomes a risk
- **Can a weak change close the discussion as `Position changed.`?**
  No: only a new position that meets the challenge does. A change
  that leaves the challenge standing is pushback, and the agent aims
  the same challenge at it. Changed requirements 3 and 6 and the
  position-changed scenario
- **Requirement 14 had a factory build stop and ask the user, but a
  run has no user.** Raised by the planner: the task fails and names
  the criterion, and a build never changes an old criterion
- **End of the spec pass.** No branch left open

## Risks

- **The acceptance criterion asked every scenario to reach 95, but a
  report passes on the mean of its scenarios.** The gate is the
  report's `pass: true` on `claude-sonnet-5-6`, the same one the run's
  verify step and `make ci` use. The baseline of risk 2 shows whether
  an old failure came back. Changed the acceptance criterion and
  Background
- **No risk tests whether anyone can write the text.** It must be
  shorter than 117 lines and pass seven scenarios, and the build runs
  no evals. Agreed. The receipt-only risk became "a draft of the new
  `SKILL.md` passes". Draft it, check its length, and run all seven
  scenarios on it. The draft is the build task's starting point
- **End of the challenge on the risk list.** No branch left open
- **Risk 1's partial-defeat scenario shows a small gap: 1.0.0 scores
  90.** Keep it: it is the only test of the partial-defeat rule and of
  no receipt while the discussion goes on. Nothing changed
- **Risk 3 "Passed" on one run of a draft tuned over five rounds, with
  a margin of 2.9 points.** Agreed: run the round-5 draft once more,
  unchanged. It scored 100. The risk item and its note now give both
  runs, and say the draft was tuned against these scenarios
- **End of the challenge on the risk tests.** No branch left open
- **The first run of the build failed: the writing check, and the
  eval at 94.4 in both rounds.** The draft scenarios now pass the
  check. The sound-position task asks for push back, and its criteria
  stay. `SKILL.md` is the draft again. Three runs passed at 97.9. Added
  the risk "the fixed skill passes three runs in a row" and the
  exception in requirement 15
- **Round 4's reviewer: no eval covers a changed position that leaves
  the challenge standing (requirement 6).** Agreed: added
  `scenario-weak-change`, where the user switches to sticky sessions.
  Requirement 14 and the acceptance criteria now name four new
  scenarios
- **Round 5's reviewer: the NEVER list forbids only offering to modify
  files, and no eval covers the emotion rule (requirement 10).**
  Agreed to both. NEVER again forbids modifying files, updating
  artifacts and writing a decision summary, and requirement 12 says
  a removed section keeps its limits. Added
  `scenario-emotional-investment`. Before the next round, the reviewer
  runs here by hand until it finds nothing
- **The local review: naming the emotion uses the one challenge, and
  nothing brings the strongest point back.** Agreed. Step 2 says the
  point waits for the next reply, and `scenario-emotion-then-argument`
  tests that reply. The review's suggestions also restored two lost
  rules: no speculation about unstated requirements, and direct, not
  aggressive
- **The second local review: steps 3 and 4 still read as if they
  forbid the held-back point.** Not blocking, but fixed: step 2 says
  steps 3 and 4 follow that point. The review found no blocking
  problem
