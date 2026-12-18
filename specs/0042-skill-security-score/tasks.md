# Tasks: Show a Security Score for Each Skill

Tasks 1–3 give one way to find, copy and hash the shipped files, and
one place that runs SkillSpector. Tasks 4–6 build the pull request
check and its baselines. Tasks 7 and 8 record and require the release
measurement. Tasks 9 and 10 put it on the site. Tasks 11–13 cover
`check-pins.sh`, the docs and the changelog fragment.

## Tasks

### 1. Shipped files and their hash
- **Status**: Done
- **Goal**: One function lists a skill's shipped files and one hashes
  them, from the working tree or from a tag
- **Boundary**: `internal/measurements/` and its tests. It adds:
  - `ShippedFiles`, the files of a skill folder minus what
    `exclude.FromInstall` names, sorted by path. At a tag it reads
    them with `git ls-tree` and `git show`
  - `ShippedHash`, the SHA-256 over each path and its content, in
    that order
- **Key files**: `internal/exclude/exclude.go`,
  `cmd/measure/check.go` (reads SKILL.md at a tag),
  `internal/measurements/measurements.go` (`Hash`)
- **Depends**: None
- **Done when**:
  - The working tree and the tag give the same hash for an unchanged
    skill
  - A change to a shipped script or reference changes the hash. A
    change under `evals/` or to `CHANGELOG.md` does not
  - Quality and token files keep their SKILL.md hash
- **Verify**: `go test ./internal/measurements/...`

### 2. `measure shipped`
- **Status**: Done
- **Goal**: Scripts can copy a skill's shipped files to a folder, so
  the scanner sees only what users install
- **Boundary**: `cmd/measure/` `shipped` command and its test
- **Key files**: Task 1, `cmd/measure/main.go` (`atFlag`)
- **Depends**: 1
- **Done when**:
  - `go run ./cmd/measure shipped skills/<name> <dir>` writes the
    shipped files under `<dir>/<name>`, and `-at <tag>` writes those
    of the tag
  - `evals/` and the other excluded files are not copied
- **Verify**: `go test ./cmd/measure/...`

### 3. One place that runs SkillSpector
- **Status**: Done
- **Goal**: The pinned version and the way SkillSpector runs are set
  in one script
- **Boundary**: `scripts/skillspector.sh` (new). It copies the shipped
  files with task 2 into a temporary folder and runs
  `uv tool run --python 3.13 skillspector==2.14.0` on them, passing
  on the other arguments
- **Key files**: `rules/bash-style/RULE.md`, the trial runs in the
  spec
- **Depends**: 2
- **Done when**:
  - The version appears nowhere else in the repository
  - `scripts/skillspector.sh skills/web-performance-audit --no-llm
    --format json` reports score 16 with 2 MEDIUM findings, as in the
    trial
  - The temporary folder is removed on exit
- **Verify**: the command above

### 4. The pull request check script
- **Status**: Done
- **Goal**: A pull request that changes a skill fails on a HIGH or
  CRITICAL finding that its baseline does not accept
- **Boundary**: `scripts/check-security.sh` (new). It:
  - finds the changed skills against a base, `HEAD^1` by default
  - runs task 3 with `--no-llm` and the skill's
    `evals/security/baseline.yaml` when it exists
  - reads the JSON with `jq` and fails on active HIGH or CRITICAL
    findings. It ignores SkillSpector's exit code
  - fails on a baseline entry whose reason is still "Accepted finding
    (auto-generated baseline)"
  - prints MEDIUM and LOW findings without failing
- **Key files**: `cmd/measure/check.go` (changed skills, `-base`),
  `scripts/check-eval-weights.sh` for style
- **Depends**: 3
- **Done when**:
  - On a copy of `clear-writing` with a change, it fails and names
    the skill, the rule, the file and line, and the local command
  - With those findings in a baseline with written reasons, it passes
  - With an auto-generated reason left in, it fails
  - A branch that changes no skill scans nothing and passes
- **Verify**: the cases above, run by hand on scratch copies

### 5. Accepting a finding
- **Status**: Done
- **Goal**: A maintainer accepts a finding without editing
  fingerprints by hand
