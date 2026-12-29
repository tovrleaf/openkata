Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and
follow it.

The idea, in the user's words:

skill page: show the newest scores in the header

Show a skill's scores at the top of its own page, in the row that the list
shows. Only the scores of the newest model. Asked for by the user on
2026-12-29.

## Why

On <https://openkata.dev/skills/> each skill has a row with its quality
score, security shield, tokens, effectiveness, downloads and version. On
the skill's page, such as <https://openkata.dev/skills/clear-writing/>, the
header shows only the downloads and a link to the archive. The scores are
hidden in the Benchmarks tab, so a visitor who opens a skill loses them.

## The idea

1. The header of the skill page shows the same figures as the list, with
   the same symbols and in the same order. They are the quality score,
   security shield, tokens on activation and effectiveness. The downloads and the
   `.tar.gz` link stay after them. For clear-writing, that is
   `[Tessl] 98% | [shield] | 2.0k tok | [Claude] 100% | 20 ↓ | .tar.gz`
2. Effectiveness is that of the newest model. The other models stay in
   the Benchmarks tab
3. The version stays out of the row. The version menu shows it already
4. Each figure links to the Benchmarks tab, where its details are
5. A figure the skill does not have is left out, with its separator

## The list changes too

Both pages show the same score, and it is the newest model's. The user
asked for the same figure on both pages, and questioned that an old
model can win.

Today the list shows the model with the highest effectiveness, however
old it is: `Best` in `cmd/openkata-web/handlers.go:413`. A better score
from Sonnet 4.5 would hide a worse one from Sonnet 5.6. It happens now: in
PR #75, github-create-pr has 100 on Sonnet 5.5 and 93 on Sonnet 5.6, and
the list picks the 100. Then nobody sees that a skill got worse on a new
model.

Replace `Best` with the newest model, and rename it. The other models stay
in the expanded entry of the list and in the Benchmarks tab.

When two models are equally new, such as Opus 5.6 and Sonnet 5.6, show the
one that `evals.model` in `openkata.yaml` names. The user decided this on
2026-12-29. If neither is that model, keep the order of
`newestModelFirst`.

The site does not read `openkata.yaml` today. One way is that
`generate-versions` writes the model into `versions.json`, for the site to
read. Planning settles how.

## What exists now

- The row in the list: `cmd/openkata-web/templates/skills.templ:31-66`.
  Move the four figures to a shared template that both pages use. It
  holds the tooltips and the hidden text for screen readers
- The page's header: `detail-meta` in
  `cmd/openkata-web/templates/skill_detail.templ`
- `ArtifactDetail` already has the quality score, tokens, security and
  models. `benchmarkModels` in `handlers.go` sorts the models newest
  first, so the first one is the one to show
- `applyIndexScores` gives scores only to the latest version of a skill.
  The page of an older version has none, and must show no row of scores
- `web/static/js/detail.js` opens a tab from the hash in the address
- `web/docs/reference/scoring.md`, "Where the scores are shown", describes
  both pages and has to change with them

## Done when

- The page of a skill shows the row, and its figures match the list
- With a better score from an older model, both pages show the newest
  model's score. A test covers this
- An older version, and a skill with no scores, show only the downloads
  and the archive link, with no stray separators
- The row wraps well on a phone, in light and dark mode
- Template tests cover all figures, some figures and none
- `scoring.md` and a changelog fragment describe the change

## Good to know

- The board card "new model: measure evals, tokens and security for every
  skill" adds tokens for each model. The two can be built in any order,
  but not at the same time: both change these templates. After it, the
  tokens in the row are those of the newest model too
- Rules and profiles have no scores, so their pages stay as they are
