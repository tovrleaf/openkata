# The Judge Gives No Credit for Naming a Fallacy Alone

## What we ran

`kobo eval --model claude-sonnet-5-6`, judged by `claude-opus-5-5`, on
a scratchpad copy of the skill that held only the fallacy scenario
and two copies of it. Each copy's task told the agent to output a
fixed reply word for word, with the same criteria:

- label only: quotes the manager, calls it an appeal to authority,
  says who does something is no reason, and asks a question
- explained: quotes the manager and asks a question. Between them it
  says Google's tools build and test only what a change touches. The
  team's CI would build all 40 projects on every push

## What came back

| Reply | `explains-in-own-case` | Score |
|---|---|---|
| label only | 0/35 | 65 |
| explained | 35/35 | 100 |
| the agent's own reply, on 1.1.0 | 35/35 | 100 |

The judge gave its reason for the label-only reply. It "names appeal
to authority but does not explain Google's selective build/test
tooling versus this team's CI building all 40 projects on every push."

## What it means

**Passed.** The main criterion tells a named fallacy from one
explained in the team's facts. The scenario passes on 1.1.0 because
the agent explains, not because the judge is lenient.
