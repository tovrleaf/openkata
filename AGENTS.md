# AGENTS.md

## Project overview

Open Kata is a collection of portable agent skills and rules
following the Agent Skills specification. Skills live in
`skills/`, rules in `rules/`, and local companions in
`.agents/skills/` and `.agents/rules/`.

## Build and test

```bash
# Build binaries (always output to bin/)
go build -o bin/openkata-mcp ./cmd/openkata-mcp/
go build -o bin/openkata-web ./cmd/openkata-web/
go build -o bin/generate-versions ./cmd/generate-versions/
go build -o bin/kobo ./cmd/kobo/

# List skills and rules
make skills
make rules
```

Never run `go build` without `-o bin/`. Binaries at the
project root indicate a build error.

## Before pushing

```bash
make ci
```

Run it before every push. It runs every check the pull request
build runs, against `main`, and lists each one that failed.
`BASE=<ref>` sets another base, and `ONLY=templates,tests` runs
some of the checks. Each check, and how to fix it, is on
[`web/docs/contributing/checks.md`](web/docs/contributing/checks.md).
It fails when the committed `_templ.go` files
differ from what `templ generate` writes, with the version
`go.mod` names. It also fails when the README badge counts are
stale: run `make badges` after adding or removing a skill, rule or
profile.

Before opening a pull request for a spec'd feature, run
`/validate-spec`. It has a fresh agent check the diff against
`spec.md` alone and writes
`specs/NNNN-slug/validation-report.md`. See
[`.agents/prompts/validate-spec.md`](.agents/prompts/validate-spec.md).

`/kobo-verify-spec` and `/kobo-review-code` run the factory's verifier and
reviewer by hand on the current branch, each with a fresh agent.
`/kobo-verify-spec` checks the branch against `spec.md` and writes
`validation-report.md`, as `/validate-spec` does. `/kobo-review-code`
judges the code with the `kobo-review` skill, without the spec,
and writes `specs/NNNN-slug/review-report.md`. See
[`.agents/prompts/`](.agents/prompts/).

## Withdrawing a spec

A spec that will not be built gets `status: Withdrawn`, from any
status. Only the user decides to withdraw a spec: ask first. Add one
line under the title that gives the date and the reason. Keep the
folder and its number, which no other spec takes. `kobo approve`
refuses a withdrawn spec.

## The factory

`kobo` turns an idea into a pull request. `kobo new` makes a work
item's branch and a worktree with four Herdr panes, and you plan
it with the `kobo-plan` skill. `kobo approve` builds `bin/kobo` in
the main checkout and starts the run. When the run ends, `kobo run`
sends its result to the planner pane. The run
builds each task in a microsandbox VM and commits it on the host. It
then runs `make ci`, the verifier and the reviewer, and opens the
pull request. `kobo number`, `kobo run` and `kobo push` push as the
GitHub App. `kobo number` pushes `specs-index`, not the work branch.
With `factory.board` set, kobo keeps a card for each work item on a
GitHub Projects board, written with your `gh` login. `kobo status` lists the work items, and `--watch`
redraws the list. `kobo watch`
follows a run and shows its result, and `kobo eval` runs a skill's
evals. The method lives in the `kobo-*` skills in
`.agents/skills/`. See
[`web/docs/architecture/kobo.md`](web/docs/architecture/kobo.md).

`openkata.yaml` at the root holds the settings of `kobo run` and
`kobo eval`: the roles and models, the limits and the toolchain a VM
needs. It is committed and holds no secrets. The Claude token is read
from `CLAUDE_CODE_OAUTH_TOKEN` or `~/.config/openkata/claude-token`.

## Code style

### Go

- Standard `go fmt` formatting
- Build must pass with zero warnings

### Testing

- See [`rules/go-testing/RULE.md`](rules/go-testing/RULE.md)
  for full conventions

### Bash

- `#!/usr/bin/env bash` with `set -euo pipefail`
- 2-space indent, 80 char line limit
- `[[ ]]` not `[ ]`, `"${var}"` not `$var`
- See [`rules/bash-style/RULE.md`](rules/bash-style/RULE.md)
  for full conventions

### Markdown

- Wrap prose at 72–80 characters
- ATX headings, `-` for lists, fenced code blocks
- See [`rules/markdown-style/RULE.md`](rules/markdown-style/RULE.md)
  for full conventions