- **Boundary**: `mk/dev.mk` target `security-accept`, and the part of
  task 4's script (or a sibling script) that writes the entry
- **Key files**: `skillspector baseline` output format
- **Depends**: 4
- **Done when**:
  - `make security-accept skills/<name> FINDING=<id> REASON="…"`
    adds that one finding to the skill's baseline with the reason.
    The ID is the one task 4 prints
  - Without `REASON`, or with an unknown ID, it fails and writes
    nothing
- **Verify**: accept a finding on a scratch copy, then task 4 passes

### 6. The check in the pull request build
- **Status**: Done
- **Goal**: CI runs task 4 on every pull request
- **Boundary**: `.github/workflows/build.yaml`: a `setup-uv` step
  pinned to a commit SHA, then `scripts/check-security.sh HEAD^1`
  next to the measurement check
- **Key files**: `.github/workflows/build.yaml`, other pinned actions
  there
- **Depends**: 4
- **Done when**: the pull request for this spec runs the step, and it
  scans no skill unless the pull request changes one
- **Verify**: the build of the pull request

### 7. `make security`
- **Status**: Done
- **Goal**: A release records a security file with the LLM verdicts
- **Boundary**: `internal/measurements/` (`Security` type,
  `SecurityDir`, `SecurityFor`), `cmd/measure/` `security` command,
  `mk/dev.mk` target `security`
- **Key files**: `cmd/measure/tokens.go` (no skill = pending
  releases, `AT=`), `cmd/measure/main.go` (`writeFile`), task 3
- **Depends**: 1, 3
- **Done when**:
  - It runs the static scan with the baseline for the score and
    band, then the LLM stage with `SKILLSPECTOR_PROVIDER=claude_cli`
    for the verdicts
  - It writes `skills/<name>/evals/security/<time>.json` with the
    fields the spec lists, and the hash comes from task 1
  - An LLM-only HIGH or CRITICAL finding, a failed scan or a failed
    LLM call stops it and writes nothing
  - With no skill named it scans each pending release. `AT=<tag>`
    scans the tag's files
  - Tests use a fake scanner, as the token tests avoid `claude`
- **Verify**: `go test ./cmd/measure/... ./internal/measurements/...`

### 8. `measure check` requires a security file
- **Status**: Done
- **Goal**: A pending release without a matching security file fails
  the build
- **Boundary**: `cmd/measure/check.go` and its test
- **Key files**: task 1, the quality and token checks there
- **Depends**: 1, 7
- **Done when**:
  - A pending release with no security file fails, naming
    `make security`
  - A security file whose hash does not match the shipped files
    fails. A change under `evals/` does not
- **Verify**: `go test ./cmd/measure/...`

### 9. Security in `versions.json`
- **Status**: Done
- **Goal**: The index carries each version's security result
- **Boundary**: `internal/versionindex/versionindex.go`,
  `cmd/generate-versions/measurements.go` and their tests
- **Key files**: how `TesslScore` and `Tokens` are added
- **Depends**: 7
- **Done when**:
  - Each version gets the fields the spec lists, plus the findings
    for the Benchmarks tab
  - They come from the newest security file for that version. No
    file gives no field
- **Verify**: `go test ./internal/versionindex/...
  ./cmd/generate-versions/...`

### 10. Security on the site
- **Status**: Done
- **Goal**: Users see the band on the card and the findings in the
  Benchmarks tab
- **Boundary**: `cmd/openkata-web/handlers.go`,
  `templates/skills.templ`, `templates/skill_detail.templ`, their
  generated `_templ.go` files and tests
- **Key files**: `skill_detail.templ` (tab condition),
  `handlers.go` (`TesslScore`, `Tokens`)
- **Depends**: 9
- **Done when**:
  - The card shows "Security: Low risk" (or Medium, High, Critical)
    with a tooltip such as "Risk 0/100, SkillSpector 2.14.0"
  - The Benchmarks tab shows when any of the four results exists.
    Its security section lists the findings and the accepted
    findings with reasons. LLM-only findings are marked as not
    counted. With no findings, it says so
  - A skill with no security file shows nothing
- **Verify**: `templ generate ./cmd/openkata-web/templates/ && go
  test ./cmd/openkata-web/...`, then a look at the local site

