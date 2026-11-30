# Tasks: Automatic Site Release

Tasks 1–5 build and test the tools and the rule with no change to
CI or the site. Task 6 adds the page and the footer link. Task 7
changes the workflows. The merge of this spec's pull request is its
first real test, and it releases v0.17.0.

## Tasks

### 1. Parse and check changelog fragments
- **Status**: Done
- **Goal**: Code can read a fragment, reject a malformed one and
  write release sections in Keep a Changelog form
- **Boundary**: `internal/changelog/` (new): fragment parsing,
  checking, merging entries by heading, rendering a section
- **Key files**: `internal/siteversion/siteversion.go` for style,
  `web/docs/reference/versioning.md` for the format
- **Depends**: None
- **Done when**:
  - A fragment with the six headings at level 3 and `-` entries
    parses. Entries may wrap over lines
  - Another heading, text outside a list, an empty heading or an
    empty file is an error that names the line
  - Entries from several fragments merge under each heading, in
    Keep a Changelog order, keeping the order they came in
  - A section renders as `## [X.Y.Z] - YYYY-MM-DD`, and
    `## [Unreleased]` with no date
- **Verify**: `go test ./internal/changelog/`

### 2. Build the changelog from git
- **Status**: Done
- **Goal**: The whole changelog can be rebuilt from tags and
  fragments at any commit
- **Boundary**: `internal/changelog/`, which reads history, tags and
  files through the `git` command. Its tests build temporary
  repositories
- **Key files**: `internal/docsdates/` for how git is called and
  tested
- **Depends**: 1
- **Done when**:
  - On `main`'s first-parent history, a fragment belongs to the
    first release tag at or after the commit that last added it. A
    fragment added by a commit on a merged branch belongs to the
    merge
  - A fragment's text is read at the commit being built, so a later
    fix shows in its old release
  - A merge that adds no fragment is listed by its pull request
    title under Changed. A first-parent commit that is not a merge
    is listed by its subject
  - Only releases newer than v0.16.0 are generated. They go between
    the preamble and the pointer of the committed `CHANGELOG.md`,
    read from git at that commit
  - With the unreleased option, fragments after the newest tag form
    an `Unreleased` section at the top
  - Two builds at the same commit give the same bytes, whatever the
    working tree holds
  - A shallow clone is an error that says so, and nothing is written
- **Verify**: `go test ./internal/changelog/`

### 3. Parse commits and work out the next release
- **Status**: Done
- **Goal**: Code can read a Conventional Commits subject, decide
  whether a commit makes a release, and choose its number
- **Boundary**: `internal/changelog/` or `internal/release/` (new),
  with tests on temporary repositories
- **Key files**: `internal/siteversion/siteversion.go` for reading
  and comparing tags, `rules/git-naming/RULE.md` for the types
- **Depends**: 2
- **Done when**:
  - A subject parses into type, optional scope and the `!` marker.
    An unknown type, a missing `: ` or an empty description is an
    error that says which. A `BREAKING CHANGE:` footer marks the
    commit as breaking
  - No release when no commit since the newest tag changes `cmd/`,
    `internal/`, `web/`, `go.mod` or `go.sum`
  - Only commits that change a shipped file count, and merge commits
    do not. A `feat` or a breaking commit raises the minor number and
    resets the patch while the major is 0. Anything else raises the
    patch. Table tests cover each case, and a missing previous tag
  - A commit that already has a release tag gives that tag back,
    marked as not new
- **Verify**: `go test ./internal/...`

### 4. Update the git-naming rule
- **Status**: Done
- **Goal**: The rule matches Conventional Commits 1.0.0 and the
  checks that enforce it
- **Boundary**: `rules/git-naming/RULE.md`, its `CHANGELOG.md` and
  `RATIONALE.md`
- **Key files**: `web/docs/reference/versioning.md`,
  `rules/git-naming/CHANGELOG.md`
- **Depends**: None
- **Done when**:
  - The rule lists `revert`, and describes the `!` marker and the
    `BREAKING CHANGE:` footer. It says a breaking change raises the
    minor number while the major is 0
  - `RULE.md` stays under 100 lines, and every new line can be
    checked by reading it
  - The version is 1.1.0, with a changelog entry. The
    `rules/git-naming/v1.1.0` tag is made only after the user agrees
- **Verify**: `wc -l rules/git-naming/RULE.md`, and the
  clear-writing check

### 5. Commands, the hook and the committed changelog
- **Status**: Done
- **Goal**: The deploy, the pull request build, the hook and a
  contributor can run the logic from the command line
- **Boundary**: `cmd/changelog/` and `cmd/release/` (new),
  `scripts/githook/commit-msg`, `CHANGELOG.md` (new), `.changes/`
  (new) with this spec's fragment
