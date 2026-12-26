---
title: Repository conventions
description: How branches, commits, pull requests, code, tests, scripts, markdown, changelogs, changelog fragments and styles are written in this repository.
order: 5
---

# Repository conventions

These are the conventions that changes to this repository follow. Most
of them are written down as rules in `rules/`, the same rules that are
published in the catalog, and `AGENTS.md` summarizes them for agents.
Reviewers expect them, and agents are told to follow them.

## Branches

A branch name is `type/short-description`.

- The types are `feature/`, `fix/`, `refactor/`, `docs/`, `test/`,
  `chore/` and `hotfix/`.
- The description is lowercase kebab-case, two to five words.
- Include the issue number when there is one, as in
  `fix/123-memory-leak`.
- Create the branch from `main`, and delete it after it is merged.

## Commits

Commit messages follow
[Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/):

```text
type(scope)!: description

Body explaining why. Wrap at 72-74 characters.

Footer references.
```

- **The header** is at most 72 characters, in the imperative mood,
  lowercase, with no period at the end. The scope is optional, and
  names the area of the codebase that changed.
- **The types** are `feat`, `fix`, `docs`, `style`, `refactor`, `test`,
  `chore`, `perf`, `ci`, `build`, `release` and `revert`. `release` is
  for the commit that releases an artifact, as in
  `release(skills): grill-me v1.0.1`.
- **A breaking change** has `!` before the colon, or a
  `BREAKING CHANGE:` footer.
- **The body** is optional when the diff is under 20 lines and touches
  one file. It is required when the change involves a decision, a
  trade-off, or behavior that is not obvious. If someone would ask
  "why?", write the body.

