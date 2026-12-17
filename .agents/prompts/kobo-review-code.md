# Review Code

Review the current branch's code with a fresh agent, as the reviewer
of `kobo run` does, and write a review report.

Run this after the branch is built. `kobo run` runs the same review in
a VM. This prompt runs it by hand, on the host.

## Workflow

1. **Find the spec folder**, if the branch has one: `specs/NNNN-slug`
   for the number in the branch name. The reviewer must not read it
2. **Prepare the diff** in a new temporary folder, as `diff.patch`.
   Without a spec folder, leave out the last argument:

   ```bash
   git diff main...HEAD -- . ':!specs/NNNN-slug'
   ```

3. **Spawn a fresh agent** with no session context. Tell it to follow
   `.agents/skills/kobo-review/SKILL.md`, with these changes:
   - the repository is the current folder, not `/work`
   - the diff is the file above, not `/job/diff.patch`
   - the report goes to the temporary folder as `review-report.md`
   - it must not open anything under `specs/NNNN-slug`, or run `git
     log` or `git show`. Commit messages and the spec would tell it
     what the code is meant to do

   Pass the temporary folder's path and the spec folder's path, as a
   folder not to read. Pass nothing else from this session
4. **Save the report**: copy it to `specs/NNNN-slug/review-report.md`
   when the branch has a spec folder. Show the result to the user and
   remove the temporary folder. Do not fix anything as part of the
   review

## Constraints

- The reviewer never reads the spec, the task plan or the progress
  log
- `AGENTS.md` and `rules/` are context for judgment, not a checklist
- The reviewer reports findings and does not fix them
