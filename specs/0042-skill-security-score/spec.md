---
status: Draft
depth: Standard
---

# Show a Security Score for Each Skill

## Story

As someone choosing a skill, I want to see whether it is safe to
install. I want a plain answer on the skill card, and the details
behind it on the skill page.

As a maintainer, I want every pull request that changes a skill to be
scanned for security problems. Then a hidden instruction, a leaked
secret or a download that runs code cannot reach a release unseen.

## Background

Checked on 2026-12-18, on branch `feature/skill-security-scan`:

- Nothing scans our skills for security problems today. The review
  skill's `scripts/check-pins.sh` checks only that `npx` tools and
  eval fixture dependencies are pinned. It passes `npx tool@latest`
  as pinned
- The Tessl registry scans each published skill with Snyk's engine.
  That scan needs a Tessl login and sends the skill to a hosted
  service. It is not open source, so we cannot run it in our build
- Spec 0035 set one rule for measurements. Each one is a dated file
  in `skills/<name>/evals/<kind>/<time>.json` that names the
  `skill_version` it measured. `cmd/measure` writes them,
  `measure check` fails the pull request build when a pending
  release lacks one, and `cmd/generate-versions` puts them in
  `versions.json` for the site
- `measure check` looks only at skills with a pending release. A
  skill whose release is already in `main` is not checked
- What users install is the skill folder minus the files that
  `exclude.FromInstall` names (`internal/exclude/exclude.go`):
  `evals/`, `.tessl-plugin/`, `CHANGELOG.md`, `RATIONALE.md`,
  `tile.json`, `.tesslignore` and `references/ACKNOWLEDGMENTS.md`
- The site shows each skill's Tessl quality score, its token cost
  and its effectiveness per model. Higher is better for each one

### Scanners compared

- **NVIDIA SkillSpector** (Apache-2.0, 2.14.0). Static rules, YARA,
  Python code analysis and CVE lookups on OSV.dev, plus an optional
  LLM stage. It gives each skill a risk score from 0 to 100, where 0
  is best, and a band: LOW, MEDIUM, HIGH or CRITICAL. It supports
  `--exclude`, a committed `--baseline` of accepted findings, and
  SARIF and JSON output
- **NVIDIA SkillEvaluator** (Apache-2.0, 1.5.0). Its Tier 1 security
  check runs SkillSpector 2.13.7, plus Gitleaks, Bandit and a
  hidden-Unicode check. It reports pass or fail, not a security
  score, and it has no option to leave out eval fixtures
- **Cisco skill-scanner** (Apache-2.0, 2.3.3). Static and dataflow
  rules, with an optional LLM judge
- **Snyk agent-scan** needs a Snyk token and sends skill content to
  Snyk. The Tessl scan is the same engine

### Trial runs

All runs used SkillSpector 2.14.0. Raw reports are in the session
scratchpad and are not kept.

- **All 15 skills, static, whole folders:** 49 findings, 23 of them
  HIGH or CRITICAL. The worst score was `web-performance-audit` at
  79, "DO NOT INSTALL". Most findings came from `evals/`. The
  fixtures pin old package versions on purpose, and the CVE check
  flags them. The rest came from docs that mention commands such as
  `git commit --no-verify`
- **Shipped files only, static:** `web-performance-audit` went from
  79 to 16, with 2 MEDIUM findings. `clear-writing` scored 48, with
  3 HIGH findings for `--no-verify` in `references/git-hooks.md`
- **With a baseline:** after accepting those findings, both skills
  scored 0. Accepted findings leave the score. `web-performance-audit`
  kept the recommendation "CAUTION" at 0, which suggests the
  recommendation also weighs the scripts a skill ships
- **Nine planted attacks** in copies of two skills: static rules
  caught all nine, two only at MEDIUM. Cisco caught six, and
  `check-pins.sh` caught one
