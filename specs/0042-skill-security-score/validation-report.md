# Validation: Show a Security Score for Each Skill

Checked against `spec.md` alone, on branch
`feature/skill-security-scan` (HEAD `3cc7865`), with the diff
against `main`. The Go tests pass:
`go test ./cmd/measure/ ./internal/... ./cmd/generate-versions/
./cmd/openkata-web/...`. `measure check -base <merge-base>` passes,
and `measure changed <merge-base>` prints only `github-create-pr`.
`check-pins.sh` was run on a scratch folder. No scan, LLM or
`tessl` command was run.

**Verdict:** 32 of 35 requirements met, 3 partly met, none failed.

## Requirements Check

### Scanner

- [x] SkillSpector pinned to an exact version, run with
  `uv tool run --python 3.13`, nothing added to the repository's
  dependencies — `scripts/skillspector.sh:15`,
  `scripts/skillspector.sh:56-60`
- [x] Scans only the installed files, with one list —
  `measurements.Shipped` drops what `exclude.FromInstall` names
  (`internal/measurements/shipped.go:28-48`, `:62`).
  `measure shipped` copies those files for the scan
  (`cmd/measure/shipped.go:68-95`), and `measure changed` and the
  hash use the same function
- [x] The pinned version is set in one place —
  `SKILLSPECTOR_VERSION` in `scripts/skillspector.sh:15` is the only
  place outside tests and docs. The recorded version is read from the
  report (`cmd/measure/security.go:609`)
- [x] An upgrade is a pull request of its own that reviews every
  entry again — a process rule. The docs state it
  (`web/docs/contributing/checks.md`, "A baseline names the
  SkillSpector version";
  `web/docs/reference/security.md`, "Upgrading SkillSpector"), and
  `scripts/security-accept.sh:106-111` refuses to add to a baseline
  made with another version

### Pull request check

- [x] Scans each changed skill against the base, static rules only,
  no keys, no model — `scripts/check-security.sh:39,52`
  (`--no-llm`); `scripts/ci.sh:129` passes the merge base
- [x] Fails on an unaccepted HIGH or CRITICAL finding. The message
  names the skill, the rule, the file and line, and the local
  command — `scripts/check-security.sh:61-80` lists each issue as
  `SEVERITY rule:file line N`, then the `make security-accept`
  command. `:104-108` prints `scripts/check-security.sh <base>`
- [x] MEDIUM and LOW are printed and do not fail —
  `scripts/check-security.sh:61-66` prints all issues, and `:68-72`
  blocks only on HIGH and CRITICAL
- [x] A skill has changed when its shipped files or baseline differ.
  A new measurement is not a change — `cmd/measure/shipped.go:126-159`.
  `TestChanged` (`cmd/measure/shipped_test.go:235-267`) covers a new
  measurement, a new baseline and a new skill
- [x] A Bash script in `scripts/` that reads the JSON and not the
  exit code — `scripts/check-security.sh`. Exit 1 is ignored, and
  `execution_successful` is read (`:52-59`)
- [x] Runs as the `security` check of `make ci`, which the build runs
  with `BASE=HEAD^1`. Skipped without `uv` unless `CI` is set —
  `scripts/ci.sh:16,121-130`; `.github/workflows/build.yaml:43`
- [x] The build installs uv with a pinned `setup-uv` step —
  `.github/workflows/build.yaml:128-130` in the diff: the action is
  pinned to a commit SHA and uv to `0.13.16`. That the SHA is
  v10.4.2 was not checked

### Baseline

- [x] The baseline lives in
  `skills/<name>/evals/security/baseline.yaml`, under `evals/`, so it
  never ships — `scripts/security-accept.sh:89`;
  `exclude.FromInstall` drops `evals/`
- [~] Every accepted finding has a reason written by a person, in
  one plain sentence. The build fails on the generated reason —
  PARTLY MET. The build fails on the generated reason
  (`scripts/check-security.sh:42-47`), and the target refuses an
  empty or generated reason (`scripts/security-accept.sh:83-86`).
  Nothing checks for one sentence. A hand-edited entry with no
  `reason` passes the build. See Issues
