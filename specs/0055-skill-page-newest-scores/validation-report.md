# Validation: Skill Page: The Newest Scores in the Header

## Requirements Check

- [x] 1. One component renders the four figures in order, in one
  `artifact-scores` group, with a separator between each two, none
  after the last and one after the group: verified by `ScoreRow` in
  `cmd/openkata-web/templates/scores.templ:38-91`, used by
  `skills.templ:29` and `skill_detail.templ:57`. Symbols, classes,
  tooltips and hidden text match the removed list markup
- [x] 2. A missing figure is left out with its separator, and no
  figure means no group and no separator: verified by the `left`
  counter and the `f.Count() > 0` guard in `scores.templ:39-41`, and
  by `TestSkillDetailScoreRow` ("some", "only the last", "none")
- [x] 3. The effectiveness, its tooltip and its hidden text name the
  shown model: verified by `scores.templ:80-86`, which uses
  `f.Newest`, and by the "Effectiveness with Sonnet 5.6" check in
  `scores_test.go`
- [x] 4. The latest version's header shows the row, then the
  downloads, a separator and `.tar.gz`, with no version: verified by
  `skill_detail.templ:56-61` and `TestSkillDetailScoreRow`
- [x] 5. On the skill page each figure links to `#benchmarks`, and in
  the list the figures are plain text: verified by `scoreLink` in
  `scores.templ:93-101`, `ScoreRow(..., true)` on the page and
  `ScoreRow(..., false)` in the list. The link count is tested in
  `TestSkillDetailScoreRow`. `detail.js:89` opens the tab on
  `popstate`, which the spec's risk test confirmed
- [x] 6. An older version and a skill with no scores show only the
  downloads, a separator and `.tar.gz`: verified by
  `applyIndexScores` (`handlers.go:595-597`) and
  `TestSkillDetailOlderVersionHasNoScoreRow` and the "none" case
- [x] 7. The shown model is the first of `benchmarkModels`, and the
  tab and the expanded entry keep that order: verified by
  `handlers.go:411-412` (`entry.Newest = entry.Models[0]`) and
  `detailScores` in `templates/helpers.go:315-322`
- [x] 8. On equal numbers `evals.model` comes first, and other ties
  go by name: verified by the `order` function in
  `handlers.go:641-657` and `TestBenchmarkModelsEvalModelTie`
- [x] 9. `SkillEntry.Best` is renamed `Newest` and set to the first
  model, and the search for the highest score is gone: verified by
  `templates/types.go:15-16` and `handlers.go:409-413`
- [x] 10. `generate-versions` writes `eval_model` in `--local` and
  bucket mode, and `versionindex.Index` has the field: verified by
  `setEvalModel` in `cmd/generate-versions/main.go`, called in
  `runLocal` and `runS3`, and `versionindex.go:17-19`
- [x] 11. The site reads `eval_model` from the index, and falls back
  to the `newestModelFirst` order when it is empty: verified by
  `idx.EvalModel` and `bundled.EvalModel` passed in `handlers.go`, and
  the empty case in `TestBenchmarkModelsEvalModelTie`
- [x] 12. `rebuild-versions` runs when `openkata.yaml` changes on
  `main`: verified by `.github/workflows/rebuild-versions.yaml:12`
- [x] 13. Each skill shows its own newest model with the model named,
  even without a result for `evals.model`: verified by
  `entry.Models[0]` and `d.Models[0]`, which do not filter by
  `evals.model`, and by the tooltip in `scores.templ:81`
- [x] 14. At 768 px or less both pages show `·` for each `|`, and
  wider screens keep `|`: verified by the `::before` rule in the
  `max-width: 768px` block of `web/static/css/style.css`, which is
  scoped to `.artifact-summary` and `.detail-meta`
- [ ] 15. On a phone the group takes a whole line and never wraps,
  the separator after it is hidden, and both lines use the same gap:
  verified in `style.css` (`flex-basis: 100%`, `white-space: nowrap`,
  `.artifact-sep--after-scores { display: none }`, a 0.5ch gap on both
  lines). FAILED: "The page does not scroll sideways at 320 px, with
  the widest figures" could not be checked. No browser is available
  in this VM, and the build commit `be5e68a` says the 390 and 320 px
  screenshots were not taken. An estimate from the CSS (14 px mono,
  3 icons, shield, 3 dots) gives about 265 px for the group, so it
  probably fits, but nobody has checked it in a browser
