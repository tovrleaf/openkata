# Validation: Renovate Keeps the Pins Current

Checked on 2026-12-18 against `spec.md` and the diff of
`docs/renovate-spec` against `main`. Renovate cannot run here, so
`renovate.json` was judged by reading it. The items marked "confirm on
the first run" can only be confirmed once the app runs.

## Requirements Check

### Installing

- [ ] The user installs the Renovate GitHub app. Manual, for the user
  after the merge. Nothing in the diff can show it
- [x] `renovate.json` at the root holds the settings — the file is new
  at the root of the repository

### Updates

- [x] Renovate looks once a month — `extends` has `schedule:monthly`,
  with `timezone` set. Confirm on the first run
- [x] At most one pull request per group — `packageRules` set
  `groupName` for each group. Each dependency lands in the group the
  spec names, as the rules are applied in order:
  - **harness**: `matchFileNames` on `internal/sandbox/harness_claude.go`
    takes both regex managers there. The regexes match the constants
    `claudeCodeImage = "node:22.23.5"` and
    `claudeCodeVersion = "2.1.337"`
  - **toolchain**: `matchDepNames: ["go", "github.com/a-h/templ"]`
    comes after the modules rule, so it takes templ out of modules. It
    covers the `go` line of `go.mod`, templ in `go.mod`, and both regex
    managers on `openkata.yaml`. The regexes match
    `go.dev/dl/go1.26.1.linux` and `templ/cmd/templ@v0.3.1020`. The
    deploy workflow and `release-site.md` no longer pin templ, and the
    workflows read Go from `go-version-file: go.mod`, so these are all
    the files that pin Go or templ
  - **actions**: `matchManagers: ["github-actions"]`
  - **modules**: `matchManagers: ["gomod"]` with depTypes `require`
    and `indirect`. See issue 2 on indirect modules
  - `prConcurrentLimit` and `prHourlyLimit` are 0, so no limit holds a
    group back. Confirm on the first run
- [x] A major gets no monthly pull request and waits in the Dependency
  Dashboard — `dependencyDashboard: true`, and a rule sets
  `dependencyDashboardApproval: true` for `matchUpdateTypes: ["major"]`.
  Confirm on the first run
- [x] Renovate never merges — `automerge: false`, and no rule turns it
  on

### Fitting the repository's checks

- [x] Branch names follow `rules/git-naming/RULE.md` —
  `branchPrefix: "chore/update-"` with Renovate's group slug gives
  `chore/update-harness` and the like: type `chore/`, lowercase
  kebab-case, 2–3 words. Confirm on the first run
- [x] Commit subjects and pull request titles follow the rule —
  `semanticCommits` enabled with type `chore` and scope `deps`, and
  `ignorePresets` drops `:semanticPrefixFixDepsChoreOthers`, which
  would give Go modules the `fix` type. The subjects this gives,
  `chore(deps): update harness` and the other three, plus
  `chore(deps): update harness (major)`, all pass
  `changelog check-message`. Confirm the exact subjects on the first
  run
- [x] The commit messages pass the `messages` check — the same six
  subjects pass `check.py -`. `renovate.json` sets no `commitBody`, so
  the messages rely on Renovate's default of no body. Confirm on the
  first run
- [x] A harness pull request says to run `kobo eval` before merging
  and `kobo snapshots --prune` after — the harness rule has a
  `prBodyNotes` entry that says both. Confirm on the first run that
  the note shows in the grouped pull request body

### First

- [x] The deploy workflow moves to the templ version of `go.mod` —
  it reads the version with `go list -m` and installs that
- [x] `release-site.md` moves to the templ version of `go.mod` — its
  install line uses `go list -m` in the same way
- [x] `release-site.md` stops saying that CI does not compare the
  generated files — it now says the templates check of `make ci`
  regenerates them and fails when they differ
- [x] `checks.md` holds no version to update — the example output
  says `templ <version>`. The wording differs from the spec; see
  issue 1
- [ ] The plan confirms Renovate's setting names and whether Go module
  updates change the `go` line — this is a requirement on the plan,
  which this validation does not read. `renovate.json` does have a
  rule for the `go` line: `matchDepTypes: ["golang"]` with
  `rangeStrategy: "bump"`. Not verified

## Out of Scope Verified

- Merging without the user: `automerge` is false
- Skills, rules and profiles that other projects install: the diff
  changes none, and no manager reads `skills/`, `rules/` or
  `profiles/`
- Harness pins moved to `openkata.yaml`: they stay in
  `internal/sandbox/harness_claude.go`, read there by regex managers

## Issues Found

1. **`checks.md` wording.** The spec says the example output changes
   to "the templ version `go.mod` names". It shows
   `Commit the files templ <version> wrote.`, a placeholder, and the
   paragraph above it says the check runs the templ version that
   `go.mod` names. The page holds no version, as the spec wants, but
   the text is not the text the spec gives. Minor
2. **Indirect Go modules may not update.** Renovate's Go module
   manager turns off updates to `// indirect` modules by default. The
   modules rule matches `indirect` but does not set `enabled: true`,
   so those modules may move only when `gomodTidy` moves them. The
   spec says "the other Go modules" and does not say whether indirect
   ones count. Ambiguous; confirm on the first run
3. **Background drift in the actions stays until a box is ticked.**
   The spec notes `actions/checkout@v4` and `@v5`, and
   `actions/setup-go@v5` and `@v6`, in use together. Moving v4 to v5
   is a major, so it waits in the dashboard. That matches the major
   requirement, but no monthly pull request ends this drift. Noted,
   not a failure
4. **Not validated by a tool.** `renovate-config-validator` is not
   installed here, so the setting names were not checked by a tool.
   `managerFilePatterns` is the name in recent Renovate releases;
   older ones use `fileMatch`

## Beyond the Spec

These changes are in the diff, but no requirement covers them. They
were not checked against the spec.

- **`setup-uv` version comment in `build.yaml`.** The `# v10.4.2`
  comment moves onto the `uses:` line, and the comment above it says
  Renovate updates it. The action is then updated by the actions
  group, which fits the spec. The uv version on the line after it,
  `version: "0.13.16"`, is a pin that no custom manager reads and the
  spec's pin table does not list. Renovate's GitHub Actions manager
  may or may not read it. Suggest: Add to the spec while it is Draft,
  as "the uv version that the build workflow installs is updated with
  the actions", or Accept the comment change and leave uv out
- **`postUpdateOptions: ["gomodTidy"]`.** Runs `go mod tidy` after a
  Go module update. Suggest: Accept (still needs code review)
- **`timezone: "Europe/Helsinki"`.** Sets when the monthly window
  falls. Suggest: Accept
- **The `description` field of `renovate.json`.** Points to the spec.
  Suggest: Accept
- **`.changes/renovate-spec.md`.** The changelog fragment for the
  `web/` changes. It covers `release-site.md` and does not mention
  Renovate, which ships nothing. Suggest: Accept
- **`specs/0041-renovate/tasks.md`.** The plan is in the diff. It was
  not read or judged, by design. Suggest: Accept
