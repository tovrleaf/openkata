---
title: Releasing a new version of the site
description: How a merge to the website is released and deployed, what CI checks, how the changelog is built, and how to deploy by hand or go back.
order: 2
---

# Releasing a new version of the site

The website, the docs and the MCP server share one release number,
shown in the footer of every page as `Release v0.17.0`. A change
reaches production when it is merged into `main`. The deploy workflow
then tags a new release, deploys it and writes its release notes, with
no manual step. The footer's release number links to that release on
the [changelog page](/changelog/). Skills, rules and profiles are
released differently, each with a tag of its own, as described in
[versioning and the manifest](../reference/versioning.md).

## Before you push

You need Go, and the `templ` command at the version that `go.mod`
names:

```bash
go install "github.com/a-h/templ/cmd/templ@$(go list -m \
  -f '{{.Version}}' github.com/a-h/templ)"
```

To see the site while you work, run `make dev`. It starts the site at
`http://localhost:8080` with hot reload, using `air` from your Go `bin`
folder. It regenerates the templates and rebuilds when Go, template or
CSS files change. Outside Lambda the
site reads its assets and artifacts from disk, and serves a few pages
that production does not, such as the design system. `make check`
tests that git, Go, make and tessl are installed. It does not test for
`templ` or `air`.

Before every push, run the checks that CI runs:

```bash
templ generate ./cmd/openkata-web/templates/
go build -o bin/openkata-web ./cmd/openkata-web/
go test ./cmd/openkata-web/...
```

Commit the regenerated `_templ.go` files together with the `.templ`
files they come from. The templates check of `make ci` regenerates
them and fails when they differ from what you committed.

If you added or removed a skill, rule or profile, run `make badges` and
commit the change. The README shows counts of each, and the pull
request build fails if they are out of date.

