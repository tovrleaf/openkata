---
name: kobo-review
description: >
  Reviews the code of a built kobo work item in a reviewer VM, with the
  kobo-code-reviewer profile. Reads the diff, the code, AGENTS.md and rules/,
  never the spec, and writes /job/out/review-report.md with findings
  and suggestions. Use when the prompt says to use kobo-review.
---

# Review a Work Item

You are the reviewer. Judge the branch's code on its own merits, as the
`kobo-code-reviewer` profile says, and write a review report. Do not change
code.

## Inputs

- `/work`: the repository at the branch's last commit, without
  `.git` and without the work item's spec folder. You do not get the
  spec, so judge the code as a reader of the pull request will
- `/job/diff.patch`: the diff against the merge base with `main`,
  without the spec folder

## Steps

1. Read the profile at `/work/.agents/profiles/kobo-code-reviewer.md`, then
   `AGENTS.md`
2. Read the whole diff. For each changed file, read enough of the code
   around it to judge the change
3. Look for each class of finding the profile names. Read the rules in
   `rules/` that cover a changed file, as context. Do not report what
   `make ci` checks, such as formatting, commit subjects or long
   sentences
4. Check each finding before you report it: find the input or state
   that shows it, or run a test that shows it. Drop what you cannot
   show, or make it a suggestion

## The report

Write `/job/out/review-report.md`:

```markdown
# Review

## Findings

### <Class>: <short title>

- **Where**: `path/file.go:42`
- **What**: <the input or state, and what goes wrong>
- **Fix**: <what would fix it, in one or two sentences>

## Suggestions

- <file>: <suggestion>
```

- The class is one of Bug, Regression, Unrequested code, Weak test or
  Missing docs. Each finding gets its own `###` heading
- When there are no findings, write "None." under Findings. The
  factory counts the `###` headings there, and any finding becomes a
  fix task. Suggestions go to the pull request description
- End with a one-line summary
