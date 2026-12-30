# Review

## Findings

### Bug: `kobo approve` treats an unmarked answer that starts with "Open" as an open item

- **Where**: `internal/factory/approve.go:367`
- **What**: `openItem` matches `Open` followed by `.`, `:`, any
  whitespace or the end of the line. The skill defines the mark only
  as `Open.`. Take a `grilling.md` written before this change, where
  items carry no mark, such as
  `- **Should the port start closed?** Open by default, as the brief asks.`
  `openItems` returns `Should the port start closed?`, and
  `kobo approve` refuses the spec with "is marked Open.". I checked
  this with a probe test against `openItems`. No test covers the
  whitespace or end-of-line forms. The tests cover only `Open.` and
  `Open:`.
- **Fix**: Match only the documented marks, `Open.` and possibly
  `Open:`, and drop the `\s|$` alternatives. Add a test for an
  unmarked item whose answer starts with the word "Open".

## Suggestions

- `internal/factory/approve.go`: `openItems` and `grillingSection`
  both find the "## name" section and stop at the next heading of
  level 2 or higher. One shared helper that returns the section's
  lines would keep the two from drifting apart.
- `internal/factory/approve.go`: the error quotes the question with
  `"%s"`. A question that holds `"` reads oddly. `%q` or the
  backticks used elsewhere would avoid that.
- `web/docs/architecture/kobo.md`: two lines of the rewrapped list
  item go past 80 characters ("...For a Standard or Deep spec it
  also" and "branch as the [GitHub App](#the-github-app). Then it
  renames the work branch to"). Rewrap the paragraph.
- `.agents/skills/kobo-plan/SKILL.md`: the line "A pass on the spec
  ends when no item is `Open.`, as item 7 of step 3 says. When" goes
  past 80 characters.
- `.agents/skills/kobo-plan/SKILL.md`: the stop marker
  `**The user stopped the pass.**` is a bold item with no
  `User:`/`Assumed:`/`Open.` mark, which breaks the rule that every
  `## Spec` item carries one. Name it as the one exception in
  "Record the grilling".

One small bug in the regex that finds `Open.` items. The rest of the
change is consistent and tested.
