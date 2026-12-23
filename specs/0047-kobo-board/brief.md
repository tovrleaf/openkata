Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and
follow it.

The idea, in the user's words:

Spec numbers from a numbers branch, and a GitHub Projects Kanban board that kobo keeps up to date.

The user's words: "I like the branch idea so it solves nonconflicting numbering with cheap solution. But I also really like a kanban approach that can be visualized like in GitLab." And about cards: "I want you to wait for my permission and then create one card to project kanban at time so I can see how it looks like."

1. Spec numbers. `kobo number` takes the next spec number from a branch that is never merged, such as `specs-index`. The branch holds one file of reserved numbers and their branches. A reservation is a commit pushed to it. A rejected (non-fast-forward) push means someone else won, so fetch and try the next number. A number is never reused, not even when its work item is abandoned. Today `kobo number` scans every branch and `specs/` folder and pushes the renamed branch; replace or simplify that. GitHub issue numbers are not used for specs, because issues and pull requests share one counter.

2. The board. It exists already: the user's project "OpenKata", https://github.com/users/tovrleaf/projects/1 (number 1, owner tovrleaf, linked to tovrleaf/openkata, private).
   - Status columns: Backlog, Planning, Building, Verifying, Pull request, Done, Failed. They follow the phases of `kobo status`.
   - Fields: Depth (Quick, Standard, Deep), Start date, Merged (dates), Spec (number), Branch (text), Pull request (text), Tokens (number), Token cost (USD) (number), Models (text).
   - Views: Board, Specs (table), Roadmap.
   Each work item is a draft item (no issue number), titled "0043 · <spec title>". kobo creates the card, moves it as the phase changes, moves it to Done when it sees the merge, and fills the fields. The user adds ideas to Backlog by hand; consider whether `kobo new` can start from a Backlog card.

3. Numbers for the fields and for statistics. Each job already records tokens. Also read `total_cost_usd` and the per-model `modelUsage` from `claude -p` (internal/sandbox/harness_claude.go). The cost is what the tokens would cost at API prices, not what the subscription costs; say so. Models is text such as "Opus 5.5 64% · Sonnet 5.5 36%". Planning runs in the user's own session on the host, so its tokens aren't counted; say so too. Write each run's figures to a file in the spec folder, such as run.json, so the site's /stats page can chart them later.

4. History. Put the existing specs on the board as Done cards (or with their real status), with Spec, Depth and Merged filled.

Rules for this work:
- Never create, move or delete cards on the real board in bulk. Before each card, ask the user for permission and create ONE card at a time, so the user can see how it looks. This holds while testing and for the history in point 4.
- Don't change the user's GitHub account or settings yourself, such as the kobo GitHub App's permissions or project settings. Write the steps for the user instead. kobo's GitHub App will need permission to write to Projects.
- Follow AGENTS.md, HERDR.md and the kobo-plan skill.
