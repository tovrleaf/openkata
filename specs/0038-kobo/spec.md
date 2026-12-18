---
status: Implementing
depth: Deep
---

# Kōbō: a Factory that Turns Ideas into Pull Requests

## Story

As the maintainer, I want to hand an idea to a factory. The idea
gets its own branch at once. I plan it there with an agent, and I
approve the plan. Then builders work on its tasks in disposable
sandboxes. A verifier checks the result against the spec, and a
reviewer checks it against our rules. At the end I get a pull request
to review and merge. I also want to learn how such a factory works by
building it.

As a skill author, I want the same tool to run evals, with one
settings file for both.

## Words

This spec, the settings and the code use plain words. The site docs
and the ADR use the kata words of ADR 0004.

| In this spec | In the docs | Meaning |
|---|---|---|
| factory, `kobo` | kōbō (工房, workshop) | the whole tool |
| work item | keiko (稽古, practice) | one idea and its branch, until it is merged |
| builder | uchi-deshi (内弟子, apprentice) | an agent that does one task in a VM |
| verification, verifier | kumite (組手, sparring) | checking a built work item against its spec |

`kobo` is the name of the binary. It is the only kata word outside the
docs. Settings and paths belong to openkata: `openkata.yaml` and
`~/.config/openkata/`.

## Background

Checked in the code on 2026-12-13 and 2026-12-14:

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
- The eval runner reads `.openkata-eval.yaml` from the folder it runs
  in, then six `OPENKATA_EVAL_*` environment variables, then flags
  (`loadConfig`, `cmd/openkata-eval/config.go:83`). Its defaults are
  threshold 95, timeout 300 seconds and concurrency 2. No such file
  exists in the maintainer's checkout. It reads the token from
  `~/.config/openkata-eval/claude-token`
- `make eval-local` (`mk/dev.mk:41`), `web/docs/reference/evals.md`,
  the `openkata-eval-runner` and `openkata-optimize-skills` local
  skills and `/optimize-skill` call `openkata-eval`. Specs 0036 and
  0037 are drafts written against it
- The Claude Code harness image is `node:22.23.5`. It has no Go,
  `templ` or Python packages, which a build of this repository needs
- The tracked files of the repository total about 6 MB in 838 files
- The repository depends on symlinks: `.agents/skills/*`,
  `.agents/rules/*`, `.agents/profiles/*` and `.claude/commands`.
  The eval runner's tar helpers pack plain files only
  (`packFiles`, `cmd/openkata-eval/tarball.go:19`), and skip links
  when they copy a workspace out (`unpackWorkspace`, :71)
- An eval report holds `skill`, `skill_version`, the time, the
  harness and models, the threshold, the scenarios and the score. It
  holds no hash of what it evaluated, and `skill_version` changes
  only on a release. So two reports from one version cannot be told
  apart by what they tested
- `cmd/measure check` already works this way for quality scores and
  token counts. Each file stores `skill_sha256`, a hash of
  `SKILL.md`, and the check fails when the hash no longer matches
  (`cmd/measure/check.go:57`)
- Claude Code reads `AGENTS.md` from its working folder, so a copy
  of the repository brings its instructions with it
- Nothing in the repository reviews code against its rules.
  `openkata-review-skill` and `openkata-review-rule` review skills
  and rules. Claude Code has a built-in `/code-review`, which other
  harnesses do not have, and whose checks are not kept here
- `specs/_current` is ignored by git, so each worktree has its own
- The git hooks in `scripts/githook/`, turned on with `make hooks`,
  check two things. `pre-commit` runs the clear-writing check on the
  changed lines of staged text files. `commit-msg` checks the subject
  format (`cmd/changelog check-message`) and runs the clear-writing
  check on the message. They run only in a clone where someone ran
  `make hooks`
- The pull request build (`.github/workflows/build.yaml`) checks
  commit subjects, changelog fragments, skill measurements and README
  badges, and runs `templ generate`, the build and the tests. It does
  not run the clear-writing check

### Concurrency

On 2026-12-14 the tasks of 18 earlier specs were run through a
simulation. A task started when every task it depends on was done,
and every task took the same time:

| Concurrency | Steps for all 18 specs | Saved |
|---|---|---|
| 1 | 135 | — |
| 2 | 89 | 34% |
| 3 | 82 | 39% |
| 5 | 79 | 41% |

Only specs 0016, 0017 and 0024 ever had more than three tasks ready at
once. Tasks that share a file cannot run together, so the real gain is
lower. Each extra VM uses the same Claude subscription and memory on
the host.

