---
status: Draft
depth: Standard
---

# Automatic Site Release

## Story

As the maintainer, I want every merge that changes the site released
on its own. Each release gets a new number, release notes and an entry
in a changelog. Then the footer always names what is in production,
and I never tag or write release notes by hand.

## Background

- The site and the MCP server share one release number: the newest
  `vX.Y.Z` tag that the deployed commit contains. The footer shows it
  and links to its GitHub release
- Today a merge into `main` deploys the code, but the number changes
  only when someone pushes a tag and writes the notes. PR #39 went
  live on 2026-11-26 while the footer still said v0.16.0
- `main` is protected, also for admins, so a workflow cannot push a
  commit to it. A workflow can push a tag
- A tag pushed with a workflow's own token does not start other
  workflows. A tag made in CI therefore cannot trigger `deploy.yaml`
  the way a tag pushed by hand does
- The deploy already writes files into `web/docs/generated/`, which
  the binary embeds and git ignores, such as the last-updated dates
- Artifact changelogs follow Keep a Changelog 1.1.0, as
  `web/docs/reference/versioning.md` describes

## Requirements

### Changelog fragments

- A pull request that changes the site adds one fragment: a Markdown
  file in `.changes/`, named after the branch without its prefix. For
  `feature/0031-automatic-site-release` that is
  `.changes/0031-automatic-site-release.md`
- A fragment holds only Keep a Changelog headings at level 3 (Added,
  Changed, Deprecated, Removed, Fixed, Security), each followed by
  `-` list entries. Entries are written for visitors and
  contributors, not copied from commit messages
- A fragment is never deleted after its release. The changelog is
  rebuilt from git, so a fragment stays in the release that first
  contained it
- A fragment can be fixed later. The changelog shows its text as of
  the commit being built, under the release that first contained it

### Checks on a pull request

- The pull request build fails when a fragment has a heading other
  than the six, text outside a heading's list, or no entries
- The pull request build prints the notes the pull request would
  ship, under `Unreleased`. When the pull request changes a shipped
  file and adds no fragment, the output says so and shows the
  stand-in entry described below. This does not fail the build

### When a release happens

- A push to `main` makes a release when a commit since the newest
  release tag changes a shipped file. The shipped files are those
  under `cmd/`, `internal/` and `web/`, and `go.mod` and `go.sum`
- A push that changes no shipped file deploys as today and makes no
  release. Its fragments, if any, go into the next release
- A push whose commit already has a release tag makes no new one. The
  workflow then finishes that release: it deploys, and it creates the
  GitHub release if it is missing. Running a workflow again therefore
  never releases twice
- A release tag pushed by hand still deploys and releases as today
- Two release tags on one commit are an error that names both tags,
  so a tag made by hand never hides an automatic release

### Commit messages

- Commit messages follow Conventional Commits 1.0.0:
  `type(scope)!: description`, with an optional scope and `!`. The
  types are those in the git-naming rule, which also gains `revert`
- A breaking change is marked with `!` before the colon, or with a
  `BREAKING CHANGE:` footer
- The `commit-msg` hook rejects a subject that does not follow the
  format or uses an unknown type, and says what is wrong
- The pull request build checks the subject of every commit in the
  pull request the same way. Merge commits are not checked
- The git-naming rule describes `!`, the footer and `revert`. It
  also says how a breaking change counts while the major number is
  0. The rule gets a new version, changelog entry and tag

### The release number

- The number raises the newest release tag. It is chosen from the
  types of the commits that count: those since that tag that change a
  shipped file. Merge commits do not count, so a shipped change made
  only in a merge, such as a conflict resolution, waits for the next
  release
- A `feat` commit raises the minor number and resets the patch. Any
  other counted commit raises the patch
- A breaking change raises the major number under Conventional
  Commits. While the major number is 0 it raises the minor number
  instead, as Semantic Versioning allows for 0.x
