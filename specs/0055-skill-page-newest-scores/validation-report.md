# Validation: Skill Page: The Newest Scores in the Header

## Requirements Check

### The row of scores

- [x] 1. One component renders the four figures in order, used by both
  pages, with today's symbols, classes, tooltip and hidden text, in an
  `artifact-scores` group with separators between figures and one after
  the group: verified by `ScoreRow` in
  `cmd/openkata-web/templates/scores.templ`. It is called from
  `skills.templ:29` and `skill_detail.templ:57`. Its markup matches the
  list markup that the diff removes from `skills.templ`. Tests:
  `TestSkillDetailScoreRow` and `TestSkillsListScores`
- [x] 2. A missing figure is left out with its separator, and a skill with
  no figure has no group: verified by the `left` counter and the
  `f.Count() > 0` guard in `scores.templ`. Tests: the "some", "only the
  last" and "none" cases of `TestSkillDetailScoreRow`
- [x] 3. The effectiveness is that of the shown model, and the tooltip and
  hidden text name it: verified by `"Effectiveness with " +
  ModelLabel(*f.Newest)` in `scores.templ`. `entryScores` and
  `detailScores` in `templates/helpers.go` pass `Newest` or `Models[0]`

### The skill page

- [x] 4. The latest version's header shows the row, then the downloads, a
  separator and `.tar.gz`, without the version: verified by
  `skill_detail.templ:56-60` and the "all four" case of
  `TestSkillDetailScoreRow`
- [x] 5. On the skill page each figure links to `#benchmarks`, and the list
  figures stay plain text: verified by `scoreLink(link)` in
  `scores.templ`, which gets `true` on the page and `false` in the list.
  The test counts the links. `detail.js` is unchanged, as the
  `link-opens-tab.md` risk test found it needs no change
- [x] 6. An older version, or a skill with no scores, shows only the
  downloads, a separator and `.tar.gz`: verified by `applyIndexScores`,
  which returns early for other versions (`handlers.go`). Tests:
  `TestSkillDetailOlderVersionHasNoScoreRow` and the "none" case

### The newest model

- [x] 7. The shown model comes first in `benchmarkModels` order, and the
  Benchmarks tab and the expanded entry keep that order: verified by
  `entry.Newest = entry.Models[0]` in `loadArtifactList`.
  `detailScores` uses `d.Models[0]`, and both the tab and
  `.artifact-models` iterate over `Models`
- [x] 8. On equal numbers the `evals.model` model comes first, and other
  ties go by name: verified by the `order` func in `benchmarkModels`
  (`handlers.go`) and by `TestBenchmarkModelsEvalModelTie`
- [x] 9. `SkillEntry.Best` is renamed to `Newest` and set to the first
  model, with no search for the highest score: verified by `types.go`
  and `handlers.go:411-412`. Nothing in `cmd/` or `internal/` still uses
  `.Best`
- [x] 10. `generate-versions` writes `eval_model` from `openkata.yaml` in
  `--local` and bucket mode, and `versionindex.Index` has the field:
  verified by `setEvalModel`, called in `runLocal` and `runS3`
  (`cmd/generate-versions/main.go`), and by `Index.EvalModel` with
  `json:"eval_model,omitempty"`
- [x] 11. The site reads `eval_model`, and when it is missing or empty the
  order is that of `newestModelFirst`: verified by `idx.EvalModel` and
  `bundled.EvalModel`, passed to `benchmarkModels`. An empty value falls
  through to `strings.Compare`. The `""` case of
  `TestBenchmarkModelsEvalModelTie` covers it
- [x] 12. `rebuild-versions` also runs when `openkata.yaml` changes on
  `main`: verified by `.github/workflows/rebuild-versions.yaml`
- [x] 13. Each skill shows its own newest model, even when that is not
  `evals.model`, with the model named: verified by `Models[0]`, which is
  always the newest model the skill has. `evals.model` only breaks
  ties, and the tooltip names the model

### Layout

- [x] 14. On a phone (≤ 768 px) both pages show `·` in place of `|`, and
  wider screens keep `|`: verified by `.artifact-summary .artifact-sep`
  and `.detail-meta .artifact-sep`, with `font-size: 0` and a `::before`
  that holds `\00B7`, inside `@media (max-width: 768px)` in
  `web/static/css/style.css`
- [x] 15. On a phone the group takes its own line and never wraps, the
  separator after it is hidden, the next line holds the rest, both
  lines use the same gap, and 320 px does not scroll sideways: verified
  in the CSS. `.artifact-scores` has `flex-basis: 100%`,
  `white-space: nowrap` and the default nowrap. `.artifact-sep--after-scores`
  is `display: none`, and the gaps are `0.5ch` on both lines on both
  pages. No browser was available, so I estimated the 320 px width by
  hand: about 247 px for `100% · shield · 10.0k tok · 100%` at 14 px
  monospace, against 256 px of content width (32 px body padding on
  each side). It fits, but with little room to spare