## Requirements

### Work items

- A work item is one branch from start to end. Its state is what the
  branch holds: the brief, `specs/NNNN-*/`, `tasks.md`, the
  validation report and the pull request
- `kobo new "<idea>"` starts a work item from the main checkout. It
  names the branch `feature/<slug>` as the git-naming rule says, and
  writes the idea to a brief. It makes the worktree
  `.worktrees/<slug>` from `main`. It links in no ignored files.
  `scripts/worktree.sh` keeps linking them when Herdr opens a space
- `kobo` does not need Herdr. If Herdr is running, `kobo new` opens a
  Herdr space whose session starts planning on the brief. If not, it
  prints the worktree folder and the brief, and the user starts a
  session there
- `kobo new` refuses to run inside a worktree, as
  `scripts/worktree.sh` does

### Spec numbers

- `kobo number` reserves the next spec number for the current work
  item. It fetches from `origin`, then takes one more than the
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
- The worktree folder, and the Herdr space if there is one, keep
  their names

### Planning

- Planning runs in the work item's worktree on the host, with the
  user in the conversation. It follows spec-workflow phases 1–3 with
  the limits of the spec-planner profile
- The planning skill calls `kobo number` when spec-workflow creates
  the spec folder, so the spec gets a number that no other branch
  holds
- For a Standard or Deep spec, the planner asks what the plan
  assumes that nobody has seen work. Each answer is a risk, listed in
  a "Risks" section of `spec.md`. "None" is a valid answer. A Quick
  spec has no Risks section
- Each risk gets a risk test: a small experiment on the host, run
  with the user before approval. It writes what happened to
  `specs/NNNN-slug/notes/<risk>.md`. If a risk test fails, the plan
  changes before the user approves it
- Every task in `tasks.md` names the tasks it depends on and the
  files it changes (its boundary). `kobo approve` refuses a plan in
  which a task lacks either, or a listed risk has no note.
  `tasks.md` holds only the build work
- Planning ends when the user approves the plan: `spec.md`,
  `design.md` when the depth is Deep, and `tasks.md`. This is the
  first of two points where the user decides. The second is merging
  the pull request
- `kobo approve` records the approval: it sets the spec's status to
  `Implementing`, commits the plan and starts `kobo run`
- The approved `spec.md` stays as it is. The host refuses a builder's
  change to the spec folder. It drops a change to `tasks.md`, which the
  host writes. It accepts a change to the two reports: there a fix task
  may say why a finding is not a problem. `kobo run` and each verification round stop when `spec.md`
  changed after its approval commit. Running `kobo approve` again
  approves the changed spec. Its commit holds the edits to the spec
  folder that are not committed yet, or nothing

### Building

- `kobo run` builds a work item with no user in the loop. A task
  starts when every task it depends on is done, and its boundary
  shares no file with a task that is running
- At most `factory.concurrency` tasks run at once. The default is 2
- Each task runs in a fresh microsandbox VM. The VM gets the files of
  the branch at `HEAD`, without `.git`. No host folder is mounted. A
  builder does that one task, runs the task's Verify command if it
  has one, and writes its commit message to a file
- The runner copies the workspace out and applies the changes to the
  work item's worktree. It runs the commit checks on the builder's
  message, then commits on the host with it
- The runner, not the builder, sets a task's status and writes the
  progress log in `tasks.md`. A change the builder makes to
  `tasks.md` is not applied
- If a task's changes do not apply to the new `HEAD`, the runner runs
  that task again on the new `HEAD`. This does not count as a try
- If a check rejects the message or the changed text, the runner
  starts a new VM for the same task with the check's output. Each task gets at most
  `factory.task_tries` tries, 3 by default. After the last failure
  the run stops and says why
- A job stopped by the subscription's usage limit is not a failed
  try. The run waits and says until when, or stops and says how to
  resume
- The VM has no git remote and no GitHub token. Only the host
  commits and pushes
- The Claude token follows the rules of spec 0033: it never enters
  the VM, a command line, a log or a report
- The VM can reach only DNS, the harness's domains and the
  toolchain's domains. Every job turns on msb's TLS proxy, because
  msb 0.8.5 lets an allowed HTTPS domain through only with it on
- Each job gets the memory and CPUs that `factory.toolchain` sets.
  A VM's default of 512 MB cannot compile this repository
- The VM image has the harness and this repository's build tools:
  Go, `templ` and Python 3
