---
status: Draft
depth: Standard
---

# Deploy Only What Is Released

## Story

As the maintainer, I want a push to `main` to deploy only when it
makes a release, and the workflows to run on current actions. Then a
merge that touches only specs or skills finishes in seconds, and the
runs carry no deprecation warnings.

## Background

- Since spec 0031, every push to `main` that changes a shipped file
  makes a release. The shipped files are those under `cmd/`,
  `internal/` and `web/`, and `go.mod` and `go.sum`
- The Deploy workflow still runs `deploy-web` and `deploy-mcp` on
  every push, as before spec 0031. A push with no release has
  changed no shipped file, so both jobs rebuild and upload the code
  that is already live
- The `release` job prints an empty version when the push makes no
  release. After a failed deploy, the next push still gets a
  version, because the changes since the last tag are still
  unreleased. A tag pushed by hand gets that tag's version
- The MCP server reports the release to clients, as
  `0.17.0+<commit>`, and the number is built in. So every release
  needs an MCP deploy, even when no MCP code changed. That was the
  case for v0.17.0
- GitHub runs actions that target Node.js 20 on Node.js 24 and warns
  about each one. See
  <https://github.blog/changelog/2025-09-19-deprecation-of-node-20-on-github-actions-runners/>.
  On 2026-11-30 the workflows used these actions on Node.js 20:
  - `aws-actions/configure-aws-credentials@v4`, in `deploy.yaml` and
    `publish.yaml`
  - `actions/checkout@v4`, in `publish.yaml` and
    `publish-on-merge.yaml`
  - `actions/setup-go@v5`, in `publish.yaml`
- `configure-aws-credentials` v6.0.0 moved to Node.js 24, and lists
  no other breaking change. It needs runner v2.327.1 or later, which
  GitHub-hosted runners have. `deploy.yaml` and `build.yaml` already
  use `checkout@v5` and `setup-go@v6`, which run on Node.js 24

## Requirements

### Deploys

- `deploy-web` and `deploy-mcp` run only when the `release` job
  reports a version. `publish-release` runs as today, after both
  succeed
- A push that makes no release runs only the `release` job. The run
  shows a notice that says nothing was deployed, and why
- A release tag pushed by hand on the head of `main` still deploys
  and releases
- A push after a failed deploy deploys and releases the changes that
  were not released, whatever the push itself changed
- Running a Deploy run of a release again deploys that release again.
  This is how unchanged code is redeployed, as is `make deploy`

### Actions

- No workflow uses an action that targets Node.js 20
- `deploy.yaml` and `publish.yaml` use
  `aws-actions/configure-aws-credentials@v6`
- `publish.yaml` and `publish-on-merge.yaml` use `actions/checkout@v5`.
  `publish.yaml` uses `actions/setup-go@v6`
- No run shows the Node.js 20 deprecation notice

### Docs

- `web/docs/contributing/release-site.md` says that a push without a
  release deploys nothing, and how to redeploy unchanged code

## Out of Scope

- Skipping the MCP deploy for a release that changes no MCP code. The
  release number it reports changes with every release
- Deploying on a schedule or from a manual workflow trigger
- Pinning actions to commit hashes

## Verification

- A merge that changes only specs or skills runs the `release` job,
  shows the notice and skips both deploys
- The next merge that changes a shipped file deploys both and
  releases, as today
- The Deploy, Publish and publish-on-merge runs show no Node.js 20
  notice
- The merge of this spec's pull request is itself a patch release,
  because it changes `release-site.md` under `web/`
