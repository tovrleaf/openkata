---
status: Draft
depth: Standard
---

# Ponytail for Reviews and Builders

## Story

As the maintainer, I want to try ponytail in the factory. Its review
should check each work item's code, and its coding style should make
builders write less code. I want to choose how ponytail is installed,
and to measure whether it helps before I keep it.

## Words

This spec uses the plain words of spec 0038: factory and `kobo`, work
item, builder, verifier and reviewer.

## Background

Read on 2026-12-14 from `DietrichGebert/ponytail`, release v5.4.0
(commit `4b36f09c2754e7663f93afe1ee8b79b684e59356`, MIT licence):

- Ponytail is one prompt, `skills/ponytail/SKILL.md`, plus six command
  skills: `ponytail-review`, `ponytail-audit`, `ponytail-debt`,
  `ponytail-gain`, `ponytail-help` and `ponytail-task-to-pr`. Its
  `AGENTS.md` is a compact version for agents that read a rules file
- `ponytail-review` reviews a change. It asks whether the logic is
  right and safe, and whether it holds under the expected load. It
  also asks whether risky code is tested, whether it is fast, and
  whether every line is needed. It reads the diff and the code the
  change touches: callers, called functions, tests and the README
- It sorts findings into three groups. **Must fix** is a bug, a
  security hole, data loss or a break at the expected load. **Should
  fix** is risky code without a test, real slowness, duplication, a
  function that mixes jobs, or code that should not exist. **Nice to
  have** is a small speed-up or a shorter form. It ends with a
  verdict, such as `Verdict: fix 1 and 3 first.`
- `ponytail-review` has no levels. The levels belong to the
  always-on `ponytail` skill, which shapes how an agent writes code:
  - **lite**: build what was asked, name the smaller option in one
    line and let the user pick
  - **full**: the default rules
  - **ultra**: also question the request, and push back on any part
    the need does not justify
- The level is set with `/ponytail lite|full|ultra|off`, in
  `~/.config/ponytail/config.json` or with `PONYTAIL_DEFAULT_MODE`.
  The Claude Code plugin keeps it in `~/.claude/.ponytail-active`
- Ways to install it, from its `INSTALL.md`:
  - a Claude Code or Codex plugin from its marketplace
  - `npx skills add DietrichGebert/ponytail`
  - copying `AGENTS.md` or a rules file into a project
  - a clone, for some agents
- Its band and board work in the interactive Claude Code only, not in
  `claude -p`
- `ponytail-task-to-pr` turns a task into a reviewed pull request in a
  worktree. It overlaps with `kobo`
- Its README reports, for Claude Code with Opus 5.5 over 39 tasks:
  53% less code, 41% less time, 26% less cost. It also reports 98% of
  risky logic with a test, against 68% without it. These are its own
  numbers
- Spec 0038 gives the factory a reviewer with a local `kobo-code-reviewer`
  profile and settings in `openkata.yaml`. It also adds a job log of
  time, tokens and results, and `kobo eval` for scenario evals

## Requirements

### Installing

- Ponytail is pinned to one commit, named in `openkata.yaml`. Moving to
  a new release is a change to that line
- How it gets into the VM is the first open question. Whatever the
  answer, the VM snapshot holds it, and its name hashes the pinned
  commit, as the toolchain does in spec 0038
- `references/ACKNOWLEDGMENTS.md` credits ponytail and its licence

### Reviewing

- `factory.roles.reviewer.skill` chooses the reviewer's instructions:
  `kobo-code-reviewer`, the default, or `ponytail-review`
- With `ponytail-review`, a Must fix or Should fix finding becomes a
  task in `tasks.md`, as a bug or broken rule does in spec 0038. A
  Nice to have goes to the pull request description under "Review
  notes"
- The review report keeps ponytail's numbering, groups and verdict

### Building

- `factory.roles.builder.ponytail` sets the builders' level: `off`,
  `lite`, `full` or `ultra`. The default is `off`
- `kobo` writes the level into the VM's ponytail settings before the
  builder starts. It does not depend on a slash command

### Measuring

- The job log records which reviewer skill and which ponytail level
  each job used
- A measurement runs the same tasks with ponytail off and with the
  chosen level, and compares lines changed, time, tokens, verifier
  results and review findings. The result goes in the docs before
  the default changes

### Docs

- `web/docs/architecture/kobo.md` explains the ponytail settings and
  the measurement
- `web/docs/reference/evals.md` says how to measure a level

## Out of Scope

- `ponytail-task-to-pr`. `kobo` already turns a task into a pull
  request
- `ponytail-audit`, `ponytail-debt` and `ponytail-gain`
- The band and the board, which need the interactive Claude Code
- Ponytail in the planning session on the host

## Rejected Approaches

- **Ponytail as the reviewer in spec 0038.** The user wants to choose
  how to install it first

## Open Questions

- **How is ponytail installed?** The options, each pinned to one
  commit:

  | Option | How | For | Against |
  |---|---|---|---|
  | Copy | Its skill files are committed in this repo, such as `third_party/ponytail/` | Works offline, and diffs show every change it makes | An update is a manual copy, and the repo holds someone else's files |
  | Remote | The snapshot build fetches the pinned commit from GitHub | Nothing third-party in the repo, and an update is one line | The build needs GitHub, and the commit can be deleted upstream |
  | Mirror | A fork or mirror under our account, fetched by the snapshot build | We control what stays available, and an update is one line | One more repo to keep in step |
  | Plugin | The harness installs it as a plugin, such as `claude plugin install ponytail@ponytail` | The way its author supports it, with its hooks | Each harness installs it its own way, which works against a harness-agnostic factory |

  Recommendation: **Remote**, pinned by commit with a checksum of the
  files used. It keeps the repo free of third-party files, and the
  snapshot caches the result. Choose **Mirror** if upstream deletions
  are a worry
- **Which levels can a builder use unattended?** Both `lite` and
  `ultra` ask the user to choose or push back, and nobody answers in
  a VM. Recommendation: allow `off` and `full` only, or let `ultra`
  write its push back into the builder's result for the verifier
- **Should ponytail also replace the local `kobo-code-reviewer`?**
  Recommendation: keep both, chosen in the settings, until the
  measurement shows which finds more that leads to a fix
