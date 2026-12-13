---
status: Draft
depth: Deep
---

# Kōbō: a Workshop that Turns Ideas into Pull Requests

## Story

As the maintainer, I want to hand an idea to a workshop. The idea
gets its own branch at once. I plan it there with an agent, and I
approve the spec. Then agents build it in disposable sandboxes,
another agent tests it against the spec, and I get a pull request
to review and merge. I also want to learn how such a factory works
by building it.

## Vocabulary

The workshop is called kōbō. The other terms are documented, and only
kōbō is used in commands and file names.

| Term | Kanji | Meaning | In kōbō |
|---|---|---|---|
| kōbō | 工房 | workshop | the factory |
| keiko | 稽古 | practice session | one work item and its branch |
| kumite | 組手 | sparring | validation of a keiko against its spec |
| uchi-deshi | 内弟子 | live-in apprentice | an agent that works on a keiko |

Code and file names write kōbō as `kobo`.

## Background

Checked in the code on 2026-12-13:

- Most stages exist as separate parts, and nothing joins them:
  - planning: the spec-workflow skill, phases 1–3, and the
    spec-planner profile
  - building: spec-workflow phase 4, commit-conventions and the
    git-naming rule. No profile covers it
  - validating: the spec-validator profile and `/validate-spec`
    (`.agents/prompts/validate-spec.md`). A fresh agent gets the spec
    and the diff. It never gets `tasks.md`
  - shipping: github-create-pr, `make push` and `/finish`
- `scripts/worktree.sh new <type/name> <brief-file>` makes
  `.worktrees/<name>` from `main` and opens a Herdr space. The space
  has a shell on the left and a Claude session on the right, which
  starts on the brief. The script must run in the main checkout
- spec-workflow takes the next spec number from the `specs/` folder
  of the current branch only. On 2026-12-13 the highest number on
  every local and remote branch was 0037, and one branch carried its
  number in its name (`origin/feature/0035-skill-token-cost`)
- spec-workflow asks the user to confirm between phases. Spec 0037
  notes that in `claude -p` nobody answers
- `cmd/openkata-eval` runs each eval in a fresh microsandbox VM
  (`msbSandbox`, `cmd/openkata-eval/microsandbox.go`). It packs the
  files into a tar in Go, with no host folder mounted, and copies
  `/work` out as a tar after the run. The Claude token never enters
  the VM: microsandbox replaces a placeholder on requests to
  `api.anthropic.com`. The `Harness` interface
  (`cmd/openkata-eval/harness.go`) and the sandbox are in package
  `main`, so no other binary can use them
- The Claude Code harness image is `node:22.23.5`. It has no Go,
  `templ` or Python packages, which a build of this repository needs
- The tracked files of the repository total about 6 MB in 838 files
- The repository depends on symlinks: `.agents/skills/*`,
  `.agents/rules/*`, `.agents/profiles/*` and `.claude/commands`.
  The eval runner's tar helpers pack plain files only
  (`packFiles`, `cmd/openkata-eval/tarball.go:19`), and skip links
  when they copy a workspace out (`unpackWorkspace`, :71)
- Claude Code reads `AGENTS.md` from its working folder, so a copy
  of the repository brings its instructions with it
- `specs/_current` is ignored by git, so each worktree has its own

## Requirements

### Keiko

- A keiko is one branch from start to end. Its state is what the
  branch holds: the brief, `specs/NNNN-*/`, the progress log in
  `tasks.md`, the validation report and the pull request
- `kobo new "<idea>"` starts a keiko from the main checkout. It
  names the branch `feature/<slug>` as the git-naming rule says,
  writes the idea to a brief and runs `scripts/worktree.sh new`.
  The session in the new space starts planning
- `kobo new` refuses to run inside a worktree, as
  `scripts/worktree.sh` does

### Spec numbers

- `kobo number` reserves the next spec number for the current
  keiko. It fetches from `origin`, then takes one more than the
  highest number found in:
  - the `specs/NNNN-*` folders of every local and remote branch
  - branch names of the form `<type>/NNNN-*`
- It renames the branch to `feature/NNNN-<slug>` and pushes it. The
  pushed branch is the reservation
- If the push fails because the name is taken, it takes the next
  number and tries again
- The user authorizes `kobo` to push the branch when it reserves a
  number. AGENTS.md says so next to the existing `make push YES=1`
  exception
- The worktree folder and the Herdr space keep their names

### Planning

- Planning runs in the keiko's Herdr space on the host, with the
  user in the conversation. It follows spec-workflow phases 1–3 with
  the limits of the spec-planner profile
- The planning skill calls `kobo number` when spec-workflow creates
  the spec folder, so the spec gets a number that no other branch
  holds
- Planning ends when the user approves the plan: `spec.md`,
  `design.md` when the depth is Deep, and `tasks.md`. This is the
  first of two points where the user decides. The second is merging
  the pull request
- `kobo approve` records the approval: it sets the spec's status to
  `Implementing`, commits the plan and starts `kobo run`

### Building

- `kobo run` builds a keiko with no user in the loop. It runs each
  Pending task of `tasks.md` in order, one task per VM
- For each task, a fresh microsandbox VM gets the files of the
  branch at `HEAD`, without `.git`. No host folder is mounted. An
  uchi-deshi does that one task, updates `tasks.md` and writes its
  commit message to a file
- The runner copies the workspace out, applies the changes to the
  keiko's worktree and commits on the host with that message. The
  git hooks of the repository run on that commit
- If a hook rejects the commit, the runner starts a new VM for the
  same task with the hook's output. Each task gets at most three
  tries. After the third failure the run stops and says why
