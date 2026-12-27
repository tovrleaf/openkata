Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and
follow it.

The idea, in the user's words:

kobo board setup: configure the project board from code, and fix the create-then-sync race in kobo board add.

The user's words: "I also would like to have a script that configures our board. Now you've done it adhoc, but it's not documented anywhere." The user chose a kobo command over a shell script in scripts/, so that the field and column names live in one place in Go, next to the sync that writes them.

## 1. kobo board setup

Reads factory.board (owner, number) from openkata.yaml, like the sync. It is safe to run again: it creates what is missing, checks types, and never deletes anything without asking. It prints the steps that only the web page can do.

The board as it was set up by hand on 2026-12-23 (https://github.com/users/tovrleaf/projects/1, made from GitHub's Kanban template, linked to tovrleaf/openkata, default repository tovrleaf/openkata, private):

- Status (single select), in order, with colour and description:
  Backlog (GRAY, "Not started yet"), Planning (BLUE, "kobo new ran; the spec is being written"), Building (YELLOW, "Plan approved; apprentices are building"), Verifying (ORANGE, "make ci, the verifier and the reviewer"), Pull request (PURPLE, "Waiting for review and merge"), Done (GREEN, "Merged"), Failed (RED, "Stopped; needs you")
- Depth (single select): Quick, Standard, Deep (the template's Size, renamed)
- Start date (date), Merged (date; the template's Target date, renamed)
- Spec (number), Branch (text), Pull request (text), Tokens (number), Token cost (USD) (number), Models (text)
- Removed from the template: Priority, Estimate
- Views: "Board" (board layout, fields Title, Status, Spec, Depth, Tokens), "Specs" (table, fields Title, Spec, Status, Depth, Start date, Merged, Tokens, Token cost (USD), Models, Branch, Pull request), "Roadmap". The template's "Priority board" and "My items" views were deleted
- The GraphQL API can set a view's name, layout, filter and visible fields (updateProjectV2View, createProjectV2View), but not sorting, grouping or a roadmap's date fields, and "Roadmap views do not support visible fields". Those are web-only steps to print: Specs sorted by Spec, Roadmap dates Start date and Merged, visibility
- Replacing Status options with updateProjectV2Field replaces all options and gives them new IDs, so items lose their status. Setup must add missing options without dropping existing ones, or ask first

Document it in web/docs/architecture/kobo.md ("The board" section): the board's layout comes from kobo board setup.

## 2. The create-then-sync race

Reproduced twice on 2026-12-27: `kobo board add 0051` and `kobo board add 0049` each created a draft item and then failed with "kobo board: board: no item: PVTI_...". The new item was not yet visible to the API, so no field was set, not even Spec. board.Find matches only the Spec field, so running the command again would create a duplicate. That is how 0052 got a duplicate card earlier (the user deleted it). Code: cmd/kobo/board.go (Create, then board.Sync without a retry), internal/factory/card.go TrySyncCard (retries once on ErrNoItem by forgetting the ID and searching again, which also cannot find a card without Spec), internal/board/board.go Find.

Fix it so a card can't be left invisible to kobo: retry with a short backoff when an item that was just created is not found, and/or set Spec first, and/or let Find also match a draft whose title starts with "NNNN ·".

## Rules

- Before creating, changing or deleting anything on the real board while testing, ask the user, one change at a time. Use the boardtest fake in tests.
- Don't change the user's GitHub account settings yourself; write steps for the user.
- Follow AGENTS.md, HERDR.md and the kobo-plan skill. The user expects Standard depth.
