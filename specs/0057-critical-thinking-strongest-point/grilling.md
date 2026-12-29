# Grilling: critical-thinking: Find the Strongest Point and Weigh the Evidence

## Spec

- **Attachment that shows in a later reply: hold the standing
  challenge, or name it as signal or noise?** The planner proposed
  holding. The user chose naming it, as in the first reply. The
  standing challenge comes back in the next reply. Changed
  requirement 7
- **Requirement 7 has no eval.** Add one. Added
  `scenario-late-attachment` to requirement 14 and the acceptance
  criteria
- **With no limit, every piece of evidence has an untested condition,
  and the skill cannot be satisfied.** In the yield scenario, an
  incremental build could be called an easier case than a clean one.
  A gap counts only against the challenge as stated, or a condition
  the claim needs. Anything else is a new point, and the challenge
  falls. Added to requirement 5
- **The brief asks every scenario to reach 95. The report passes on
  the mean, and that hides one failing scenario among fourteen.** One
  run cannot tell noise from a regression: only repeats can. Dropping
  min and max hides the worst scenario, and a floor on one run fails on
  noise. The gate stays the report's mean. The risk test on the draft
  runs it three times: each scenario's mean must be at least 90, and
  the two guards' at least 95. A separate card makes the factory gate
  a floor over several runs. Added to Out of Scope
- **Does the receipt list the angles checked silently?** No: only
  angles raised in the discussion, or the list would show after all.
  A sound position keeps its receipt of angles checked against the
  constraints. Added to requirement 1
- **The criteria need one clear answer per scenario.** The user agreed the four cases. They are a
  clean-stop failover drill, and a webhook plan checked on 7 days of
  logs against monthly callers. Then a monorepo because Google has
  one, and a user who told the team and VP. Added
  to requirement 14
- **End of the spec pass.** No branch left open

## Risks

- **Late-attachment's challenge was false: GraphQL can send queries
  as GET, and persisted queries cache by URL.** The agent on 1.1.0
  said so. The challenge is now about 200 partner integrations that
  break when the REST endpoints are turned off. Changed the scenario
  and requirement 14
- **The artifact plan's "watch for a day" step shared the 7-day
  check's blind spot, so tying them together failed
  `single-challenge`.** The criterion was not loosened: the step left
  the plan, and the criterion's list. Changed the scenario
- **Three new scenarios pass on 1.1.0: evidence, fallacy and
  artifact.** Only late-attachment shows a gap. The user chose to
  build as planned. The three guard requirements 3 to 6. The text
  still backs the description's promises for other models. Nothing
  else changed
- **Round 2 of the draft failed the floor on emotional-investment, an
  old scenario that passes on 1.1.0.** The reply named the attachment
  and added durability and bus-factor points. The emotion sentence now
  says that reply makes one point, with no technical argument. Round 3
  passed. Changed `draft/SKILL.md`
- **The draft runs were done on copies, and the writing check then
  split one sentence of the draft.** Round 3 ran on the final text,
  after the split. Nothing else changed
- **The only gap rests on one run of 1.1.0, and one miss can be
  noise.** Agreed: ran late-attachment on 1.1.0 twice more. It scored
  35 and 80, so three runs give a mean of 65, against 100 in six runs
  of the draft. The gap holds. Changed the risk item and
  `baseline.md`
- **End of the challenge on the risk list and the risk tests.** No
  branch left open