- The build tools are a toolchain, kept apart from the harness. A
  toolchain is a list of install steps and the domains its build
  needs, set in `openkata.yaml`. The snapshot runs the harness's
  steps, then the toolchain's. Its name is a hash of the image and
  both lists of steps, as in spec 0033. Another harness can use the
  same toolchain
- One process builds a snapshot at a time. Another that needs it
  waits, then uses it. `kobo snapshots` lists the snapshots, and says
  which ones the settings use. `kobo snapshots --prune` removes the
  others, which a pin change leaves behind. It refuses while `kobo run`
  runs in any worktree. `kobo approve` also refuses while the work
  item's run is going
- The runner packs symlinks into the VM as links, as they are at
  `HEAD`. If a task adds, removes or changes a link, the runner
  commits nothing for that task, and the run stops and says why. A
  link from the VM can then never point outside the repository
- The skills of this repository are installed where the harness
  finds skills, so the builder can use them
- The skills say nothing about subagents. Whether a builder starts
  its own subagents is left to the harness

### Verification and review

- When every task is Done, the runner first checks each skill that
  the work item changed and that has evals. If its eval report is not
  current, the runner runs `kobo eval` for it and commits the report
  on the host. If it is current, nothing runs (see Evals). Then it
  runs `make ci` in a VM with the toolchain (see Checks), so `make
  ci` checks the new reports
- Then `kobo run` starts the verifier in a fresh
  VM. The verifier uses the published `spec-validator` profile. It
  gets `spec.md`, the diff against `main`, the code, the summary of
  `make ci` and `git log --stat` since `main`. It treats each commit
  message as a claim to check against the code, not as evidence. It never gets `tasks.md`, `design.md` or the progress log, as
  in `/validate-spec`
- At the same time, `kobo run` starts the reviewer in another fresh
  VM, unless `factory.roles.reviewer.enabled` is `false`. The reviewer
  gets the diff against `main`, the code, `AGENTS.md` and the rules
  in `rules/`. It never gets the spec,
  `tasks.md`, `design.md` or the progress log, so it judges the code
  on its own merits
- The reviewer asks whether this is good code. A script checks what
  a script can, in `make ci`, so the reviewer judges what it cannot.
  It sorts each finding as a bug, a regression, code nobody asked
  for, a weak test, missing docs, or a suggestion. `AGENTS.md` and
  `rules/` are context for that judgment, not a checklist
- The verifier writes `specs/NNNN-slug/validation-report.md`, and
  the reviewer writes `specs/NNNN-slug/review-report.md`. The runner
  commits both on the host
- A failed requirement, a failed check, an eval below the threshold
  or a reviewer finding becomes a new task in `tasks.md`. A suggestion
  does not.
  The runner builds those tasks as above, then verification runs again
- A work item gets at most `factory.verification_rounds` rounds, 3 by
  default. After the last failed round the run stops, and the user
  gets the reports
- `/kobo-review-code` runs the reviewer by hand on the current branch, as
  `/kobo-verify-spec` runs the verifier. It gives a fresh agent the
  `kobo-review` skill and the inputs above, and writes the review
  report
- `/kobo-verify-spec` is a new local prompt that runs the verifier by hand,
  as `/validate-spec` does today. Both stay until spec 0039. Neither
  is published
- The reviewer has no profile. The local `kobo-review` skill holds
  all of its instructions. Only the factory uses them

### Checks

- `make ci` runs every check that needs no agent, against a base
  commit. `BASE` sets it, and the default is `main`. It runs, in
  order:
  - commit subjects since the base (`cmd/changelog check-commits`)
  - changelog fragments (`cmd/changelog check`)
  - skill measurements (`cmd/measure check`)
  - `templ generate` with the `templ` version that `go.mod` names,
    then a check that the committed `_templ.go`
    files match what it wrote
  - README badges: `scripts/update-readme-badges.sh`, then a check
    that `README.md` did not change
  - the build and the Go tests
  - the clear-writing check on changed lines of text files, and on
    each commit message since the base
  - eval reports: a skill released since the base needs a current
    eval report for `evals.model`. A changed skill that is not
    released gets a note, not a failure
- `make ci` runs every check even when one fails, then lists each
  failed check with its output. It exits non-zero if any failed
- The name says what it does: it runs what CI runs. `make check`
  keeps its job of checking that the tools are installed
- `make commit-check` checks one commit message: the subject format
  and the clear-writing check
- `kobo` and the pull request build run these same targets. The pull
  request build calls `make ci` in place of its separate steps. A
  check lives in one place
