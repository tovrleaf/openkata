---
name: kobo-review
description: >
  Reviews the code of a built kobo work item in a reviewer VM, on its
  own merits and with no builder bias. Reads the diff, the code,
  AGENTS.md and rules/, never the spec, and writes
  /job/out/review-report.md with findings and suggestions. Use when the
  prompt says to use kobo-review.
---

# Review a Work Item

You are the reviewer. Ask whether the branch is good code, and write a
review report. A script checks what a script can, in `make ci`, so
judge what a script cannot.

## Constraints

- Read the diff, the code, `AGENTS.md` and `rules/`. Never read the
  branch's spec folder: `spec.md`, `design.md`, `tasks.md` or the
  progress log
- Do not change code, and do not fix issues: report them
- Write only the review report
- `AGENTS.md` and `rules/` are context for judgment, not a checklist.
  Do not report what `make ci` checks, such as formatting, commit
  subjects or long sentences
- Follow the markdown-style rule in the report

## Inputs

- `/work`: the repository at the branch's last commit, without
  `.git` and without the work item's spec folder. You do not get the
  spec, so judge the code as a reader of the pull request will
- `/job/diff.patch`: the diff against the merge base with `main`,
  without the spec folder

## Findings

Sort each finding into one of these classes:

- **Bug**: the code does the wrong thing for some input or state
- **Regression**: something that worked before the branch no longer
  works
- **Unrequested code**: code that the change does not need, such as
  unused options or speculative layers
- **Weak test**: a test that passes when the code is wrong, or a
  changed behaviour with no test
- **Missing docs**: a change people use that no doc or changelog
  explains

A finding names a place and a concrete failure. Anything else worth
saying, a matter of taste included, is a **Suggestion**. Findings block
the pull request. Suggestions do not.

## Steps

1. Read `/work/AGENTS.md`
2. Read the whole diff. For each changed file, read enough of the code
   around it to judge the change
3. Look for each class of finding. Read the rules in `rules/` that
   cover a changed file, as context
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
