---
title: Checks
description: What make ci checks, why, and how to fix a failure.
order: 6
---

# Checks

`make ci` runs every check that needs no agent. Three places run it:
the pull request build, `kobo` in a VM before it verifies a work item,
and you before you push. All three run the same script,
`scripts/ci.sh`, so a check lives in one place.

![You, kobo and the pull request build all run make ci. It runs ten
checks and lists the ones that failed.](checks/make-ci.svg)

```bash
make ci
```

```text
subjects       ok
fragments      ok
measurements   ok
templates      ok
badges         ok
scripts        ok
build          ok
tests          ok
writing        FAIL
messages       ok
security       ok

--- writing failed:
a.md:3: long (26 words) | This sentence goes on and on with many words…

Failed: writing. See web/docs/contributing/checks.md.
```

Every check runs, even after one fails. At the end, `make ci` shows
the output of each failed check and exits with 1. The whole run takes
10 to 20 seconds on a laptop, most of it in the Go tests.

## The base

The checks look at what changed since a base commit: the commits, the
text files and the releases. `BASE` names it, and the default is
`main`. `make ci` uses the commit where `HEAD` left `BASE`, the merge
base, so new commits on `main` do not count as yours.

```bash
make ci BASE=origin/main
make ci BASE=HEAD~3
```

The pull request build checks out the merge of the pull request into
`main` and runs `make ci BASE=HEAD^1`. `HEAD^1` is `main` there.

## Run one check

`ONLY` takes the names of the checks to run, separated by commas:

```bash
make ci ONLY=writing,messages
```

An unknown name stops `make ci` before any check runs, and it lists
the names.

## The checks

### subjects