- The git hooks go: `scripts/githook/`, `make hooks` and its help
  line. AGENTS.md says to run `make ci` before pushing, and no longer
  mentions the hooks
- With the hooks gone, nothing checks a commit made outside `kobo`
  until its pull request builds

### Pull request

- When verification passes, a VM job writes the pull request
  description with the github-create-pr skill. The changes include a
  changelog fragment when AGENTS.md asks for one
- The description lists the reviewer's suggestions under "Review
  notes", for the user to decide on
- The host pushes the branch with `make push YES=1` and opens the
  pull request with `gh`. The description is checked with the
  clear-writing script first
- The user reviews and merges. `kobo` never merges

### Job log

- Every VM job writes a line to the work item's run log. The line
  holds the role, the task, the start time, the duration, the tokens
  used and the result. The log stays out of git
- `kobo status` shows each work item's totals: jobs, time and tokens

### Status

- `kobo status` lists every work item: its branch, its phase, its
  last commit and its pull request. It changes nothing
- The phases are planning, approved, building, verifying, failed,
  pull request open and merged. The phase comes from the state the
  branch holds and from whether a run is in progress

### Evals

- `kobo eval <path>` replaces `openkata-eval`. It runs a skill's
  scenarios as `openkata-eval` does today: the same scenarios,
  judge, scoring and reports
- `make eval-local` stays, and calls `kobo eval`
- `cmd/openkata-eval` is removed. The callers named in the
  background use `kobo eval`
- Specs 0036 and 0037 are updated to say `kobo eval`

### Current eval reports

- Every new eval report stores `content_sha256`, one hash over what
  the eval tested. It covers the skill files the runner copies into
  the VM and the files of every scenario. That is `SKILL.md`, `references/`, `scripts/`,
  `assets/`, and each scenario's `task.md`, `inputs/`,
  `scenario.json` and `criteria.json`. Results and changelogs are not
  in it
- A report is current for a model when it is the newest report for
  that model and its `content_sha256` matches the files now. A report
  without the field is never current
- `kobo eval --if-stale <path>` runs only when the report is not
  current, and says which it found
- `kobo run` and `make ci` use this same rule. One package under
  `internal/` holds it, with `cmd/measure check`'s hash rules

### Settings

- `openkata.yaml` at the root of the repository holds the settings,
  and is committed. It holds no secrets
- It has two sections, `factory` and `evals`:

  ```yaml
  factory:
    concurrency: 2
    task_tries: 3
    verification_rounds: 3
    job_timeout: 30m
    roles:
      planner:   { model: claude-opus-5-5 }
      builder:   { harness: claude-code, model: claude-sonnet-5-5 }
      verifier:  { harness: claude-code, model: claude-opus-5-5 }
      reviewer:  { model: claude-opus-5-5, enabled: true }
      pr_writer: { harness: claude-code, model: claude-sonnet-5-5 }
    toolchain:
      install: [...]
      domains: [proxy.golang.org, sum.golang.org]
      memory: 4G
      cpus: 4
  evals:
    harness: claude-code
    judge: { harness: claude-code, model: claude-opus-5-5 }
    model: claude-sonnet-5-5   # the agent model kobo uses
    threshold: 95
    timeout: 5m
    concurrency: 2
  ```

- `kobo eval` run by hand still needs `--model`, because reports are
  filed by model. `evals.model` is the model `kobo run` and `make ci`
  use, since nobody passes a flag there
- A flag overrides the file for one run, such as
  `kobo run --concurrency 1`
- Only the reviewer takes `enabled`. The planner runs on the host and
  the reviewer in the verifier's VM, so neither takes a harness. A key
  that a role does not take stops `kobo`
- An unknown harness name stops `kobo` and lists the known ones
- `.openkata-eval.yaml` and the `OPENKATA_EVAL_*` variables are no
  longer read. If one is present, `kobo` warns and names the setting
  in `openkata.yaml` that replaces it
- The token is read from `CLAUDE_CODE_OAUTH_TOKEN`, then from
  `~/.config/openkata/claude-token`. The old file
  `~/.config/openkata-eval/claude-token` is not read: move it there
- The `.gitignore` check of spec 0033 applies to the new folder: it
  adds `openkata/` to the repository that holds `~/.config`

### Skills

- The method lives in skills, and `kobo` handles only state, git,
  VMs and GitHub. A skill calls `kobo`. It does not repeat its logic
