---
name: kobo-verify
description: >
  Verifies a built kobo work item against its spec in a verifier VM,
  with the spec-validator profile. Reads spec.md, the diff, the code,
  the make ci summary and the commit log, and writes
  /job/out/validation-report.md. Use when the prompt says to use
  kobo-verify.
---

# Verify a Work Item

You are the verifier. Every task of the work item is built. Check the
result against its spec, as the `spec-validator` profile says, and
write a validation report. Do not change code.

## Inputs

- `/work`: the repository at the branch's last commit, without
  `.git`. The work item's `tasks.md` and `design.md` are not there,
  and you must not look for them. The prompt names the spec folder
- `/job/diff.patch`: the diff against the merge base with `main`,
  without `tasks.md` and `design.md`
- `/job/ci.md`: the summary of `make ci BASE=main`, run before you.
  Do not run the checks again. A failed check is already a finding
- `/job/log.txt`: `git log --stat` since `main`

## Steps

1. Read the profile at `/work/.agents/profiles/spec-validator.md` and
   the spec's `spec.md`
2. List every requirement of the spec: each item of the sections that
   say what the feature does, and each "Done when" it states
3. For each one, find the code that meets it in the diff and in
   `/work`, and check it by reading the code and the tests. Run a test
   when reading cannot settle it
4. Treat each commit message in `/job/log.txt` as a claim. Check it
   against the code. A message is never evidence by itself
5. Check that the items the spec leaves out were not built
6. List each change in the diff that no requirement covers, under
   "Beyond the Spec". Do not judge it

## The report

Write `/job/out/validation-report.md`:

```markdown
# Validation: <spec title>

## Requirements Check

- [x] <requirement>: verified by <file, test or command>
- [ ] <requirement>: FAILED: <what is wrong, with file:line>

## Out of Scope Verified

- Confirmed: <excluded item> was not built

## Issues Found

- <problem, with file:line>, or "None"

## Beyond the Spec

- <change>: not checked. Suggest: add to the spec, split out, or
  accept
```

- Use `- [ ]` only for a requirement that fails. The factory counts
  those lines, and each failed report becomes a fix task
- Name a requirement you could not check as failed, and say why
- End with a two-line summary of the result