- [x] 16. On a phone the skill page's two lines take their own
  full-width, left-aligned row under the title and version menu, and
  the tags move to the row under it: verified by `.detail-meta`
  (`grid-row: 4; grid-column: 1 / -1; justify-content: flex-start`)
  and `.detail-header .artifact-tags` (`grid-row: 5`) in `style.css`
- [x] 17. The figures keep their colors in light and dark mode:
  verified by reading `style.css`. `.artifact-score-link` sets no
  color, and each figure's own span sets it (`.artifact-score`,
  `.artifact-tokens--warn`, `.security-band--*`). The Tessl logo keeps
  its light and dark images
- [x] 18. A handler test with a better score on an older model
  checks the list and the page: verified by
  `TestNewestModelShownOnBothPages` in `handlers_test.go`. The page
  side checks `applyIndexScores`' order, and `detailScores` takes the
  first model
- [x] 19. A handler test with two equally new models, with and
  without `eval_model`: verified by `TestBenchmarkModelsEvalModelTie`
- [x] 20. Template tests for all four figures, some and none, no
  trailing separator, and the token warning on its own span inside
  the link: verified by `TestSkillDetailScoreRow` and
  `TestSkillDetailTokenWarnInsideLink` in `scores_test.go`. See Issues
  for a weak assertion
- [x] 21. A test that an older version has no row: verified by
  `TestSkillDetailOlderVersionHasNoScoreRow`
- [x] 22. A test that `generate-versions` writes `eval_model`:
  verified by `TestSetEvalModelFromSettings` in
  `cmd/generate-versions/eval_model_test.go`
- [x] 23. The existing list tests pass, changed only for the rename:
  verified by the diff of `skills_test.go` and `tokens_test.go`
  (`Best` to `Newest`, and the new `applyIndexScores` argument), and
  `tests ok` in `/job/ci.md`
- [x] 24. `scoring.md` "Where the scores are shown" describes the
  newest model, the tie rule and the header row with its links:
  verified by `web/docs/reference/scoring.md:149-156`
- [x] 25. A changelog fragment exists: verified by
  `.changes/0055-skill-page-newest-scores.md`

## Out of Scope Verified

- Confirmed: no tokens for each model were added. `TokenCount` and
  `tokenCount` are unchanged
- Confirmed: rules and profiles get no scores. `rules.templ`,
  `profiles.templ`, `rule_detail.templ` and `profile_detail.templ`
  are unchanged (but see Beyond the Spec for the shared CSS)
- Confirmed: the version stays in the list row (`skills.templ:32`)
- Confirmed: an older version's page shows no scores
  (`applyIndexScores` still returns early)

## Issues Found

- The "group ends with no separator" check in
  `cmd/openkata-web/templates/scores_test.go:79-86` can never fail.
  The generated HTML has a space between the group's `</span>` and the
  after-group separator (`scores_templ.go`, write 28), so the regex
  does not match. The fallback substring then ends inside
  `class="artifact-sep `, so `HasSuffix(..., artifact-sep">|</span>)`
  is always false. The separator count in the same test still catches
  an extra separator, but not one in the wrong place
- The phone layout at 320 px was not checked in a browser (commit
  `be5e68a` says so). See requirement 15

## Beyond the Spec

- The phone CSS now shows `·` separators in every `.artifact-summary`
  and `.detail-meta`, so the rules and profiles lists and their
  detail pages also show dots on a phone, where before every
  `.artifact-sep` was hidden: not checked. Suggest: add to the spec,
  or accept
- `.detail-meta` is now `display: flex` on all screens, and on a
  phone it moves to grid row 4 with the tags in row 5. This also
  changes the rule and profile detail headers: not checked. Suggest:
  accept, or add to the spec
- The `.artifact-sep` inside the expanded list entry's model list
  (`.artifact-models`) stays hidden on a phone: not checked. Suggest:
  accept
- `newerModelNumbers` was split out of `newestModelFirst` in
  `handlers.go`: not checked. Suggest: accept

Result: 24 of 25 requirements verified. One fails only because the
320 px no-scroll check could not be run here, and one test assertion
is vacuous.
