# A changed skill's report does not match the release

## What ran

`git archive` of `skills/critical-thinking` at 4437590, the merge of PR
#76, and at `skills/critical-thinking/v1.0.0`, into the scratchpad. The
1.0.0 security file was copied next to the tag's files. The scratch
program hashed each tree with `Shipped` and `ShippedHash` and compared
the hash with the 1.0.0 security file.

## What came back

| Tree | Shipped hash | Matches 1.0.0 |
|---|---|---|
| 4437590, after PR #76 | `1a51bdca…` | no |
| `v1.0.0` tag | `08efb545…` | yes |

At 4437590 the frontmatter still says 1.0.0, and the six new reports
say `skill_version` 1.0.0. `SKILL.md` differs from the tag in 149
lines.

## What it means for the plan

With requirement 1, the six reports of PR #76 would have held
`1a51bdca…` and would not have counted for 1.0.0. The rule tells
unreleased text from released text without git tags.

Not proved: the index code itself, which does not exist yet. The tests
of requirement 3 must cover this case for both indexes.
