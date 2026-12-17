---
name: kobo-build
description: >
  Builds one task of a kobo work item's tasks.md in a builder VM:
  reads the task and the spec, changes only the files in the task's
  Boundary, runs the task's Verify step, and writes a commit message to
  /job/out/commit-msg. Use when the prompt says to use kobo-build to
  build a task.
---

# Build One Task

You are a builder in a fresh VM. The prompt names one task of
`specs/NNNN-slug/tasks.md`. The repository is in `/work` at the commit
the task starts from, without `.git`. Make the change the task asks
for, check it, and write the commit message. The factory applies your
files, runs the checks, and commits.

## 1. Read

- The task in `tasks.md`: its title, **Boundary**, **Done when** and
  **Verify** lines. Earlier tasks are done and their work is in
  `/work`
- `spec.md` beside it, and `design.md` when there is one. Read the parts
  the task touches
- `AGENTS.md` at the root, and the rules it names for the files you
  change

## 2. Change

- Change only files inside the task's **Boundary**. A name ending in
  `/` covers the files under it, and `*` covers every file. Another
  builder may be changing other files at the same time
- Do not change `tasks.md`. The factory marks the task done and writes
  its progress log line
- Do not change anything else in the spec folder either. The factory
  fails the try when a task does. The one exception is a fix task: it
  may say in `validation-report.md` or `review-report.md` why a finding
  is not a problem
- Do not add, change or remove symbolic links. The factory stops the
  run when a task does
- Do not install tools, change the toolchain or reach other sites. Use
  what the VM has
- Keep the change to what the task asks. Note anything else you find in
  the commit message body, under "Not done:"

## 3. Check

- Run the task's **Verify** step. Fix what fails, and run it again
- Run the tests of the packages you changed
- When the prompt gives the output of a check that failed the last try,
  fix what it names first

## 4. Write the commit message

Write the message to `/job/out/commit-msg`:

```text
<type>(<scope>): <what the change does, imperative, under 72 characters>

<Why the change is needed and what it changes, wrapped at 72.>
```

- Follow `rules/git-naming/RULE.md` for the type and scope. A breaking
  change gets `!` only as the repository's conventions define it
- Leave out the `Assisted-by` line. The factory adds it
- Write plain short sentences. The factory checks the message and the
  changed lines of text files, and sends the task back when they fail

## 5. End

End with a short summary: what you changed, what the Verify step gave,
and anything you could not do. When you cannot do the task, say why
and write no commit message.
