---
status: Draft
depth: Standard
---

# Skill Frontmatter

## Story

As the maintainer, I want to know which Agent Skills fields our
skills should use and how to check them. Then every published skill
follows the specification and tells agents and people all it can.

## Background

The [Agent Skills specification](https://agentskills.io/specification)
defines these frontmatter fields:

| Field | Required | Constraints |
|---|---|---|
| `name` | Yes | 1–64 characters: lowercase letters, numbers and hyphens. No hyphen at the start or end, no `--`. Must match the folder name. |
| `description` | Yes | 1–1024 characters. Says what the skill does and when to use it. |
| `license` | No | A license name or a bundled license file. Keep it short. |
| `compatibility` | No | 1–500 characters. Environment needs: product, system packages, network access. Most skills do not need it. |
| `metadata` | No | A map from string keys to string values. Keys should be unique enough not to clash. |
| `allowed-tools` | No | Space-separated pre-approved tools, such as `Bash(git:*) Read`. Experimental: support varies between agents. |

The specification points to `skills-ref validate ./my-skill` as the
reference validator.

What the repo has today:

- All 14 skills in `skills/` use only `name`, `description`,
  `metadata.version` and `metadata.tags`.
- The repo license is MIT.
- `cmd/generate-versions` reads frontmatter line by line, not as
  YAML, and knows only `description` and `tags`.
- The templates in `create-skill` and `openkata-skill-conventions`
  decide which fields new skills get.
- Spec `0021-quality-lint` (Draft) plans a static lint that also
  checks frontmatter.

## Decisions

These were confirmed with the user on 2026-12-06.

- **Skills list their technical dependencies in `compatibility`.**
  A skill that runs anything beyond the agent's own file and shell
  tools names it there: commands, runtimes, browsers and network
  access. Optional tools are marked as optional. Text-only skills
  leave the field out.
- **The requirement is OpenKata's own.** The local
  `openkata-skill-conventions` skill states it, and
  `openkata-review-skill` checks it. The published `create-skill`
  does not require the field, since other repos have their own
  conventions.
- **The site shows it for every skill.** `cmd/generate-versions`
  reads `compatibility` into `versions.json`, and each skill page
  displays it. A skill without the field shows that it needs no
  tools.
- **First candidates**, to confirm skill by skill:

  | Skill | Dependencies |
  |---|---|
  | web-performance-audit | bash, curl, Node.js with npx, Chrome or Chromium for Lighthouse, network access to npm and the app; git optional |
  | clear-writing | python3; git for `--changed` and the hooks |
  | github-create-pr | gh, git |
  | commit-conventions, git-worktree, spec-workflow | git |

- **Versions are pinned.** Confirmed on 2026-12-07, and already in
  effect: `openkata-skill-conventions` states it, and
  `openkata-review-skill` checks it with `scripts/check-pins.sh`. A
  tool run by `npx` names an exact version, and eval fixtures list
  exact dependency versions. `compatibility` can then name the tool
  with the version the skill was tested with.

## Requirements

This spec starts as an investigation. Its first result is a set of
decisions, written back into this spec, before any skill changes.

### Investigation

- Check every skill against each rule of the specification, and
  list what fails.
- For each optional field, decide whether OpenKata uses it, and
  for which skills:
  - `license`
  - `compatibility`: which skills have real environment needs
  - `metadata` keys beyond `version` and `tags`, such as `author`
  - `allowed-tools`: whether an experimental, agent-specific field
    fits skills that must be platform-agnostic
- Decide how skills are checked against the specification: a Go
  test, `skills-ref validate` in CI, or both. Decide how this
  relates to spec `0021-quality-lint`.
- Decide whether the site, the MCP server or `versions.json` show
  any new field.
- Decide how the change is released: a patch version and tag for
  each changed skill, or none until each skill's next release.
- Decide whether rules (`RULE.md`) and profiles are in scope.

### Changes (to be fixed by the investigation)

- Every skill passes the chosen check.
- The skill templates and conventions describe the chosen fields,
  so new skills get them.
- The check runs in CI and fails the build when a skill breaks the
  specification.
- Every skill with technical dependencies declares them in
  `compatibility`, and its page on the site shows them.

## Out of Scope

- Rewriting skill bodies or descriptions, except where a check
  fails.
- Fields that the Agent Skills specification does not define.

## Rejected Approaches

- None yet.

## Open Questions

- Whether to adopt `license`, `allowed-tools` or more `metadata`
  keys, and for which skills.
- Go test, `skills-ref validate`, or both, and whether this spec
  absorbs `0021-quality-lint` or builds on it.
- Whether the MCP server returns `compatibility`, and whether other
  new fields appear on the site, in the MCP server or in
  `versions.json`.
- Whether every changed skill gets a version bump and tag.
- Whether rules and profiles are in scope.