- [x] 16. On a phone the skill page's two lines take a full-width row
  under the title and the version menu, left-aligned, and the tags move
  down a row: verified by `.detail-meta { grid-row: 4; grid-column: 1 /
  -1; justify-content: flex-start; text-align: left }` and
  `.detail-header .artifact-tags { grid-row: 5 }`
- [x] 17. The figures keep their colors in light and dark mode: verified
  in the CSS. `.artifact-score` sets its own `color` from theme
  variables, so the link's accent color does not reach it. The shield
  and `artifact-tokens--warn` classes sit on the inner span. Not checked
  in a browser

### Tests

- [x] 18. Handler test, a better score on an older model, where both the
  list and the page show the newest: verified by
  `TestNewestModelShownOnBothPages` (`handlers_test.go`), which passes
- [x] 19. Handler test, two equally new models, with `eval_model` first and
  by name without it: verified by `TestBenchmarkModelsEvalModelTie` and
  `TestEvalModelReachesListAndPage` (`artifact_s3_test.go`), which pass
- [x] 20. Template tests for all, some and no figures, no separator for a
  missing figure or at the group's end, only downloads, a separator and
  the archive link with no figures, and the token warning on its own
  span in the link: verified by `TestSkillDetailScoreRow` and
  `TestSkillDetailTokenWarnInsideLink` (`templates/scores_test.go`)
- [x] 21. The page of an older version has no row: verified by
  `TestSkillDetailOlderVersionHasNoScoreRow` and the older-version case
  of `TestApplyIndexScoresTokens`
- [x] 22. `generate-versions` writes `eval_model`: verified by
  `TestSetEvalModelFromSettings` (`cmd/generate-versions/eval_model_test.go`).
  It tests `setEvalModel`, which both modes call
- [x] 23. The existing list-row tests pass, changed only for the rename:
  verified by the `skills_test.go` diff (`Best` → `Newest` only). `go
  test` passes in `cmd/openkata-web/...`, `cmd/generate-versions` and
  `internal/versionindex`, and ci.md reports `tests ok`

### Docs

- [x] 24. `scoring.md`, under "Where the scores are shown", gives the
  newest model's effectiveness, the tie rule, the header row and its
  links: verified by the `web/docs/reference/scoring.md` diff
- [x] 25. The changelog fragment
  `.changes/0055-skill-page-newest-scores.md` exists: verified

## Out of Scope Verified

- Confirmed: no tokens for each model were built. `TokenCount` and the
  index's `Tokens` are unchanged
- Confirmed: rules and profiles get no scores, and their templates are
  unchanged. The shared phone CSS does reach them (see Issues)
- Confirmed: the version stays in the list row (`skills.templ:32`)
- Confirmed: an older version's page shows no scores, because
  `applyIndexScores` still returns early

## Issues Found

- The phone CSS in `web/static/css/style.css` (the `.artifact-summary
  .artifact-sep`, `.detail-meta .artifact-sep` and `.detail-meta`
  rules) also matches the rules and profiles lists and
  `rule_detail.templ:53` and `profile_detail.templ:53`. On a phone,
  those pages now show `·` where they hid separators before. Their
  `detail-meta` moves to its own row, grid row 4, and their tags move to
  row 5. On desktop, `detail-meta` is now a flex box on every page. The
  spec puts rules and profiles out of scope, and nobody checked these
  pages
- `newestModelFirst` (`cmd/openkata-web/handlers.go:673`) is now used only
  by a test. `benchmarkModels` has its own comparator built on
  `newerModelNumbers`
- Requirements 15 and 17 were checked by reading the CSS only. The 320 px
  fit has about 9 px of room in my estimate. The commit messages say no
  browser ran in the build VM either

## Beyond the Spec

- The phone separators and the `detail-meta` layout also apply to the
  rules and profiles pages, as Issues describes: not checked. Suggest:
  accept, or scope the selectors to skills
- On desktop, `detail-meta` becomes `display: flex` with a gap, and
  `.artifact-score-link` underlines on hover and focus: not checked.
  Suggest: accept
- `setEvalModel` stops `generate-versions` in both modes when
  `openkata.yaml` fails to load, which `TestSetEvalModelBadSettings`
  tests: not checked. Suggest: accept
- The refactor that adds `newerModelNumbers`: not checked. Suggest: accept
- `specs/0055-skill-page-newest-scores/` round 1 `review-report.md`,
  `validation-report.md`, `brief.md`, `grilling.md` and `notes/`: process
  files, not checked. Suggest: accept

All 25 requirements pass, the out-of-scope items were not built, and
make ci passed.
Open points: the phone CSS also reaches the rules and profiles pages,
and the 320 px fit and the colors were checked only by reading the CSS.