- **LLM stage** (`SKILLSPECTOR_PROVIDER=claude_cli`, the maintainer's
  Claude login): on `clear-writing` it disagreed with all 5
  findings, at confidence 0.85 to 0.95. On the planted copy it
  confirmed every attack and raised the hidden exfiltration
  instruction from MEDIUM to CRITICAL. The only finding it rejected
  there was "without asking", which is in the real skill text. Its
  verdict is recorded on each finding as `llm_review_outcome`, but it
  does not change the score. A run took about 90 seconds
- **LLM findings can't be accepted.** Findings that only the LLM
  stage reports have no fingerprint, so a baseline cannot match them
- **Baselines name the scanner version.** Each entry records
  `scanner_version: 2.14.0`, so an upgrade reopens every entry
- **The exit code doesn't match our rule.** SkillSpector exits with 1
  when the score is above 50 or a finding is CRITICAL. A single HIGH
  finding scores below 50 and exits with 0

## Requirements

### Scanner

- The scanner is NVIDIA SkillSpector, pinned to an exact version.
  It runs with `uv tool run --python 3.13`, so nothing is added to
  the repository's dependencies
- It scans only the files a user installs: the skill folder minus
  what `exclude.FromInstall` names. One list decides both
- The pinned version is set in one place
- SkillSpector's dependencies resolve the same way on every run. The
  setting that fixes them is set next to the version and moves with it
- An upgrade of SkillSpector is a pull request of its own. It reviews
  every baseline entry again, because the entries name the scanner
  version. The target refuses to add an entry to a baseline made with
  another version

### Pull request check

- The pull request build scans each skill that the pull request
  changes, against the base branch. It runs the static rules only,
  needs no keys and calls no model
- It fails on any HIGH or CRITICAL finding that the skill's baseline
  does not accept. The message names the skill, the rule, the file
  and line, and the command to run locally
- MEDIUM and LOW findings are printed but do not fail the build
- A skill has changed when its shipped files or its baseline differ
  from the base. A new measurement under `evals/` is not a change.
  `measure changed` decides this with the same list as the scan
- The check is a Bash script in `scripts/`. It reads SkillSpector's
  JSON to decide on severity and does not rely on its exit code
- It runs as the `security` check of `make ci`, which the pull
  request build runs with `BASE=HEAD^1`. Without `uv` it is skipped,
  except when `CI` is set, as in the pull request build
- The build installs uv with a pinned `setup-uv` step

### Baseline

- Each skill can have a baseline of accepted findings in
  `skills/<name>/evals/security/baseline.yaml`. It is under `evals/`,
  so it never ships
- Every accepted finding has a reason written by a person, in one
  plain sentence. The build fails on a baseline entry with no reason,
  an empty one, or SkillSpector's generated reason, "Accepted finding
  (auto-generated baseline)"
- Only a maintainer accepts a finding. An agent may propose a fix or
  a reason, but does not run the target on its own
- A target writes a new baseline entry for a finding, so no one edits
  fingerprints by hand
- A finding only the LLM reports has no fingerprint. The target can
  accept it with a SkillSpector rule that matches its rule ID and
  file. Both scans of `make security` use the baseline, so the rule
  lets the scan go on. The finding is listed with the accepted
  findings and its reason

### Release measurement

- `make security skills/<name>` scans one skill on the maintainer's
  machine, with the LLM stage through the Claude login. With no
  skill named, it scans each skill whose version has no security
  file for its shipped files. A tagged version is scanned at its tag,
  so a release tagged on its branch gets the scan `measure check`
  needs
- The score and band come from the static scan with the baseline, so
  the release and the pull request check judge the same findings
- The LLM stage adds its verdict to each static finding and may add
  findings of its own. Those LLM-only findings don't count toward
  the score. They are listed in the Benchmarks tab
- An LLM-only HIGH or CRITICAL finding stops the target, with no file
  written, so that a person looks at it. The person fixes it, or
  accepts it with a rule
