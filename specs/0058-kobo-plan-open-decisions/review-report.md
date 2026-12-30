# Review

## Findings

### Bug: steps 4 and 6 point at the wrong part of step 3

- **Where**: `.agents/skills/kobo-plan/SKILL.md:162` and
  `.agents/skills/kobo-plan/SKILL.md:200`
- **What**: Steps 4 and 6 say to record a challenge in `grilling.md`
  "as item 7 of step 3 says". Item 7 of step 3 is "End clearly", which
  says when the spec pass ends. How to record the grilling is in the
  "Record the grilling" subsection, which these lines pointed to as
  "as step 3 says" before the branch. A planner who follows the
  reference finds no format for `## Risks` or `## Design` items. Line
  129 uses the same phrase and is right there, so this looks like the
  phrase was replaced in every place, not just the one that needed it.
- **Fix**: Put back "as step 3 says" on lines 162 and 200, or name the
  subsection: "as Record the grilling in step 3 says".

## Suggestions

- `.agents/skills/kobo-plan/SKILL.md:31`: a resumed session now goes
  on "from the items in `## Spec` marked `Open.`". A session that
  stopped during the risk or design challenge has no open spec items,
  so this line no longer says where to go on. The general "go on from
  where it stopped" covers it loosely. One clause about the last item
  under `## Risks` or `## Design` would close the gap.
- `internal/factory/approve.go:368`: `openItem` matches only `Open`
  with a capital O, straight after the bold question. A hand-written
  `open.` or `**Q?** — Open.` slips through `kobo approve`. The skill
  fixes the exact form, so this is fine as is. A case-insensitive
  match would make the check less brittle.
- `internal/factory/approve.go:374`: `openItems` repeats the section
  walk of `grillingSection` and `checkRisks`. A shared helper that
  returns a section's lines would make the three easier to keep in
  step.
- `web/docs/architecture/kobo.md:51`: "For those specs" now follows
  two sentences about the spec pass, so "those specs" reads less
  clearly than before. "For a Standard or Deep spec" would be plainer.

The Go check and its tests are sound and pass; one wrong cross-reference
in the kobo-plan skill blocks the pull request.