- [x] A target writes the entry, so no one edits fingerprints —
  `make security-accept` (`mk/dev.mk`, `security-accept`) runs
  `scripts/security-accept.sh`, which copies fingerprints from
  `skillspector baseline` (`:122-147`)
- [x] An LLM-only finding is accepted with a rule on rule ID and
  file. Both scans use the baseline, the scan goes on, and the
  finding is listed as accepted with its reason —
  `scripts/security-accept.sh:47-68` (`--llm`);
  `cmd/measure/security.go:754-760` passes `--baseline` to both
  runs; `:651-659` lists `llm.Suppressed` as accepted with
  `suppression_reason`. Covered by
  `TestSecurityLLMFindingAcceptedByRule`

### Release measurement

- [~] `make security skills/<name>` scans one skill with the LLM
  through the Claude login. With no skill, it scans each skill with
  a pending release — PARTLY MET. The named-skill path is met
  (`mk/dev.mk`, `security`; `cmd/measure/security.go:465,750`). With
  no skill, `unscanned` skips any version that has a tag
  (`cmd/measure/security.go:563`). `measure check` also counts a
  version as pending when its tag is not in the base yet
  (`cmd/measure/check.go:18-21`). A release tagged on its branch
  before the merge is pending but is not scanned by `make security`
  with no skill
- [x] Score and band come from the static scan with the baseline —
  `cmd/measure/security.go:611-612`; `TestSecurity` checks the static
  16 LOW against an LLM report of 30 MEDIUM
- [x] The LLM adds a verdict to each static finding. LLM-only
  findings don't count and are listed in the Benchmarks tab —
  `cmd/measure/security.go:617-649`;
  `cmd/openkata-web/templates/skill_detail.templ` (`SkillSecurity`,
  "Found only by the LLM")
- [x] An LLM-only HIGH or CRITICAL finding stops the target with no
  file written — `cmd/measure/security.go:636-642`.
  `TestSecurityStops` covers HIGH and CRITICAL and checks that no
  file was written
- [x] Writes `skills/<name>/evals/security/<time>.json` with every
  listed field: `skill_version`, `shipped_sha256`, LLM-only findings
  with severity and explanation, `scanner_version` and
  `llm_provider`, `score` and `band`, findings with `llm_verdict`,
  accepted findings with `reason` —
  `internal/measurements/measurements.go:54-89`;
  `cmd/measure/security.go:503,605-659`
- [x] `AT=<tag>` scans a released tag's files — `mk/dev.mk`
  (`$(if $(AT),-at $(AT))`); `cmd/measure/security.go:520,743-745`;
  `TestSecurityAtTag`
- [x] `measure check` requires a security file for a pending release
  and fails on a stale hash — `cmd/measure/check.go:95-108`;
  `TestCheckPendingRelease` covers a new script (stale) and an eval
  fixture (not stale)
- [x] One function in `internal/measurements` hashes the shipped
  files, sorted by path, from the working tree or `git ls-tree` at a
  tag, used by all three — `Shipped` and `ShippedHash`
  (`internal/measurements/shipped.go`). `EvalFiles` sorts
  (`internal/measurements/evals.go:64`) and `shippedAt` sorts
  (`shipped.go:59`). Used through `shippedHash` in
  `cmd/measure/security.go:580-586` and `cmd/measure/check.go:100`
- [x] A failed scan or LLM call stops with an error and writes no
  partial result — `cmd/measure/security.go:596-603,764-783` (exit
  above 1, missing report, `execution_successful` false,
  `llm_available` false); `TestSecurityStops`

### Site

- [~] `versions.json` gets the band, score, scanner version and the
  number of accepted findings from the newest file for the version —
  PARTLY MET. Band, score and scanner version are there
  (`internal/versionindex/versionindex.go:33-64`;
  `cmd/generate-versions/measurements.go:28-37`). The accepted
  findings are there as a list (`accepted_findings`), not as a
  number. The count can be derived, but no field holds it, and
  `omitempty` drops the list when it is empty
- [x] The card shows a band-colored shield between the quality score
  and the token count, with no text. Screen readers hear
  "Security: Low risk" and the others. The tooltip reads "Risk
  0/100, SkillSpector 2.14.0" —
  `cmd/openkata-web/templates/skills.templ:41-47`;
  `helpers.go` (`SecurityBandLabel`, `SecurityBandClass`,
  `SecurityTitle`); `web/static/css/style.css` (green, yellow, red);
  `TestSkillsListScores`
