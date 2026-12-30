---
name: kobo-plan
description: >
  Plans a kobo work item with the user, from its brief to an approved
  spec, design and tasks.md. Reserves the spec number with kobo number,
  runs a risk test for each untested assumption, and ends with kobo
  approve. Use in a work item's worktree when a session starts on its
  brief, or when the user says "plan this work item".
---

# Plan a Work Item

Turn the work item's brief into a plan the factory can build: `spec.md`,
`design.md` for a Deep spec, and `tasks.md`. The user approves the plan,
and `kobo approve` records it. After that, `kobo run` builds it without
the user.

Follow the `spec-workflow` skill, phases 1–3, within the limits of the
`spec-planner` profile. Write only under `specs/`, never change other
code, and stop when the plan is approved. The steps below say where
this skill differs.

## 1. Read the brief

- Check that you are in the work item's worktree: `git branch
  --show-current` gives `feature/<slug>`, or
  `feature/NNNN-<slug>` once it has a number
- Read the brief at `$(git rev-parse --git-dir)/kobo/brief.md`. It holds
  the idea in the user's words
- If the branch has a number already, a planning session ran before.
  Read `specs/NNNN-*/` and go on from where it stopped. If the folder
  holds `grilling.md`, read it too, and go on from the items in
  `## Spec` marked `Open.`. If it stopped in the risk or design
  challenge, go on from the last item under `## Risks` or `## Design`.

## 2. Specify

Follow spec-workflow phase 1, with these changes:

- **The number.** Do not pick the next number yourself, and do not
  make a branch. When you are ready to make the spec folder, run
  `kobo number` (or `bin/kobo number`). It pushes the number to the
  `specs-index` branch as the GitHub App. That reserves it. The work
  branch is not pushed. The command renames the branch to
  `feature/NNNN-<slug>` and prints the number on its last line.
  AGENTS.md allows this push. Then make
  `specs/NNNN-<slug>/` and write the folder's path to `specs/_current`
- **The depth.** Agree on Quick, Standard or Deep with the user, as
  spec-workflow says, and write it in the frontmatter
- **The status** stays `Draft` until `kobo approve` changes it

## 3. Grill the spec (Standard and Deep)

A Quick spec gets no grilling. Skip this step for it.

Grill a Standard or Deep spec with the `grill-with-docs` skill, after
`spec.md` is written and before you find the risks. The rules below
win where that skill differs: it says to go on relentlessly, and this
pass ends at a clear point. "Grill" means every pass. The passes that
challenge the risks, in steps 4 and 5, and a Deep spec's design, in
step 6, use `critical-thinking`. They keep one challenge until it is
defended, get no list, and do not count towards the check-in.

1. **List the open decisions first.** Read the brief, the spec and the
   code. Then show the open decisions as a numbered list, and say how
   many need the user. Write the list into `## Spec` of `grilling.md`
   before the first question
2. **Ask only what needs the user.** A decision goes to the user when
   its answer changes what gets built, is costly to undo, or is a
   matter of taste. Always ask about what the user will notice: an
   output format, a limit, what happens to existing data. Settle the
   rest yourself
3. **Show your assumptions together**, before the first question, as
   one short list with a reason of one line each. The user names the
   ones to change, and each becomes a question
4. **Ask one question at a time**, the hardest first, since it may
   settle others. Give your recommended answer
5. **Show progress**, such as "3 of 7". After each answer, look for a
   new decision. When you find one, say so and give the new total
6. **Check in once, after 10 questions** to the user. Ask whether to
   go on, stop, or split the spec. Assumptions do not count
7. **End clearly.** The pass is done when each decision is answered by
   the user or recorded as an assumption. Say that it is done

When the user says stop, each open decision becomes an assumption with
your recommended answer. Show them as one list. Make the last item of
`## Spec` say `**The user stopped the pass.**`, and name the decisions
that became assumptions.

- Put what the grilling decides into `spec.md`, or into `design.md` for
  a Deep spec
- Write no glossary entry and no ADR, though `grill-with-docs` would.
  You write only under `specs/`. A task can turn a decision into docs

### Record the grilling

Record it in `specs/NNNN-slug/grilling.md` as you go, so a resumed
session can see where it stopped. `## Spec` lists the decisions of the
spec. Write the list into it before the first question, one item per
decision, and update each item as it is settled. Add an item for a
decision you find during the pass. After the bold question, an item
says `User:`, `Assumed:` or `Open.`. An assumed item gives its reason.
A Deep spec's `## Design` lists the points raised against the design.
`## Risks` lists the points raised against the risk list and the risk
tests. Each of those items gives the point, the answer, and what changed
in the plan. They carry no mark. A section with no item says `None.`

