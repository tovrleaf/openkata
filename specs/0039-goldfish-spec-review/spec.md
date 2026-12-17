---
status: Draft
depth: Standard
---

# Review the Plan with Fresh Eyes Before the Build

## Story

As the maintainer, I want an agent that has not seen the planning
conversation to read a finished plan before I approve it. It tells me
whether we are building the right thing and whether the spec is
complete enough to build. Gaps then cost a planning edit, not a
failed build.

As the maintainer, I want the word "validate" to mean this check
before the build, and "verify" to mean the check after it.

## Words

| Word | Meaning |
|---|---|
| work item | one idea and its branch, until it is merged |
| plan | `spec.md`, `design.md` when the depth is Deep, and `tasks.md` |
| validation, validator | checking the plan before the build: is it the right thing, and is it complete? |
| verification, verifier | checking the code after the build: does it do what the spec says? |
| review, reviewer | checking the code for quality and against our rules |
| builder | an agent that does one task |

## Background

Checked in the repository on 2026-12-14:

- `/validate-spec` (`.agents/prompts/validate-spec.md`) runs after
  the build. A fresh agent gets the `spec-validator` profile,
  `spec.md` and the diff against `main`, and never gets `tasks.md`.
  It writes `specs/NNNN-slug/validation-report.md`
- The published `spec-validator` profile (`profiles/spec-validator/`,
  1.0.0) describes that after-build check. `.agents/profiles/` links
  to it
- The published `spec-workflow` skill (1.3.0) calls its phase 5
  "Validate". Phase 5 writes `validation-report.md`, and mode
  detection uses that file to tell when a spec is complete
- Nothing checks a plan before the build. spec-workflow asks the user
  to confirm the spec and the tasks. The agent that wrote them is the
  one that shows them
- These files name `validate-spec`, `spec-validator` or
  `validation-report`: `AGENTS.md`,
  `docs/adr/0009-feature-development-workflow.md`,
  `web/docs/architecture/kobo.md`,
  `cmd/openkata-web/handlers.go`, the create-rule evals
  `scenario-2` and `scenario-3`, and `specs/0037-profile-evals`.
  Earlier specs keep their `validation-report.md` files as records
- Spec 0038 (`feature/0038-kobo`, Draft) plans `kobo`, a factory.
  The user plans a work item on the host and approves it with
  `kobo approve`. Builders then do its tasks in microsandbox VMs.
  After the build a validator and a reviewer run in fresh VMs. At
  commit `caff5f4` spec 0038 still calls the after-build check
  validation and uses `/validate-spec`. The plan is that spec 0038
  adds `/kobo-verify-spec` beside `/validate-spec`, and keeps both as
  they are

### The model this spec draws on

