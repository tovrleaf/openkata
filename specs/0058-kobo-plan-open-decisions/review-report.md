# Review

## Findings

### Bug: an open item with text after `Open.` passes `kobo approve`

- **Where**: `internal/factory/approve.go:367`
- **What**: `openItem` matches an item only when `Open.` is the last
  thing in it (`Open\.\s*$`). The planner is told to give a recommended
  answer for each decision, so items such as
  `- **How long does an entry live?** Open. Recommended: one day` or
  `- **B?** Open: waiting on the user` are likely. `openItems` returns
  nothing for both, and `kobo approve` accepts a spec with unsettled
  decisions. A probe test on
  `"- **How long?** Open. Recommended: one day\n- **B?** Open: waiting\n- **C?** Open.\n"`
  returned only `[C?]`.
- **Fix**: Match the mark at the start of the text after the bold
  question, for example `\*\*(.+?)\*\*\s*Open\b`, and add a test case
  with text after `Open.`. Or have the skill say that an open item holds
  nothing after `Open.`.

## Suggestions

- `.agents/skills/kobo-plan/SKILL.md`: "A pass on the spec ends when no
  item is `Open.`, as step 3 says" points at the wrong place. Inside
  step 3, numbered item 3 is "Show your assumptions together"; the end
  of the pass is item 7, "End clearly".
- `internal/factory/approve.go`: `openItems` and `grillingSection`
  both find the `## name` section and stop at the next `#`/`##`
  heading with the same code. A shared helper that returns the
  section's lines would keep the two in step.
- `internal/factory/approve.go`: the non-greedy `\*\*(.+?)\*\*` reaches
  across bold spans, so a settled item that ends in `**word** Open.`
  is reported as open, with the wrong question in the message.
  Matching the question with `[^*]+`, as `riskName` does, avoids this.
- `internal/factory/approve_test.go`: no test shows that an item
  marked `Open.` under `## Risks` or `## Design` is left alone, which
  is what the code means to do.
- `web/docs/architecture/kobo.md:55`: the line "design, and refuses an
  item marked `Open.`. When it makes the spec folder, `kobo number`"
  runs past 80 characters; rewrap the paragraph.

One bug: the `Open.` check misses open items that carry any text after
the mark. The rest of the change is sound and its tests pass.
