# Tasks: Skill Page: The Newest Scores in the Header

Task 1 puts `eval_model` into the index. Task 2 orders the models
with it and shows the newest model in the list. Task 3 moves the
figures to a shared template and adds them to the skill page's header,
with the phone layout. Task 4 writes the docs and runs beside the
others.

Run `templ generate` with the version that `go.mod` names, and commit
the `_templ.go` files it writes:
`go run github.com/a-h/templ/cmd/templ@v0.3.1020 generate`.

## Tasks

### 1. Write the eval model into versions.json
- **Status**: Done
- **Goal**: `versions.json` names the model of `evals.model` in a
  top-level field `eval_model`, and the index is rebuilt when
  `openkata.yaml` changes
- **Boundary**: `internal/versionindex/versionindex.go` and its test,
  `cmd/generate-versions/main.go`, `cmd/generate-versions/bucket.go`
  and their tests, `.github/workflows/rebuild-versions.yaml`
- **Key files**: `internal/settings/settings.go` (`Load`, `Evals`),
  `cmd/generate-versions/bucket_test.go`
- **Depends**: None
- **Done when**:
  - `versionindex.Index` has `EvalModel string` with the JSON name
    `eval_model`, left out when empty. `Parse` and `Marshal` keep it
    (requirement 10)
  - `generate-versions` reads `openkata.yaml` with `settings.Load`
    from the working directory and sets `EvalModel` to
    `Evals.Model`, in `--local` and in bucket mode. A settings file
    that fails to load stops the bucket build before the upload, as a
    partial index does today
  - A test shows that the generator writes `eval_model` from a
    settings file (requirement 22)
  - `rebuild-versions.yaml` also runs on a push to `main` that changes
    `openkata.yaml` (requirement 12)
- **Verify**: `go test ./internal/versionindex/...
  ./cmd/generate-versions/...`

### 2. Order the models newest first and show the newest
- **Status**: Done
- **Goal**: Both pages show the newest model's effectiveness, and a
  tie between equally new models goes to `eval_model`
- **Boundary**: `cmd/openkata-web/handlers.go` (`loadArtifactList`,
  `applyIndexScores`, `benchmarkModels`, `newestModelFirst` and their
  callers), `cmd/openkata-web/handlers_test.go`,
  `cmd/openkata-web/tokens_test.go`,
  `cmd/openkata-web/templates/types.go` (`SkillEntry`),
  `cmd/openkata-web/templates/skills.templ` and
  `skills_templ.go` (the rename only),
  `cmd/openkata-web/templates/skills_test.go` (the rename only)
- **Key files**: `internal/versionindex/versionindex.go`
- **Depends**: 1
- **Done when**:
  - `benchmarkModels` takes the index's `EvalModel`. On equal numbers
    the model it names comes first, and other ties keep the order by
    name. With an empty `EvalModel` the order is that of
    `newestModelFirst` today (requirements 7, 8 and 11)
  - Both callers of `applyIndexScores` pass the index's `EvalModel`,
    on S3 and in dev mode
  - `SkillEntry.Best` is `Newest`, set to the first model. Its comment
    says so, and nothing looks for the highest effectiveness
    (requirement 9). Each skill shows its own newest model
    (requirement 13)
  - A handler test: a skill with 100 on `claude-sonnet-5-5` and 93 on
    `claude-sonnet-5-6`. The list entry's `Newest` and the page's
    first model are both `claude-sonnet-5-6` with 93 (requirement 18)
  - A test: `claude-opus-5-6` and `claude-sonnet-5-6` with
    `eval_model` set to `claude-sonnet-5-6` order Sonnet first, and
    without it Opus first (requirement 19)
  - The test at `handlers_test.go` that expects the best model now
    expects the newest
- **Verify**: `go test ./cmd/openkata-web/...`

### 3. One row of scores on both pages
- **Status**: Done
- **Goal**: The list and the skill page's header show the same row of
  figures from one template. On the page the figures are links
