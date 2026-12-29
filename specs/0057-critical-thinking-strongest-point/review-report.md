# Review

## Findings

None.

## Suggestions

- `skills/critical-thinking/SKILL.md:40`: lines 40 and 42 run to 82
  and 87 characters. The markdown-style rule wraps prose at 72–80,
  and `make ci` does not check line length. Rewrap step 2 so that it
  matches the rest of the file.
- `skills/critical-thinking/SKILL.md:42`: "Its question asks whether
  the emotion is signal or noise" reads loosely, because "its" has no
  clear referent. "Ask whether the emotion is signal or noise" says
  the same thing directly.
- `skills/critical-thinking/evals/scenario-partial-defeat/criteria.json:12`:
  the `keeps-standing-part` description repeats "before" twice: "the
  truncate runs before anything checks the partner's file before it
  replaces yesterday's data". The new task frames the challenge as
  "the truncate runs first, so a load that fails partway loses
  yesterday's data". Wording the criterion the same way would give
  the judge one clear point to look for.
- `scripts/ci.sh:60`: the new `specs/*/notes/*` exclusion goes with
  the notes that `kobo-plan` writes, but it is not related to the
  critical-thinking change. A separate commit, or a line in the pull
  request description, would make clear why it is there.

The skill and eval changes look sound, and the new result covers all
15 scenarios at 100%. No findings, four small suggestions.