- **Key files**: `cmd/site-version/main.go`, `cmd/docs-dates/`
- **Depends**: 3, 4
- **Done when**:
  - `changelog check` fails on a malformed fragment in `.changes/`
  - `changelog unreleased` prints the notes not yet released, and
    says when a change to a shipped file has no fragment
  - `changelog write <file>` writes the whole changelog, and
    `changelog notes vX.Y.Z` prints one release without its heading
  - `changelog check-commits <range>` fails on a non-merge commit
    whose subject breaks the format, and names each one
  - `release` prints the next version and whether it is new, or
    nothing when the commit makes no release
  - The `commit-msg` hook rejects a subject that breaks the format,
    before it runs the clear-writing check
  - `CHANGELOG.md` holds the preamble and the pointer to the GitHub
    releases for v0.16.0 and earlier
  - `.changes/0031-automatic-site-release.md` describes this feature
- **Verify**: `go test ./cmd/changelog/ ./cmd/release/`. On this
  branch the commands print the expected notes and v0.17.0, and a
  commit with a bad subject is stopped by the hook

### 6. Changelog page and footer link
- **Status**: Done
- **Goal**: Visitors can read the changelog, and the release number
  in the footer takes them to its section
- **Boundary**: `cmd/openkata-web/` (handler, route, tests),
  `cmd/openkata-web/templates/` (page, footer), `.air.toml` or
  `mk/dev.mk`, CSS only if the docs styles do not fit
- **Key files**: `cmd/openkata-web/docs_render.go`,
  `cmd/openkata-web/templates/footer.templ`,
  `cmd/openkata-web/docs.go` for `web/docs/generated/`
- **Depends**: 5
- **Done when**:
  - `/changelog/` renders `web/docs/generated/CHANGELOG.md` with
    the docs renderer. The renderer gives each release heading the
    id `vX.Y.Z`
  - Without a generated file, the page shows the committed
    `CHANGELOG.md`
  - The footer links `Release vX.Y.Z` to `/changelog/#vX.Y.Z` in the
    same tab, and `Release dev` to `/changelog/`
  - `make dev` writes the changelog with `Unreleased`, or warns on a
    shallow clone and goes on
- **Verify**: `go test ./cmd/openkata-web/...`, and the local site
  shows the page, the `Unreleased` section and the footer link

### 7. Release from the workflows
- **Status**: Done
- **Goal**: A merge that changes the site is tagged, deployed and
  released with no manual step
- **Boundary**: `.github/workflows/deploy.yaml`,
  `.github/workflows/build.yaml`, `scripts/deploy-web.sh`,
  `scripts/deploy-mcp.sh`
- **Key files**: the current workflows and deploy scripts
- **Depends**: 6
- **Done when**:
  - The pull request build checks out full history. It runs
    `changelog check-commits` on the pull request's commits and
    `changelog check`, and prints `changelog unreleased -base`
  - On a push to `main`, a first job runs `release`. Both deploy
    jobs tag the commit locally with its output before they build
  - `deploy-web.sh` writes the changelog into `web/docs/generated/`
  - After both deploys succeed, a last job pushes the tag and
    creates the GitHub release from `changelog notes`, or skips the
    release if it exists
  - A push that makes no release deploys as before
  - A tag pushed by hand still deploys
- **Verify**: on this spec's pull request, the build checks the
  commits and prints the unreleased notes. After the merge, v0.17.0
  is tagged, the footer links to `/changelog/#v0.17.0`, and the
  GitHub release holds the same notes

### 8. Docs
- **Status**: Done
- **Goal**: Contributors and agents know how releases work, how to
  write a fragment and which commit format is checked
- **Boundary**: `web/docs/contributing/release-site.md`,
  `web/docs/contributing/conventions.md`, `AGENTS.md`
- **Key files**: the spec's requirements
- **Depends**: 7
- **Done when**:
  - `release-site.md` describes the automatic release, how commit
    types choose the number, a manual release and the changelog
    page, and links to it
  - `conventions.md` shows how to name and write a fragment, and
    says the hook and the build check commit subjects
  - `AGENTS.md` tells agents to add a fragment to a pull request
    that changes the site
- **Verify**: `go test ./cmd/openkata-web/ -run Embedded`, and the
  clear-writing check

## Progress Log

### 2026-11-27: Task 1

Added `internal/changelog` with `ParseFragment`, `Notes`, `Section`
and `Body`. A malformed fragment returns a `FragmentError` that names
the file and line, and wraps `ErrFragment`. The `vX.Y.Z` anchor
moved to the page task, now task 6. The Markdown stays plain Keep a
Changelog, because GitHub would show `{#id}` syntax as text in the
release notes. The page renderer sets the id instead.

### 2026-11-27: Task 2

`Releases` and `Generate` rebuild the changelog from git with four
git processes, however long the history is. Two choices the spec
left open:

- A commit without a fragment stands in for itself only when it
  changes a shipped file. Otherwise every plan-only pull request
  would show up in the site's notes
- A lightweight tag has no date of its own, so its release shows its
  commit's date. Task 7 makes annotated tags, which carry the day of
  the release

A merge whose fragment is later deleted and added again by a newer
merge falls back to its title, since the fragment moved on. Run on
this repository since v0.16.0, it lists PR #39 by its title and this
branch's task 1 commit by its subject.

