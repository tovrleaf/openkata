---
name: openkata-review-skill
description: >
  Lints, reviews, and optimizes a skill using the Tessl toolchain. Validates
  structure, evaluates quality, and applies improvements. Use when the user
  creates a new skill, updates an existing skill, asks to review or optimize
  a skill, or says "lint", "review", or "optimize" in the context of skills.
---

# Review Skill

Run the Tessl quality pipeline on a skill — lint, review, optimize. Works
on both new and updated skills in `.agents/skills/` or `skills/`.

## Workflow

1. **Identify the skill** — Determine which skill to review from the
   user's request. Resolve the directory path. If ambiguous, list
   available skills and ask.

2. **Lint** — Run `tessl skill lint <skill-directory>`. Fix any
   structural issues before proceeding.

3. **Review** — Run `tessl review run <skill-directory>`. Read the
   full output: scores, suggestions and warnings. This context is
   needed for changelogs and commits.

4. **Optimize** — Run `tessl review fix <skill-directory>`.
   Read the diff and suggested changes. Apply improvements that make
   sense. If the interactive prompt blocks, apply the diff manually.

5. **Re-lint** — Run `tessl skill lint <skill-directory>` again to
   confirm the optimized skill is still valid.

6. **Report** — Summarize what changed, the before/after review score,
   and any remaining warnings.

7. **Persist score** — After review, record the final score
   with `make quality skills/<name> SCORE=<n>`. It writes a
   quality file in `evals/quality/` for the version in the
   frontmatter, with the hash of the SKILL.md. This keeps
   scores queryable without re-running tessl, and the site
   reads them from there. Never put a score in
   `.tessl-plugin/plugin.json`.
   Then run `scripts/check-security.sh main` for the static
   security scan. For each HIGH or CRITICAL finding, fix it, or
   tell the user why it looks safe. Only the user accepts it,
   with `make security-accept`. The release records the full
   scan with `make security`.

8. **Quality checklist** — If `skills/create-skill/` and
   `skills/create-skill/references/skill-design-checklist.md` both
   exist, run the checklist against the reviewed skill. Report
   findings. A missing `## Boundaries` section is a blocking
   failure — do not pass the review without it. If either path
   is missing, skip silently.

9. **Pinned versions** — Run this skill's
   `scripts/check-pins.sh <skill-directory>`. It lists each tool run
   by `npx` without an exact version, and each eval fixture
   dependency with `^`, `~`, `*` or `latest`. Any line it prints is a
   blocking failure: pin it to the version the skill was tested with.

10. **Feed learnings back** — After every review, check whether the
    insights could improve `create-skill` or the skill design
    checklist. If a pattern keeps surfacing (e.g., a common mistake,
    a better convention), ask the user if they want to update the
    skill creation workflow so future skills benefit.

## When Applying Improvements

- **Generalize from feedback.** Don't overfit fixes to specific cases.
  A skill will be used across many different prompts — ensure changes
  apply broadly, not just to the example that surfaced the issue.
- **Look for repeated patterns.** If the agent keeps writing the same
  helper script or taking the same multi-step approach when using a
  skill, bundle that into `scripts/` so every future invocation
  benefits.
- **Explain the why.** When adding instructions, explain reasoning
  instead of using heavy-handed `ALWAYS`/`NEVER` rules. Agents respond
  better to understanding why something matters.
- **Keep it lean.** Remove instructions that aren't pulling their
  weight. If something isn't improving outputs, cut it.

## Example Scenario

User: "Review the create-adr skill."

1. Runs `tessl skill lint skills/create-adr` — passes
2. Runs `tessl review run skills/create-adr` — 99%
3. Runs `tessl review fix` — no changes needed
4. Runs checklist — all sections pass
5. Reports: 99%, no blocking issues, one orphaned file warning

## Boundaries

**DOES:**
- Run tessl lint, review, and optimize on skills
- Run the skill design checklist and the pinned-versions check
- Suggest improvements and feed learnings back

**Does NOT:**
- Create new skills
- Publish or release skills
- Modify `create-skill` without asking

## Gotchas

- `tessl review fix` asks before it applies its changes. Apply them
  by hand when the prompt can't be answered.
- Markdown links in SKILL.md are validated by the linter as file paths
  relative to the skill directory. Use plain text references for files
  outside the skill folder.
