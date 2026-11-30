# Validation: Automatic Site Release

Checked `spec.md` against the branch `feature/0031-automatic-site-release`
at `7fb23bb`, and its diff against `main`. Deploy-time behaviour is
judged from `.github/workflows/deploy.yaml` and the scripts. The rest
was run in a scratch git repository, with binaries built from
`cmd/changelog` and `cmd/release`. `go test ./...` passes, and so does
`go vet` on the new packages.

Result: 36 met, 2 partial, 0 missing.

## Requirements Check

### Changelog fragments

- [x] One fragment per site pull request, named after the branch
  without its prefix. `.changes/0031-automatic-site-release.md`
  exists. The naming is documented in
  `web/docs/contributing/conventions.md:243-248` and `AGENTS.md:149-152`
- [x] Only the six level-3 headings, each followed by `-` entries.
  See `internal/changelog/fragment.go:16,85-147`. The fragment in this
  branch follows them, and its entries are written for visitors
- [x] A fragment is never deleted, and stays in the release that first
  held it. `internal/changelog/git.go:399-433` assigns each fragment
  to the commit that last added it. Documented in
  `conventions.md:263-264`, and tested by `TestReleasesAssignsFragments`
- [x] A fragment fixed later shows its new text under its first
  release. The text is read at the target commit (`git.go:126-134`).
  In the scratch run, editing `.changes/one.md` after `v0.17.0`
  changed the `notes v0.17.0` output. Tested by
  `TestReleasesUsesFragmentTextAtCommit`

### Checks on a pull request

- [x] The build fails on a wrong heading, text outside a list, or no
  entries. See `.github/workflows/build.yaml:25-26` and
  `cmd/changelog/main.go:111-133`. In the scratch run, `## Added`,
  stray text and an empty `### Fixed` were each reported, with exit 1
- [x] The build prints the notes under `Unreleased`, and names the
  stand-in when no fragment is added, without failing. See
  `build.yaml:28-31`, `cmd/changelog/main.go:137-161` and
  `git.go:493-520`. On a simulated pull request merge,
  `unreleased -base HEAD^1` printed the stand-in and the note about
  the missing fragment, with exit 0

### When a release happens

- [x] A push to `main` releases when a commit since the newest tag
  changes a shipped file: `cmd/`, `internal/`, `web/`, `go.mod` or
  `go.sum`. See `git.go:221`, `commit.go:92-155` and
  `deploy.yaml:57-62`
- [x] A push that changes no shipped file makes no release, and its
  fragments go to the next one. See `commit.go:141-143`.
  `deploy.yaml:134` skips `publish-release` on an empty version. In
  the scratch run, the fragment of a docs-only commit landed in
  `0.17.0`
- [x] A commit that already has a tag makes no new one. The run then
  deploys and creates a missing GitHub release. `commit.go:105-107`
  returns `New: false`, and `deploy.yaml:78,111,153` tag only when
  `new` is true. `deploy.yaml:158-167` skips an existing GitHub
  release, and `scripts/tag-release.sh:19-27` can run again safely
- [x] A tag pushed by hand still deploys and releases.
  `deploy.yaml:7` runs on `v[0-9]*`, `cmd/release` reports the
  existing tag, and `publish-release` creates the GitHub release
- [~] Two release tags on one commit are an error that names both.
  PARTIAL. `git.go:349-356` returns the error, and both commands exit
  1 in the scratch run. But the workflow step at `deploy.yaml:61`
  pipes `go run ./cmd/release` into `tee` under the default `bash -e`
  shell, without `pipefail`. So the error does not fail the step. See
  issue 1

### Commit messages

