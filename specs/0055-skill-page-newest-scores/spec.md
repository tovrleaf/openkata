---
status: Implementing
depth: Standard
---

# Skill Page: The Newest Scores in the Header

## Story

As a visitor who opens a skill from the [skills
list](https://openkata.dev/skills/), I want its scores at the top of
its page. Today they are hidden
in the Benchmarks tab. As a maintainer, I want both pages to show the
newest model's effectiveness. A skill that got worse on a new model
must not hide behind an old, better score.

## Background

- The list row is in `cmd/openkata-web/templates/skills.templ`. After
  the name it shows the quality score, the security shield, the tokens
  on activation, the effectiveness, the downloads and the version.
  Each figure has a tooltip and hidden text for screen readers, and is
  followed by a `|` separator. The row sits in a `<summary>`, so its
  figures are not links
- The skill page's header, `detail-meta` in
  `cmd/openkata-web/templates/skill_detail.templ`, shows the downloads,
  a separator and the `.tar.gz` link
- The list shows the model with the highest effectiveness:
  `SkillEntry.Best`, set in `loadArtifactList` in
  `cmd/openkata-web/handlers.go`. In the live index, four skills have a
  better score on Sonnet 5.5 than on Sonnet 5.6. For example,
  github-create-pr has 100 and 93, and the list shows 100
- `benchmarkModels` orders the models with `newestModelFirst`: by the
  numbers in the ID, highest first, then by name. On equal numbers,
  `claude-opus-5-6` comes before `claude-sonnet-5-6`. No skill has two
  equally new models today
- `applyIndexScores` gives scores only to the page of the latest
  version. The page of an older version has no quality score, tokens,
  security or models
- `evals.model` in `openkata.yaml` is `claude-sonnet-5-6`.
  `internal/settings` reads the file. The site does not
- `versions.json` is written by `cmd/generate-versions`: with `--local`
  by `make versions`, and from the bucket by the `publish` and
  `rebuild-versions` workflows. Both workflows run at the root of a
  checkout, where `openkata.yaml` is. The `deploy` workflow does not
  rebuild the index
- Every reader of `versions.json` names the sections it reads: the
  site and the MCP server through `versionindex.Parse`, and
  `web/static/js/search.js` by `skills`, `rules` and `profiles`. A new
  top-level field breaks none of them
- `web/static/js/detail.js` opens the tab that the hash names, on load
  and on `popstate`
- On a phone, the stylesheet hides every `.artifact-sep`, and puts
  `detail-meta` in the middle column of the header's third row, next
  to the version menu

## Requirements

### The row of scores

1. One templ component renders the four figures: the quality score,
   the security shield, the tokens on activation and the
   effectiveness, in that order. The list and the skill page both use
   it. Each figure keeps today's symbols, classes, tooltip and hidden
   text. The figures sit in one group, `artifact-scores`, with a
   separator between each two and none after the last. One separator
   follows the group, before the downloads
2. A figure the skill does not have is left out, with its separator.
   A skill with no figure has no group and no separator for it
3. The effectiveness is that of the shown model (requirements 7 and 8).
   Its tooltip and hidden text name that model, as the list does today

### The skill page

4. The header of the latest version's page shows the row, then the
   downloads, a separator and the `.tar.gz` link. For clear-writing
   today: `[Tessl] 98% | [shield] | 2.0k tok | [Claude] 100% | 20 ↓ |
   .tar.gz`. The version is not in the row
5. On the skill page, each figure is a link to `#benchmarks`.
   Following it opens the Benchmarks tab and changes the address to
   `#benchmarks`, as a click on the tab does. In the list, the figures
   stay plain text
6. The page of an older version, and of a skill with no scores, shows
   only the downloads, a separator and the `.tar.gz` link, as today

### The newest model

7. The shown model is the first in the order of `benchmarkModels`. The
   Benchmarks tab and the expanded entry of the list keep that order
8. On equal numbers, the model that `evals.model` names comes first.
   Other ties keep the order by name
9. `SkillEntry.Best` is renamed to `Newest`, and is set to the first
   model. The list no longer looks for the highest effectiveness
10. `cmd/generate-versions` writes `evals.model` from `openkata.yaml`
    into `versions.json`, as the top-level field `eval_model`, in both
    `--local` and bucket mode. `versionindex.Index` has the field
11. The site reads `eval_model` from the index. When it is missing or
    empty, the order is that of `newestModelFirst`, as today
12. The `rebuild-versions` workflow also runs when `openkata.yaml`
    changes on `main`, so a new `evals.model` reaches the site
13. Each skill shows its own newest model, even when that is not
    `evals.model`. The tooltip names the model. A skill is never left
    without its effectiveness because it has no result for
    `evals.model`

### Layout

14. On a phone, 768 px wide or less, both pages show a middle dot `·`
    in place of each `|`. Wider screens keep the `|`
15. On a phone, the group of figures takes a whole line of its own,
    and never wraps. The separator after the group is hidden, so no
    line starts or ends with a separator. The next line holds the
    downloads, a separator and the `.tar.gz` link on the skill page,
    or the version in the list. Both lines use the same gap between
    items. The page does not scroll sideways at 320 px, with the
    widest figures: `100%`, `10.0k tok` and `100%`
16. On a phone, the skill page's two lines take their own full-width
    row under the title and the version menu, left-aligned. The tags
    move to the grid row under it
17. The figures keep their colors in light and dark mode

### Tests

18. A handler test: a skill with a better score on an older model.
    The list entry and the skill page both show the newest model's
    score
19. A handler test: two equally new models. The one `eval_model`
    names comes first. Without `eval_model`, the order is by name
20. Template tests for the skill page cover all four figures, some of
    them and none. A left-out figure has no separator, and the group
    ends with no separator inside it. With no figure, only the
    downloads, one separator and the archive link are left. Over 5,000
    tokens, the figure keeps `artifact-tokens--warn` on its own span
    inside the link
21. A test that the page of an older version has no row of scores
22. A test that `generate-versions` writes `eval_model`
23. The existing tests of the list row pass, changed only for the
    rename and the group of figures

### Docs

24. `web/docs/reference/scoring.md`, "Where the scores are shown",
    says that the list and the skill's header show the newest model's
    effectiveness, and how a tie is broken. It describes the header
    row and its links
25. A changelog fragment, `.changes/0055-skill-page-newest-scores.md`

## After the Merge

- Run the `rebuild-versions` workflow once by hand, so the live index
  gets `eval_model` before `openkata.yaml` next changes. Until then,
  ties keep the order by name. No skill has a tie today

## Out of Scope

- Tokens for each model: the board card "new model: measure evals,
  tokens and security for every skill". It changes these templates
  too, so the two are not built at the same time
- Rules and profiles, which have no scores
- The version in the list row, which stays
- Showing an older version's scores on its own page

## Rejected Approaches

- **Keep the best score in the list, and show the newest on the
  page.** The user wants the same figure on both pages, and an old
  model must not hide a worse score on a new one
- **`|` on a phone, with free wrapping.** A `|` ended a line on its
  own in both places. The `·` is quieter, but with free wrapping it
  still fell at the start or end of a line (`phone-separators.md`)
- **Order equally new models by name.** That puts Opus before Sonnet,
  whatever model the evals run with. The user decided on 2026-12-29
  that `evals.model` wins
- **Show the effectiveness only for `evals.model`.** A skill without
  that result would lose the only effectiveness it has. Its own newest
  result, with the model named, says more
- **Embed `evals.model` in the web binary at build time.** The deploy
  workflow would need build flags, and the site would show a model the
  index might not have yet. The index carries the results, so it
  carries the model too

## Risks

- **A link to `#benchmarks` opens the tab** (`link-opens-tab.md`).
  `detail.js` opens tabs only on load and on `popstate`. **Passed** in
  Chromium and in WebKit as an iPhone 14. A click or tap on a plain
  link opened Benchmarks, set the address and did not scroll, so
  `detail.js` needs no change. Firefox was not tested
- **The header row on a phone, as links** (`phone-row.md`). The four
  figures as `<a>` elements fit a 390 px screen in their own row and
  keep their colors in both themes. **Passed** after one change: the
  row overlapped the tags until they moved one grid row down, which
  requirement 16 now says. Each figure's own class keeps its color
  inside the link, the token warning too. Hover and focus show. Tested
  in Chromium and in WebKit as an iPhone 14, on clear-writing only
- **Separators on a phone** (`phone-separators.md`). The user wanted
  separators on a phone, where none show today. **Passed** in WebKit
  with the third try: a `·` in place of the `|`, and the figures in a
  group that takes a whole line. No line starts or ends with a
  separator, and both pages fit at 320 px with the widest figures.
  The list needed a smaller gap inside the group. Only the light theme
  was tested
