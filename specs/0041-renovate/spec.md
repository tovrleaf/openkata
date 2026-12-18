---
status: Done
depth: Standard
---

# Renovate Keeps the Pins Current

## Story

As the maintainer, I want a pull request each month for the versions
this repository pins. Without one, a pin stays where it was until
someone happens to look. I install the Renovate GitHub app once, and
the repository holds its settings.

## Background

Found on 2026-12-17:

- Nothing reminds anyone to update a pin. The repository has no
  Dependabot or Renovate settings, and no scheduled workflow
- The pins, and where they are:

  | Pin | Where |
  |---|---|
  | Node image `node:22.23.5` | `internal/sandbox/harness_claude.go` |
  | Claude Code `2.1.337` | `internal/sandbox/harness_claude.go` |
  | Go `1.26.1` | `go.mod`, the toolchain in `openkata.yaml` |
  | templ | `go.mod`, `openkata.yaml`, `.github/workflows/deploy.yaml`, `web/docs/contributing/release-site.md` |
  | GitHub Actions | `.github/workflows/*.yaml` |
  | Go modules | `go.mod` |

- The pins have drifted already. `go.mod` and `openkata.yaml` use
  templ v0.3.1020, and the deploy workflow and `release-site.md` still
  install v0.3.1001. The workflows use both `actions/checkout@v4` and
  `@v5`, and both `actions/setup-go@v5` and `@v6`
- The harness pins are Go constants, and the toolchain pins are shell
  lines in `openkata.yaml`. Dependabot reads neither. Renovate reads
  them with a custom regex manager
- A pin change makes a new snapshot name, so every machine builds the
  snapshot again on its next run. Spec 0038 adds `kobo snapshots
  --prune`, which removes the old snapshots
- The harness tests use recorded Claude Code output. They do not show
  that a new Claude Code version still prints what the harness parses

## Requirements

### Installing

- The user installs the Renovate GitHub app on the repository. This
  is a manual step, and only the user can take it
- `renovate.json` at the root holds the settings

### Updates

- Renovate looks once a month and opens at most one pull request per
  group:
  - **harness**: the Node image and Claude Code
  - **toolchain**: Go and templ, in every file that pins them
  - **actions**: the GitHub Actions
  - **modules**: the other Go modules
- A major version, such as Node 22 to 24, gets no monthly pull
  request. Renovate lists it in its Dependency Dashboard: one issue it
  keeps current, with a box to tick that opens the major's pull
  request. Node 22 is supported until April 2027, so the dashboard is
  the reminder to move on
- Renovate never merges. The user merges, as with every pull request
- Renovate skips the eval fixtures under `evals/`. Their
  `package.json` and `go.mod` files are test inputs, not this
  repository's dependencies

### Fitting the repository's checks

- The branch names, commit subjects and pull request titles follow
  `rules/git-naming/RULE.md`, so the pull request build passes them
- The commit messages pass the `messages` check of `make ci`.
  Renovate's default bodies may not. Either its messages are short
  enough, or the check skips commits made by Renovate. The plan
  chooses one
- A harness pull request says, in its body, to run `kobo eval` on one
  skill before merging. That builds the new snapshot and parses real
  Claude Code output. After the merge, `kobo snapshots --prune`
  removes the old snapshot

### First

- Before Renovate starts, the deploy workflow and `release-site.md`
  move to the templ version of `go.mod`. `release-site.md` also stops
  saying that CI does not compare the generated `_templ.go` files: the
  templates check of `make ci` does
- The example output on `web/docs/contributing/checks.md` names templ
  v0.3.1020. It changes to "the templ version `go.mod` names", so the
  page holds no version to update
- The plan confirms Renovate's setting names, and whether its Go
  module updates also change the `go` line of `go.mod`

## Out of Scope

- Merging updates without the user
- Updating the skills, rules and profiles that other projects install
- Moving the harness pins to `openkata.yaml`. They stay with the code
  that parses the harness's output

## Rejected Approaches

- **Dependabot.** It cannot read the Go constants or the install
  lines in `openkata.yaml`, so the harness and toolchain pins would
  still drift
- **A scheduled workflow that opens an issue.** It needs no app, but
  each update is then made by hand. It is the fallback if the app
  cannot be installed

## Decisions

Settled by the user on 2026-12-18:

- **The `messages` check.** Renovate's commits are checked like any
  other. `renovate.json` keeps their messages short, so the check
  passes them
- **One pull request or four?** Four, one per group, because a
  harness update needs a manual eval run and the others do not
- **The Assisted-by trailer.** Renovate's commits have none. Renovate
  is not an agent