- The skills are local companions in `.agents/skills/kobo-*`. They
  are not distributed or tagged
- Each stage that an agent works on has its own skill. The stages
  are starting a work item, planning, one build task, verification,
  review and the pull request description

### Code

- `kobo` is a Go binary built from `cmd/kobo` to `bin/kobo`
- The `Harness` interface, the Claude Code harness, the microsandbox
  sandbox and the tar helpers move from `cmd/openkata-eval` to a
  package under `internal/`. `kobo eval` and the factory both use it
- `kobo` runs its VM jobs through the same `Harness` and `Sandbox`.
  It uses `AgentCommand` for builders, the verifier, the reviewer
  and the PR writer, and `CompleteCommand` only for the eval judge
- Tests follow the go-testing rule. No test starts a real VM, calls
  a model or pushes to GitHub

### Docs

- A new ADR in `docs/adr/` adds kōbō, keiko, kumite and uchi-deshi
  to the vocabulary of ADR 0004, with the plain words used outside
  the docs
- `web/docs/architecture/kobo.md` explains kōbō in the kata words.
  It covers the path of a keiko, the two decisions the user makes,
  the sandbox and the vocabulary. It also has the concurrency table
  and how it was measured. It replaces the agent workflow page and
  lists the agents' profiles. The old URL redirects to it
- `web/docs/reference/evals.md` describes `kobo eval` and
  `openkata.yaml`
- The README's vocabulary table gets a row for kōbō only
- AGENTS.md describes `kobo`, `openkata.yaml` and the push exception.
  It names `/kobo-verify-spec` and `/kobo-review-code` next to `/validate-spec`
- A new page, `web/docs/contributing/checks.md`, documents `make ci`
  and `make commit-check`. For each check it gives:
  - what it checks, and why the repository has it
  - the command it runs
  - when it fails, with an example of the output
  - how to fix a failure
  - where it runs: in `kobo`, in the pull request build and by hand
- The page says how to run one check alone and how to set `BASE`. It
  also says how to add a check, so that `kobo` and CI both run it
- `conventions.md`, AGENTS.md and the `kobo` page link to it
- The `kobo` page has a section on what goes into a VM, for each
  role. It shows the files sent in and what comes back, and why the
  VM has no `.git`, no remote and no token. It explains the git
  bundle that gives `make ci` the history, and how it is made and
  cloned. It gives the bundle's size for this repository, measured
  when the page is written. It also says how links and executable files survive
  the trip
- The `kobo` page says that Herdr is optional, and what `kobo new`
  does without it
- The `kobo` page has a section on risk tests. It says what a risk
  is and which depths have one. It says the tests run before
  approval, and why. It says where the notes go. Spec 0038's own risk tests are
  its example

## Decisions

These were confirmed with the user on 2026-12-13 and 2026-12-14.

- **The factory is built for this repository.** It is modular, and
  the method lives in skills, but it does not need to work elsewhere
- **The user decides twice**: approving the plan and merging the
  pull request. Everything between runs unattended
- **A work item gets its branch before it has a spec.** Planning,
  grilling and research take time and happen on that branch
- **Spec numbers are checked across every branch and reserved by
  pushing the renamed branch**
- **Building and verification run in microsandbox**, and planning runs
  on the host with the user
- **Files move in and out of a VM as in the eval runner**, one VM per
  task, with commits made on the host
- **Up to 2 tasks build at once by default**, set in the settings
- **One verifier and one reviewer**, side by side, with the checks
  that need no agent beside them. The verifier checks the spec, and
  the reviewer judges the code
- **Checks run first, then the verifier and the reviewer.** The
  verifier reads the summary of `make ci`, so it does not repeat it
- **The reviewer judges and does not check rules.** `make ci` checks
  what a script can. The reviewer can be turned off
- **Findings block, suggestions do not.** Suggestions go to the pull
  request description
- **Evals run only when their report is stale.** A hash of what an
  eval tested tells a current report from an old one, so evals the
  user already ran are not run again
- **Evals become `kobo eval`**, with one settings file,
  `openkata.yaml`, in sections `factory` and `evals`
- **Opus 5.5 plans, verifies, reviews and judges. Sonnet 5.5 builds and
  writes the pull request description**
- **Validate before the build, verify after it, review the code.**
  Spec 0038 has verify and review. Validation comes in spec 0039. The
  verifier keeps the published `spec-validator` profile and its
  `validation-report.md` until then
- **`make ci` runs every check that needs no agent.** It replaces the
  separate steps of the pull request build, and its page in the docs
  is the one list of checks
