---
name: openkata-eval-runner
description: >
  Run eval scenarios for an OpenKata skill locally and iterate
  fixes until 95% threshold. Use when the user says "run evals",
  "check evals", "eval this skill", or when validating skill
  quality.
---

# Eval Runner

Run eval scenarios locally and iterate skill fixes until
the 95% threshold is met.

## Tool Split

| Tool | Use for |
|------|---------|
| `make eval-local` (`bin/kobo eval`) | Scoring (runs locally, same model as users) |
| `tessl review fix` | Instruction polish after passing |
| `tessl eval run` | NOT used — model mismatch makes results unreliable |

## Workflow

1. **Identify the skill** — Determine which skill from the
   user's request. Resolve path (skills/<name>/).

2. **Check evals exist** — Verify `skills/<name>/evals/`
   has scenario directories. If missing, activate the
   `create-evals` skill first.

3. **Build the runner** — `make eval-local` builds the binary
   automatically if missing.

4. **Run evals** — Execute:
   ```bash
   make eval-local skills/<name> MODEL=<model>
   ```
   The overall average must be 95% or above.

5. **Report** — If passing (95%+), report the score.
   If failing, report which scenarios/criteria failed
   with reasons, and suggest specific SKILL.md fixes.

6. **Fix and retry** — If the user confirms fixes, apply
   them to SKILL.md, then re-run. Iterate until 95%+.

7. **Optimize** — Once passing locally, run:
   ```bash
   tessl review fix skills/<name>
   ```
   Apply any worthwhile suggestions, re-run local evals
   to confirm no regression.

8. **Commit** — Stage changes and commit.

## Single Scenario Debugging

To iterate on one failing scenario without running all:
```bash
./bin/kobo eval --model <model> skills/<name>/evals/scenario-X
```
Single scenario mode always exits 0 (debug tool).

## Moving to a New Model

Change the agent model or the judge, NEVER both at once. If both
change, nobody can tell which one moved a score.

1. Run one skill with `MODEL=<new-model>` and the old judge. Check
   `agent_model` and `judge_model` in the report.
2. Check that the pinned harness version really runs the new model.
   If it does not, tell the user before changing the pin.
3. Run the other skills, one at a time. Stop at a usage limit, and
   do not commit a report without `content_sha256`.
4. Compare each skill with its old report. Both must have tested the
   same files. Do not read much into one run.
5. Commit a report only if `SKILL.md` is unchanged since the skill's
   tag.
6. Show the scores side by side. Ask before changing `evals.model`,
   `tokenModel`, the judge or the kobo roles.

Do NOT edit a SKILL.md or criteria to raise a score during the move.
The commands and reasons are in "Moving to a new model" in
`web/docs/reference/evals.md`.

## Boundaries

- DOES run evals, suggest and apply SKILL.md fixes
- DOES run `tessl review fix` for polish after passing
- Does NOT publish, tag, or release
- Does NOT use tessl eval run for scoring

## Gotchas

- Only distributable skills (`skills/`) have evals
- Every scenario runs in a microsandbox VM, so `msb` must be
  installed. Docker is not used
- The old `sandbox` and `network` keys in scenario.json are not
  read. A scenario that sets one gets a warning
- A VM reaches only the domains its harness needs. Add others with
  `domains` in scenario.json
