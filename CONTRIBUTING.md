# Contributing to Open Kata

## Types of contributions

| Artifact | Location | Scope |
|----------|----------|-------|
| Distributable skill | `skills/<name>/` | Portable, platform-agnostic |
| Distributable rule | `rules/<name>/` | Portable, platform-agnostic |
| Distributable profile | `profiles/<name>/` | Portable, platform-agnostic |
| Local skill | `.agents/skills/<name>/` | Repo-specific, not distributed |
| Local rule | `.agents/rules/<name>/` | Repo-specific, not distributed |
| Local profile | `.agents/profiles/<name>.md` | Repo-specific, not distributed |

## Prerequisites

- [Go 1.26+](https://go.dev/dl/) — for building the MCP server
- [Tessl CLI](https://docs.tessl.io/introduction-to-tessl/installation) —
  for reviewing and evaluating kata

The repository's `.mcp.json` gives Claude Code two MCP servers.
Claude Code asks you to approve them the first time you open the
repository. The tessl server needs the Tessl CLI, and its reviews need
`tessl login`. The Playwright server needs Node.js, and it lets an
agent open the local site from `make dev` in a browser.

## Adding a skill

1. Use the `create-skill` skill or follow its workflow manually
2. Place in `skills/<name>/` for distributable,
   `.agents/skills/<name>/` for local
3. Symlink distributable skills into `.agents/skills/` for
   local use
4. Include CHANGELOG.md (Keep a Changelog format)
5. Include `references/ACKNOWLEDGMENTS.md` if drawing on
   external sources
6. Run `tessl review run` — target 95%+

## Adding a rule

1. Use the `create-rule` skill or follow its workflow manually
2. Place in `rules/<name>/` for distributable,
   `.agents/rules/<name>/` for local
3. Symlink distributable rules into `.agents/rules/`
4. Validate against the Quality Checklist in
   [`create-rule`](skills/create-rule/SKILL.md)
5. Include CHANGELOG.md and ACKNOWLEDGMENTS.md as needed

## Adding a profile

1. Use the `create-profile` skill or follow its workflow manually
2. Place in `profiles/<name>/<name>.md` for distributable,
   `.agents/profiles/<name>.md` for local
3. Symlink distributable profiles into `.agents/profiles/`
4. Include CHANGELOG.md (Keep a Changelog format)
5. Check that the scope matches the repository, that it does not
   overlap another profile, and that the rules it names exist

## Quality bar

- Skills must score 95%+ on `tessl review run`
- Rules must pass the Quality Checklist in `create-rule`
- All conventions in SKILL.md/RULE.md must be specific and
  literally enforceable
- Token cost matters — keep SKILL.md under 500 lines,
  RULE.md under 100 lines

## Commits

Follow Conventional Commits with lowercase descriptions:

    type(scope): description

See the `commit-conventions` skill for full details.

## Changelogs

- Follow Keep a Changelog format
- Blank lines around `###` headings
- Do not mention dev-only artifacts (`.tessl-plugin/`,
  `.tesslignore`, tessl.json)

## Design principles

- **Platform-agnostic** — no coupling to specific agents,
  MCP servers, or tooling
- **Progressive disclosure** — keep main files lean, move
  detail to `references/`
- **Explain the why** — reasoning over rigid ALWAYS/NEVER rules
- **Self-contained** — each artifact must work when installed
  standalone
