# Validate Spec

Check a built feature against its spec with an agent that has no
builder bias, and write a validation report.

Run this after all tasks of a spec are built and before opening a
pull request.

## Workflow

1. **Resolve the spec** — The user may name one: a bare number
   (`23` → `0023`), words from the slug (`docs sec`), or a full
   directory name. Scan `specs/` for matches. One match: use it.
   Several: list them and ask. None: list the specs and ask. With
   no hint, use the path in `specs/_current`, then the session
   context.
2. **Confirm the spec** — Read `specs/NNNN-slug/spec.md` to check
   it exists. Update `specs/_current` to point to it.
3. **Get the diff** — Run `git diff main...HEAD`. If the work is
   already merged, use the commit range the user gives.
4. **Spawn a fresh agent** — Use a new agent with no session
   context. Give it the instructions in
   `profiles/spec-validator/spec-validator.md` and pass only:
   - the path to `specs/NNNN-slug/spec.md`
   - the raw diff, whole. Never tell the agent to skip part of it
   - the paths of the relevant source files
   - the validation report template in
     `skills/spec-workflow/references/spec-templates.md`

   Do not pass `tasks.md`, `design.md`, the progress log or any
   other session context.

   Ask the agent to end the report with a **Beyond the Spec**
   section. It lists every change in the diff that no requirement
   covers, says it was not checked, and suggests one of:
   - **Add to the spec**, while it is still Draft. Write the
     requirement as what is needed, not as what the code does
   - **Split out** into its own pull request or spec
   - **Accept**, for a small change the changelog fragment covers.
     It still needs a code review
5. **Report** — The agent writes
   `specs/NNNN-slug/validation-report.md`. Show the result to the
   user. If issues are found, the feature returns to the build
   phase. Do not fix them as part of validation. The user decides
   what happens to each change beyond the spec.

## Constraints

- The validator reads the spec and the code, never the task plan.
- The validator reports issues and does not fix them.
- The validator checks the code against the spec, not its quality.
  Changes beyond the spec are listed, not judged.
- Commit the report with the feature so the check is on record.