- The VM has no git remote and no GitHub token. Only the host
  commits and pushes
- The Claude token follows the rules of spec 0033: it never enters
  the VM, a command line, a log or a report
- The VM can reach only DNS, the harness's domains and the domains
  a build of this repository needs, such as the Go module proxy
- The VM image has the harness and this repository's build tools:
  Go, `templ` and Python 3
- The build tools are a toolchain, kept apart from the harness. A
  toolchain is a list of install steps and the domains its build
  needs. The snapshot runs the harness's steps, then the
  toolchain's. Its name is a hash of the image and both lists of
  steps, as in spec 0033. Another harness can use the same toolchain
- The runner packs symlinks into the VM as links, as they are at
  `HEAD`. If a task adds, removes or changes a link, the runner
  commits nothing for that task, and the run stops and says why. A
  link from the VM can then never point outside the repository
- The skills of this repository are installed where the harness
  finds skills, so the uchi-deshi can use them

### Kumite

- When every task is Done, `kobo run` starts kumite in a fresh VM.
  The agent gets `spec.md`, the diff against `main` and the code. It
  never gets `tasks.md`, `design.md` or the progress log, as in
  `/validate-spec`
- Kumite writes `specs/NNNN-slug/validation-report.md`. The runner
  commits it on the host
- If the report fails a requirement, the runner adds a task to
  `tasks.md` for each failure and builds those tasks as above. Then
  kumite runs again in a new VM
- A keiko gets at most three kumite rounds. After the third failed
  round the run stops, and the user gets the report

### Pull request

- When kumite passes, a VM job writes the pull request description
  with the github-create-pr skill. The keiko's changes include a
  changelog fragment when AGENTS.md asks for one
- The host pushes the branch with `make push YES=1` and opens the
  pull request with `gh`. The description is checked with the
  clear-writing script first
- The user reviews and merges. `kobo` never merges

### Status

- `kobo status` lists every keiko: its branch, its phase, its last
  commit and its pull request. It changes nothing
- The phases are planning, approved, building, kumite, failed, pull
  request open and merged. The phase comes from the state the
  branch holds and from whether a run is in progress

### Skills

- The method lives in skills, and `kobo` handles only state, git,
  VMs and GitHub. A skill calls `kobo`. It does not repeat its logic
- The skills are local companions in `.agents/skills/kobo-*`. They
  are not distributed or tagged
- Each stage that an agent works on has its own skill. The stages
  are starting a keiko, planning, one build task in a VM, kumite in
  a VM and the pull request description. A stage's skill can be changed
  without changing `kobo`

### Code

- `kobo` is a Go binary built from `cmd/kobo` to `bin/kobo`
- The `Harness` interface, the Claude Code harness, the microsandbox
  sandbox and the tar helpers move from `cmd/openkata-eval` to a
  package under `internal/`. `openkata-eval` uses that package and
  behaves as before. Its tests pass
- `kobo` runs its VM jobs through the same `Harness` and `Sandbox`.
  It uses `AgentCommand` for the uchi-deshi, kumite and the PR
  writer. It needs no judge, so it does not use `CompleteCommand`
- Tests follow the go-testing rule. No test starts a real VM, calls
  a model or pushes to GitHub

### Docs

- A new ADR in `docs/adr/` adds kōbō, keiko, kumite and uchi-deshi
  to the vocabulary of ADR 0004
- `web/docs/architecture/kobo.md` explains the workshop: the path of
  a keiko, the two decisions the user makes, the sandbox and the
  vocabulary. `agent-workflow.md` links to it
- The README's vocabulary table gets a row for kōbō only
- AGENTS.md describes `kobo` and its push exception

## Decisions

These were confirmed with the user on 2026-12-13.

- **Kōbō is built for this repository.** It is modular, and the
  method lives in skills, but it does not need to work elsewhere
- **The user decides twice**: approving the plan and merging the
  pull request. Everything between runs unattended
- **A keiko gets its branch before it has a spec.** Planning,
  grilling and research take time and happen on that branch
- **Spec numbers are checked across every branch and reserved by
  pushing the renamed branch**
- **Building and kumite run in microsandbox**, and planning runs on
  the host with the user
- **Files move in and out of a VM as in the eval runner**, one VM per
  task, with commits made on the host
- **One spec** covers the whole path, from idea to pull request

## Rejected Approaches

- **A queue of ideas** (GitHub issues or a queue file) before a
  keiko starts. It is more to build, and ideas start at once
- **Shell scripts first.** `kobo status` would soon outgrow them,
  and Go can reuse the sandbox code of `openkata-eval`
- **Building on the host in the keiko's worktree.** It works today,
  but an unattended agent with all tools allowed would run on the
  user's machine
- **Planning inside a VM.** Planning is a conversation with the
  user, and it writes only to `specs/`
- **Copying `.git` into the VM** so the agent commits there. Hooks
  would not run on the host, and the history would pass through the
  VM
- **A GitHub token in the VM.** Only the host needs to push
- **Distributable skills in `skills/`.** Versions, changelogs and
  evals would slow down a design that is still changing
- **Two specs**, one for the workshop and one for the sandbox. The
  user wants the whole path in one place

## Out of Scope

- Harnesses other than Claude Code. The interface allows them
- Running kōbō in CI or on Linux
- Several keiko builds sharing one VM, or a limit on how many run at
  once
- Merging, and removing worktrees after a merge. `/finish` does that
- Using kōbō in other repositories
- Evals for the `kobo-*` skills