- **Boundary**: `cmd/openkata-web/templates/scores.templ` (new) and
  `scores_templ.go`, `cmd/openkata-web/templates/skills.templ` and
  `skills_templ.go`, `cmd/openkata-web/templates/skill_detail.templ`
  and `skill_detail_templ.go`,
  `cmd/openkata-web/templates/skills_test.go`,
  `cmd/openkata-web/templates/skill_detail_test.go`,
  `cmd/openkata-web/templates/scores_test.go` (new),
  `web/static/css/style.css`
- **Key files**: `cmd/openkata-web/templates/helpers.go`,
  `web/static/js/detail.js`,
  `specs/0055-skill-page-newest-scores/notes/phone-row.md`,
  `specs/0055-skill-page-newest-scores/notes/phone-separators.md`
- **Depends**: 2
- **Done when**:
  - One component renders the quality score, the shield, the tokens
    and the effectiveness, in that order, inside a group
    `artifact-scores`. A separator stands between each two figures
    and none after the last. One separator follows the group. A
    figure the skill does not have is left out with its separator,
    and with no figure there is no group (requirements 1 to 3)
  - The list uses it, with plain figures. The skill page uses it with
    each figure in `<a href="#benchmarks">`. Each figure keeps its
    classes, tooltip and hidden text (requirements 1 and 5)
  - The header of the latest version shows the group, a separator,
    the downloads, a separator and `.tar.gz`. An older version and a
    skill with no scores show only the downloads, a separator and
    `.tar.gz` (requirements 4 and 6)
  - In the CSS, a link keeps each figure's own color, with no
    underline until hover. Each figure stays on one line
    (requirement 17)
  - At 768 px and less, each separator shows as `·` on both pages.
    The group takes a whole line and does not wrap, and the separator
    after it is hidden. Both lines of a row use the gap of `0.5ch`
    that the notes measured. On the skill page the row takes its own
    full-width grid row, left-aligned. The tags move to the row under
    it (requirements 14 to 16)
  - Template tests cover all four figures, some and none, the group's
    separators and the warning class inside a link (requirement 20).
    A test shows that the page of an older version has no group
    (requirement 21). The existing list tests pass, changed only for
    the group (requirement 23)
  - Take screenshots of the built page at 390 and 320 px, in the light
    and the indigo theme. They show no line that starts or ends with
    `·`, and no sideways scroll. The verifier may skip them where no browser
    runs, and says so. The user then checks them before the merge
- **Verify**: `go run github.com/a-h/templ/cmd/templ@v0.3.1020
  generate && go test ./cmd/openkata-web/...`

### 4. Docs and changelog fragment
- **Status**: Done
- **Goal**: The docs and the release notes describe the row and the
  newest model
- **Boundary**: `web/docs/reference/scoring.md` ("Where the scores
  are shown"), `.changes/0055-skill-page-newest-scores.md` (new)
- **Key files**: `.changes/0035-skill-token-cost.md`,
  `web/docs/contributing/conventions.md` (changelog fragments)
- **Depends**: None
- **Done when**:
  - "Where the scores are shown" says that the list and the skill's
    header show the newest model's effectiveness. A tie goes to the
    model the evals run with. It drops "best" and "If two
    models tie, one of them is named". It describes the header's row,
    its links to the Benchmarks tab and that an older version has no
    row (requirement 24)
  - The fragment has `### Added` for the row on the skill page. Its
    `### Changed` covers the list's newest model and the dots on a
    phone (requirement 25)
  - The clear-writing check passes on both files
- **Verify**: `python3 .agents/skills/clear-writing/scripts/check.py
  --changed HEAD web/docs/reference/scoring.md
  .changes/0055-skill-page-newest-scores.md`

### 5. Fix what the verifier found in round 1
- **Status**: Done
- **Goal**: Fix what the verifier found in round 1, in `specs/0055-skill-page-newest-scores/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 6. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0055-skill-page-newest-scores/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

## Progress Log

- 2026-12-29, task 4: docs(site): describe the score row and the newest model

- 2026-12-29, task 1: feat(versions): write the eval model into versions.json

- 2026-12-29, task 2: feat(web): show the newest model's score on skills

- 2026-12-29, task 3: feat(web): show one row of scores on the list and the skill page

- 2026-12-29, task 5: test(web): check the score group ends without a separator

- 2026-12-29, task 6: test(web): check the eval model reaches the list and the page
