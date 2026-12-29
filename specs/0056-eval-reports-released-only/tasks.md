# Tasks: Eval Reports: Show a Score Only for the Released Skill

The chore pull request from `chore/eval-report-hashes` added both hashes
to the 33 reports before approval (requirement 10). No task changes a
report.

Task 1 writes the shipped hash into new reports. Task 2 applies the rule
to the index, and task 3 adds the older versions to it. Task 4 shows them
on the site and fixes the model's name. Task 5 changes the verifier of
`kobo run`. Task 6 writes the docs and the changelog fragment, beside the
others.

Run `templ generate` with the version that `go.mod` names, and commit
the `_templ.go` files it writes:
`go run github.com/a-h/templ/cmd/templ@v0.3.1020 generate`.

## Tasks

### 1. Write the shipped hash into each report
- **Status**: Done
- **Goal**: Every new eval report holds `shipped_sha256`, made as the
  security scan makes it
- **Boundary**: `internal/evals/output.go` and `internal/evals/output_test.go`
- **Key files**: `internal/measurements/shipped.go` (`Shipped`,
  `ShippedHash`), `cmd/measure/security.go` (`shippedHash`)
- **Depends**: None
- **Done when**:
  - `JSONOutput` has `ShippedSHA256` with the JSON name
    `shipped_sha256`, right after `content_sha256` (requirement 1)
  - `WriteJSONOutput` sets it to
    `measurements.ShippedHash(measurements.Shipped(skillPath, ""))`,
    also when a scenario did not finish and `content_sha256` is left
    out
  - A test shows the value equals `ShippedHash` of the skill's files,
    and that a result with an unfinished scenario still has it
  - `content_sha256` is made as before (requirement 2)
- **Verify**: `go test ./internal/evals/...`

### 2. Count a report only when it tested the release
- **Status**: Done
- **Goal**: Both indexes show, for each model, the newest report whose
  `shipped_sha256` matches the version's security file
- **Boundary**: `internal/evalresults/evalresults.go` and its test,
  `cmd/generate-versions/main.go` (`runLocal`),
  `cmd/generate-versions/bucket.go` (the `skills` case of the build),
  `cmd/generate-versions/bucket_test.go`, a new
  `cmd/generate-versions/released_test.go`
- **Key files**: `internal/measurements/measurements.go`
  (`SecurityFor`), `cmd/generate-versions/measurements.go`
- **Depends**: None
- **Done when**:
  - `ForVersion` takes the version's shipped hash as well. A report
    counts only when its `skill_version` is the version and its
    `shipped_sha256` equals the hash. A report without
    `shipped_sha256` never counts, and an empty hash counts no report
    (requirements 3 to 5)
  - A newer report that does not count does not hide an older one that
    does (requirement 6)
  - Both callers pass the `shipped_sha256` of `measurements.SecurityFor`
    for the version, read from the skill folder of the reports. With no
    security file they pass "". Neither reads git tags
    (requirement 7)
  - Tests in `evalresults` cover these cases:
    - a matching report counts
    - a newer report of unreleased text leaves the older one shown
    - a report without the hash does not count
    - with no security file, no report counts
    - a report for a new model counts after a scenario changed, since
      its shipped hash still matches
  - A test for the local index and one for the live index each build a
    skill with a security file and two reports. The older matches, and
    the newer has another `shipped_sha256`. The index holds the older
    one's score
- **Verify**: `go test ./internal/evalresults/... ./cmd/generate-versions/...`

### 3. Put the older versions into the index
- **Status**: Done
- **Goal**: `versions.json` holds the models of each older version with
  a security file
- **Boundary**: `internal/versionindex/versionindex.go` and its test,
  `cmd/generate-versions/main.go`, `cmd/generate-versions/bucket.go`,
  `cmd/generate-versions/bucket_test.go`,
  `cmd/generate-versions/released_test.go`
- **Key files**: `internal/measurements/measurements.go` (`ReadDir`,
  `SecurityDir`), `internal/evalresults/evalresults.go`
- **Depends**: 2
- **Done when**:
  - `versionindex.Artifact` has `Versions map[string]Version` with the
    JSON name `versions`, left out when empty. `Version` has `Models
    map[string]Model` with the JSON name `models`. `Parse` and
    `Marshal` keep them (requirement 14)
  - Both modes list the versions that have a security file and are
    lower than the latest, by `versionindex.Compare`. Bucket mode keeps
    only those with a folder in the bucket. Each gets the models of
    `ForVersion` with its security file's hash. A version with no model
    is left out, and so is the latest (requirements 14 and 15)
  - Tests for both modes use a skill with security files for 1.0.0 and
    1.1.0, whose latest is 1.1.0. Its `versions` holds 1.0.0 with the
    matching report, and not 1.1.0. A security file of a version above the
    latest is not in `versions`. In bucket mode, a version without a
    folder is not in `versions`