The Elephant-Goldfish Model (EGM,
<https://github.com/google/elephant-goldfish-model>, Apache-2.0)
was read on 2026-12-14. Its tagline is "Design with an elephant.
Review with a goldfish."

- The elephant holds the project context and drafts the spec.
  Goldfish reviewers read the draft and the sources it links to,
  without the earlier conversation. The user resolves trade-offs and
  approves the spec
- `/egm-review` runs five stages: zoom out with an inventive
  catalyst, a comprehension test, a critic review, a second zoom out
  and an implementation readiness review. The critic looks at design,
  structure and style. Each stage writes its own report, such as
  `comprehension_report.md`
- The comprehension reviewer gets the document alone and says back
  what it understood
- A consolidated report sorts findings as Blocker, Major or Nit, with
  a traceability matrix. A Blocker or a Major needs a checkable
  citation, a file path with a heading or a short quote, or is marked
  unverified
- It splits the document at a heading such as
  `## Detailed Implementation Plan` into a feature part and a
  detailed part
- `/egm-resolve` sorts each finding as PROPOSE FIX, CONTEST, ESCALATE
  or DECLINE, with at most one re-audit for each stage
- The review stops if the harness cannot start a fresh subagent
- Its README gives an example from a maintainer's project. The plan
  checked the change with `npm run build`. A reviewer that read the
  codebase found that this did not bundle the Worker the change
  modified

## Requirements

### The validator

- The validator checks a plan before the build. It answers two
  questions: are we building the right thing, and is the plan
  complete enough to build without asking?
- It runs in a fresh context. It gets the plan, the files the plan
  names and the code. It never gets the planning conversation
- It reads `spec.md` alone first, and writes back in its own words
  what it understood the feature to be. Where its account differs
  from the spec, the spec is unclear
- It checks that the tasks in `tasks.md` cover every requirement,
  and that no task does work no requirement asks for
- It checks the plan against the code: the files, commands and
  checks it names exist and do what the plan expects. A task's Verify
  command must exercise the change it verifies
- It reports findings and does not change the plan
- Each finding is a blocker, a major or a minor. A blocker or a major
  cites a file and a heading, a line or a short quote, or says it
  could not be checked
- It writes a report in `specs/NNNN-slug/`. The report states the
  plan's commit, so a later change to the plan shows the report is
  stale. The report's name is an open question

### Running it by hand

- `/validate-spec` runs the validator on the plan of the current
  work item, before the user approves it. It finds the spec as the
  current prompt does
- It runs only in a harness that can start a fresh agent. Without
  one it stops and says so
- The user decides on each finding: fix the plan, accept the risk
  or reject the finding. The decision goes in the report

### In kobo

- At the end of planning, `kobo` runs the validator in a fresh VM.
  The VM gets the files of the branch at `HEAD` and no planning
  conversation
- `kobo approve` shows the report's blockers and majors before it
  records the approval. Whether it refuses a plan without a current
  report is an open question
- The validator uses no feature of one harness alone. It is a
  profile and a prompt that any harness can run

### Renames

- The after-build check is called verification everywhere. The
  `/kobo-verify-spec` prompt of spec 0038 does it
- `/validate-spec` does the before-build check of this spec. It no
  longer checks code
- The files named in the background use the new words

## Out of Scope

- Building any of this before spec 0038 is built
- Changing the reviewer of spec 0038
- Running the validator in CI
- Validating specs that are already Implementing or Done
- Rewriting the reports of earlier specs

## Rejected Approaches

- None yet. The open questions below hold the choices

## Open Questions

The user chose to leave these for when the work starts. Each has a
recommendation.

- **Adopt EGM, vendor it or write our own?** Recommended: our own
  validator inspired by EGM, with fewer stages fitted to `spec.md`,
  `design.md` and `tasks.md`. It runs in any harness, and a kobo VM
  gives the fresh context. EGM is credited in
  `references/ACKNOWLEDGMENTS.md`. Installing the plugin ties us to
  its stages, report names and plugin support. A vendored copy must
  follow upstream
- **Which stages?** Recommended: comprehension (`spec.md` alone),
  completeness (tasks against requirements) and implementation
  readiness (the plan against the code). Leave out zoom out and the
  style critic. The clear-writing check covers style. A rejected
  stage goes under Rejected Approaches
- **One agent or one for each stage?** Recommended: one agent for
  each stage, run side by side, as EGM does, so the comprehension
  reader never sees the code. It costs more tokens
- **What happens to the published artifacts?** Recommended:
  - `spec-validator` 2.0.0 becomes the before-build validator, and
    a new published `spec-verifier` profile takes the after-build
    job
  - `spec-workflow` 2.0.0 adds a validation step at the end of
    phase 3. Phase 5 becomes "Verify" and writes
    `verification-report.md`. Mode detection reads both report names,
    so earlier specs stay complete
  - Both changes are breaking and get major versions
- **Does `kobo approve` require the report?** Recommended: it refuses
  a plan with no report, or with a report on an older commit. It does
  not refuse a plan with open blockers: it shows them, and the user
  still decides
- **The report's name.** Recommended: `plan-review.md`. A name such as
  `validation-report.md` would clash with the reports of earlier
  specs
- **Should the validator see `design.md`?** Recommended: yes, except
  in the comprehension stage
