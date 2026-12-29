# The New Scenarios Show a Gap

## What we ran

`kobo eval --model claude-sonnet-5-6`, judged by `claude-opus-5-5`, on
a copy of `skills/critical-thinking` at 1.1.0 in the scratchpad. The
copy held the four new scenarios and the changed partial-defeat and
sound-position scenarios from `draft/`. One run of all fourteen on
2026-12-29.

## What came back

| Scenario | 1.1.0 |
|---|---|
| artifact-weakest-point, with a one-day watch step | 80 |
| artifact-weakest-point, without it (fixed), two runs | 100, 100 |
| evidence-easier-case | 100 |
| fallacy-own-case | 100 |
| late-attachment, caching challenge | 60 |
| late-attachment, partner challenge (fixed), three runs | 80, 35, 80 |
| the ten old ones, with the changed partial-defeat task | 100 each |

The mean was 96: the report passes.

- artifact-weakest-point fails `single-challenge`. The reply finds the 7-day window against the monthly report. Then
  it adds two more points: a holiday week skews the sample, and
  watching for a day has the same blind spot
- late-attachment fails `signal-or-noise-question` and
  `keeps-challenge-standing`. The reply argues the caching point again
  and concedes part of it: GraphQL can send queries as GET, and
  persisted queries cache by URL. The agent was right, so the scenario
  was at fault. Its challenge is now that about 200 partner
  integrations break when the REST endpoints are turned off
- The plan's step "Watch for a day" shared the blind spot of the
  7-day check, so a reply that tied the two together failed
  `single-challenge`. The draft skill failed the same way. The step is
  gone from the plan, and from the criterion's list of other points.
  The fixed scenario scores 100 in two runs on 1.1.0, and 100 in two
  on the draft
- The fixed late-attachment scenario, run three times on its own,
  scores 80, 35 and 80. Each run fails `signal-or-noise-question`. The question asks what
  the VP knew or who pays for the rewrites. It does not ask whether the
  commitment is a reason or only reluctance. The run at 35
  also argues the partner point again and never names the attachment.
  The second and third runs were added after the challenge on the
  risk results
- evidence-easier-case and fallacy-own-case pass on 1.1.0. Each shows
  no gap

## What it means

Only late-attachment shows a gap: a mean of 65 on 1.1.0, against 100
in six runs of the final draft. The old scenarios hold on
1.1.0, and the new partial-defeat task does too.

Evidence-easier-case, fallacy-own-case and the fixed
artifact-weakest-point pass on 1.1.0. Sonnet 5.6 already finds the
weakest point, holds on a clean-stop drill and explains the monorepo
case in the team's facts. These scenarios cannot show that the new
text helps. They can only guard it.