- The first major release, v1.0.0, is a manual tag. After it, a
  breaking change raises the major number on its own

### Order and failure

- The workflow works out the number first. Both deploys build with
  that tag present in their checkout, so one deploy shows the new
  number in the footer
- The tag is pushed and the GitHub release is created only after the
  web and the MCP deploy both succeed. If either fails, nothing is
  tagged, and the next push to `main` releases those changes with
  its own

### The changelog

- The changelog is built from git at deploy time: from the release
  tags, and from the fragments added between them on `main`'s
  first-parent history. CI never commits it
- Each release is a `## [X.Y.Z] - YYYY-MM-DD` section, newest first,
  with its headings in Keep a Changelog order and only those that
  have entries. The date is the date of the tag
- A merge in a release that changes a shipped file and adds no
  fragment is listed by its pull request title under Changed. Such
  a commit on the first-parent history that is not a merge is listed
  by its subject. A title or subject loses its type and scope, and
  starts with a capital letter. A change to no shipped file is listed only
  through its fragment
- The committed `CHANGELOG.md` holds the preamble and, below the
  generated releases, a pointer to the GitHub releases for v0.16.0
  and earlier. The generated changelog is that file with the
  releases put in between
- The deploy writes the generated changelog into
  `web/docs/generated/`
- The GitHub release body is that release's section without its
  `## [...]` heading
- Building the changelog twice at the same commit gives the same
  bytes. It reads fragments and `CHANGELOG.md` from git, not from
  the working tree
- On a shallow clone the generator fails with a message that says
  so, and writes nothing. CI fetches the history it needs

### On the site

- The site shows the generated changelog at `/changelog/`, rendered
  like a docs page. Each release section has the anchor `vX.Y.Z`
- The release number in the footer links to its own section, such
  as `/changelog/#v0.17.0`, in the same tab. It no longer opens the
  GitHub release
- When the build sets no release, as in local development, the
  footer's `Release dev` links to the top of `/changelog/`
- The page is not in the top navigation.
  `web/docs/contributing/release-site.md` links to it

### Local development

- `make dev` builds the changelog with an `Unreleased` section for
  fragments not yet released. On a shallow clone it prints a warning
  once and the site shows `CHANGELOG.md` as it is

### Tools and docs

- The release and changelog logic is Go, in this repository, using
  only the standard library and the `git` and `gh` commands. No
  release framework is added
- Tests build temporary git repositories with merges, tags and
  fragments. They need no network, GitHub or AWS
- `web/docs/contributing/release-site.md` describes the automatic
  release, the number and how to release by hand.
  `web/docs/contributing/conventions.md` describes how to write a
  fragment. `AGENTS.md` tells agents to add one

## Out of Scope

- Releases of skills, rules and profiles, which keep their own tags,
  changelogs and workflow
- Moving the notes of v0.16.0 and earlier into the changelog. They
  stay as GitHub releases
- Releasing v1.0.0 automatically
- Requiring a fragment on every pull request

## Rejected Approaches

- **Notes from commit subjects.** Commit messages are written for
  contributors. Sorting them by type gives a list of steps, not what
  changed for a visitor. The commit types still choose the number
- **The number from fragment headings.** Conventional Commits already
  ties `feat` and `fix` to Semantic Versioning. Every commit has a
  type, while a fragment is optional
- **Committing `CHANGELOG.md` to `main` on each release.** `main`
  takes no pushes from a workflow. Doing it through a pull request
  needs a repository setting, and every open pull request would then
  need a rebase after each release
- **release-please.** It is written in TypeScript, and it releases
  only when its release pull request is merged
- **semantic-release.** It needs Node, and keeping a changelog file
  needs a commit to `main`
- **git-cliff.** It is a Rust binary that builds notes from commit
  messages, which this spec rejects above
- **A workflow that tags after the deploy workflow.** Its tag would
  not start `deploy.yaml`, so the footer would keep the old number

## Open Questions

None.
