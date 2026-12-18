# Verify Spec

Check a built work item against its spec with a fresh agent, as the
verifier of `kobo run` does, and write a validation report.

Run this after all tasks of a spec are built. `kobo run` runs the same
check in a VM. This prompt runs it by hand, on the host.

## Workflow

1. **Resolve the spec**: as `/validate-spec` does. With no hint, use
   the spec number in the branch name
2. **Prepare the inputs** in a new temporary folder:
   - `diff.patch`: the diff without the plan:

     ```bash
     git diff main...HEAD -- . ':!specs/NNNN-slug/tasks.md' \
       ':!specs/NNNN-slug/design.md'
     ```

   - `ci.md`: the output of `make ci BASE=main`. Run it and keep its
     summary even when it fails
   - `log.txt`: `git log --stat main..HEAD`
3. **Spawn a fresh agent** with no session context. Tell it to follow
   `.agents/skills/kobo-verify/SKILL.md`, with these changes:
   - the repository is the current folder, not `/work`
   - the inputs are the three files above, not `/job/...`
   - the report goes to `specs/NNNN-slug/validation-report.md`
   - it must not open `tasks.md` or `design.md` of the spec, or run
     `git log` with patches. The diff and the log are its history

   Pass the spec folder's path and the temporary folder's path. Pass
   nothing else from this session
4. **Report**: show the result to the user. Do not fix anything as
   part of verification. Remove the temporary folder

## Constraints

- The verifier reads the spec and the code, never the task plan
- The verifier reports issues and does not fix them
- `/validate-spec` stays as it is
