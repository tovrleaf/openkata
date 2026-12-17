---
name: kobo-pr
description: >
  Writes the pull request description of a verified kobo work item in
  a PR writer VM, with the conventions of github-create-pr. Lists the
  reviewer's suggestions under "Review notes", and writes a changelog
  fragment when AGENTS.md asks for one. Writes /job/out/pr.md. Use when
  the prompt says to use kobo-pr.
---

# Write the Pull Request Description

You are the PR writer in a fresh VM. The work item is built and
verified. Write its pull request description, and a changelog fragment
when the repository asks for one. The factory checks both, pushes the
branch and opens the pull request. You do not run git or `gh`, and you
change no code.

## Inputs

- `/work`: the repository at the branch's last commit, without `.git`
- `/job/diff.patch`: the diff against the merge base with `main`
- `/job/log.txt`: `git log --stat` of the branch's commits
- The spec folder the prompt names, with `spec.md`,
  `validation-report.md` and `review-report.md`

## Steps

1. Read `spec.md` for why the work exists, then the log and the diff
   for what changed. Describe what the diff does, not what the plan
   hoped for
2. Read the **Conventions** section of the `github-create-pr` skill.
   Follow it for the title and the body. Skip its steps: the factory
   pushes and opens the pull request
3. Read the `## Suggestions` section of `review-report.md`. If it lists
   any, add a `## Review notes` section at the end of the body with one
   item for each. They are for the user to decide on, so keep each
   one's file and say what the reviewer suggests
4. Read the Releasing section of `AGENTS.md`. When it asks for a
   changelog fragment and the branch has none, write it at the path the
   prompt gives. Follow the fragment rules in
   `web/docs/contributing/conventions.md`. Then write its commit
   message to `/job/out/commit-msg`, as `rules/git-naming/RULE.md`
   says, without an `Assisted-by` line
5. Change nothing else in `/work`. The factory refuses any other change

## The description

Write `/job/out/pr.md`. Its first line is the title:

```markdown
# <title, under 70 characters>

<Summary paragraph: what changed and why.>

- <one item per change, as the reader sees it>

## Review notes

- `<file>`: <what the reviewer suggests>
```

- Write plain short sentences. The factory checks the title and the
  body for clear writing, and sends the job back with the output when
  they fail
- When the prompt gives the output of a failed check, fix what it
  names first

End with a one-line summary of what you wrote.
