---
title: Security scanning
description: How each skill is scanned for security problems with SkillSpector, how a finding is accepted, what the risk on the site means, and what the scan cannot tell you.
order: 7
---

# Security scanning

[SkillSpector](https://github.com/NVIDIA/SkillSpector) is NVIDIA's open
source scanner for agent skills. It looks for things like hidden
instructions, commands that send data away and code that runs
downloads. We run it on each skill in pull requests and at each
release, and the site shows its result. It runs on our machines and in
the pull request build. Nothing a user installs depends on it.

## What it scans

The scan reads only the files a user installs with the skill. That is
every file but `evals/`, `.tessl-plugin/` and the files kept for
maintainers: `CHANGELOG.md`, `RATIONALE.md`, `tile.json`,
`.tesslignore` and `references/ACKNOWLEDGMENTS.md`. The eval fixtures
hold files that look risky on purpose, so they are never scanned.

`scripts/skillspector.sh` copies those files to a temporary folder and
runs SkillSpector on the copy with `uv`. It is the only place that
names the SkillSpector version. It also sets a date: uv takes no
package uploaded after it. SkillSpector's dependencies then resolve
the same way on every run.

## The two stages

A scan has two stages:

- **The static rules** match patterns in the files. They give the same
  answer on every run.
- **The LLM stage** asks an LLM to review each finding of the rules,
  and to report problems of its own. We run it through the Claude
  login of whoever runs the scan.

The **risk** from 0 to 100, where 0 is best, comes from the static
rules only. Findings a maintainer accepted do not count. The LLM's
verdict on each finding is recorded and shown. It does not change the
risk, because an LLM may answer differently on the next run.

A finding only the LLM reports does not count toward the risk either.
A HIGH or CRITICAL one stops the scan with no result, so that a person
looks at it. They fix the skill or accept the finding, and scan again.

## In a pull request

`make ci` runs the `security` check, as
[checks](../contributing/checks.md#security) describes. It scans each
skill whose installed files or baseline changed since the base, with
the static rules only. A new measurement under `evals/` does not count
as a change. The check fails on:

- a HIGH or CRITICAL finding that the skill's baseline does not accept
- a baseline entry that still has SkillSpector's generated reason
- a scan that did not finish

MEDIUM and LOW findings are printed and pass. Without `uv`, the check
is skipped on your machine. The pull request build always runs it.

## At a release

`make security skills/<name>` runs both stages and writes
`skills/<name>/evals/security/<time>.json`, which goes into the
release commit. A scan takes about a minute. It then rebuilds the
local site index, so `make dev` shows the result. With no skill, it
scans each skill whose version has no scan of its files yet, a tagged
version at its tag. `AT=<tag>` scans the
files of a released version.

The file records the risk, the band and each finding with the LLM's
verdict. It lists the findings only the LLM reported, and the
accepted findings with their reasons. It also holds a hash of the scanned files. The
pull request build fails when a release has no scan, or when its
installed files changed after the scan.

## Accepting a finding

Some findings are safe. A guide that tells people how to skip a git
hook matches a rule about tool misuse, but the agent runs nothing. A
maintainer accepts such a finding with a reason:

```bash
make security-accept skills/clear-writing \
  FINDING=TM1:references/git-hooks.md \
  REASON="The guide tells people how to skip the hook; the agent runs nothing."
```

This adds the finding to `skills/<name>/evals/security/baseline.yaml`,
which never ships. Commit it. Every entry has a reason written by a
person. The target writes the entry, so no one edits it by hand.
Only a maintainer accepts a finding, never an agent on its own.

A static finding is accepted by its **fingerprint**. A fingerprint
covers the whole file and the SkillSpector version, so any edit to
that file brings the finding back. Accept it again if it is still
safe.

A finding only the LLM reports has no fingerprint. Add `LLM=1` to
accept it with a **rule**, which matches the rule ID and the file
whatever the line. A rule never reopens, and it also accepts later
findings of that rule in that file. Use one only when all of them
would be safe. The target refuses a rule for a static finding.

## Upgrading SkillSpector

Change `SKILLSPECTOR_VERSION` and the date in
`scripts/skillspector.sh` together. Fingerprints change with the
version, so every accepted static finding comes back. The target refuses to add to a
baseline made with another version. Delete each baseline, review its
findings again, and accept the safe ones again with
`make security-accept`.

## On the site

The skills list shows a shield in the band's color: green for LOW,
yellow for MEDIUM, and red for HIGH and CRITICAL.
[How we score skills](scoring.md#security-scan) gives the bands.
Hovering over the shield shows the risk and the SkillSpector version.

The Benchmarks tab of a skill's page lists each finding with its
severity, rule, file and line, SkillSpector's explanation and the
LLM's verdict. The file and line link to that line in the Files tab.
It also lists the findings only the LLM reported, and the accepted
findings with their reasons. The site shows a scan only for the latest
version of a skill.

## What it cannot tell you

A low risk means the scan found no known problem. It does not prove
that a skill is safe. In published tests, scanners missed most
attacks hidden in plain text, so read a skill before you trust it.

The scan has limits of its own:

- **Coverage notes count as findings.** Sometimes the static parser
  cannot fully check part of a file. SkillSpector then reports a HIGH
  finding on each line that links to that file: "Referenced artifact
  was not completely inspected". The LLM does not review these. They raise
  the risk of makefile-conventions.
- **The LLM varies.** The same skill can get other verdicts, and other
  LLM-only findings, on the next run.
- **A rule matches more than you reviewed.** On a later run, the LLM
  may report the same rule at other lines of the file, and the rule
  accepts those too.