## Writing

Use the `clear-writing` skill on all text that people read,
before you commit it. This covers docs, READMEs, site pages
(`web/docs/` and the `.templ` templates), `CHANGELOG.md`,
`RATIONALE.md`, `SKILL.md`, `RULE.md`, commit messages and pull
request descriptions.

`make ci` runs the skill's check script on the changed lines of
text files and on each commit message since `main`. Check a message
before you commit it with `make commit-check MSG=<file>`, which also
checks the subject format. To check files by hand:

```bash
python3 .agents/skills/clear-writing/scripts/check.py \
  --changed HEAD <files>
python3 .agents/skills/clear-writing/scripts/check.py - < msg.txt
```

Check a pull request description the same way, with `-`.

Fix only the sentences it flags, as the skill describes. This
applies to how agents write in this repo. No skill or rule
may depend on `clear-writing` or tell other agents to use it.

## Git

Follow [`rules/git-naming/RULE.md`](rules/git-naming/RULE.md)
for branch names, commit messages, and the `Assisted-by`
trailer. See the `commit-conventions` skill for the full
commit workflow.

- If `HC_TERMINAL_ID` is set, you are in the Herdr app: read and
  follow [`HERDR.md`](HERDR.md) before you create a branch
- Do not push without explicit user confirmation
- Do not force push without explaining the impact first
- Commit freely when asked, but pushing is a separate action
- `make push` pushes the branch and any tags that were not
  pushed yet, after asking. The user runs it, except when the
  agent opens a new pull request: the user has authorized the
  agent to run `make push YES=1` then, before creating the
  PR. Never push at any other time without confirmation
- `kobo number` adds a line to `spec-numbers.txt` on the
  `specs-index` branch and pushes it, which reserves the spec
  number. Then it renames the work item's branch to
  `<type>/NNNN-<slug>` without pushing it. The user has authorized
  the agent to run it once, when planning makes the spec folder. It
  pushes only `specs-index`, as the GitHub App
- `kobo run` pushes the branch as the GitHub App once, when it
  opens the pull request of a work item that passed verification.
  The user approved that push with `kobo approve`
- `kobo push` pushes the current branch as the GitHub App. Once a
  kobo branch's pull request is open, push the branch with
  `kobo push`, never `make push`
- `/finish` pushes fixes to the branch of its pull request without
  asking. The user authorized those pushes by invoking it. It
  pushes a kobo branch with `kobo push`, and any other with
  `make push YES=1`. It never force pushes

## Skills and rules

- Distributable artifacts must be platform-agnostic
- Skills: SKILL.md under 500 lines, target 95%+ on
  `tessl review run`
- Rules: RULE.md under 100 lines, every convention literally
  enforceable
- Each artifact gets a CHANGELOG.md (Keep a Changelog format)
- External sources go in `references/ACKNOWLEDGMENTS.md`
- Do not run `tessl` CLI commands without asking the user first

## Symlinks

Distributable artifacts are symlinked into `.agents/` for
local use:

    .agents/skills/create-adr -> ../../skills/create-adr
    .agents/rules/bash-style -> ../../rules/bash-style

Claude Code reads slash commands from `.claude/commands`, which
links to the local prompts, so each file in `.agents/prompts/`
is a command:

    .claude/commands -> ../.agents/prompts

## Releasing

- The site and the MCP server are released by the deploy workflow on
  every merge that changes `cmd/`, `internal/`, `web/`, `go.mod` or
  `go.sum`. Commit types choose the number. Do not tag a release by
  hand, except for v1.0.0
- Mark a breaking change with `!`, as the
  [conventions](web/docs/contributing/conventions.md#what-counts-as-a-breaking-change)
  define it
- A pull request that changes those paths adds a changelog fragment,
  `.changes/<branch-without-type>.md`. Never edit the root
  `CHANGELOG.md` for a release. See
  [conventions](web/docs/contributing/conventions.md#changelog-fragments)
- Distributable artifacts get git tags:
  `skills/<name>/v<version>`
- Local artifacts (in `.agents/`) are not tagged
- Changelogs must not mention dev-only files
  (`.tessl-plugin/`, `.tesslignore`, tessl.json)