- [x] The Benchmarks tab gets a security section with severity, rule
  name, file and line, explanation and LLM verdict. File and line
  link to the line in the Files tab, which opens the code view and
  marks the line. Accepted findings come with the reason, and
  LLM-only findings are listed apart as not counted. A skill with no
  findings says so — `skill_detail.templ` (`SkillSecurity`,
  `securityTable`); `helpers.go` (`SecurityFindingURL`);
  `web/static/js/detail.js` (`openFromHash`, `showLine`);
  `TestSkillDetailSecurity`. "The scan found nothing." shows only
  when all three lists are empty. A skill with accepted findings and
  no active ones gets no such line
- [x] The Benchmarks tab shows for a security result alone —
  `HasBenchmarksTab` in `helpers.go`, used by `SkillTabs` and the
  template; covered by the test "a security scan alone shows the
  Benchmarks tab"
- [x] The handler and the card get the field as for the Tessl score
  and tokens — `cmd/openkata-web/handlers.go:407,607` (`securityScan`)
- [x] No security file shows nothing — `skills.templ:41`
  (`if s.Security != nil`); `securityScan(nil)` returns nil; the test
  "no scan, no tab"

### Pinned versions

- [x] `check-pins.sh` flags an `npx` tool whose version is not an
  exact `x.y.z` —
  `.agents/skills/openkata-review-skill/scripts/check-pins.sh:36-57,66`.
  On a scratch file it flagged `@latest`, `@next`, `@^1`, `@1.2` and
  `"pkg@latest"`. It passed `@1.2.3`, `@1.2.3-beta.1` and
  `"pkg@2.0.0"`

### Documentation

- [x] The contributing docs explain the PR check, how to accept and
  how to record — `web/docs/contributing/checks.md` ("security"),
  `web/docs/contributing/release-artifact.md` step 6
- [x] The release skill runs `make security` with `make quality` and
  `make tokens` — `.agents/skills/openkata-ryu-release/SKILL.md`
  step 6
- [x] The review skill, `release-artifact.md` and `scoring.md`
  explain `make security` —
  `.agents/skills/openkata-review-skill/SKILL.md:45-49` (brief: it
  names `make security` as what records the full scan);
  `release-artifact.md` step 6; `scoring.md` "Security scan"
- [x] The site explains what the score means and what it doesn't —
  `web/docs/reference/security.md` ("What it cannot tell you"); the
  closing note of the Benchmarks section in `skill_detail.templ`

## Out of Scope Verified

- Rules and profiles are not scanned: `printChanged` and
  `unscanned` glob only `skills/*/SKILL.md`
- Local skills in `.agents/skills/` are not scanned
- No LLM stage in the PR build: `check-security.sh` always passes
  `--no-llm`
- Kobo's sandboxes skip the check without `uv` (`scripts/ci.sh:121`)
- Third-party skills are not scanned
- No second scanner was added

## Issues Found

