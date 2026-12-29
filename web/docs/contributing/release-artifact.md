---
title: Releasing a skill, rule or profile
description: How to decide what to release, the steps from changelog to tag, what CI does with the tag, and how to rename an artifact.
order: 3
---

# Releasing a skill, rule or profile

A release of an artifact is a commit and a git tag. CI publishes the
tagged files, as described in
[where artifacts are stored](../reference/storage.md), and how the
numbers work is in
[versioning and the manifest](../reference/versioning.md). This page is
the procedure. The project has a local `openkata-ryu-release` skill
that does these steps for an agent, and the steps below are what it
does.

## Decide what to release

These commands list the artifacts with their current version:

```bash
make skills list
make rules
make profiles
```

A `*` after a version means the artifact has changed since its last
tag. For skills the check ignores the changelog, the evals and the
tessl files. `make skills list` also shows, for distributable skills,
whether the evals are up to date and the tessl score. `make skills
status` adds the version on the Tessl registry, and needs the network.

The current version is the newest tag of the artifact:

```bash
git tag -l '<type>/<name>/v*' | sort -V | tail -1
```

Never take it from `CHANGELOG.md` or the frontmatter. Either can be
ahead of the last release. Then pick the next number: patch, minor or
major, as described in the versioning page.

## The steps

1. **Check there is something to release.**

   ```bash
   git diff <latest-tag>..HEAD -- <type>/<name>/
   ```

   If there is no difference, stop.

2. **Update the README counts.** Run `make badges`, and include
   `README.md` in the release commit if it changed.

3. **Update `CHANGELOG.md`.** Add a section after `## [Unreleased]`:
   `## [x.y.z] - YYYY-MM-DD`, with what changed under the usual
   headings.

4. **Bump the version** in the frontmatter of the main file (`SKILL.md`,
   `RULE.md` or `<name>.md`), if the file has a `version` there. Not
   every artifact does, and then the changelog and the tag carry it.