If the change ships to the site, add a changelog fragment, as described
in [the repository conventions](conventions.md#changelog-fragments).

Branch and commit names follow the
[git-naming rule](https://github.com/tovrleaf/openkata/blob/main/rules/git-naming/RULE.md).
Commit subjects follow Conventional Commits, and their types choose
the release number. Pull requests are merged with a merge commit or a rebase, never
squashed, so each commit keeps its message and trailers.

## What CI checks on a pull request

The Build workflow runs on every pull request into `main`. It checks
out the full history, then:

1. checks that every commit subject in the pull request follows
   Conventional Commits, with `go run ./cmd/changelog check-commits`
2. checks the fragments in `.changes/`, with `changelog check`
3. prints the notes the merge would release, with
   `changelog unreleased`. When the pull request changes a shipped
   file and adds no fragment, the output says so. This does not fail
   the build
4. installs `templ` and generates the templates
5. checks that the README badge counts are current
6. runs `go build ./...` and `go test ./...`

Run the same checks before you push:

```bash
go run ./cmd/changelog check-commits main..HEAD
go run ./cmd/changelog check
go run ./cmd/changelog unreleased -base main
```

## When a merge makes a release

A push to `main` makes a release when a commit since the newest release
tag changes a shipped file. The shipped files are those under `cmd/`,
`internal/` and `web/`, and `go.mod` and `go.sum`. A push that changes
none of them, such as one that only touches specs or skills, deploys
without a new release. Its fragments go into the next release.

The release number raises the newest tag of the form
`vMAJOR.MINOR.PATCH`, such as `v0.17.0`. Artifact tags, which look like
`skills/<name>/v1.0.0`, are never mistaken for it. The types of the
commits since that tag that change a shipped file choose the number.
Merge commits do not count.

- A `feat` commit raises the minor number and resets the patch.
- A breaking change, marked with `!` or a `BREAKING CHANGE:` footer,
  raises the major number. While the major number is 0 it raises the
  minor number instead, so `v1.0.0` is released by hand.
- Any other commit raises the patch.

To see the number your branch would release once merged, run
`go run ./cmd/release`.

### Releasing by hand

The first major release, `v1.0.0`, is made by hand. A commit can hold
only one release tag, and the deploy fails when it finds two. A merge
that changes a shipped file gets its tag from the deploy, so tag a
merge that changes none:

1. Open a pull request that changes no shipped file, such as one that
   adds only a fragment that announces the release.
2. Merge it. The deploy runs and makes no release.
3. Tag the merge, the head of `main`, with an annotated tag, and push
   it. `make push` pushes tags that were not pushed yet, and asks
   first.

```bash
git tag -a v1.0.0 -m "Release v1.0.0"
```

The release holds the fragments merged since the last release. The
tag starts the Deploy workflow, which deploys the commit and
creates the GitHub release for it. The deploy of a tag does nothing
unless the tag is on the head of `main`. So a tag on an older commit,
such as one made to record the past, never puts old code in
production.

## What happens on merge

Pushing to `main`, or pushing a release tag, starts the Deploy workflow.
Its jobs authenticate to AWS with the `openkata-ci` role, through
GitHub's OIDC, so no keys are stored. Each job checks out the full git
history, which the dates, the tags and the changelog come from.

**Release.** The first job works out the release, with
`go run ./cmd/release`. It prints the version, or nothing when the push
makes no release. When the commit already has its tag, as after a tag
pushed by hand, the job reports that tag, and nothing is tagged again.

**Web server.** The job tags the commit with the new release, in its
own checkout only. Then it runs `scripts/deploy-web.sh`:

1. generate the templates
2. write the docs last-updated dates from git, with
   `go run ./cmd/docs-dates -require`
3. write the changelog into `web/docs/generated/`, with
   `go run ./cmd/changelog write`
4. read the release number with `go run ./cmd/site-version -require`
5. build the `openkata-web` binary for Linux on arm64, with the release
   and the changelog built in
6. zip it and replace the code of the `openkata-web` Lambda function

**MCP server.** The job tags its checkout the same way and reads the
release number. It builds `cmd/openkata-mcp`, then replaces the code of
the `openkata-mcp` function.

**Publish the release.** When both deploys succeed, the last job pushes
the tag and creates the
[GitHub release](https://github.com/tovrleaf/openkata/releases), with
the release's notes from `changelog notes`. If either deploy fails,
nothing is tagged. The next push to `main` then releases those changes
with its own. A workflow that is run again never releases twice.

The two deploy jobs run on every merge, whatever changed. A deploy
replaces function code only. It does not touch the bucket, the index or
the tables. Publishing an artifact is a separate workflow, started by a
tag, as described in [where artifacts are stored](../reference/storage.md).

If the web job runs on a shallow clone, or a docs page has no date,
nothing is deployed. If the commit contains no release tag, step 4
fails, so the site never shows `Release dev`.

## The changelog

The [changelog page](/changelog/) lists the site's releases, newest
first, in the [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
format. The deploy builds it from git: from the release tags, and from
the fragments that each merge on `main` added. Each release section
holds the entries of its fragments. A merge that changes a shipped file
and adds no fragment is listed by its pull request title, under
Changed. A commit on `main` that is not a merge is listed the same way,
by its subject. Both lose their type and scope. CI never commits the
changelog. The committed `CHANGELOG.md` holds only its introduction,
and a pointer to the GitHub releases for v0.16.0 and earlier.

The GitHub release of each version holds the same notes as its section
on the page.

To see the changelog with the changes not released yet, run `make dev`
and open `/changelog/`. The local site builds it from git on every
request. The footer then shows `Release dev`, which links to the top of
the page. On a clone without its history, the page shows
`CHANGELOG.md` as it is.

## Deploying by hand

```bash
make deploy web
make deploy mcp
```

These run the same two scripts, `scripts/deploy-web.sh` and
`scripts/deploy-mcp.sh`. Set `AWS_PROFILE` to a profile that may update
the functions. The web script needs `templ` installed in your Go
`bin` folder, and a clone with its full history.

## Checking a release, and going back

Watch the Deploy run on the Actions page, then open the site and check
the change.

There is no rollback step. A deploy overwrites the function code, and
the scripts create no versions or aliases to switch back to. To go
back, revert the change and merge the revert. That deploys again.
You can also check out an earlier commit and deploy it by hand.