```markdown
# Grilling: <title>

## Spec

- **Should the cache survive a restart?** User: No. A stale cache hid
  a bug last time. Added requirement 4 and a rejected approach
- **Which file holds the cache?** Assumed: `cache.json` next to the
  settings, as the other state files are
- **How long does an entry live?** Open.

## Risks

- **The list says `None.`, but the plan needs a quota.** Added the
  risk "API quota", with a risk test

## Design

- **The queue has no bound.** Defended: the producer is rate limited.
  Nothing changed
```

A pass on the spec ends when no item is `Open.`, as item 7 of step 3 says. When
the user stops it, the last item records that.

`kobo approve` refuses a Standard or Deep spec without `grilling.md`,
or whose `## Spec` section is missing or empty. It refuses an item
marked `Open.` too: settle it as the user's answer or as an
assumption. For a Deep spec it refuses a missing or empty `## Design`.

## 4. Find the risks (Standard and Deep)

Ask the user: **"What does this plan assume that nobody has seen
work?"** Give the assumptions you found too: a tool's behaviour you
only read about, a limit nobody measured, a format nobody parsed.

Each answer is a risk. List them in a `## Risks` section of `spec.md`,
one list item each, naming its note in backticks:

```markdown
## Risks

- **The toolchain in a VM** (`toolchain.md`). Go and templ install in
  a snapshot, and the tests pass in a VM that reaches only the Go
  proxy. **Passed** after two changes: ...
```

If the user and you find none, the section says `None.` A Quick spec
has no Risks section.

Then challenge the written list with the `critical-thinking` skill.
Argue the strongest case that the plan assumes something the list does
not name. This matters most when the list says `None.` Go on until the
user has defended the list or added the risk. A risk added this way
gets a risk test in step 5, like any other. Record the challenge in
`grilling.md` under `## Risks`, as "Record the grilling" in step 3 says.
Only a Standard or Deep spec has a risk list to challenge.

## 5. Run a risk test for each risk

A risk test is a small experiment on the host that shows whether the
assumption holds. Run each one with the user, before the plan is
approved:

1. Say what you will run and what result would prove the assumption
   wrong. Ask before anything that costs money, pushes, or changes
   files outside `specs/` and the scratchpad
2. Run it. Keep it small: minutes, not hours
3. Write what happened to `specs/NNNN-slug/notes/<note>.md`: what you
   ran, what came back, and what it means for the plan. Put the
   result in the risk's list item too
4. If the risk test failed, change the plan before going on. A risk
   test is not a task, and `tasks.md` holds only the build work

Then challenge each written result with the `critical-thinking` skill.
Ask: does the test prove the assumption, or only a friendly case of it?
In spec 0038 a usage limit could not be reached, so the test built one
from the CLI's messages. That proved the messages, not the limit. When
the challenge holds, run a stronger test. Or write what the test did
not prove, in the risk's list item and in its note. Record the
challenge in `grilling.md` under `## Risks`. Only a Standard or Deep
spec has risk tests to challenge.

`kobo approve` refuses a risk whose note is missing.

## 6. Design (Deep)

Follow spec-workflow phase 2. Use what the risk tests showed.

Then grill `design.md` with the `critical-thinking` skill, before you
write `tasks.md`. Only a Deep spec has a design to grill. Go on until
the user has defended each point it raised or changed the design. Put
what the grilling decides into `design.md`, and record it in
`grilling.md` under `## Design`, as "Record the grilling" in step 3 says.

## 7. Write tasks.md

Follow spec-workflow phase 3. The factory builds tasks in parallel, so
every task needs these fields:

```markdown
### 3. Parse the settings file
- **Status**: Pending
- **Goal**: One sentence on what the task achieves
- **Boundary**: `internal/settings/settings.go` and its test,
  `openkata.yaml` (new)
- **Key files**: `cmd/kobo/eval.go`
- **Depends**: 1, 2
- **Done when**: What must be true, specific enough to check
- **Verify**: `go test ./internal/settings/...`
```

- **Boundary** names, in backticks, every file or folder the task may
  change. A name in parentheses after a file says which part, such as
  `` `mk/dev.mk` (`ci`) ``. Two tasks whose boundaries overlap never
  run at the same time
- **Depends** names the tasks that must be Done first, or `None`
- Number tasks from 1, in the order they should run

## 8. Approve

Show the user the plan: the spec, the design and the tasks, with the
risk test results. When the user approves it, and only then, run
`kobo approve`. It checks the plan, sets the spec's status to
`Implementing` and commits the spec folder. It also copies the brief
into the folder as `brief.md`, so the branch holds it.

After approval, the `kobo watch` pane follows the run. The result of the
run comes to this session as a message from kobo run. When it comes,
tell the user the result and the next step. If the run passed, the
next step is to approve the pull request. If it failed, say what
failed and how to resume.

If `kobo approve` refuses the plan, fix what it lists, and ask the user
again when the fix changes the plan.

## Boundaries

- Write only under `specs/`, and `specs/_current`
- Run `kobo number` once, when the spec folder is made. Push nothing
  else
- Never run `kobo approve` without the user's approval in this
  session