- [x] Conventional Commits `type(scope)!: description`, with the
  rule's types plus `revert`. See `internal/changelog/commit.go:13-16,
  30-62`. `rules/git-naming/RULE.md:29-57` lists the same types
- [x] A breaking change is marked by `!` or a `BREAKING CHANGE:`
  footer. See `commit.go:65-71` and `TestIsBreaking`. In the scratch
  run, a commit with only the footer after `v1.0.0` gave `v2.0.0`
- [x] The `commit-msg` hook rejects a bad subject or an unknown type,
  and says what is wrong. See `scripts/githook/commit-msg:15-20` and
  `cmd/changelog/main.go:223-251`. In the scratch run, `feat:nospace`
  gave "want a space after the colon". `Update stuff` gave "want
  type(scope): description"
- [x] The pull request build checks every commit subject except
  merges. `build.yaml:22-23` checks `HEAD^1..HEAD^2`, and
  `commit.go:171` uses `--no-merges`. The scratch run flagged
  `bad subject` and `wip(x): nope`
- [x] The git-naming rule describes `!`, the footer, `revert` and the
  0.x rule, with a new version, changelog entry and tag. See
  `RULE.md:7,46,51-57` and the `[1.1.0]` section of
  `rules/git-naming/CHANGELOG.md`. The tag `rules/git-naming/v1.1.0`
  points to `32fe652`, on this branch

### The release number

- [x] The number raises the newest tag the commit contains, from the
  counted commits, without merges. See `commit.go:101-140`, which
  uses `--merged`, `--no-merges` and the shipped paths. Tested by
  `TestNextReleaseOnMerges`
- [x] `feat` raises the minor number and resets the patch. Any other
  type raises the patch. See `commit.go:145-153`. In the scratch run,
  a `feat` gave `v0.17.0`
- [x] A breaking change raises the major number, or the minor number
  while the major is 0. See `commit.go:147-150`. In the scratch run,
  `feat(web)!` at 0.17.0 gave `v0.18.0`. A breaking change after
  `v1.0.0` gave `v2.0.0`
- [x] v1.0.0 is a manual tag, and after it a breaking change raises
  the major number. The code never makes 1.0.0 from 0.x. Documented
  in `web/docs/contributing/release-site.md:108-131`

### Order and failure

- [x] The number is worked out first, and both deploys build with the
  tag present. The `release` job is `deploy.yaml:23-62`. The deploy
  jobs at `deploy.yaml:64-128` need it, and run `tag-release.sh`
  before they build. See also `scripts/deploy-web.sh:22`
- [x] The tag is pushed and the release created only after both
  deploys succeed. See `deploy.yaml:132-167`: the job needs
  `release`, `deploy-web` and `deploy-mcp`, with an implicit
  `success()`

### The changelog

- [x] Built from git at deploy time from first-parent history, and
  never committed by CI. See `git.go:376-447` and
  `scripts/deploy-web.sh:15-18`. `web/docs/generated/*` is
  git-ignored (`.gitignore:15`)
- [x] `## [X.Y.Z] - YYYY-MM-DD`, newest first, with headings in order
  and only those with entries, dated by the tag. See
  `fragment.go:158-185` and `git.go:329,338`. The scratch output
  shows `## [0.17.0] - 2026-11-30` above `## Earlier releases`
- [~] Stand-in entries. PARTIAL. A merge without a fragment is listed
  under Changed by the first line of its body. A commit that is not a
  merge is listed by its subject, without type and scope, and
  capitalised (`git.go:157-204`). A change to no shipped file is
  listed only through fragments (`git.go:173`). But `standIn` also
  strips the type from the pull request title (`git.go:199`), and the
  spec strips it only from subjects. See issue 2
- [x] The committed `CHANGELOG.md` holds the preamble and the v0.16.0
  pointer, and the releases go in between. See `CHANGELOG.md:1-18`
  and `git.go:233-255`
- [x] The deploy writes the changelog into `web/docs/generated/`. See
  `scripts/deploy-web.sh:18`. Lambda serves it from there
  (`cmd/openkata-web/changelog.go:23,35-36`)
- [x] The GitHub release body is the section without its heading. See
  `cmd/changelog/main.go:187-199` and `deploy.yaml:164-167`
- [x] Two builds give the same bytes, and fragments and `CHANGELOG.md`
  are read from git. See `git.go:209-231`. In the scratch run, two
  `write` runs were equal under `cmp`. Changes to `CHANGELOG.md` and
  a fragment in the working tree did not change the output
- [x] A shallow clone fails with a clear message and writes nothing,
  and CI fetches the full history. See `git.go:290-296` and
  `main.go:174-182`. A `--depth 1` clone gave "shallow clone, full
  history is needed", exit 1, and no file. Every job uses
  `fetch-depth: 0` (`build.yaml:15-16`, `deploy.yaml:33,73,107,143`)

### On the site

- [x] `/changelog/` is rendered like a docs page, with sections
  anchored `vX.Y.Z`. See `cmd/openkata-web/main.go:95`,
  `changelog.go:128-155` and `templates/changelog.templ`.
  `TestRenderChangelog` checks `<h2 id="v0.17.0">`
- [x] The footer release links to its own section in the same tab.
  See `templates/footer.go:11-16` and `footer.templ:28`, which has no
  `target`. Tested by `TestFooterReleaseOpensInTheSameTab`
- [x] `Release dev` links to the top of `/changelog/`. See
  `footer.go:12-13` and `TestFooterWithoutARelease`
- [x] The page is not in the top navigation, and `release-site.md`
  links to it. No `templates/nav*.templ` links to the changelog. See
  `release-site.md:14,180`

### Local development

- [x] `make dev` builds the changelog with an `Unreleased` section. A
  shallow clone warns once and shows `CHANGELOG.md`. See
  `changelog.go:34-54`, which uses `sync.Once` and falls back to
  `os.ReadFile`. `make dev` runs `air`, which serves the local handler

### Tools and docs

- [x] Go, with the standard library and the `git` and `gh` commands,
  and no release framework. `internal/changelog` imports only the
  standard library, and `go.mod` is not in the diff. `gh` is used only
  in `deploy.yaml:160-167`
- [x] Tests build temporary repositories with merges, tags and
  fragments, without network. See
  `internal/changelog/git_test.go:27,43,320`. All pass
- [x] The docs cover the automatic release, the number, releasing by
  hand and writing a fragment, and tell agents to add one. See
  `release-site.md:85-131`, `conventions.md:241-275` and
  `AGENTS.md:149-152`

## Out of Scope Verified

- Skill, rule and profile releases are untouched. The only rule
  change is git-naming, which the spec requires
- No notes for v0.16.0 and earlier were moved. `CHANGELOG.md` points
  to the GitHub releases, and `-since` defaults to `v0.16.0`
- v1.0.0 is not released automatically. A breaking change at 0.x
  raises the minor number
- A fragment is not required. A missing one only prints a stand-in

## Issues Found

1. **The release step hides errors** (`.github/workflows/deploy.yaml:61`).
   The step pipes `go run ./cmd/release` into `tee` under the default
   `bash -e` shell, without `pipefail`. A failure of `cmd/release`
   leaves the step green with an empty `version`. Two release tags on
   one commit cause such a failure, and so do git and compile errors.
   The MCP server then deploys without a release, and the web deploy
   fails later at `changelog write`
2. **The stand-in strips the pull request title's type**
   (`internal/changelog/git.go:199`). The spec strips it only from
   subjects of commits that are not merges. A pull request titled
   `fix: Repair c` is listed as `Repair c`
3. **A stale comment** (`cmd/openkata-web/templates/footer.templ:5-7`).
   It still says the release links to its page on GitHub
4. **Imprecise docs** (`web/docs/contributing/release-site.md:184-185`).
   They say a merge without a fragment is listed by its pull request
   title. They leave out that this applies only to merges that change
   a shipped file. Commits that are not merges are listed by subject
5. **An edge case.** The release number counts only commits that are
   not merges (`commit.go:120`). The changelog compares each merge to
   its first parent (`git.go:436`). So a shipped change made only in a
   merge, such as a conflict resolution, gets a stand-in entry but
   makes no release on its own

## Resolution

The feature went back to the build phase for these issues:

- Issue 1: the step sets `pipefail`, in `7144230`
- Issues 2 and 5: the spec now describes the behaviour, in `108a72c`.
  Stripping the type from a title is wanted, and a change made only in
  a merge waits for the next release
- Issues 3 and 4: the comment and the docs are fixed, in `108a72c`