- **Verify**: `go test ./internal/versionindex/... ./cmd/generate-versions/...`

### 4. Show an older version's scores and name models from their ID
- **Status**: Done
- **Goal**: An older version's page shows its effectiveness and its
  models, and a model without a label is named like "Sonnet 5.6"
- **Boundary**: `cmd/openkata-web/handlers.go` (`applyIndexScores` and
  its comment), `cmd/openkata-web/templates/helpers.go` (`ModelLabel`,
  `detailScores`), `cmd/openkata-web/templates/skill_detail.templ` and
  its `_templ.go`, tests in `cmd/openkata-web/` and
  `cmd/openkata-web/templates/`
- **Key files**: `cmd/openkata-web/templates/scores.templ`
  (`ScoreFigures`, `ScoreRow`), `cmd/openkata-web/templates/types.go`,
  `specs/0055-skill-page-newest-scores/spec.md`
- **Depends**: 3
- **Done when**:
  - The page of an older version that is in `versions` gets its models
    in the order of `benchmarkModels`. Its Benchmarks tab lists them
    as on the latest version's page (requirement 16)
  - Its row of scores shows only the newest model's effectiveness, a
    link to `#benchmarks`. No quality score, security or tokens show
    on it (requirement 16)
  - An older version that is not in `versions` shows no row and no
    models. The list and the latest version's page do not change
    (requirements 16 and 17)
  - `ModelLabel` returns the label when there is one. Otherwise it
    names the model from its ID, as `TokenModelLabel` does, so
    `claude-sonnet-5-6` gives "Sonnet 5.6" (requirement 18)
  - Tests cover an older version with models, one without, the latest
    version's unchanged row, and `ModelLabel` with and without a label
- **Verify**: `go test ./cmd/openkata-web/...`

### 5. Pick a skill only for changes the eval tests, and keep one report
- **Status**: Done
- **Goal**: The verifier of `kobo run` ignores changes to measurement
  files, and keeps one report of a skill and model on a branch
- **Boundary**: `internal/factory/verify.go` (`evals`, `commitPaths`)
  and `internal/factory/verify_test.go`, `internal/measurements/evals.go`
  (only to export the rule of `EvalContentHash`) and its test
- **Key files**: `internal/exclude/exclude.go`
- **Depends**: None
- **Done when**:
  - A skill is picked only when a path changed since the base that
    `content_sha256` covers. Those are the installed files and each
    scenario's `task.md`, `scenario.json`, `criteria.json` and
    `inputs/`. It uses
    the rule `EvalContentHash` uses, exported from `measurements` if
    needed, not a copy (requirement 12)
  - When the verifier commits a new report, the same commit removes the
    reports of that skill and model that the branch added since the
    base. A report the base holds is never removed (requirement 13)
  - Tests cover these cases:
    - a branch that changes only a report and a quality file picks no
      skill
    - a changed `SKILL.md` or scenario picks the skill
    - after a second eval, the folder holds one report of the branch,
      and the base's report stays
- **Verify**: `go test ./internal/factory/... ./internal/measurements/...`

### 6. Write the docs and the changelog fragment
- **Status**: Done
- **Goal**: The docs say which reports count and how older versions
  show, and the change has a changelog fragment
- **Boundary**: `web/docs/reference/evals.md`,
  `web/docs/reference/scoring.md`,
  `web/docs/contributing/release-artifact.md`,
  `web/docs/contributing/checks.md`, `web/docs/reference/storage.md`,
  `web/docs/architecture/kobo.md`,
  `.changes/0056-eval-reports-released-only.md` (new)
- **Key files**: `specs/0056-eval-reports-released-only/spec.md`,
  `web/docs/contributing/conventions.md` (changelog fragments)
- **Depends**: None
- **Done when**:
  - Each page says what requirement 19 lists for it. The ADRs in
    `docs/adr/` do not change
  - The fragment describes the change for users. A score shows only
    for the version it tested. An older version's page shows its own
    effectiveness. A model without a label gets a readable name
  - The clear-writing check passes on the changed lines:
    `python3 .agents/skills/clear-writing/scripts/check.py --changed
    HEAD <files>`
- **Verify**: `make ci ONLY=writing,fragments` passes

### 7. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0056-eval-reports-released-only/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

## Progress Log

- 2026-12-29, task 1: feat(evals): write shipped_sha256 into each eval report

- 2026-12-29, task 2: feat(evals): count a report only when it tested the release

- 2026-12-29, task 5: feat(factory): pick skills by what the eval tests, keep one report

- 2026-12-29, task 6: docs(evals): say which eval reports count for a version

- 2026-12-29, task 3: feat(generate-versions): add older skill versions to the index

- 2026-12-29, task 4: feat(web): show older version scores and name models from ID

- 2026-12-29, task 7: docs(scoring): say an older version shows its effectiveness