### 11. Exact `npx` versions
- **Status**: Done
- **Goal**: `check-pins.sh` flags `@latest`, `@next` and ranges
- **Boundary**: `.agents/skills/openkata-review-skill/scripts/check-pins.sh`
- **Key files**: its `NPX_CMD` pattern
- **Depends**: None
- **Done when**: `npx tool@latest` and `npx tool@^1` fail,
  `npx tool@1.2.3` passes, and all 15 skills still pass
- **Verify**: the script on scratch files and on `skills/`

### 12. Docs and skills
- **Status**: Done
- **Goal**: Maintainers know how to run, accept and record the scan,
  and users know what the score means
- **Boundary**: `web/docs/contributing/release-artifact.md`,
  `web/docs/contributing/authoring.md`,
  `web/docs/reference/scoring.md`,
  `.agents/skills/openkata-ryu-release/SKILL.md`,
  `.agents/skills/openkata-review-skill/SKILL.md`
- **Key files**: how they describe `make quality` and `make tokens`
- **Depends**: 4, 5, 7
- **Done when**:
  - The release skill runs `make security` in the step with
    `make quality` and `make tokens`
  - The docs explain the check, accepting a finding, the release
    measurement, and what a static scan does not catch
  - The clear-writing check passes on the changed lines
- **Verify**: `python3 .agents/skills/clear-writing/scripts/check.py
  --changed HEAD <files>`

### 13. Changelog fragment
- **Status**: Done
- **Goal**: The site release notes the security score
- **Boundary**: `.changes/skill-security-scan.md`
- **Key files**: `web/docs/contributing/conventions.md` (fragments)
- **Depends**: 10
- **Done when**: `go run ./cmd/changelog check` passes
- **Verify**: `go run ./cmd/changelog check`

## Progress Log

### 2026-12-18: All tasks built

Main changed under the plan: the pull request build now runs
`make ci`. The check is the `security` check of `scripts/ci.sh`,
and task 6 adds only the `setup-uv` step. Kobo's VMs reach only the
Go proxy, so the check is skipped without `uv` unless `CI` is set.

Changes from the tasks as written:

- Task 4 first counted any file under `skills/<name>/` as a change.
  A new measurement file then set off the check. `measure changed`
  now compares the shipped files and the baseline with the base
- Task 5 accepts a finding as `<rule>:<file>`, every occurrence of
  the rule in that file. A baseline entry holds no line, so one
  occurrence cannot be told from another
- Task 7: the LLM run can drop a static finding's fingerprint. A
  verdict is also matched by rule, file and line, or the finding
  showed up twice
- Task 10: the card shows only the shield, between the quality score
  and the token count, as the user asked. Each finding's file and
  line link to that line in the Files tab, such as
  `#files:references-git-hooks-md:L11`. The page opens the file's
  code and marks the line. The Low
  risk shield uses a brighter green than the site's `--color-green`,
  which looks black at icon size
- Task 12: `authoring.md` is unchanged. The accept steps are on the
  checks page, next to the check

Two real scans with the LLM stage are recorded. commit-conventions
1.4.0, whose tag is not in `main`, scored 0. The measurement check
needs it. clear-writing 1.0.0 scored 48 (MEDIUM), with 3 HIGH
findings for `--no-verify` in `references/git-hooks.md`. The LLM
disagreed with all 5 findings.

A static run on all 15 skills took about 30 seconds. Five skills
have HIGH findings and will fail the check when they next change:
clear-writing, create-skill, git-worktree, github-create-pr and
makefile-conventions.

### 2026-12-18: Scans of every skill, and rules for LLM findings

All 15 skills have a security scan. The scan of github-create-pr
stopped first. The LLM found a HIGH force push in step 6, which the
user says is on purpose. LLM findings have no fingerprint, so `make security-accept`
now takes `LLM=1` and writes a SkillSpector rule for the rule ID and
file. `make security` passes the baseline to the LLM run as well, and
lists a finding the rule accepts with the accepted findings.

A rule is broad. On the next run the LLM reported SQP-2 at other lines
of the same SKILL.md, and the rule accepted those too.
