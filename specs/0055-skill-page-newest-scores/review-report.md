# Review

## Findings

### Weak test: no test passes the index's eval_model to the pages

- **Where**: `cmd/openkata-web/handlers.go:411`,
  `cmd/openkata-web/handlers.go:570` and
  `cmd/openkata-web/handlers.go:791`
- **What**: `TestBenchmarkModelsEvalModelTie` calls `benchmarkModels`
  directly. Every other test passes `""` as the eval model to
  `applyIndexScores`, or uses an index with no `eval_model`. If
  `loadArtifactList`, `loadArtifactDetailS3` or
  `loadArtifactDetailLocal` passed `""` in place of `idx.EvalModel`
  or `bundled.EvalModel`, every test would still pass. The list
  and the page would then name `claude-opus-5-6` before
  `claude-sonnet-5-6`, though `openkata.yaml` sets
  `evals.model: claude-sonnet-5-6`. That breaks the tie-break the
  changelog fragment and `scoring.md` promise.
- **Fix**: Add a test that loads a fake `versions.json` with
  `"eval_model"` and two equally new models, through
  `loadArtifactList` and a detail loader. Check that the eval model
  comes first.

## Suggestions

- `cmd/openkata-web/templates/scores_test.go`: the "group ends with
  a separator" check can never fail. The `group` string ends with
  the `</span>` that closes `artifact-scores`, or with a partial
  `<span class="artifact-sep ` in the fallback branch. So it never
  ends with `<span class="artifact-sep">|</span>`. The separator
  count catches an extra bar, so the check can go, or it can test
  for `<span class="artifact-sep">|</span></span>`.
- `cmd/openkata-web/handlers.go`: production code no longer calls
  `newestModelFirst`. Only a test in `handlers_test.go` uses it, but
  the `benchmarkModels` doc comment still points to it.
  `benchmarkModels` could call `newestModelFirst` for the name
  fallback, or the helper could move into the test.
- `web/static/css/style.css`: the phone changes to `.detail-meta`
  (its own full-width row, left-aligned, middle dots) also apply to
  rule and profile pages. They also put middle dots in the rules and
  profiles lists, where bars were hidden before. This looks
  deliberate, but the changelog fragment covers only skills. Say
  that it affects every detail page, or check those pages on a phone.
- `cmd/generate-versions/main.go`: `setEvalModel` loads
  `openkata.yaml` with `KnownFields(true)`. An unknown key added to
  the factory settings now stops the site's index build in
  `publish.yaml` and `rebuild-versions.yaml`. A short comment would
  tell a reader that this failure is intended.

One finding, a weak test: no test passes the index's eval model
through to the list and the skill page. The rest of the change is
sound and its tests pass.