- **No-skill `make security` skips releases tagged on their
  branch.** `unscanned` (`cmd/measure/security.go:563`) skips any
  tagged version. `measure check` (`cmd/measure/check.go:18-21`)
  still treats such a version as pending until its tag is in the
  base. So `make security` with no skill can say "Every pending
  release has a security scan." while `measure check` fails for that
  skill. `web/docs/reference/security.md` describes the code ("each
  skill whose version has no tag yet"), not the spec
- **`versions.json` has no count of accepted findings.** It carries
  the list, so the count can be derived, but the spec names a number
- **A baseline entry with no reason passes the build.**
  `check-security.sh` checks only for the generated reason. Yet
  `web/docs/contributing/checks.md` says the check fails "on a
  baseline entry with no reason", which the code does not do
- **A rule's reason goes to every finding it matches.** In
  `skills/github-create-pr/evals/security/2026-12-18T101841.json`, a
  LOW SQP-2 finding at line 45 about "fix before pushing" carries the
  force-push reason. The spec allows a rule that matches the rule ID
  and file, so this is within the spec. The site still shows a reason
  that does not fit that finding
- **"Says so" only when all lists are empty.** A skill with accepted
  or LLM-only findings and no active ones shows no line that says
  there are no active findings. The spec may mean this. Check
  whether it does
- **Scan time differs between docs.** `release-artifact.md` says
  "about 90 seconds" and `security.md` says "about a minute"

## Beyond the Spec

None of these changes is covered by a requirement, and none was
checked.

- **github-create-pr v1.1.1 release.** Edits `SKILL.md` and
  `CHANGELOG.md`, rewrites `evals/scenario-0/criteria.json`, and adds
  the quality, token, eval-result and two security files and a
  baseline. Suggest: **Split out** into its own release pull request.
  The security baseline for it can stay with that release
- **Security files for released versions of the other 14 skills.**
  Only a new release needs a scan under the spec, so this is a
  backfill. Suggest: **Accept**. The changelog fragment covers the
  shields these files put on the site
- **`--exclude-newer` date pin in `scripts/skillspector.sh`.**
  SkillSpector's dependencies resolve only to packages uploaded
  before a set date. Suggest: **Add to the spec**: "SkillSpector's
  dependencies resolve the same way on every run, and the setting
  that fixes them moves with the version"
- **Full findings in `versions.json`.** The index carries each
  finding, LLM-only finding and accepted finding, with its
  explanation and verdict, so the Benchmarks tab can list them.
  Suggest: **Add to the spec**: "`versions.json` carries the findings
  the Benchmarks tab lists"
- **Only a person accepts a finding.** The review skill tells the
  agent to fix a HIGH or CRITICAL finding or explain it, and says
  only the user accepts. `security.md` says the same. Suggest:
  **Add to the spec**: "Only a maintainer accepts a finding. An
  agent proposes a fix or a reason"
- **`security-accept.sh` safeguards.** It refuses `LLM=1` for a
  static finding, refuses to add to a baseline made with another
  SkillSpector version, and writes a header on a new baseline.
  Suggest: **Add to the spec** for the version refusal, since it
  enforces the upgrade requirement. **Accept** the rest
- **`make security` refuses a tagged version whose shipped files
  changed** (`securitySkill`, `cmd/measure/security.go:515-541`).
  This mirrors `make quality` and `make tokens`. Suggest: **Accept**
- **`make security` rebuilds the local site index** (`mk/dev.mk`).
  Suggest: **Accept**
- **`llm_confidence` and `category` recorded per finding**, and the
  "Unsure" and "Not reviewed" verdict labels. Suggest: **Accept**
- **Link to the SkillSpector project page** in the Benchmarks
  section (`ScannerURL`). Suggest: **Accept**
- **Refactor in `cmd/measure`**: `skillName`, `skillTag`, and
  `changedSinceTagError.what`. Suggest: **Accept**
- **`web/docs/reference/versioning.md` order moved from 7 to 8**,
  to make room for the new page. Suggest: **Accept**
- **`make-ci.svg` and the `checks.md` sample** now list ten checks.
  Suggest: **Accept**

## Resolution

The user decided on each issue and each change beyond the spec on
2026-12-18. The builder then made these changes:

- **`make security` with no skill:** fixed in the code. It now scans
  each skill version with no scan of its files, a tagged version at
  its tag. `TestSecurityAllScansTaggedRelease` covers a release
  tagged on its branch. The spec and `security.md` say the same
- **A count of accepted findings:** the spec now asks for the
  findings the Benchmarks tab lists, accepted ones included
- **Reasons on accepted findings:** `check-security.sh` now fails on
  an entry with no reason or an empty one, as `checks.md` says. The
  spec says so. One plain sentence stays a rule for people
- **A rule's reason on every finding it matches:** accepted, as the
  limit `security.md` names
- **"The scan found nothing.":** accepted as built
- **Scan time:** both docs now say about a minute
- **The github-create-pr v1.1.1 release:** kept on this branch. It is
  tagged, and it was the first finding accepted with a rule
- **Added to the spec:** the date that fixes SkillSpector's
  dependencies, the findings in `versions.json`, that only a
  maintainer accepts a finding, and that the target refuses a
  baseline made with another SkillSpector version
- **Everything else beyond the spec:** accepted