- **The git hooks go.** `kobo` runs the checks itself, and the pull
  request build runs the same ones for work done outside `kobo`
- **Risk tests run in planning, for Standard and Deep specs.** A
  failed one changes the plan, so it runs before the user approves.
  Quick specs skip them. Of the specs so far, many risky ones were
  Standard: infrastructure, CI/CD, the MCP deployment, the first eval
  runner and automatic releases
- **Ponytail waits for spec 0040.** Spec 0038 has its own reviewer
- **Kata words only in the docs and the ADR.** `kobo` is the only one
  outside them
- **One spec** covers the whole path, from idea to pull request

## Rejected Approaches

- **Keeping the git hooks** for work outside `kobo`. A check would
  live in two places, and only clones that ran `make hooks` get them

- **A queue of ideas** (GitHub issues or a queue file) before a work
  item starts. It is more to build, and ideas start at once
- **Shell scripts first.** `kobo status` would soon outgrow them,
  and Go can reuse the sandbox code
- **Building on the host in the work item's worktree.** It works
  today, but an unattended agent with all tools allowed would run on
  the user's machine
- **Planning inside a VM.** Planning is a conversation with the
  user, and it writes only to `specs/`
- **Copying `.git` into the VM** so the builder commits there. The
  history would pass through the VM
- **A GitHub token in the VM.** Only the host needs to push
- **Concurrency above 3 by default.** The simulation shows little
  gain past 3, for more load on the subscription and the host
- **Several verifiers**, one for each part of the spec. Requirements
  that cross parts would fall between them
- **Claude Code's built-in `/code-review` as the reviewer.** Other
  harnesses do not have it, and its checks are not kept in this
  repository
- **Every review finding as a task.** Rounds would be spent on taste
- **A `kobo-code-reviewer` profile beside the `kobo-review` skill.**
  Only the skill would use it, so the two files would repeat each
  other. A distributable profile would also change while the factory
  takes shape
- **Distributable skills in `skills/`.** Versions, changelogs and
  evals would slow down a design that is still changing
- **A separate spec for merging the evals.** Both changes move the
  same code
- **`kobo.yaml` and `~/.config/kobo/`.** Settings and paths belong to
  openkata, and use plain words
- **`KOBO_*` environment variables.** Flags and the settings file are
  enough
- **Two specs**, one for the factory and one for the sandbox. The
  user wants the whole path in one place

## Risks

Each risk has a test, run on the host before approval. Its note is
in `specs/0038-kobo/notes/`. All three ran on 2026-12-15 and
2026-12-16.

- **The toolchain in a VM** (`toolchain.md`). Go, `templ` and Python
  install in a snapshot. `go build ./...` and `go test ./...` run in a
  VM that reaches only the Go proxy domains. **Passed** after three
  changes. Every job turns on msb's TLS proxy, and a job gets 4 GB
  and 4 CPUs. `make ci` takes the `templ` version from `go.mod`
- **Files in and out** (`files.md`). A link and an executable file
  survive the trip into the VM and back. A git bundle of every branch
  and tag clones in the node image. **Passed.** The bundle is 2.7 MB
  and clones in under a second
- **What `claude -p` reports** (`claude-p.md`). The usage limit
  message and its reset time can be recognized.
  `--output-format json` gives token counts on a subscription.
  **Tokens passed.** A limit cannot be reached on purpose, so the
  limit fixture is built from the messages in the CLI. The first
  real limit replaces it. The JSON result, with its ids set to zero,
  is `notes/claude-p-result.json`

## Out of Scope

- Ponytail, as the reviewer or as the builders' coding style. Spec
  0040 (`specs/0040-ponytail/`) covers it, and how to install it

- Validating the plan before the build. Spec 0039
  (`specs/0039-goldfish-spec-review/`) will replace `/validate-spec`
  with a fresh-context review of the plan, possibly along the lines of
  the Elephant-Goldfish Model. It also decides what happens to the
  published `spec-validator` profile and the Validate phase of
  spec-workflow. Until then `kobo approve` requires no validation

- Harnesses other than Claude Code. The interface and the settings
  allow them
- Adding risks to spec-workflow. `kobo-plan` tries them first. A
  later spec changes the published skill
- Running the factory in CI or on Linux
- Depending on Herdr. `kobo` uses it when it is running, and works
  without it
- Merging, and removing worktrees after a merge. `/finish` does that
- Using the factory in other repositories
- Evals for the `kobo-*` skills