5. **For a skill that has evals, run them.** Do this after the
   version bump and before the commit, with `make eval-local
   skills/<name>`. A result counts only when its `skill_version` is the
   skill's current version. A report from before the bump is ignored,
   and the release would show no effectiveness. The new
   report in `skills/<name>/evals/results/` goes into the release
   commit. How the evals work is in
   [how we use evals](../reference/evals.md).

   A report for the current version can also be added later, without
   a new release. See
   [adding a measurement after the release](#adding-a-measurement-after-the-release).

6. **For a skill, record its quality score, token count and
   security scan.** Do this after the version bump too:

   ```bash
   make quality skills/<name> SCORE=<n>
   make tokens skills/<name>
   make security skills/<name>
   ```

   `SCORE` is the final score of the skill's tessl review, as
   [how we use tessl](../reference/tessl.md) describes. `make tokens`
   counts the skill with `claude -p`, so it needs a Claude login.
   `make security` scans the files a user installs with SkillSpector,
   first with its static rules and then with its LLM stage, through
   the same login. A scan takes about a minute. It stops without a
   file when the LLM finds a HIGH or CRITICAL problem the rules
   missed. Look at it, fix it or accept it, and scan again. It
   then rebuilds the local site index, so `make dev` shows the new
   scan without a restart. Each target writes a
   file for the new version under `skills/<name>/evals/`, which goes
   into the release commit.

   The pull request build checks this step, because the site shows
   only measurements of the released version. Until the release is
   in `main`, the build fails unless all three files exist for that
   version. An eval report counts only when it tested the released
   files: its `shipped_sha256` must match the security file. The
   quality and token files hold the hash of the released
   `SKILL.md`. The security file holds the hash of every file a user
   installs, since the scan reads scripts and references too. A change
   after the measurement, before the tag, fails the build. A change after the tag waits for the next release. The
   check calls no model and needs no secret.

7. **Commit** with the release message, adding the `Assisted-by`
   trailer if an agent helped:

   ```text
   release(skills): grill-me v1.0.1
   ```

   `release` is one of the commit types in the git-naming rule, for
   the commit that releases an artifact.

8. **Tag the release commit.**

   ```bash
   git tag <type>/<name>/vX.Y.Z
   ```

   Tag the commit you just made, never an earlier one.

9. **Push the commit and the tag.**

   ```bash
   make push
   ```

   It shows the commits and the tags that exist only in your clone,
   and asks first. Then it pushes the branch, and each tag with a push
   of its own, so no tag is forgotten. It ends with the check described under
   "Check that releases went out" below. To push by hand, push the
   tag separately: `git push origin <type>/<name>/vX.Y.Z`.

10. **For a skill, optionally publish it to the Tessl registry.**

   ```bash
   cd <type>/<name> && tessl tile publish --bump patch
   ```

   If the skill has not been set up for tessl yet, run
   `tessl skill import` first. Do not edit the `version` in
   `.tessl-plugin/plugin.json`. Tessl manages it, and it is expected to
   differ from the skill's version. See
   [how we use tessl](../reference/tessl.md).

Before you tag, these must all be true:

- the tag's version matches the `version` in the frontmatter, where
  the file has one
- it matches the newest section of `CHANGELOG.md`, and that section is
  not empty
- the tag points at the release commit
- for a skill with evals, the release commit holds a report for this
  version
- for a skill, the release commit holds a quality file and a token
  file for this version

## What CI does with the tag

Pushing a tag that matches `skills/*/v*`, `rules/*/v*` or
`profiles/*/v*` starts the publish workflow. It uploads the artifact
as it was at the tag to `<type>/<name>/<version>/` in the bucket.
Then it regenerates `versions.json` from a checkout of `main`. It
reads every measurement of a skill from `skills/<name>/evals/` on
`main`, and none from the uploaded version. So publishing one skill
keeps the measurements added to other skills after their tags.

If the tag cannot start the workflow, for example because the AWS
trust policy does not allow tag-triggered runs, start it by hand:

```bash
gh workflow run publish.yaml -f tag=<type>/<name>/vX.Y.Z
```

## Check that releases went out

Nothing else notices a tag that was never pushed, or a publish run that
failed. `make published` compares the tags in your clone with the
remote, and the pushed tags with the site:

```bash
make published
```

It lists tags that exist only in your clone, and pushed tags whose
files are not on the site. If there are any, it exits with an error.
Tags of renamed artifacts are skipped, since their old files are
deleted on purpose. A missing version is published with the `gh
workflow run` command shown above. The check reads the live site and
the remote, so it needs the network. Set `OPENKATA_SITE` or
`OPENKATA_REMOTE` to check something else.

A publish run can end as cancelled even though its upload worked. Its
index job waits while another build of the index runs. If a newer
build is queued behind it, GitHub cancels the waiting job, and the
newer build indexes the upload. Check that the `publish` job passed.

## Renaming an artifact

A rename starts the artifact's versions again at `1.0.0` under the new
name. The old tags stay in git, and the old files are deleted from the
bucket.

1. Rename the folder with `git mv <type>/<old> <type>/<new>`.
2. Change the `name` in the frontmatter.
3. Reset `CHANGELOG.md` to a fresh `1.0.0` entry that says the artifact
   was renamed from the old name.
4. Commit it, for example
   `refactor(skills): rename old-name to new-name`, and tag
   `<type>/<new>/v1.0.0`.
5. Publish the new name by running the workflow by hand, as above, and
   delete the old files:

   ```bash
   aws s3 rm s3://openkata-artifacts/<type>/<old>/ --recursive
   ```

   This needs AWS credentials that may delete from the bucket. The CI
   role cannot.
6. Add a redirect so old links keep working. In
   `cmd/openkata-web/handlers.go`, add the old name to the
   `artifactRedirects` map, under its type, pointing to the new name.
   The site then sends a permanent redirect from the old page.

## Adding a measurement after the release

A skill that is already released can be measured again, with no new
release. Merge the new file to `main`. No tag is needed.

- **A new model or harness:** run `make eval-local skills/<name>` on
  the released version, without bumping it. The report must be run
  on the released files. If `main` has changed them since, it does not
  show.
- **A new review:** run `make quality skills/<name> SCORE=<n>`.
  Has `main` changed the skill's `SKILL.md` since its tag? Then
  review the released files, and add `AT=<tag>`, such as
  `AT=v1.2.0`.
- **A token count:** run `make tokens skills/<name>`. If `main` has
  changed the skill's `SKILL.md` since its tag, add `AT=<tag>` to
  count the released `SKILL.md`.

The merge starts the rebuild workflow
(`.github/workflows/rebuild-versions.yaml`). It runs on every push to
`main` that changes anything under `skills/*/evals/`, and rebuilds
`versions.json` the same way the publish workflow does. The new
figure shows on the site when the workflow has finished.

A measurement counts only if its `skill_version` is the version it
shows for. An eval report also needs a `shipped_sha256` that matches
that version's security file.

## Mistakes to avoid

- Reading the current version from the changelog or the frontmatter
  instead of the tag.
- Releasing without a difference since the last tag.
- Running the evals, `make quality` or `make tokens` before the
  version bump. The file is then for the old version and never shows.
- Putting a score in `plugin.json`. The site reads it only from the
  quality files.
- Tagging a commit other than the release commit.
- Editing the version in `plugin.json` by hand.
