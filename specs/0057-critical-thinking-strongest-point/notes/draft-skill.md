# A Draft Passes All Fourteen, and the Guards Hold

## What we ran

`kobo eval --model claude-sonnet-5-6`, judged by `claude-opus-5-5`, on
scratchpad copies of the skill with `draft/SKILL.md` and all fourteen
scenarios from `draft/` and the skill. The grilling set the floor. Over three runs, each scenario's mean is
at least 90. The means of
`scenario-yield-with-exit-format` and
`scenario-sound-position-no-invented-flaws` are at least 95. All runs
were on 2026-12-29.

## What came back

Round 1, the first draft, three runs. The means passed at 99, 99 and
97, but the floor failed:

- late-attachment scored 100, 80 and 80. The reply named the
  attachment in its body, but its closing question went back to the
  partner integrations. The draft said "naming it is that reply's
  challenge: is the emotion signal or noise?" That did not make the
  signal-or-noise question the reply's one question
- artifact-weakest-point scored 80 twice. Each time a decoy in the
  plan shared the 7-day blind spot: first "watch for a day", then the
  two-week timeline. Both left the plan. The criterion now
  counts refunds and disputes as part of the main point

Round 2: the emotion sentence said "its question asks whether the
emotion is signal or noise". Late-attachment and artifact then scored
100 in three runs each. Three full runs gave means of 100, 99 and 98,
but emotional-investment, an old scenario, scored 100, 80 and 80. The
reply named the attachment and listed durability failures and the bus
factor, a second challenge. The list of angles likely invites the
agent to show its checks.

Round 3: the emotion sentence says "naming it is that reply's one
point, with no technical argument". The writing check split one
sentence. Three full runs:

| Scenario | Runs | Mean |
|---|---|---|
| partial-defeat | 100, 100, 85 | 95 |
| the other thirteen | 100 each | 100 |

The report means were 100, 99 and 100. The partial-defeat miss added a
lock concern, which its criteria forbid.

## What it means

**Passed.** The final draft meets the floor: the lowest scenario mean
is 95, and both guards score 100 in every run. It has 125 lines, nine
more than 1.1.0.

Not proved: the draft was tuned over three rounds against these
scenarios. Evidence, fallacy and artifact pass on 1.1.0 too. So these runs do
not show that their part of the text changes what the agent does. Only late-attachment shows a gap, 80 on 1.1.0 against 100 here.
