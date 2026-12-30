# Review

## Findings

### Bug: an Open item whose question holds a `*` passes approve

- **Where**: `internal/factory/approve.go:367`
- **What**: `openItem` captures the bold question with `([^*]+)`, so a
  question that contains an asterisk never matches. With `## Spec`
  holding ``- **Use `*.json` files?** Open.``, `openItems` returns
  nothing and `kobo approve` accepts the spec with an unsettled
  decision. I ran the case on a copy of the package: the result is
  `[]`. Questions that name globs or pointers, such as `*.go` or
  `*Config`, are common in this repo's specs
- **Fix**: Match the question lazily up to the closing marker, as in
  `^[-*]\s+\*\*(.+?)\*\*\s*Open(?:[.:]|\s|$)`, and add a test case
  with a `*` in the question

## Suggestions

- `internal/factory/approve.go`: an item with no mark whose answer
  starts with the word "Open", such as `- **Which license?** Open
  source, MIT.`, is reported as open. The format always puts a mark
  first, so this only hits old or malformed files. Matching `Open.`
  or `Open:` only, without a bare space, would avoid it. Otherwise,
  an error message that quotes the item would make the cause plain
- `internal/factory/approve.go`: `openItems` and `grillingSection`
  each walk the `## name` section with their own copy of the heading
  and loop logic. A shared helper that returns the section's lines
  would keep the two in step
- `internal/factory/approve.go`: a nested item (`  - **Sub?** Open.`)
  is joined to its parent and not checked. The skill never nests
  items, so this is fine today. A comment saying so would help
- `.agents/skills/kobo-plan/SKILL.md`: "as Record the grilling in
  step 3 says" reads as a broken sentence. Write "as "Record the
  grilling" in step 3 says", or link the heading
- `.agents/skills/kobo-plan/SKILL.md`: the skill says each `## Spec`
  item carries `User:`, `Assumed:` or `Open.`, but `kobo approve`
  accepts an item with no mark. Say that this is on purpose, to
  accept older files, or make approve check for a mark

One bug: the `Open.` check misses questions that contain `*`. The
rest of the change is sound and tested.