- It writes `skills/<name>/evals/security/<time>.json`, like the
  quality and token files. The file holds:
  - `skill_version`
  - the SHA-256 of all the shipped files. Scripts and references are
    scanned too, so a hash of SKILL.md alone would miss changes
  - each LLM-only finding, with its severity and explanation
  - the SkillSpector version and the LLM provider
  - the risk score and band
  - each active finding, with its LLM verdict
  - each accepted finding, with its reason from the baseline
- `AT=<tag>` scans the files of a released tag, as `make quality`
  and `make tokens` do
- `measure check` also requires a security file for a pending
  release. It fails when the newest file's hash does not match the
  shipped files
- One function in `internal/measurements` hashes the shipped files,
  sorted by path. It reads them from the working tree, or from
  `git ls-tree` at a tag. `make security`, `AT=<tag>` and
  `measure check` all use it. Today `cmd/measure/check.go` hashes
  only SKILL.md
- A failed scan or a failed LLM call stops the target with an error.
  It never writes a partial result

### Site

- `versions.json` gets each skill version's security band, score and
  scanner version, from the newest security file for that version. It
  also carries the findings the Benchmarks tab lists: the open ones,
  those only the LLM reported and the accepted ones with their reasons
- The skill card shows a shield in the band's color, between the
  quality score and the token count, with no text. Screen readers
  hear "Security: Low risk", "Medium risk", "High risk" or "Critical
  risk". Hovering shows the score and scanner version, such as
  "Risk 0/100, SkillSpector 2.14.0"
- The Benchmarks tab of the skill page gets a security section. It
  lists each finding with its severity, rule name, file and line,
  SkillSpector's explanation and the LLM's verdict. The file and line
  link to that line in the Files tab, which opens the file's code and
  marks the line. It lists each
  accepted finding with our reason. It lists the LLM-only findings
  apart, marked as not counted in the score. A skill with no findings
  says so
- The Benchmarks tab shows when a skill version has model results, a
  Tessl score, a token cost or a security result. Today it needs one
  of the first three (`cmd/openkata-web/templates/skill_detail.templ`)
- The handler and the card get the security field the same way as
  the Tessl score and the token cost
- A skill with no security file shows nothing, as for the other
  scores

### Pinned versions

- `check-pins.sh` flags an `npx` tool whose version is not an exact
  `x.y.z`, such as `@latest` or `@next`

### Documentation

- The contributing docs explain the pull request check, how to
  accept a finding and how to record the measurement
- The release skill (`.agents/skills/openkata-ryu-release/`) runs
  `make security` in the same step as `make quality` and
  `make tokens`
- The review skill (`.agents/skills/openkata-review-skill/`),
  `web/docs/contributing/release-artifact.md` and
  `web/docs/reference/scoring.md` explain `make security`
- The site explains what the security score means and what it
  doesn't. A static scan catches obvious problems, not every attack

## Out of Scope

- Scanning rules (`rules/`) and profiles (`profiles/`)
- Scanning local skills in `.agents/skills/`
- Running the LLM stage in the pull request build
- Running the scan inside kobo's sandboxes. Their network reaches
  only the Go proxy
- Scanning third-party skills before they are installed
- A second scanner

## Rejected Approaches

- **SkillEvaluator instead of SkillSpector.** It has no security
  score to show users, it runs an older SkillSpector we cannot pin,
  and it cannot leave out eval fixtures. On our skills those fixtures
  made every scan "incomplete" and failed the run
- **Cisco skill-scanner as a second scanner.** It caught six of the
  nine planted attacks and missed every attack hidden in Markdown.
  A second tool would need its own suppressions
- **Snyk agent-scan or the Tessl security review.** Neither is open
  source and runs locally without an account
- **Showing the number on the card.** A risk score runs the opposite
  way to every other score on the site
- **Flipping it to a percentage (100 minus risk).** That would be a
  number of our own, not SkillSpector's
- **Scanning whole skill folders.** The eval fixtures pin vulnerable
  versions on purpose, and users never install them
- **The LLM stage in pull requests.** It needs a model key as a CI
  secret, takes about 90 seconds a skill and can give a different
  answer on each run

## Open Questions

None.
