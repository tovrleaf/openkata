# Risk: Who Can Write to the Board

Tested on 2026-12-23. The board is the user project "OpenKata",
<https://github.com/users/tovrleaf/projects/1>. Result: **failed for
the GitHub App, passed for the user's `gh` login**. The plan changed:
kobo writes to the board with `gh`, not as the app.

## The GitHub App

A Go program in the scratchpad made an installation token the way
`ghapp.Token` does, for app 6324720 on `tovrleaf/openkata`, and sent
one read-only GraphQL query:

```graphql
{ user(login:"tovrleaf") { projectV2(number:1) { title id } } }
```

What came back:

```text
installation target=User permissions=map[contents:write metadata:read
  pull_requests:write workflows:write]
graphql 200: {"data":{"user":{"projectV2":null}},"errors":[{"type":
  "NOT_FOUND","message":"Could not resolve to a ProjectV2 with the
  number 1."}]}
```

The app is installed on a user account and has no projects
permission. GitHub offers a "Projects" permission to apps only for
projects that an organization owns. Its docs, and the GitHub Agentic
Workflows docs, use a classic token with the `project` scope for a
project that a user owns. No permission the user could give the app
lets it write to this board.

## The user's `gh` login

`gh auth status` shows the scopes `gist, project, read:org, repo,
workflow`. The same query, run with `gh api graphql`, found the
project `PVT_kwHOAAKZgc4Bw520` with no items. It has the views Board
(board), Specs (table) and Roadmap (roadmap). It has every field the
brief names:

| Field | Type | Options |
|---|---|---|
| Status | single select | Backlog, Planning, Building, Verifying, Pull request, Done, Failed |
| Depth | single select | Quick, Standard, Deep |
| Start date, Merged | date | |
| Spec, Tokens, Token cost (USD) | number | |
| Branch, Pull request, Models | text | |

## What it means for the plan

- kobo reads and writes the board with the `gh` CLI that runs on the
  host, as `kobo status` already does for pull requests. The cards show
  the user as their author
- The GitHub App needs no new permission, so the user changes nothing
  in the app's settings
- A builder VM has no `gh` login, so no VM can touch the board
