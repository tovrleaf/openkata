# Grilling: Spec Numbers from a Branch, and a Board That kobo Keeps

## Spec

- **Should `kobo new` start from a Backlog card?** Yes. `kobo new
  --card "<words>"` finds the one Backlog card whose title holds the
  words, and takes its title and body as the idea. The card becomes the
  work item's card. Added requirements 17–19 and removed the open
  question and the out-of-scope line
- **What is the figures file called, and when is it written?**
  `usage.json`, since the state folder already has a `run.json`. It is written from every job of the work item, after the PR
  writer's job and before the push. A failed run commits it too. Changed
  requirement 21 and its acceptance criterion
- **Who moves a card to Done when its worktree is gone?** `kobo status` reads the board's cards in Pull request too. A merged
  one moves to Done, and one closed without a merge to Failed. The
  watch reads the board at most once a minute. Added requirement 14
  and its criterion
- **Does `kobo number` still push the work item's branch?** No. The
  line in `spec-numbers.txt` is the reservation, and `kobo run` pushes
  the branch when it opens the pull request. Until then the plan lives
  only on the user's machine, which the user accepted. Requirement 5
  stands, and requirement 25 now updates `AGENTS.md` and `kobo-plan`
- **What Status do old specs get?** A spec whose pull request was
  merged is Done, whatever its frontmatter says. A Draft that was never
  built is Backlog. A Withdrawn spec gets a card that is archived at once, as the user
  asked. GitHub keeps an archived card's fields and shows it under
  "Archived items". Changed requirement 23,
  and added requirement 15 so that a spec withdrawn later is archived
  too
- **What do Tokens and Models measure?** Tokens is all four kinds:
  input, output, cache write and cache read, as `kobo status` counts
  them. Models gives each model's share of the cost. `usage.json`
  keeps each kind apart. Requirement 22 stands

## Design

- **A hanging `gh` stalls the run.** `Run.Save` syncs the card, so a
  `gh` call that never returns would stop a run that the board must
  never stop. Changed: each board `gh` call has a 20-second timeout,
  `GH_PROMPT_DISABLED=1` and no stdin, and a timeout is a warning
- **The first `kobo status` would create cards in bulk.** Any sync that found no card would create one. Every numbered work
  item open when 0047 ships would get a card at once, from an
  unwatched pane.
  Changed: only `kobo number` and `kobo board add` create cards. Other
  syncs update, and `kobo status` points to `kobo board add`, which now
  takes an open work item too. Changed requirements 13 and 23
- **A stale `bin/kobo` could reserve outside the file.** After the
  seed, kobo reads only `spec-numbers.txt`, so a number an old binary
  pushed as a branch would be handed out again. Defended: only 0047
  and 0048 are in flight, 0048 is numbered the old way before 0047
  ships, and the seed's scan finds its branch. No old binary runs after
  that. Nothing changed
