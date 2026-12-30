# Review

## Findings

None.

## Suggestions

- `internal/factory/approve.go`: `openItems` and `grillingSection`
  both walk the lines of a `## name` section with the same heading and
  stop logic. One helper that returns a section's lines would let both
  share it, so the two cannot drift apart.
- `internal/factory/approve.go`: a blank line ends an item in
  `openItems`. In a loose item, such as `- **Q?**` followed by a blank
  line and an indented `Open.`, the mark is not seen. The skill's
  format never writes items like that, so this is not a finding. A
  comment that says only tight items are read would help.
- `internal/factory/approve.go`: the doc comment of `checkGrilling`
  still lists only the section checks. Add that it also refuses an
  item in `## Spec` marked `Open.`.
- `internal/factory/approve_test.go`: add a case where the `Open.`
  mark sits on the wrapped line, such as `- **Which file?**\n  Open.\n`.
  The code handles it, because it joins the lines, but no test checks
  it.

The approve check and the planner changes are correct and tested, and
the docs and changelog cover them: no findings, four small suggestions.
