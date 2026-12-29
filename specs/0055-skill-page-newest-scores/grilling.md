# Grilling: Skill Page: The Newest Scores in the Header

## Spec

- **The deploy workflow does not rebuild `versions.json`, so how does
  a change of `evals.model` reach the site?** Add `openkata.yaml` to
  the paths of `rebuild-versions.yaml`, and run that workflow once by
  hand after the merge. No skill has a tie today, so the gap is
  harmless. Added requirement 12, the section "After the Merge" and
  the rejected approach "Embed `evals.model` in the web binary"
- **A skill whose evals never ran on `evals.model` would show an
  older model than the others. Show it, or hide the figure?** Show the
  skill's own newest result, with the model named in the tooltip.
  Hiding it would hide the only result the skill has. Added
  requirement 13 and the rejected approach "Show the effectiveness
  only for `evals.model`"
- **On a phone, six items in the header's narrow middle column would
  stack tall. Where do they go?** Their own full-width row under the
  title and the version menu, left-aligned and wrapping between
  figures, as the list's row does. Requirement 16 says so
- **The user wants separators on a phone, where the stylesheet hides
  them today. How do they look when a row wraps?** A `|` ended a line
  on its own. The user asked for a middle dot, which still fell at
  line ends. Then the user chose the third try. The figures sit in a
  group on a line of their own, and the downloads start the next. Requirements 14
  and 15 replace "the separators are hidden there". Added the risk
  "Separators on a phone" and its note `phone-separators.md`
- No branch of the spec is left open

## Risks

- **Risk 2 would inject the list's spans, but on the page each figure
  is a link. The link color, hover and focus had never been applied to
  them.** The user agreed. Risk 2 injects each figure inside
  `<a href="#benchmarks">` and checks the colors, hover and focus
- **Both risk tests ran only in Chromium, but every browser on an
  iPhone runs on WebKit. Risk 1 relies on WebKit firing `popstate`
  for a link that changes only the hash.** The user had WebKit
  installed and both tests run again in it, as an iPhone 14. Both
  passed, and the run also saw the token warning keep its color inside
  a link. The notes and the Risks section say so
- No branch of the risks is left open