`make commit-check MSG=<file>` rejects a subject that does not follow
the format or uses an unknown type, and says what is wrong. `make ci`
checks every commit since `main` the same way, except merge commits,
and so does the pull request build. See [checks](checks.md). The types also choose the
site's next release number, as described in
[releasing a new version of the site](release-site.md#when-a-merge-makes-a-release).

### What counts as a breaking change

No tool detects a breaking change. The author of the commit decides,
and marks it. A change to the site or the MCP server is breaking when
something outside this repository that relies on it stops working:

- an MCP tool is removed or renamed, or its parameters or result
  change so that an existing client fails
- a public URL goes away without a redirect, such as a docs page, an
  artifact's page or an endpoint
- the manifest or the version index changes so that an existing
  reader fails

A new tool, page or optional field is not breaking. Nor is a redesign,
an internal refactor or a bug fix, even one that people notice.

A missed mark gives the release a smaller number. Before you merge,
check the number with `go run ./cmd/release`. If it is too low, reword
the commit with `git rebase`. Once the tag is pushed, the number stays.

```text
feat(mcp)!: rename the search tool to find

BREAKING CHANGE: clients that call the search tool must call find.
```

### The Assisted-by trailer

Every commit that an AI agent helped with ends with a trailer naming
the agent and the model:

```text
Assisted-by: Claude Code:claude-sonnet-5-5
```

The agent is the tool you used, such as Claude Code, Codex or OpenCode,
and the model is the one it ran on. The trailer makes AI contributions
visible in the history, so they can be filtered and reviewed.

## Pull requests and merging

Pull requests are never squash-merged. Merge with a merge commit only: the
ruleset on `main` refuses a rebase merge. Squashing replaces many described commits with one, and loses
the reasoning of each step, its spec reference and its trailers.

Agents are asked to follow three rules about git:

- Do not push without explicit confirmation.
- Do not force push without first explaining what it will do.
- Committing is fine when asked, but pushing is a separate action.

The exceptions: an agent may run `make push YES=1` when it opens a
new pull request. The kobo factory pushes as the GitHub App with
`kobo number` (to `specs-index`), `kobo run` and `kobo push`. Once a kobo pull request is
open, push its branch with `kobo push`, never `make push`.

[Releasing a new version of the site](release-site.md) lists the checks
to run before you push.

## Go

- Format with `go fmt`, and build with zero warnings.
- Always build to `bin/`, as in
  `go build -o bin/openkata-web ./cmd/openkata-web/`. A binary at the
  project root is a sign of a build error.

### Tests

- Use the standard library only. No testify or other frameworks.
- Run `go test ./...`, and `go test -race ./...` for races.
- Keep a test next to the code it tests, so `handlers.go` has
  `handlers_test.go`. Fixtures go in `testdata/`.
- Test HTTP handlers with `net/http/httptest`.
- Write table-driven tests with named subtests.
- A failure message names the function, the inputs, what it got and
  what it wanted. A message such as "unexpected result" is not
  allowed.
- Compare errors with `errors.Is` and `errors.As`, never by their
  text.
- A test helper calls `t.Helper()` first.
- Test behavior, not implementation. Skip trivial logic, and do not
  aim for 100% coverage.

## Bash

- Start with `#!/usr/bin/env bash` and `set -euo pipefail`, then a
  `#` line saying what the script does.
- Indent with 2 spaces, and keep lines to 80 characters.
- Quote variables with braces, as in `"${var}"`.
- Use `[[ ]]` and `(( ))`, not `[ ]`, `test` or `let`.
- Name functions and variables in `lower_snake_case`, and constants in
  `UPPER_SNAKE_CASE` declared with `readonly`.
- Use `local` for function variables. A script with functions has a
  `main` function, called last with `main "$@"`.
- Check return values, use arrays for argument lists, and never use
  `eval`. Errors go to stderr.
- Keep scripts under 100 lines. Shell is for small utilities.

## Markdown

These apply to every markdown file, including these docs.

- Start with one `#` heading, use ATX headings only, and never skip a
  level.
- Wrap prose at 72 to 80 characters. Links, tables, headings and code
  blocks may be longer.
- Use `-` for unordered lists, and indent nested lists by 2 spaces.
- Use fenced code blocks, always with a language. Use `text` when none
  applies.
- Use descriptive link text, and relative links within the repository.
- Keep table cells under 60 characters, and use a list when the data
  has no uniform structure.
- One blank line around headings, lists, code blocks and tables. No
  trailing spaces, and a single newline at the end of the file.

## Diagrams

A diagram in these docs is an SVG file, drawn by hand or by an agent.
The site puts the file's contents into the page, so the diagram
follows the theme and needs no JavaScript. GitHub shows the same file
as an image.

Put the file in a directory named after the page, and link it with
image syntax on a line of its own. The alt text says what the diagram
shows:

```markdown
![A keiko starts as an idea and ends as a pull request. A failed
check goes back to the build as fix tasks.](kobo/path.svg)
```

That link lives in `architecture/kobo.md`, and the file is
`architecture/kobo/path.svg`. The build
fails when the file is missing, lies outside `web/docs`, does not
start with `<svg`, or shares its paragraph with text.

Each SVG follows these conventions.

- Set a `viewBox` and a `width` of 8/7 of the viewBox width, with no
  `height`. Text drawn at 14 units then shows at the body size.
- Keep the viewBox about 480 units wide or less. Lay the diagram out
  top to bottom. Its text then stays readable on a phone.
- Give the `svg` element an `id` that no other diagram uses. Start
  every other `id` in the file with it, and start every rule in the
  `<style>` block with it. Inlined, the styles apply to the whole
  page.
- Add a `<title>` with `role="img"` and `aria-labelledby` on the
  `svg` element pointing to it. The title is the image link's alt
  text, word for word. Screen readers read the title on the site and
  the alt text on GitHub, and a test checks that the two match.
- Take every color from a semantic token, with the japandi value as
  the fallback. Repeat the color rules in an
  `@media (prefers-color-scheme: dark)` block with the indigo values
  as fallbacks. The fallbacks are used only on GitHub. On the site
  the tokens win.
- Set `font-family: var(--font-body, system-ui, sans-serif)` and
  `font-size: 14px` on the `svg`.
- Keep no Mermaid or other source in the file.

This template has two boxes and an arrow. Copy it as a starting
point:

```xml
<svg xmlns="http://www.w3.org/2000/svg" id="ex-flow" viewBox="0 0 300 120" width="343" role="img" aria-labelledby="ex-flow-title">
  <title id="ex-flow-title">Start leads to end.</title>
  <style>
    #ex-flow { font-family: var(--font-body, system-ui, sans-serif); font-size: 14px; }
    #ex-flow .box { fill: var(--color-surface-raised, #fff); stroke: var(--color-ink-muted, #6b6b6b); stroke-width: 1.25; }
    #ex-flow .edge { fill: none; stroke: var(--color-ink-muted, #6b6b6b); stroke-width: 1.25; }
    #ex-flow .head { fill: var(--color-ink-muted, #6b6b6b); }
    #ex-flow text { fill: var(--color-ink, #0a0a0a); text-anchor: middle; }
    @media (prefers-color-scheme: dark) {
      #ex-flow .box { fill: var(--color-surface-raised, #2a2a3e); stroke: var(--color-ink-muted, #a0a0a0); }
      #ex-flow .edge { stroke: var(--color-ink-muted, #a0a0a0); }
      #ex-flow .head { fill: var(--color-ink-muted, #a0a0a0); }
      #ex-flow text { fill: var(--color-ink, #f0eeeb); }
    }
  </style>
  <defs>
    <marker id="ex-flow-arrow" viewBox="0 0 10 10" refX="10" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
      <path class="head" d="M0,0 L10,5 L0,10 z"/>
    </marker>
  </defs>
  <rect class="box" x="10" y="40" width="100" height="40" rx="3"/>
  <text x="60" y="65">Start</text>
  <path class="edge" d="M110,60 H190" marker-end="url(#ex-flow-arrow)"/>
  <rect class="box" x="190" y="40" width="100" height="40" rx="3"/>
  <text x="240" y="65">End</text>
</svg>
```

The diagrams on the [kobo](../architecture/kobo.md) page add pills,
choices and notes.
[A script](https://github.com/tovrleaf/openkata/blob/main/specs/0025-static-assets-and-diagrams/generate_diagrams.py)
can start a new diagram. Once a file is edited by hand, edit the
file, not the script.

## Changelogs

Every changelog follows Keep a Changelog, as described in
[versioning and the manifest](../reference/versioning.md). It has an
`## [Unreleased]` section at the top and versions below it, newest
first. Entries say
what changed in a sentence. "Fixed bug" is not enough, and "Fixed crash
when uploading files larger than 10MB" is. A changelog does not mention
the tessl files.

The site's changelog is the exception. Its releases are built from
fragments, so do not edit `CHANGELOG.md` at the root.

### Changelog fragments

A pull request that changes the site adds a fragment: a file in
`.changes/` with the changelog entries it ships. A change ships to the
site when it touches `cmd/`, `internal/`, `web/`, `go.mod` or `go.sum`.
Name the file after the branch, without its type, as in
`.changes/0031-automatic-site-release.md` for
`feature/0031-automatic-site-release`.

```markdown
### Added
- A changelog page at `/changelog/`

### Fixed
- The footer link opens the release in the same tab
```

- Use only the Keep a Changelog headings, `### Added`, `### Changed`,
  `### Deprecated`, `### Removed`, `### Fixed` and `### Security`,
  each with a list of entries.
- Write each entry for a visitor of the site, as one sentence about
  what changed. Leave out how it was built.
- Link the pages an entry names, with full URLs such as
  `https://openkata.dev/docs/architecture/kobo/`. The links then also
  work in the GitHub release notes. The changelog page opens them in
  the same tab.
- Keep the fragment when the pull request is merged. The deploy reads
  it from git, so no one moves or deletes it.

The pull request build fails when a fragment has another heading, text
outside a list or no entries. It prints the notes the merge would
release. A pull request that changes the site and adds no fragment
still passes, and its title stands in as one entry under Changed. Check
a fragment before you push:

```bash
go run ./cmd/changelog check
go run ./cmd/changelog unreleased -base main
```

## Templates and CSS

The website's styles follow the design system rule.

- Use `var(--token)` for every color, spacing and font. Never hard-code
  them.
- Use the semantic color tokens, such as `--color-ink` and
  `--color-surface`, for anything themed. New components must work in
  every theme.
- Put each component in its own file in `components/`, each layout in
  `layouts/`, and import them from `style.css`.
- Use solid borders, and no inline styles.
- Name components with BEM: `.block`, `.block__element` and
  `.block__element--modifier`.
- Define fonts as tokens, and vendor them locally. Do not load fonts
  from an external CDN.
- After a template changes, run `templ generate` and commit the
  regenerated files.