**Checks** that each commit subject since the base follows
Conventional Commits, `type(scope): description`, with a known type.
Merge commits are left out. The types choose the site's next release
number, so a wrong type gives a wrong number. See
[commits](conventions.md#commits).

**Runs** `go run ./cmd/changelog check-commits <base>..HEAD`.

```text
6efdd8f: commit subject does not follow Conventional Commits: "fixed
stuff": want type(scope): description, with a colon and a space
```

**Fix** the subject with `git rebase`, then push again. Check a
message before you commit it with `make commit-check MSG=<file>`.

### fragments

**Checks** that each changelog fragment in `.changes/` uses only the
Keep a Changelog headings, with entries as list items. The release
joins the fragments into `CHANGELOG.md`, so a broken one breaks the
release notes. See
[changelog fragments](conventions.md#changelog-fragments).

**Runs** `go run ./cmd/changelog check`.

```text
.changes/my-branch.md:1: heading "## Fixed" is not one of ### Added,
### Changed, ### Deprecated, ### Removed, ### Fixed, ### Security
```

**Fix** the line it names.

### measurements

**Checks** each skill that the branch releases. A release needs a
quality score and a token count for its `SKILL.md`. A skill with evals
also needs a current eval report for the model that `evals.model` in
`openkata.yaml` names. A report is current when it holds the hash of
the skill's files as they are now, in its `content_sha256`. The `content_sha256` decides whether a
report is current. The `shipped_sha256` decides whether the site shows
it: it must match the security file of the version. The site
shows these numbers on the skill's page, so a release must not ship
without them.

A skill that changed but is not released gets a note, not a failure.
Its eval waits for the release.

**Runs** `go run ./cmd/measure check -base <base>`.

```text
commit-conventions 1.5.0: no eval report for claude-sonnet-5-6. Run
make eval-local skills/commit-conventions MODEL=claude-sonnet-5-6
```

**Fix** by running the command it gives, then commit what it writes.
`make quality` and `make tokens` record the other two.
`kobo eval --if-stale` runs an eval only when the report is not
current.

### templates

**Checks** that the committed `_templ.go` files match what
`templ generate` writes from the `.templ` files. It runs the templ
version that `go.mod` names, so everyone generates the same code.

**Runs** `go run github.com/a-h/templ/cmd/templ@<version> generate`,
then compares the files with the commit. It writes the files, so a
failure leaves them changed in your working tree.

```text
 M cmd/openkata-web/templates/home_templ.go
Commit the files templ <version> wrote.
```

**Fix** by committing the files it wrote.

### badges

**Checks** that the counts of skills, rules and profiles in the
README badges are current.

**Runs** `./scripts/update-readme-badges.sh`, then compares
`README.md` with the commit. It also writes the file.

**Fix** by committing the `README.md` it wrote. `make badges` does
the same update.

### scripts

**Checks** that no tracked shell script has a shellcheck warning or
error. It looks at every `.sh` file that `git ls-files` lists. It
passes when there are none.

It is skipped when `shellcheck` is not installed, except in the pull
request build, which sets `CI`. With `CI` set, a missing `shellcheck`
fails the check. `kobo`'s VMs have no `shellcheck`, so they skip it.
`SHELLCHECK` names another program to run.

**Runs** `shellcheck -S warning` on those files.

**Fix** each warning it shows, or change the line as the warning's
`SC` code explains at `https://www.shellcheck.net/wiki/`.

### build

**Checks** that every Go package compiles.

**Runs** `go build ./...`. With more than one package it writes no
binaries.

**Fix** the compiler errors it shows.

### tests

**Checks** that the Go tests pass. Tests that need a VM or a model
are skipped unless `OPENKATA_INTEGRATION=1` is set, so this check
needs neither.

**Runs** `go test ./...`.

**Fix** the failing tests it shows.

### writing

**Checks** the changed lines of text files since the base with the
clear-writing script. It flags long sentences and other hard reading.
The files are Markdown, text and `.templ` files. Eval fixtures under
`evals/` are left out, since some hold hard text on purpose. So are
`validation-report.md` and `review-report.md` in a spec folder, which
`kobo run` commits as its agents wrote them. So are a spec's
`brief.md` and its `notes/` folder, which hold the brief and the
planning drafts.

**Runs** `python3 .agents/skills/clear-writing/scripts/check.py
--changed <base> <files>`.

```text
a.md:3: long (26 words) | This sentence goes on and on with many words…
```

**Fix** the sentences it flags, as the `clear-writing` skill
describes. Lines you did not change are not checked.

### messages

**Checks** the whole message of each commit since the base, merges
left out, with the same clear-writing script.

**Runs** `git log -1 --format=%B <commit> | python3
.agents/skills/clear-writing/scripts/check.py -` for each commit.

```text
6efdd8f fixed stuff:
  <stdin>:3: long (26 words) | This sentence goes on and on…
```

**Fix** the message with `git rebase`.

### security

**Checks** each skill that changed since the base for security
problems, such as a hidden instruction or a script that sends data
away. It scans the files a user installs, not the eval fixtures, with
the static rules of NVIDIA SkillSpector. It fails on a HIGH or
CRITICAL finding that the skill's baseline does not accept. It also
fails on a baseline entry with no reason or SkillSpector's generated
one. MEDIUM and LOW findings are printed
and pass.
[Security scanning](../reference/security.md) explains the
scan and its limits.

The check needs `uv`, `jq` and the network. Without `uv` it is
skipped, except in the pull request build. `kobo`'s VMs have no
`uv`, so they skip it too.

**Runs** `scripts/check-security.sh <base>`.

```text
clear-writing: risk 48 of 100, MEDIUM
  HIGH TM1:references/git-hooks.md line 11: Tool Parameter Abuse
  clear-writing has HIGH or CRITICAL findings. Fix them, or accept
  each one that is safe, with a reason:
    make security-accept skills/clear-writing FINDING=TM1:references/git-hooks.md REASON="<why>"
```

**Fix** the finding, or accept it when it is safe. A finding is
often a false alarm. Text that tells people about
`git commit --no-verify` looks the same to the rules as an
instruction to bypass a hook. To accept it, run the command the check
gives, with one sentence on why it is safe:

```bash
make security-accept skills/clear-writing \
  FINDING=TM1:references/git-hooks.md \
  REASON="The guide tells people how to skip the hook; the agent runs nothing."
```

It adds the finding to `skills/<name>/evals/security/baseline.yaml`.
Commit that file. An entry matches the file's content as it is now,
so an edit to that file brings the finding back. Accept it again if
it is still safe.

`make security` stops when its LLM stage finds a HIGH or CRITICAL
problem that the static rules did not. If you look at it and it is
safe, accept it with `LLM=1`:

```bash
make security-accept skills/github-create-pr \
  FINDING=SQP-2:SKILL.md LLM=1 \
  REASON="Step 6 pushes with --force-with-lease on purpose."
```

Such a finding has no fingerprint, so this adds a rule that matches
the rule ID and the file, whatever the line. It also accepts later
findings of that rule in that file. Use it only when all of them
would be safe.

A baseline names the SkillSpector version it was made with, in
`scripts/skillspector.sh`. An upgrade brings back every accepted
finding, so it is a pull request of its own that reviews each one
again.

## Check a commit message

`make commit-check` runs the subjects and messages checks on one
message, before you commit it:

```bash
make commit-check MSG=msg.txt
git commit -F msg.txt
```

The repository has no git hooks. A commit made by hand is first
checked when you run `make ci`, or when its pull request builds.

## Add a check

1. In `scripts/ci.sh`, write a function named `check_<name>`. It
   prints what is wrong and returns non-zero on failure. Use
   `${merge_base}` or `${range}` for what changed.
2. Add the name to `all` at the top of the script, in the order it
   should run. Cheap checks go first.
3. If the check can run in a throwaway repository, add a case to
   `TestCI` in `scripts/scripts_test.go`.
4. Describe it on this page.

The pull request build and `kobo` both call `make ci`, so they run the
new check with no change of their own. A check that needs an agent,
such as a review, does not belong here. `kobo` runs those as their own
jobs.