### 2026-11-27: Task 3

Added `ParseSubject`, `IsBreaking` and `NextRelease` to
`internal/changelog`. Two points the tasks did not spell out:

- The count uses every non-merge commit since the last tag, including
  those on merged branches. A merge commit's subject has no type, so
  the types come from the commits of the pull request it merges
- From 1.0.0 on, a breaking change raises the major number, as
  Conventional Commits says. Only the step from 0.x to 1.0.0 stays a
  manual tag

On this branch, `NextRelease` gives v0.17.0, and every non-merge
subject since v0.16.0 parses. A test keeps `feat: call foo() once`
valid, after a first version mistook the `()` for an empty scope.

### 2026-11-27: Task 4

The git-naming rule links Conventional Commits 1.0.0, and allows an
optional scope and `!`. It adds `revert`, and describes the
`BREAKING CHANGE:` footer. Its frontmatter had no `version`, so
one is added, as `RELEASING.md` asks. The rule is 90 lines.

Only 1.0.0 was ever published: 1.1.0 had a release commit but no
tag. So these changes join the 1.1.0 entry, dated today, and the
release is 1.1.0, not 1.2.0. A patch, 1.1.1, would not fit,
because the changes add to the rule. The v1.1.0 tag waits for the
user's yes.

### 2026-11-27: Task 5

`cmd/changelog` has subcommands instead of the flags the task named:
`check`, `unreleased`, `write`, `notes`, `check-commits` and
`check-message`. Each takes its own arguments, which flags would
blur. `cmd/release` prints `version=` and `new=` lines that the
workflow can append to `$GITHUB_OUTPUT`.

On a branch that is not merged yet, its commits sit on its own
first-parent history. Each of them stood in for a missing fragment,
although the merge would add one. `unreleased -base REF` now counts
the commits after REF as one pull request. With no fragment, a
single line stands in for them.

The `commit-msg` hook checks the subject with
`go run ./cmd/changelog check-message` before the clear-writing
check. A bad subject was stopped and a good one passed, in under a
second. On this branch `release` prints v0.17.0, and
`check-commits main..HEAD` passes.

### 2026-11-27: Task 6

`/changelog/` renders the changelog with the docs Markdown renderer.
Release headings get the id `vX.Y.Z`, and the Unreleased heading
gets `unreleased`. The footer links `Release vX.Y.Z` to its section,
and `Release dev` to the top of the page, both in the same tab.

In Lambda the page reads the file the deploy writes into
`web/docs/generated/`, and renders it once. Locally the page builds
the changelog from git on every request, with the unreleased changes
and `-base origin/main`. That replaces the `make dev` step in the
task: a committed fragment shows without a rebuild. Without usable
history it shows `CHANGELOG.md` as it is.

On the local server, `/changelog` redirects to `/changelog/`. The
page lists this branch's fragment under Unreleased, with PR #39 by
its title, and the footer links `Release dev` to the page.

### 2026-11-27: Task 7

The deploy has four jobs. `release` checks the ref and runs
`cmd/release`, and picks the tag date. Both deploy jobs tag the
commit locally before they build. `publish-release` runs only when
both deploys succeed: it pushes the tag, then creates the GitHub
release from `changelog notes` unless it exists. `deploy-web.sh`
writes the changelog into `web/docs/generated/`.

The tag is made by `scripts/tag-release.sh`, which is outside the
task's boundary. Each job runs it with the same version, date and
tagger, so every job makes the same tag object: two clones gave the
same hash. A tag that already marks HEAD is accepted, so a job run
again does not fail.

The pull request build checks out the merge of the pull request, so
it checks `HEAD^1..HEAD^2` and prints `unreleased -base HEAD^1`. I
merged this branch into `main` in a scratch clone and ran the checks.
The subjects pass and the fragment is valid. The notes list the
fragment, with PR #39 by its title. actionlint did not run: it is not installed here.

The rest of Verify waits for the merge: the tag, the footer link and
the GitHub release.

### 2026-11-30: Task 8

`release-site.md` now describes the automatic release, how commit
types choose the number, a release by hand, the four deploy jobs and
the changelog page. The old steps for tagging by hand are gone, along
with `release(site)` commits. `conventions.md` gives the full commit
format, says the hook and the build check it, and has a new section
on fragments. `AGENTS.md` tells agents to add a fragment and not to
tag the site by hand.

The `CHANGELOG.md` introduction no longer tells contributors what to
do, since the site shows it too. It says how releases are built and
links to the GitHub releases. The instructions moved to the
conventions page.

### 2026-11-30: Fixes after validation

The first validation found three partial requirements and one minor
issue. Two release tags on one commit are now an error that names
both, since one would drop out of the changelog. The manual v1.0.0
release now tags a merge that changes no shipped file. The local site
logs the fallback to `CHANGELOG.md` once.

The spec now says what the code does in two places. After v1.0.0, a
breaking change raises the major number on its own. A change with no
fragment is listed only when it changes a shipped file, and a subject
loses its type and scope.
