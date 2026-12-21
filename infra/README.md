# Infrastructure

AWS infrastructure for Open Kata (website + MCP server).

## Prerequisites

- AWS CLI configured (`aws configure`)
- IAM user with [iam-admin-policy.json](iam-admin-policy.json)

## IAM Policies

| File | Purpose | Apply to |
|------|---------|----------|
| [iam-admin-policy.json](iam-admin-policy.json) | Create/destroy infra, deploy | Your IAM user |
| [iam-ci-policy.json](iam-ci-policy.json) | Deploy code, publish skills to S3 | `openkata-ci` role |
| [iam-ci-trust-policy.json](iam-ci-trust-policy.json) | OIDC trust for GitHub Actions | `openkata-ci` role (trust relationships) |
| [iam-mcp-role-policy.json](iam-mcp-role-policy.json) | S3 read, DynamoDB access | `openkata-mcp-role` (Lambda execution) |
| [iam-web-role-mcp-policy.json](iam-web-role-mcp-policy.json) | S3 read, DynamoDB access | `openkata-web-role` (Lambda execution) |

## Create infrastructure (one-time)

Run in order:

```bash
# 1. Web server (Lambda + Function URL)
./infra/create-web-stack.sh

# 2. MCP server (Lambda + S3 + DynamoDB tables + Function URL)
#    Creates: openkata-downloads (counters), openkata-download-events (event log)
./infra/create-mcp-stack.sh

# 3. Route /mcp to MCP Lambda via CloudFront
./infra/add-mcp-to-cloudfront.sh

# 4. Add MCP permissions to web Lambda role
#    Console: IAM → Roles → openkata-web-role → Add inline policy
#    Paste contents of iam-web-role-mcp-policy.json
#    Name: openkata-web-mcp-access

# 5. Update CI role
#    Console: IAM → Roles → openkata-ci → Update inline policy
#    Replace with contents of iam-ci-policy.json

# 6. Cache /static/* at the edge (after a deploy that sets
#    Cache-Control on static files)
./infra/add-static-cache-behavior.sh

# 7. Compress pages at the edge with Brotli or gzip. Caches no page
#    that has no Cache-Control
./infra/add-html-compression.sh
```

## Deploy code

```bash
make deploy          # web server
make deploy-mcp      # MCP server (TODO)
```

## CI/CD (GitHub Actions)

### OIDC Setup (one-time, in AWS console)

1. IAM → Identity providers → Add provider
   - Type: OpenID Connect
   - URL: `https://token.actions.githubusercontent.com`
   - Audience: `sts.amazonaws.com`

2. IAM → Roles → Create role
   - Trusted entity: Custom trust policy
   - Paste contents of [iam-ci-trust-policy.json](iam-ci-trust-policy.json)
   - Role name: `openkata-ci`

3. Attach inline policy to the role:
   - Paste contents of [iam-ci-policy.json](iam-ci-policy.json)
   - Name: `openkata-deploy`

## Branch protection

[protect-main.sh](protect-main.sh) sets the ruleset
`main: require build` on `main`. It finds the ruleset by name and
updates it, or creates it, so it can run again. The ruleset requires:

- the `build` check from GitHub Actions
- one approval, and approval of the last push
- extra approval for unattributed changes
- merge commits only

Repository admins can bypass it, always.

Run it by hand with an admin `gh` login. No workflow runs it:

```bash
./infra/protect-main.sh
```

It prints the ruleset's ID and rules when it is done.
