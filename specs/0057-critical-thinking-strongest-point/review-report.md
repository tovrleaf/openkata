# Review

## Findings

### Missing docs: the writing check's new exclusion is not documented

- **Where**: `scripts/ci.sh:60`
- **What**: `changed_text` now leaves out `specs/*/notes/*`, so
  `make ci` no longer checks the writing in a spec's planning notes.
  The `writing` section of `web/docs/contributing/checks.md` lists
  what the check leaves out: eval fixtures, `validation-report.md`
  and `review-report.md`. It does not list the notes. A contributor
  who reads that page will expect `make ci` to check them.
  `specs/*/brief.md` is also missing from that list, from before
  this branch.
- **Fix**: Name the `notes/` folder of a spec in the list of
  exclusions in the `writing` section of `checks.md`. Name
  `brief.md` there too.

## Suggestions

- `skills/critical-thinking/SKILL.md`: step 2 now lists five
  angles, but only the fallacy and counterevidence angles have new
  scenarios. A scenario where the strongest point is an alternative
  the user did not weigh, or the cost of being wrong, would test
  that the agent checks every angle. As it stands, it could keep
  falling back on assumptions.
- `skills/critical-thinking/SKILL.md`: "Whenever the user shows
  emotional investment, naming it is that reply's one point, with
  no technical argument" may conflict with `scenario-late-attachment`.
  That scenario lets the reply say the partner question is still
  open. Saying in step 2 that the reply may mention the standing
  challenge without arguing it would make the two agree.
- `skills/critical-thinking/SKILL.md`: the line "noise. The next
  reply makes or resumes the" is wrapped much shorter than the lines
  around it. Rewrapping the paragraph would make it easier to read.

One missing-docs finding: the writing check's new `notes/` exclusion is not in
`checks.md`. The skill changes and new evals look sound.
